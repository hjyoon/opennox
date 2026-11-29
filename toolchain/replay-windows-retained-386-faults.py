"""Diagnose existing 386 failures using exact retained executables, without rebuilding."""
from pathlib import Path
import collections
import hashlib
import json
import os
import shutil
import subprocess
import urllib.parse
import urllib.request
import zipfile

repo = Path.cwd().resolve()
report = Path(os.environ['REPORT_DIR']).resolve() / 'faults386'
report.mkdir(parents=True, exist_ok=False)
source = os.environ['SOURCE_REVISION']
artifact_id = os.environ['RETAINED_ARTIFACT_ID']
assert artifact_id.isdecimal()
assert subprocess.check_output(['git', 'rev-parse', 'HEAD'], text=True).strip() == source
api = 'https://api.github.com/repos/' + os.environ['GITHUB_REPOSITORY']
headers = {'Authorization': 'Bearer ' + os.environ['GH_TOKEN'], 'Accept': 'application/vnd.github+json'}


class ArtifactRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, response_headers, url):
        redirected = super().redirect_request(req, fp, code, msg, response_headers, url)
        if urllib.parse.urlsplit(req.full_url).netloc != urllib.parse.urlsplit(url).netloc:
            redirected.remove_header('Authorization')
        return redirected


opener = urllib.request.build_opener(ArtifactRedirect())


def request(path):
    return opener.open(urllib.request.Request(api + path, headers=headers), timeout=120)


def sha(path):
    with Path(path).open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


with request('/actions/artifacts/' + artifact_id) as response:
    artifact = json.load(response)
assert artifact['workflow_run']['head_sha'] == source and not artifact['expired']
assert artifact['name'] == 'opennox-server-windows-386'
(report / 'original-artifact.json').write_text(json.dumps(artifact, indent=2))
archive = report / 'retained.zip'
with request('/actions/artifacts/' + artifact_id + '/zip') as stream, archive.open('xb') as output:
    shutil.copyfileobj(stream, output)
assert archive.stat().st_size == artifact['size_in_bytes']
assert artifact['digest'] == 'sha256:' + sha(archive)
binaries = {}
with zipfile.ZipFile(archive) as bundle:
    assert bundle.read('source-revision.txt').decode('utf-8-sig').strip() == source
    manifest = json.loads(bundle.read('test-binaries.json').decode('utf-8-sig'))
    (report / 'original-summary.json').write_bytes(bundle.read('summary.json'))
    for package in ['server', 'legacy']:
        record = next(row for row in manifest if row['name'] == package + '.test.exe')
        executable = report / record['name']
        with bundle.open('test-binaries/' + record['name']) as stream, executable.open('xb') as output:
            shutil.copyfileobj(stream, output)
        assert executable.stat().st_size == record['bytes'] and sha(executable) == record['sha256']
        binaries[package] = dict(record=record, path=str(executable))

fixture_artifacts = report / 'native-fixture-artifacts'
fixture_artifacts.mkdir()
profile = os.environ.get('RETAINED_386_FAULT_PROFILE', 'retained-386-faults')
environment = dict(os.environ, GOTOOLCHAIN='local', GOARCH='386', CGO_ENABLED='1',
                   GOGC='100', GODEBUG='', GOMAXPROCS='2',
                   OPENNOX_LOCAL_TEST_ARTIFACTS=str(fixture_artifacts))
environment.pop('GOEXPERIMENT', None)
if profile == 'retained-386-readiness':
    environment.pop('GOMAXPROCS')
compiler = Path(environment['CC'])
assert compiler.name == 'i686-w64-mingw32-clang.exe' and compiler.is_file()
assert environment['CGO_CFLAGS'] == '-O2 -g'
(report / 'environment.json').write_text(json.dumps(dict(
    selected={name: environment.get(name) for name in ['GOARCH', 'CGO_ENABLED', 'GOGC', 'GODEBUG',
              'GOMAXPROCS', 'GOEXPERIMENT', 'CC', 'CXX', 'CGO_CFLAGS', 'CGO_CFLAGS_ALLOW',
              'OPENNOX_LOCAL_TEST_ARTIFACTS']},
    compiler_version=subprocess.check_output([str(compiler), '--version'], text=True),
    original_independent_C_probes_keep_native_386_compiler=True,
    native_test_executables_never_rebuilt=True), indent=2))
results = []


