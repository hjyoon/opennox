#!/usr/bin/env python3
"""Summarize the documented OpenNox comparisons and check their references."""

import argparse
from bisect import bisect_right
from collections import Counter
from dataclasses import dataclass
from functools import cache
import json
from pathlib import Path
import re
import sys
from urllib.parse import unquote, urlsplit


ROOT = Path(__file__).resolve().parents[1]
INDEX = ROOT / "docs/original-differences.md"
REPORT = ROOT / "docs/porting-completion.md"
PLATFORM_RESULTS = ROOT / "docs/platform-verification.json"
ORACLE = ROOT / "toolchain/oracle"
STATES = {
    "verified": "확인 완료",
    "partial": "부분 확인",
    "unverified": "미확인",
    "deferred": "보류",
    "intentional": "의도적 차이",
}
PENDING = ("partial", "unverified", "deferred")
GROUPS = {
    "C": "호환성 차이와 보호 동작",
    "E": "요청 기능",
    "N": "멀티플레이와 접속",
    "U": "UI와 입력",
    "G": "게임플레이·저장·상점·캠페인",
    "R": "성능과 진단",
    "Q": "원본 대조",
}
PLATFORMS = {"linux/amd64": "Linux amd64", "windows/amd64": "Windows amd64", "darwin/arm64": "macOS arm64"}
PRODUCTS = ("client", "client-hd", "server", "server-hd")
CHECKS = {
    "build": "빌드",
    "help": "`-h` 실행",
    "headless": "헤드리스 경기",
}
RESULTS = {"pass": "통과", "fail": "실패", "blocked": "환경 오류", "unrun": "미실행"}
LINK = re.compile(r"\]\(([^()\s]+)\)")
RECORD = re.compile(r'^\| ([CEGNQRU]\d+) (.*?) <a id="([a-z]\d+)"></a> \| ')
PE_ADDRESS = re.compile(r"(?<![\w])(?:0[xX])?(00[4-9][0-9a-fA-F]{5})(?![\w])")
GO_SYMBOL = re.compile(r"\b[A-Za-z_]\w*_[0-9A-Fa-f]{6,8}\b")
GO_DECL = re.compile(
    r"^[ \t]*(?:func[ \t]+(?:\([^\n()]*\)[ \t]+)?|(?:type|var|const)[ \t]+)([A-Za-z_]\w*)\b",
    re.M,
)


@dataclass(frozen=True)
class Record:
    key: str
    title: str
    path: Path
    line: str
    status: str

    @property
    def link(self):
        return self.path.relative_to(INDEX.parent).as_posix() + "#" + self.key.lower()


@cache
def read(path):
    return path.read_text(encoding="utf-8")


def unique_keys(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"duplicate JSON key {key!r}")
        result[key] = value
    return result


def invalid_number(value):
    raise ValueError(f"invalid JSON number {value}")


def read_json(path):
    try:
        return json.loads(read(path), object_pairs_hook=unique_keys, parse_constant=invalid_number)
    except ValueError as err:
        raise ValueError(f"{path.name}: {err}") from err


def read_records():
    by_label = {label: key for key, label in STATES.items()}
    result = {}
    for path in (INDEX, *sorted(INDEX.parent.joinpath("original").glob("*.md"))):
        for line in read(path).splitlines():
            match = RECORD.match(line)
            if not match:
                continue
            key, title, anchor = match.groups()
            label = line.removesuffix(" |").rsplit(" | ", 1)[-1]
            if key in result or anchor != key.lower():
                raise ValueError(f"{path.name}: duplicate or mismatched record ID {key}")
            if label not in by_label:
                raise ValueError(f"{path.name}: missing or unknown status for {key}")
            result[key] = Record(key, title, path, line, by_label[label])
    indexed = set()
    for kind, first, last in re.findall(r"\[([CEGNQRU])(\d+)–\1(\d+)\]", read(INDEX)):
        indexed.update(f"{kind}{number:02d}" for number in range(int(first), int(last) + 1))
    if indexed != result.keys():
        raise ValueError(f"Record IDs differ from the index: {sorted(indexed ^ result.keys())}")
    return result


@cache
def markdown_anchors(path):
    content = read(path)
    anchors = set(re.findall(r'<(?:a|span) (?:id|name)="([^"]+)"', content))
    for heading in re.findall(r"^#{1,6} (.+)$", content, re.M):
        anchors.add(re.sub(r"[^\w\- ]", "", heading.strip().lower()).replace(" ", "-"))
    return anchors


