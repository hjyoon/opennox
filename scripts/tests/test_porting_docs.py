import hashlib
import json
from pathlib import Path
import re
import runpy
import subprocess
import unittest


ROOT = Path(__file__).resolve().parents[2]
DOCS = ROOT / 'docs'
ORACLE = ROOT / 'toolchain/oracle'
STATUS = runpy.run_path(str(ROOT / 'toolchain/porting-status.py'))


class PlatformResultsTests(unittest.TestCase):
    def setUp(self):
        self.results = STATUS['read_json'](STATUS['PLATFORM_RESULTS'])

    def test_checked_in_results_match_the_product_tables(self):
        report = (DOCS / 'porting-completion.md').read_text(encoding='utf-8')
        self.assertIn(STATUS['platform_tables'](self.results), report)

    def test_every_required_product_counts(self):
        for target in self.results['targets'].values():
            for product in target['products'].values():
                product.update(build='pass', help='pass', headless='pass')
        server = self.results['targets']['linux/amd64']['products']['server']
        for state in ['unrun', 'blocked', 'fail']:
            with self.subTest(state=state):
                server['headless'] = state
                table = STATUS['platform_tables'](self.results)
                self.assertIn('| 4/4 | 4/4 | 3/4 |', table)
                self.assertIn('| 12/12 | 12/12 | 11/12 |', table)
        for invalid in ['na', None, True, []]:
            with self.subTest(invalid=invalid), self.assertRaises(ValueError):
                server['headless'] = invalid
                STATUS['platform_tables'](self.results)

    def test_reject_ambiguous_metadata(self):
        for change in [{'revision': '0' * 40}, {'cgo_enabled': 0}, {'cgo_enabled': True},
                       {'go': 'go1.27'}, {'targets': []}]:
            with self.subTest(change=change), self.assertRaises(ValueError):
                STATUS['platform_tables'](self.results | change)
        with self.assertRaisesRegex(ValueError, 'duplicate JSON key'):
            json.loads('{"build":"fail","build":"pass"}', object_pairs_hook=STATUS['unique_keys'])


