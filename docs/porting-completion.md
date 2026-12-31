# 플랫폼 포팅 검증 현황

[지원 대상](../README.md#supported-platforms)은 Linux amd64, Windows amd64, macOS arm64다.
플랫폼마다 일반·HD 클라이언트와 일반·HD 전용 서버를 검증한다.
아래 표는 **각 플랫폼에서 검증한 커밋**을 기준으로 한다. 세 플랫폼의 검증 시점은 다를 수 있다.
[원본 동작과의 차이](#원본과의-차이-기록)는 별도로 집계한다.

## 제품 빌드와 시작

제품은 Mac에서 빌드했다. Go 버전, 아키텍처, cgo 설정, Git 리비전, XWIS 모듈과
일반·HD 및 클라이언트·서버 태그를 확인했다.
`-h`의 통과 조건은 도움말 출력과 종료 코드 0이다. [제품 검증 방법](../toolchain/README.md#빌드-검증)

<!-- porting-status platforms start -->

`go1.27.5`에서 `CGO_ENABLED=0`을 설정해 빌드했다.

| 플랫폼 | Go 대상 | 검증 리비전 | 빌드 | `-h` 실행 | 헤드리스 경기 |
| --- | --- | --- | ---: | ---: | ---: |
| Linux amd64 | `linux/amd64` | [`23ede703e`](https://github.com/hjyoon/opennox/commit/23ede703e4f3f2c1d3df0fe8ce5310b6b58d068a) | 4/4 | 4/4 | 4/4 |
| Windows amd64 | `windows/amd64` | [`2f36b1011`](https://github.com/hjyoon/opennox/commit/2f36b1011deeca7a1b941f5b1c6083213891cc7d) | 4/4 | 4/4 | 4/4 |
| macOS arm64 | `darwin/arm64` | [`23ede703e`](https://github.com/hjyoon/opennox/commit/23ede703e4f3f2c1d3df0fe8ce5310b6b58d068a) | 4/4 | 4/4 | 4/4 |
| 합계 | 세 플랫폼 | — | 12/12 | 12/12 | 12/12 |

<details>
<summary>제품별 결과</summary>

| 플랫폼 | 제품 | 빌드 | `-h` 실행 | 헤드리스 경기 |
| --- | --- | --- | --- | --- |
| Linux amd64 | `client` | 통과 | 통과 | 통과 |
| Linux amd64 | `client-hd` | 통과 | 통과 | 통과 |
| Linux amd64 | `server` | 통과 | 통과 | 통과 |
| Linux amd64 | `server-hd` | 통과 | 통과 | 통과 |
| Windows amd64 | `client` | 통과 | 통과 | 통과 |
| Windows amd64 | `client-hd` | 통과 | 통과 | 통과 |
| Windows amd64 | `server` | 통과 | 통과 | 통과 |
| Windows amd64 | `server-hd` | 통과 | 통과 | 통과 |
| macOS arm64 | `client` | 통과 | 통과 | 통과 |
| macOS arm64 | `client-hd` | 통과 | 통과 | 통과 |
| macOS arm64 | `server` | 통과 | 통과 | 통과 |
| macOS arm64 | `server-hd` | 통과 | 통과 | 통과 |

</details>

<!-- porting-status platforms end -->

- macOS arm64는 Apple Silicon에서 실행했다. Linux amd64는 Docker Desktop의 amd64 컨테이너에서 실행했다.
- Windows amd64는 `archcraft`를 경유해 교차 빌드한 실행 파일을 전송하고, SHA-256을
  대조한 뒤 Windows `10.0.26300.0`의 OpenSSH 세션 0에서 직접 실행했다.

## 동작 검증

- 세 플랫폼의 일반·HD 클라이언트에서 CTF, FlagBall 점수와 왕관 획득·반납을 검증했다.
  헤드리스 화면과 무음 출력을 사용했다. [멀티플레이 목표 시나리오](../scripts/e2e/host-game-objective-modes.yaml)
- 세 플랫폼의 일반·HD 전용 서버에서 So_Beach 시작, Estate·Trilevel·Estate 전환과 종료 코드 0을 확인했다.
  로컬 HTTP 요청으로 맵 전환과 종료를 요청했다. [전용 서버 회귀 절차](../scripts/run-headless-server-e2e.sh)
- macOS arm64에서 `CGO_ENABLED=0` 단축 시험 45개 패키지와 번들 맵 스크립트 회귀가 통과했다.
  UDP 스트림 `netstr` 시험은 Linux amd64에서 43개, Windows amd64에서 44개가 통과했다.
  Windows에서 소켓 읽기 가능 여부, 점유 포트 재시도와 로비 참가 26개 시나리오를 확인했다.
  [Go 회귀 시험](refactoring.md#go-regression-tests) · [로비 참가 시험](../src/gui_noxworld_join_native_test.go)

| 확인할 내용 | 근거와 한계 |
| --- | --- |
| 원본 주소와 의미 기반 명명 | [원본 매니페스트와 집계](../toolchain/oracle/README.md). 함수 본체와 내부 분기를 구분한다. |
| 플래그와 피해 유형 | [이름·값·원본 표 주소](enums.md). 장비 비트와 피해 유형 번호를 구분한다. |
| 원본과의 차이 | [항목별 기록](original-differences.md). 복원한 동작, 사용자 선택, 보호 동작과 보류 사유를 함께 남긴다. |
| Go 회귀 시험 | [리팩토링 안내](refactoring.md#go-regression-tests). 선택적 cgo ABI 시험 결과는 별도로 기록한다. |
| 캠페인 | [재생 조건과 저장 상태](../scripts/e2e/campaign/README.md), [세 직업 엔딩](original/gameplay-0001.md#g13), [원본 CD 확인 범위](original/comparisons.md#q02). 마지막 장면 재생과 전체 진행을 구분한다. |
| 멀티플레이 | [네트워크와 로비](original-differences.md#멀티플레이로비접속), [UDP 맵 전송 시험](native-map-transfer.md). |
| 맵 생성과 저장 | [테마 판독](native-theme-reader.md), [바닥 타일](native-floor-map.md). 당시 검증한 입력과 ABI를 명시한다. |

플랫폼별 실제 창·음향·입력 장치, 전체 캠페인과 외부 호스트 접속은 각각 재현 조건이 필요하다.

### Windows amd64에서 발견한 호환성 차이

- Winsock이 UDP 포트 점유를 보고하면 이전 OpenNox의 방 개설이나 게임 참가가 실패했다.
  `GAME.EXE`가 사용하는 `WSAEADDRINUSE` 처리를 복원했다. 로컬 UDP 소켓을 먼저 점유한
  뒤 서버와 클라이언트가 다음 사용 가능한 포트로 이동하는 것을 확인했다. [원본 분기와 회귀](original-differences.md#n51)
- 시험 호스트의 `window/wolapi.wnd`에는 Register 버튼이 없다. 로그인 창을 열 때 이 버튼을
  요구하지 않도록 수정했다. 같은 설치본의 데이터를 복제해 두 클라이언트가 로그인 창과
  서버 목록을 열고 로컬 경기를 시작하는 것을 확인했다. 로그인에는 시나리오의 테스트용
  응답을 사용했다. [로그인 창 대조](original-differences.md#n52)

### Linux amd64 단축 회귀

첫 실행에서 테스트가 있는 45개 패키지 중 39개가 통과했다. 설정을 보완한 재시험에서
메모리 히트맵, Go 실행기, 레거시, 대화 오디오, 배포 버전 조회의 다섯 패키지가 통과했다.
쓰기 가능한 출력 경로, Linux 컨테이너 내부 임시 디렉터리, OpenAL 무음 장치,
GHCR에 접속하기 위한 CA 인증서를 각 시험에 제공했다.

루트 패키지의 첫 실행은 4GiB보다 높은 콜백 주소를 요구하는 시험에서 실패했고,
이어서 실행한 반짝임 콜백 시험에서 전체 시간 제한인 8분에 도달했다.
`CGO_ENABLED=0`과 `-buildmode=pie`로 다시 빌드한 뒤 두 시험을 확인했다.
Arena 참가 시험에서 대소문자를 구분하는 Linux가 `Save`를 찾지 못했다.
회귀 시험의 확인 경로를 실제 저장 경로인 `datapath.Save()`로 바꾸고 Linux와 macOS에서 재검증했다.
루트 패키지의 2,102개 최상위 시험을 네 컨테이너로 나눠 다시 실행해 참가 회귀의 재시험까지 2,087개가 통과했다. 15개는 시험의 건너뛰기 조건에 해당했다. 첫 실행과 재시험을 합쳐 테스트가 있는 45개 Linux Go 패키지에서 통과 결과를 확보했다.
[콜백 주소 폭 시험](../src/client_draw_queue_original_native_test.go#L27) ·
[반짝임 콜백 시험](../src/sparkle_registered_callback_native_4b6770_test.go#L36) ·
[참가 시 저장 경로 시험](../src/gui_noxworld_join_native_test.go)

## 원본과의 차이 기록

[차이 기록](original-differences.md)에 등록한 항목 중 **확인 완료**와 **의도적 차이**의
비율을 계산한다. 각 판정은 해당 행의 입력과 경로에 한정된다.
[상태 기준](original-differences.md#상태-기준)에서 나머지 세 상태의 의미를 확인할 수 있다.

<!-- porting-status records start -->

| 분류 | 전체 | 확인 완료 | 부분 확인 | 미확인 | 보류 | 의도적 차이 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 호환성 차이와 보호 동작 | 106 | 0 | 2 | 0 | 0 | 104 |
| 요청 기능 | 12 | 1 | 0 | 0 | 1 | 10 |
| 멀티플레이와 접속 | 52 | 41 | 9 | 1 | 0 | 1 |
| UI와 입력 | 78 | 65 | 10 | 0 | 0 | 3 |
| 게임플레이·저장·상점·캠페인 | 1,024 | 993 | 10 | 0 | 0 | 21 |
| 성능과 진단 | 7 | 0 | 2 | 0 | 0 | 5 |
| 원본 대조 | 552 | 316 | 214 | 1 | 3 | 18 |
| 합계 | 1,831 | 1,416 | 247 | 2 | 4 | 162 |

기록된 검증 범위에서 판정이 끝난 항목은 **1,578/1,831건 (86.2%)**이다.
이 중 1,416건은 확인 완료, 162건은 의도적 차이다. 남은 항목은 253건이다.

| 저장소에서 자동으로 확인한 근거 | 연결된 항목 |
| --- | ---: |
| 구현 파일 링크 또는 Go 선언 | 1,451 |
| Go 회귀 또는 E2E 시나리오 링크 | 1,345 |
| 원본 매니페스트가 덮는 주소 | 1,591 |

<!-- porting-status records end -->

한 항목에 여러 종류의 근거가 있을 수 있다. 자동 검사는 링크, Go 선언과 원본 주소의
등록 범위를 확인한다. 동작 판정은 실행 결과를 검토한 뒤 각 행에 기록한다.
`GAME.EXE`는 [매니페스트 대조](../toolchain/oracle/README.md#실행-파일과-go-소스-대조)와
[진입 주소 집계](../toolchain/oracle/README.md#원본-진입점-주소-집계)를 따로 실행한다.

보류 항목에는 [외부 macOS 좌클릭 지연](original/comparisons.md#q01)과
[원본 CD가 필요한 11장 전체 진행](original/comparisons.md#q02)이 있다.
[일반 메시지 큐가 비었을 때의 전송](original/comparisons.md#q107),
[맵 메타데이터 조회](original/comparisons.md#q108)와 [역순 UDP 맵 조각](original/comparisons.md#q109)은
각 행에 남은 확인 조건을 적었다. 전체 미완료 목록은 아래 `--pending` 명령으로 확인한다.

## 검증 자료 관리

[플랫폼별 시험 결과](platform-verification.json)에 대상별 Git 커밋 ID 전체와 제품별 결과를 기록한다.
각 제품의 `build`, `help`, `headless`에는 `pass`, `fail`, `blocked`, `unrun` 중 하나를 쓴다.
실행하지 못한 제품도 집계에 포함한다. `go`에는 빌드 당시의 패치 버전까지 적는다.
제품 빌드의 `cgo_enabled` 값은 `false`다. 저장소 루트에서 다음 명령으로 표를 갱신하고 확인한다.

```sh
python3 -B toolchain/porting-status.py --write
python3 -B toolchain/porting-status.py --check
python3 -B toolchain/porting-status.py --pending
python3 -B -m unittest discover -s scripts/tests -p 'test_porting_docs.py'
```

`--check`는 원본 대조 행과 생성된 두 표가 입력 자료와 일치하는지 검사한다.
[문서 회귀 시험](../scripts/tests/test_porting_docs.py)은 Git이 추적하는 Markdown의
내부 링크와 표, 빌드 안내의 Go 버전, 기준 설치본 목록과 두 매니페스트의 관계를 검사한다.
`--json`은 전체 항목의 상태, 구현·회귀 링크, 관련 Go 선언과 원본 주소 조회 결과를 출력한다.
`other_address_literals`에는 매니페스트에 없는 주소 표기가 포함된다. 런타임 메모리나 비교용
값에도 주소 형식이 쓰이므로, 그 위치의 실제 역할을 대조한 뒤 코드 범위를 등록할 수 있다.

### 원본 비교 자료를 보존하는 기준

`src/**/testdata`의 원본 비교 입력, 예상 결과와 `*.proof.json`은 시험의 근거다.
과거 수집 환경의 절대 경로나 명령행이 포함된 경우에도 이를 실행 경로로 사용하지 않는다.
재현할 때는 문서에 적힌 원본 파일과 새 출력 경로를 지정한다. 해시가 고정된 시험 자료는
경로 표기나 줄 끝을 일괄 변경하면 원본과의 바이트 비교가 깨질 수 있다.

- 같은 파일을 서로 다른 Go 패키지에서 `go:embed`로 포함할 수 있다.
  [클라이언트](../src/client_draw_queue_original_native_test.go)와
  [레거시 시험](../src/legacy/drawable_predicate_native_test.go)은 각각 패키지 안의 사본을 읽는다.
- 연산 조건이 다르면 결과가 같아도 별도 자료로 남긴다.
  [생성기 처치 기여도 시험](../src/legacy/generator_credit_original_4d61b0_test.go)은
  가장 가까운 값으로 반올림한 결과와 0 방향으로 절삭한 결과를 각각 읽는다.
  [트롤 사망 구름의 기존 대조군](../src/server/testdata/troll_dead_cloud_54a270_original.json)과
  [게임 시작 시 설정](../src/server/testdata/troll_dead_cloud_54a270_startup_original.json)은
  같은 37.5틱 입력에서 각각 38틱과 37틱을 기록했다. [현재 회귀](../src/server/monster_dead_troll_54a270_native_test.go)는 37틱을 기대한다.
- [네이티브 비교 기준선](../toolchain/native-baselines/interesting-sound-5466f0/seal.json)은
  당시 사용한 시험 코드와 입력 파일의 이름, 크기와 SHA-256을 함께 고정한다.

## 이전 검증 기록

Windows 실기 시험 전에 Mac에서 시도한 Wine 8은 `bcryptprimitives.dll`을 찾지 못했다.
Wine 10은 네 제품 모두 Rosetta의 `invalid gdt selector index 5` 오류를 기록했다.
제품별 표에는 Windows에서 직접 실행한 결과를 사용한다.

개발 중간의 진행률, 로컬 임시 경로, 당시의 도구체인과 원본 비교 결과는
정리 전 커밋 `7336abd69`에서 조회할 수 있다. 아래 자료의 버전과 수치는
해당 실험 시점의 기록이다.

- [캠페인과 플랫폼 시험 일지](https://github.com/hjyoon/opennox/blob/7336abd69dad43a4292b3bfd7d842805f7347722/docs/porting-completion.md)와 [2026년 11월 14–18일 작업별 JSON 53개](https://github.com/hjyoon/opennox/tree/7336abd69dad43a4292b3bfd7d842805f7347722/docs)
- [포팅 인벤토리](https://github.com/hjyoon/opennox/blob/7336abd69dad43a4292b3bfd7d842805f7347722/toolchain/PORTING-INVENTORY.md), [Object ABI](https://github.com/hjyoon/opennox/blob/7336abd69dad43a4292b3bfd7d842805f7347722/toolchain/ABI-OBJECT.md), [C 포인터 감사](https://github.com/hjyoon/opennox/blob/7336abd69dad43a4292b3bfd7d842805f7347722/docs/native-c-pointer-audit.md)
- [도구체인별 시험 기록](https://github.com/hjyoon/opennox/blob/7336abd69dad43a4292b3bfd7d842805f7347722/toolchain/README.md), [원본 대조 초기 기록](https://github.com/hjyoon/opennox/blob/7336abd69dad43a4292b3bfd7d842805f7347722/toolchain/oracle/README.md), [기능별 매니페스트 원본](https://github.com/hjyoon/opennox/tree/7336abd69dad43a4292b3bfd7d842805f7347722/toolchain/oracle)
- [포팅 시작 소스](../toolchain/SOURCE.md)와 [이전 Linux 386 기준선](../toolchain/BASELINE-linux-386.md)

전체 Git 이력이 있는 저장소에서는 파일을 복원하지 않고도 다음과 같이 읽을 수 있다.

```sh
git show 7336abd69:docs/porting-completion.md
git ls-tree -r --name-only 7336abd69 -- docs toolchain/oracle
git show 7336abd69:docs/game1-5-native-validation-20261114.json
```