def replay(label, package, pattern, count=1, gc='100', *, runtime_env=None, timeout=1000):
    executable = binaries[package]['path']
    args = [executable, '-test.v=test2json', '-test.count=' + str(count),
            '-test.timeout=15m', '-test.run=' + pattern]
    env = dict(environment if runtime_env is None else runtime_env, GOGC=gc)
    raw, errors = report / (label + '.stdout.log'), report / (label + '.stderr.log')
    with raw.open('xb') as output, errors.open('xb') as error:
        try:
            process = subprocess.run(args, cwd=repo / 'src' / package, env=env,
                                     stdout=output, stderr=error, timeout=timeout)
            code = process.returncode
        except subprocess.TimeoutExpired:
            code = None
    events = report / (label + '.jsonl')
    with raw.open('rb') as stream, events.open('xb') as output, (report / (label + '.converter.stderr.log')).open('xb') as error:
        conversion = subprocess.run(['go', 'tool', 'test2json', '-t', '-p',
                                     'github.com/opennox/opennox/v1/' + package],
                                    stdin=stream, stdout=output, stderr=error, env=env, timeout=180)
    actions, unfinished = collections.Counter(), set()
    with events.open(encoding='utf-8') as stream:
        for line in stream:
            event = json.loads(line)
            name, action = event.get('Test'), event['Action']
            if name and action == 'run':
                unfinished.add(name)
            elif name and action in ['pass', 'skip', 'fail']:
                unfinished.discard(name)
                actions[action] += 1
    row = dict(label=label, package=package, source=source, args=args, GOGC=gc, timeout_seconds=timeout,
               GODEBUG=env.get('GODEBUG', ''), GOMAXPROCS=env.get('GOMAXPROCS'),
               binary_exit_code=code, binary_exit_hex=None if code is None else hex(code & 0xffffffff),
               converter_exit_code=conversion.returncode, actions=dict(actions),
               unfinished_tests=sorted(unfinished), stdout_sha256=sha(raw), stderr_sha256=sha(errors),
               executable_sha256=sha(executable), original_binary=binaries[package]['record'])
    assert row['executable_sha256'] == row['original_binary']['sha256']
    results.append(row)
    (report / 'results.json').write_text(json.dumps(results, indent=2))
    print(json.dumps(row), flush=True)


damage_pattern = '^TestDamagePredicatesInitialMemory4E1400$'
focused = {
    'retained-386-damage': ('legacy-damage', damage_pattern, 10),
    'retained-386-readiness': ('legacy-readiness', '^TestReadinessRawInitialMemory4E0960$', 50),
}
if profile in focused:
    prefix, pattern, repetitions = focused[profile]
    for label, gc, debug in (
        ('ordinary-gc', '100', ''),
        ('gc-stress', '10', ''),
        ('synchronous-preemption', '10', 'asyncpreemptoff=1'),
        ('fixed-stack', '10', 'gcshrinkstackoff=1'),
        ('synchronous-preemption-fixed-stack', '10', 'asyncpreemptoff=1,gcshrinkstackoff=1'),
    ):
        replay(prefix + '-' + label, 'legacy', pattern, count=repetitions, gc=gc,
               runtime_env=dict(environment, GODEBUG=debug), timeout=90)
else:
    gate_env = dict(environment)
    gate_env.pop('GOMAXPROCS')
    golem_gate_pattern = '^Test(SkeletonDeathOriginal54A310|GolemDeathOriginal549E90|UIStateTradeNativeValue)$'
    golem_mass_pattern = '^TestGolemDeathOriginal549E90$/^pc53_tozero$/^Go$/^golem-cache-10000000-divisor-12$'
    replay('legacy-skeleton-golem-trade-GC-stress', 'legacy', golem_gate_pattern,
           count=10, gc='10', runtime_env=gate_env)
    replay('legacy-golem-unmapped-mass-GC-stress', 'legacy', golem_mass_pattern,
           count=40, gc='10', runtime_env=gate_env)
    replay('legacy-golem-unmapped-mass-synchronous-preemption', 'legacy', golem_mass_pattern,
           count=40, gc='10', runtime_env=dict(gate_env, GODEBUG='asyncpreemptoff=1'))

    for index in range(10):
        replay('server-required-nil-cold-' + str(index), 'server', '^TestCurePoisonCast52CDB0NilTargetAndRequiredArgument$')
    replay('server-cure-poison-controls', 'server', '^TestCurePoisonCast52CDB0', count=10)
    replay('legacy-troll-original', 'legacy', '^TestTrollDeathOriginal54A270$', count=3)
    replay('legacy-troll-GC-stress', 'legacy', '^TestTrollDeathOriginal54A270$', count=3, gc='10')
    replay('legacy-damage-predicate-faults-GC-stress', 'legacy', damage_pattern, count=10, gc='10')
    replay('server-full-original', 'server', '.')
    replay('legacy-full-original', 'legacy', '.')
(report / 'scope.json').write_text(json.dumps(dict(
    profile=profile,
    diagnostic_only=True, no_rebuild_or_engine_or_runtime_or_test_changes=True,
    exact_retained_executables=binaries, artifact_zip_sha256=sha(archive),
    direct_binary_exit_separate_from_converter=True,
    original_failed_native_gate_still_failed=True), indent=2))
