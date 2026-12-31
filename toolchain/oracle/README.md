# GAME.EXE 원본 대조

기준 실행 파일은 Westwood Nox `GAME.EXE`, PE32/I386, 이미지 베이스 `0x00400000`이다.
SHA-256은 `0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a`다.
원본 게임 데이터는 저장소 외부에 둔다.

## 매니페스트

| 파일 | 용도 |
| --- | --- |
| [nox-2023-1003-01.json](nox-2023-1003-01.json) | 기준 설치본의 상대 경로, 파일 크기, SHA-256과 전체 트리 해시 |
| [game-exe-functions.json](game-exe-functions.json) | 코드·데이터 범위, 의미 이름과 근거, 공통 분기 목적지. Go 주소와 진입점 집계에 사용한다. |
| [game-exe-supplement.json](game-exe-supplement.json) | 과거 개별 시험이 따로 검증한 구간. 주 매니페스트와 경계가 다른 범위만 보존한다. |

[이전의 기능별 JSON 19개](https://github.com/hjyoon/opennox/tree/7336abd69dad43a4292b3bfd7d842805f7347722/toolchain/oracle)에
기록된 주소·길이·해시를 비교하면 길이가 0보다 큰 고유 범위가 117개다. 그중 61개는
주 매니페스트에 같은 범위가 있다. 나머지 56개는 보조 파일에 보존했다.

- 코드 11개는 DefaultDamage 본체, 호출 9곳과 콜백 저장 명령이다.
- 데이터 45개에는 정렬 구간 35개가 포함된다. 실행 섹션에 있는 정렬 바이트도 데이터로 분류한다.

일부는 주 매니페스트의 여러 구간을 합친 범위이거나 그 안의 한 명령이다. 아래 집계에는 더하지 않는다.

## 원본 코드 범위의 의미 기반 이름

| 검사 | 확인 결과 |
| --- | --- |
| 주 매니페스트 | 코드 범위 13,688개, 고유 시작 주소 13,648개, 데이터 범위 2,572개, 공통 분기 목적지 60개 |
| 실행 파일에서 참조한 진입 주소 | 8,118개 중 8,118개에 등록 이름이 있다. |
| Go 선언 | 앱 6,256개, 번들 라이브러리 13개 주소 모두 의미 이름이 있다. ABI용 C 내보내기 이름에 주소만 남은 2,014개 주소도 Go 선언과 연결된다. |
| 실행 섹션 | `.text` 1,569,302바이트 중 1,521,415바이트는 등록 범위가 덮고, 나머지 47,887바이트는 정렬 패턴이다. `optimus`는 4,096바이트 전체를 확인했다. |
| 동적 대상의 분기 | 간접 호출 717곳, 간접 점프 9곳의 분기 문맥을 확인했다. |

`functions`에는 함수 본체, 한 함수 안의 분기·호출 지점, 길이가 다른 검증 범위가 함께 있다.
심볼 표가 없는 실행 파일이므로 이 숫자로 전체 독립 함수 수를 확정할 수 없다.
[Ghidra와 예전 소스의 함수 후보](verification.md#독립-함수-후보의-경계-대조)를
[당시의 참조 검사와 합친 결과](verification.md#캠페인-자동-저장과-로드-확인-콜백)는
고유 진입 주소 8,185개다. 현재 스캐너가 직접 찾는 주소 8,118개와 조사 방법이 다르다.
[함수와 필드 명명 규칙](../../docs/refactoring.md#go-names)을 적용하고,
[동작 차이](../../docs/original-differences.md)는 코드 범위와 별도로 기록한다.

[간접 호출 경계 시험](verification.md#원본-간접-호출-717곳의-호출-경계)은
717곳에서 원본 호출 명령을 실행해 목적지와 복귀 위치 등을 확인했다. 입력과 콜백 응답은
시험에서 준비했다. [주변 처리까지 실행한 시나리오](verification.md#간접-분기-통합-시나리오-집계)는
별도로 보관한 시험을 합쳐 호출 407곳을 포함한다. [간접 점프 9곳](verification.md#간접-점프의-실행-검증)도
실행했다. 실제 장치의 응답과 모든 가능한 호출 대상까지 검증한 범위로 해석하면 안 된다.

## 실행 파일과 Go 소스 대조

아래 명령은 저장소 루트에서 실행한다. 예시의 게임 폴더는 저장소와 같은 상위 디렉터리에 있는
`Nox`다. Go 명령은 `-C src`로 이동하므로 원본 경로가 `../../Nox`가 된다.
`code-verify`는 기준 설치본 목록에 등록된 `GAME.EXE`의 해시를 확인하고 지정한 코드·데이터
구간을 대조한다. 나머지 게임 파일의 일치 여부는 [전체 설치본 검증](#전체-설치본-검증)에서 확인한다.

```sh
CGO_ENABLED=0 ./scripts/go.sh -C src run ./internal/noxoracle code-verify \
  -root ../../Nox -manifest ../toolchain/oracle/game-exe-functions.json \
  -oracle-manifest ../toolchain/oracle/nox-2023-1003-01.json -go-source .
CGO_ENABLED=0 ./scripts/go.sh -C src run ./internal/noxoracle code-verify \
  -root ../../Nox -manifest ../toolchain/oracle/game-exe-supplement.json \
  -oracle-manifest ../toolchain/oracle/nox-2023-1003-01.json
```

Windows에서는 PowerShell에서 `$env:CGO_ENABLED = '0'`을 지정하고 `./scripts/go.sh` 대신
`.\scripts\go.ps1`을 사용한다. 여러 줄로 나뉜 명령은 줄 끝의 `\`를 빼고 한 줄로 입력한다.

### 원본 진입점 주소 집계

[진입점 스캐너](find-game-exe-function-entries.py)는 Python 3과 Capstone을 사용한다.
Capstone 5.0.6에서 확인했다. JSON 보고서가 필요하면 `--json`에 새 파일 경로를 지정한다.

```sh
python3 -B toolchain/oracle/find-game-exe-function-entries.py --exe ../Nox/GAME.EXE
python3 -B -m unittest discover -s toolchain/oracle -p test_find_game_exe_function_entries.py
```

`entries`의 `registered_names`가 등록 여부를 나타낸다. `executable_section_coverage`는
겹치는 범위를 한 번만 센다. `gaps`의 끝 주소는 포함하지 않는다. `unresolved_indirect_sites`는
목적지를 하나로 고정할 수 없는 위치다. `unresolved_indirect_contexts`와 키를 대조해
[분기 문맥](verification.md#간접-분기의-대상과-호출-근거)이 없는 위치를 찾는다.
`resolved_switch_targets`에는 분기표의 순서와 중복 목적지가 보존된다.

## 전체 설치본 검증

[Makefile](../../Makefile)의 전체 검증은 기준 트리와 동일한 사본을 요구한다.
설치 경로나 사용자 저장 파일이 섞인 플레이 폴더는 이 검사의 입력으로 적합하지 않을 수 있다.
`oracle-test`는 NXZ 압축·해제 전후에 설치본과 주 매니페스트를 검사한다.
보조 매니페스트와 Go 선언은 [위의 두 명령](#실행-파일과-go-소스-대조)으로 따로 확인한다.

```sh
CGO_ENABLED=0 make oracle-test NOX_ORACLE_ROOT=../Nox
```

PowerShell에서는 트리 자체를 다음과 같이 검증한다.

```powershell
$env:CGO_ENABLED = '0'
.\scripts\go.ps1 -C src run ./internal/noxoracle verify -root ../../Nox -manifest ../toolchain/oracle/nox-2023-1003-01.json
```

`seal`은 일반 파일을 상대 경로 순으로 정렬해 `경로 NUL 크기 NUL 파일 SHA-256 LF`를 이어 붙인
해시를 `tree_sha256`에 기록한다. 심볼릭 링크·특수 파일, 대소문자 충돌과 이식 불가능한 경로를
거부한다. 기준을 추가할 때는 기존 파일을 보존하고 새 ID와 파일명으로 검토한다.

[단계별 실행 근거](verification.md) · [초기 검증 자료](../../docs/porting-completion.md#이전-검증-기록) · [플랫폼 검증 현황](../../docs/porting-completion.md)
