import json
from pathlib import Path
import re
import unittest


ROOT = Path(__file__).resolve().parents[2]
DOCS = ROOT / 'docs'
ORACLE = ROOT / 'toolchain/oracle'


class PortingDocumentationTests(unittest.TestCase):
    def test_product_toolchain(self):
        version = (ROOT / '.go-version').read_text().strip()
        self.assertRegex(version, r'^\d+\.\d+\.\d+$')
        self.assertEqual((ROOT / 'toolchain/go-version.txt').read_text().strip(), f'go{version}')
        for path in [ROOT / 'go.work', ROOT / 'src/go.mod', *ROOT.glob('src/third_party/*/go.mod')]:
            with self.subTest(path=path):
                contents = path.read_text()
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
        primary = json.loads((ORACLE / 'game-exe-functions.json').read_bytes())
        extra = json.loads((ORACLE / 'game-exe-supplement.json').read_bytes())
        for key in ['schema', 'oracle_id', 'file_sha256', 'path', 'format', 'image_base']:
            self.assertEqual(extra[key], primary[key], key)
        known = set()
        for manifest in [primary, extra]:
            for record in manifest['functions'] + manifest['data']:
                span = (int(record['address'], 16), record['size'])
                self.assertNotIn(span, known, record['name'])
                known.add(span)
        guide = (ORACLE / 'README.md').read_text(encoding='utf-8')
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