@cache
def check_link(anchor_path, url):
    parsed = urlsplit(url)
    if parsed.scheme or parsed.netloc:
        return None
    target = (anchor_path.parent / unquote(parsed.path)).resolve() if parsed.path else anchor_path
    if not target.is_relative_to(ROOT) or not target.exists():
        raise ValueError(f"missing target {url}")
    fragment = unquote(parsed.fragment)
    lines = re.fullmatch(r"L([1-9]\d*)(?:-L([1-9]\d*))?", fragment)
    if lines:
        first = int(lines[1])
        last = int(lines[2] or lines[1])
        if not (first <= last <= len(read(target).splitlines())):
            raise ValueError(f"line outside target {url}")
    elif fragment and target.suffix == ".md":
        if fragment not in markdown_anchors(target):
            raise ValueError(f"missing anchor {url}")
    return target


def read_original_ranges():
    spans = []
    for filename in ("game-exe-functions.json", "game-exe-supplement.json"):
        manifest = read_json(ORACLE / filename)
        for key in ("functions", "data", "jump_continuations"):
            for record in manifest.get(key, []):
                start = int(record["address"], 16)
                spans.append((start, start + record.get("size", 1)))
    starts, ends = [], [0]
    for start, end in sorted(spans):
        starts.append(start)
        ends.append(max(ends[-1], end))
    return starts, ends


def audit(records):
    starts, ends = read_original_ranges()
    symbols = {}
    needed = {symbol for r in records.values() for symbol in GO_SYMBOL.findall(r.line)}
    for path in (ROOT / "src").rglob("*.go"):
        if path.name.endswith("_test.go") or "testdata" in path.parts:
            continue
        for match in GO_DECL.finditer(path.read_text(encoding="utf-8")):
            if match[1] in needed:
                symbols.setdefault(match[1], set()).add(path.relative_to(ROOT).as_posix())
    report = {}
    issues = []
    for entry in records.values():
        sources, tests, comparisons = set(), set(), set()
        for url in LINK.findall(entry.line):
            try:
                path = check_link(entry.path, url)
            except ValueError as err:
                issues.append(f"{entry.key}: {err}")
                continue
            if path is None or not path.is_file():
                continue
            name = path.relative_to(ROOT).as_posix()
            scenario = name.startswith("scripts/e2e/") and path.suffix in {".yaml", ".json"}
            if path.name.endswith("_test.go") or scenario:
                tests.add(name)
            elif name.startswith("src/") and path.suffix in {".go", ".c", ".h"} and "testdata" not in path.parts:
                sources.add(name)
            elif "testdata" in path.parts or name.startswith("toolchain/oracle/"):
                comparisons.add(name)
        matched_symbols = {
            symbol: sorted(symbols[symbol]) for symbol in sorted(set(GO_SYMBOL.findall(entry.line)) & symbols.keys())
        }
        addresses = {int(value, 16) for value in PE_ADDRESS.findall(LINK.sub("", entry.line))}
        inside = [addr for addr in sorted(addresses) if addr < ends[bisect_right(starts, addr)]]
        report[entry.key] = {
            "status": entry.status,
            "title": entry.title,
            "record": "docs/" + entry.link,
            "implementation_links": sorted(sources),
            "source_symbols": matched_symbols,
            "test_links": sorted(tests),
            "comparison_links": sorted(comparisons),
            "addresses_in_manifests": [f"0x{addr:08X}" for addr in inside],
            "other_address_literals": [f"0x{addr:08X}" for addr in sorted(addresses - set(inside))],
        }
    if issues:
        raise ValueError("\n".join(issues))
    return report


def status_tables(records, evidence):
    out = ["| 분류 | 전체 | " + " | ".join(STATES.values()) + " |",
           "| --- |" + " ---: |" * (len(STATES) + 1)]
    for prefix, group in GROUPS.items():
        counts = Counter(r.status for r in records.values() if r.key.startswith(prefix))
        out.append(f"| {group} | {sum(counts.values()):,} | " + " | ".join(f"{counts[k]:,}" for k in STATES) + " |")
    total = Counter(r.status for r in records.values())
    count = sum(total.values())
    out.append(f"| 합계 | {count:,} | " + " | ".join(f"{total[k]:,}" for k in STATES) + " |")
    closed = total["verified"] + total["intentional"]
    pending = sum(total[k] for k in PENDING)
    source_count = sum(bool(r["implementation_links"] or r["source_symbols"]) for r in evidence.values())
    test_count = sum(bool(r["test_links"]) for r in evidence.values())
    address_count = sum(bool(r["addresses_in_manifests"]) for r in evidence.values())
    out.extend([
        "",
        f"기록된 검증 범위에서 판정이 끝난 항목은 **{closed:,}/{count:,}건 ({closed / count:.1%})**이다.",
        f"이 중 {total['verified']:,}건은 확인 완료, {total['intentional']:,}건은 의도적 차이다. 남은 항목은 {pending:,}건이다.",
        "",
        "| 저장소에서 자동으로 확인한 근거 | 연결된 항목 |",
        "| --- | ---: |",
        f"| 구현 파일 링크 또는 Go 선언 | {source_count:,} |",
        f"| Go 회귀 또는 E2E 시나리오 링크 | {test_count:,} |",
        f"| 원본 매니페스트가 덮는 주소 | {address_count:,} |",
    ])
    return "\n".join(out)