class PortingDocumentationTests(unittest.TestCase):
    def test_local_links_and_tables(self):
        # Check exact spellings against the index even on a case-insensitive filesystem.
        paths = subprocess.check_output(['git', 'ls-files', '-z'], cwd=ROOT).decode('utf-8').split('\0')
        known = {name for name in paths if name}
        known.update(parent.as_posix() for name in paths for parent in Path(name).parents)
        for name in paths:
            if not name.endswith('.md'):
                continue
            path = ROOT / name
            with self.subTest(path=name):
                width = None
                fence = None
                for n, line in enumerate(path.read_text(encoding='utf-8').splitlines(), 1):
                    if fence:
                        if line.startswith(fence):
                            fence = None
                        continue
                    if line.startswith(('```', '~~~')):
                        fence = line[:3]
                        continue
                    if line.startswith('|'):
                        cells = len(re.split(r'(?<!\\)\|', line.rstrip().removeprefix('|').removesuffix('|')))
                        if width is None:
                            width = cells
                        self.assertEqual(cells, width, f'Uneven table at line {n}')
                    else:
                        width = None
                    urls = STATUS['LINK'].findall(line) + re.findall(r'\b(?:href|src)="([^"]+)"', line)
                    for url in urls:
                        try:
                            target = STATUS['check_link'](path, url.strip('<>'))
                        except ValueError as err:
                            self.fail(f'Line {n}: {err}')
                        if target is not None and target.relative_to(ROOT).as_posix() not in known:
                            self.fail(f'Line {n}: untracked or miscapitalized target {url}')
                self.assertIsNone(fence, 'Unclosed code fence')

    def test_native_reference_seals(self):
        seals = sorted((ROOT / 'toolchain/native-baselines').glob('*/seal.json'))
        self.assertTrue(seals)
        for path in seals:
            for record in STATUS['read_json'](path)['frozen_files']:
                with self.subTest(seal=path, payload=record['payload']):
                    payload = (path.parent / record['payload']).read_bytes()
                    self.assertEqual(len(payload), record['bytes'])
                    self.assertEqual(hashlib.sha256(payload).hexdigest(), record['sha256'])

    def test_product_toolchain(self):
        version = (ROOT / '.go-version').read_text().strip()
        self.assertRegex(version, r'^\d+\.\d+\.\d+$')
        self.assertEqual((ROOT / 'toolchain/go-version.txt').read_text().strip(), f'go{version}')
        for path in [ROOT / 'go.work', ROOT / 'src/go.mod', *ROOT.glob('src/third_party/*/go.mod')]:
            with self.subTest(path=path):
                contents = path.read_text(encoding='utf-8')
                self.assertIn(f'go {version}', contents.splitlines())
                for pin in re.findall(r'^toolchain (\S+)$', contents, re.M):
                    self.assertEqual(pin, f'go{version}')
        for path in [ROOT / 'README.md', ROOT / 'toolchain/README.md', *DOCS.glob('build-*.md')]:
            with self.subTest(path=path):
                pins = re.findall(r'\b(?:Go |go)(\d+\.\d+\.\d+)', path.read_text(encoding='utf-8'))
                self.assertEqual(set(pins), {version})

    def test_product_targets(self):
        for path in [ROOT / 'README.md', DOCS / 'porting-completion.md']:
            with self.subTest(path=path):
                pairs = re.findall(r'^\| [^|]+ \| `(\w+/\w+)` \|', path.read_text(encoding='utf-8'), re.M)
                self.assertCountEqual(pairs, ['linux/amd64', 'windows/amd64', 'darwin/arm64'])

    def test_reference_ranges(self):
        primary = STATUS['read_json'](ORACLE / 'game-exe-functions.json')
        extra = STATUS['read_json'](ORACLE / 'game-exe-supplement.json')
        installation = STATUS['read_json'](ORACLE / f"{primary['oracle_id']}.json")
        self.assertEqual(installation['id'], primary['oracle_id'])
        files = installation['files']
        self.assertEqual(installation['file_count'], len(files))
        self.assertEqual(installation['total_bytes'], sum(r['size'] for r in files))
        digest = hashlib.sha256()
        for row in files:
            digest.update(f"{row['path']}\0{row['size']}\0{row['sha256']}\n".encode())
        self.assertEqual(digest.hexdigest(), installation['tree_sha256'])
        hashes = [r['sha256'] for r in files if r['path'] == primary['path']]
        self.assertEqual(hashes, [primary['file_sha256']])
        for key in ['schema', 'oracle_id', 'file_sha256', 'path', 'format', 'image_base']:
            self.assertEqual(extra[key], primary[key], key)
        known = set()
        for manifest in [primary, extra]:
            for record in manifest['functions'] + manifest['data']:
                span = (int(record['address'], 16), record['size'])
                self.assertNotIn(span, known, record['name'])
                known.add(span)
        guide = (ORACLE / 'README.md').read_text(encoding='utf-8')
        self.assertIn(primary['file_sha256'], guide)
        self.assertIn(primary['format'], guide)
        self.assertIn(primary['image_base'], guide)
        starts = {int(r['address'], 16) for r in primary['functions']}
        for label, count in [
            ('코드 범위', len(primary['functions'])), ('고유 시작 주소', len(starts)),
            ('데이터 범위', len(primary['data'])), ('공통 분기 목적지', len(primary['jump_continuations'])),
        ]:
            self.assertIn(f'{label} {count:,}개', guide)
        self.assertIn(f"코드 {len(extra['functions'])}개", guide)
        self.assertIn(f"데이터 {len(extra['data'])}개", guide)

    def test_difference_index_and_anchors(self):
        index = DOCS / 'original-differences.md'
        contents = index.read_text(encoding='utf-8')
        records = {}
        for path in [index, *sorted((DOCS / 'original').glob('*.md'))]:
            lines = path.read_text(encoding='utf-8').splitlines()
            for n, line in enumerate(lines):
                match = re.match(r'^\| ([A-Z]\d+) ', line)
                if not match:
                    continue
                key = match[1]
                self.assertNotIn(key, records)
                self.assertTrue(lines[n - 1].startswith('| '), f'Broken table at {key}')
                self.assertIn(f'<a id="{key.lower()}"></a>', line.split(' | ', 1)[0])
                records[key] = path
        indexed = set()
        for kind, first, last, dest in re.findall(r'\[([A-Z])(\d+)–\1(\d+)\]\(([^)]+)\)', contents):
            path = index if dest.startswith('#') else DOCS / dest
            for number in range(int(first), int(last) + 1):
                key = f'{kind}{number:02d}'
                self.assertEqual(records.get(key), path, key)
                indexed.add(key)
        self.assertSetEqual(set(records), indexed)

    def test_comparison_links(self):
        targets = {}
        for path in ORACLE.glob('*.md'):
            text = path.read_text(encoding='utf-8')
            for target, fragment in re.findall(r'\]\((\.\./\.\./docs/original[^)#]*)#([^)]+)\)', text):
                self.assertNotRegex(fragment, r'^L\d+', 'Use the record ID instead of a moving line number')
                if re.fullmatch(r'[a-z]\d+', fragment):
                    if target not in targets:
                        data = (path.parent / target).read_text(encoding='utf-8')
                        targets[target] = set(re.findall(r'<a id="([a-z]\d+)">', data))
                    self.assertIn(fragment, targets[target], target)