def require_fields(value, expected, location):
    if not isinstance(value, dict) or set(value) != set(expected):
        raise ValueError(f"{PLATFORM_RESULTS.name}: expected {', '.join(expected)} in {location}")


def platform_tables(evidence):
    require_fields(evidence, ("go", "cgo_enabled", "targets"), "root")
    version = evidence["go"]
    if not isinstance(version, str) or not re.fullmatch(r"go\d+\.\d+\.\d+", version):
        raise ValueError(f"{PLATFORM_RESULTS.name}: expected the Go version including the patch number")
    if evidence["cgo_enabled"] is not False:
        raise ValueError(f"{PLATFORM_RESULTS.name}: product checks require cgo_enabled=false")
    require_fields(evidence["targets"], PLATFORMS, "targets")
    out = [f"`{version}`에서 `CGO_ENABLED=0`을 설정해 빌드했다.",
           "",
           "| 플랫폼 | Go 대상 | 검증 리비전 | " + " | ".join(CHECKS.values()) + " |",
           "| --- | --- | --- |" + " ---: |" * len(CHECKS)]
    totals = {check: Counter() for check in CHECKS}
    details = []
    for go_target, name in PLATFORMS.items():
        target = evidence["targets"][go_target]
        require_fields(target, ("revision", "products"), go_target)
        revision = target["revision"]
        if not isinstance(revision, str) or not re.fullmatch(r"[0-9a-f]{40}", revision):
            raise ValueError(f"Expected a full Git revision for {go_target}")
        require_fields(target["products"], PRODUCTS, f"{go_target} products")
        counts = {check: Counter() for check in CHECKS}
        for product in PRODUCTS:
            result = target["products"][product]
            require_fields(result, CHECKS, f"{go_target} {product}")
            for check, observed in result.items():
                if not isinstance(observed, str) or observed not in RESULTS:
                    raise ValueError(f"Invalid result for {go_target} {product} {check}: {observed!r}")
                counts[check][observed] += 1
            details.append(f"| {name} | `{product}` | " + " | ".join(RESULTS[result[k]] for k in CHECKS) + " |")
        for check in CHECKS:
            totals[check].update(counts[check])
        commit = f"[`{revision[:9]}`](https://github.com/hjyoon/opennox/commit/{revision})"
        out.append(f"| {name} | `{go_target}` | {commit} | " + " | ".join(check_count(counts[k]) for k in CHECKS) + " |")
    out.append("| 합계 | 세 플랫폼 | — | " + " | ".join(check_count(totals[k]) for k in CHECKS) + " |")
    out.extend(["", "<details>", "<summary>제품별 결과</summary>", "",
                "| 플랫폼 | 제품 | " + " | ".join(CHECKS.values()) + " |",
                "| --- | --- |" + " --- |" * len(CHECKS),
                *details, "", "</details>"])
    return "\n".join(out)


def check_count(counts):
    return f"{counts['pass']}/{sum(counts.values())}"


def replace_report_block(text, name, body):
    start = f"<!-- porting-status {name} start -->"
    end = f"<!-- porting-status {name} end -->"
    if text.count(start) != 1 or text.count(end) != 1:
        raise ValueError(f"Missing or duplicate markers in {REPORT.name}: {name}")
    before, rest = text.split(start, 1)
    _, after = rest.split(end, 1)
    return f"{before}{start}\n\n{body}\n\n{end}{after}"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    action = parser.add_mutually_exclusive_group()
    action.add_argument("--check", action="store_true", help="validate records and the checked-in report")
    action.add_argument("--write", action="store_true", help="refresh the tables in docs/porting-completion.md")
    action.add_argument("--pending", action="store_true", help="list partial, unverified and deferred records")
    action.add_argument("--json", action="store_true", help="print per-record status and source evidence")
    args = parser.parse_args()
    try:
        records = read_records()
        if args.pending:
            for row in records.values():
                if row.status in PENDING:
                    print(f"{row.key}\t{STATES[row.status]}\tdocs/{row.link}\t{row.title}")
            return 0
        evidence = audit(records)
        if args.json:
            print(json.dumps(evidence, ensure_ascii=False, indent=2))
            return 0
        progress = status_tables(records, evidence)
        platforms = platform_tables(read_json(PLATFORM_RESULTS))
        if args.check or args.write:
            old = read(REPORT)
            new = replace_report_block(old, "platforms", platforms)
            new = replace_report_block(new, "records", progress)
            if args.write:
                if new != old:
                    REPORT.write_text(new, encoding="utf-8")
            elif new != old:
                raise ValueError("porting-completion.md is out of date. Run toolchain/porting-status.py --write")
            print(f"{len(records):,} records checked")
        else:
            print(platforms)
            print()
            print(progress)
        return 0
    except (OSError, ValueError, KeyError) as err:
        print(f"porting-status: {err}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
