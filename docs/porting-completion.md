# 플랫폼 포팅 검증 현황

[지원 대상](../README.md#supported-platforms)은 Linux amd64, Windows amd64,
macOS arm64다. 각 대상에서 일반·HD 클라이언트와 일반·HD 전용 서버를 확인한다.
제품 빌드, 프로그램 시작, 게임 동작, 원본 대조는 따로 집계한다.

## 제품 빌드와 시작

[검증한 소스](https://github.com/hjyoon/opennox/commit/09e05af90705040eae21e885fb56251d83c8805c)는
Go 1.27.5와 `CGO_ENABLED=0`을 사용했다. 다음 표는 해당 리비전의 로컬 검증 결과다.

| 플랫폼 | Go 대상 | 빌드와 메타데이터 검증 | `-h` 실행 확인 | 실행 환경 |
| --- | --- | ---: | ---: | --- |
| Linux amd64 | `linux/amd64` | 4/4 | 4/4 | Mac의 Docker Desktop |
| Windows amd64 | `windows/amd64` | 4/4 | 미실행 | Mac에서 교차 빌드 |
| macOS arm64 | `darwin/arm64` | 4/4 | 4/4 | Apple Silicon Mac |
| 합계 | 3개 대상 | 12/12 | 8/12 | |

[빌드와 검증 명령](../README.md#build-opennox)은 네 제품을 명시한다.
[검증기](../toolchain/README.md#빌드-검증)는 실행 파일의 빌드 정보를 읽는다.
`-h`는 프로세스 시작과 도움말 출력까지만 확인한다. 그래픽·음향·입력, 캠페인 진행과
멀티플레이 호환성은 해당 환경에서 별도 시험이 필요하다. 다른 아키텍처와
32비트 비교용 제품은 이 표의 분모에서 제외한다.

## 동작 검증

위 리비전의 macOS arm64 단축 시험(`CGO_ENABLED=0`)에서 테스트가 있는
45개 Go 패키지가 통과했다. 테스트 파일이 없는 21개 패키지는 통과 수에서 제외했다.

| 확인할 내용 | 근거와 한계 |
| --- | --- |
| 원본 주소와 의미 기반 명명 | [원본 매니페스트와 집계](../toolchain/oracle/README.md). 함수 본체와 내부 분기를 구분한다. |
| 플래그와 피해 유형 | [이름·값·원본 표 주소](enums.md). 장비 비트와 피해 유형 번호를 구분한다. |
| 원본과의 차이 | [항목별 기록](original-differences.md). 복원한 동작, 사용자 선택, 보호 동작과 보류 사유를 함께 남긴다. |
| Go 회귀 시험 | [리팩토링 안내](refactoring.md#go-regression-tests). 선택적 cgo ABI 시험 결과는 별도로 기록한다. |
| 캠페인 | [재생 조건과 저장 상태](../scripts/e2e/campaign/README.md), [세 직업 엔딩](original/gameplay-0001.md#g13), [원본 CD 확인 범위](original/comparisons.md#q02). 마지막 장면 재생과 전체 진행을 구분한다. |
| 멀티플레이 | [네트워크와 로비](original-differences.md#멀티플레이로비접속), [UDP 맵 전송 시험](native-map-transfer.md). |
| 맵 생성과 저장 | [테마 판독](native-theme-reader.md), [바닥 타일](native-floor-map.md). 당시 검증한 입력과 ABI를 명시한다. |

기능 단위 전체 목록과 가중치가 확정되지 않아 게임 전체의 완료율은 산출하지 않는다.
빌드 성공률과 원본 주소 등록률은 각 검사의 범위 안에서만 해석한다.

## 검증 자료 관리

목표 플랫폼과 매니페스트 집계, 차이 기록의 번호·링크를 수정한 뒤에는 저장소 루트에서
`python3 -B -m unittest discover -s scripts/tests -p test_porting_docs.py`를 실행한다.

`src/**/testdata`의 원본 비교 입력, 예상 결과와 `*.proof.json`은 시험의 근거다.
과거 수집 환경의 절대 경로나 명령행이 포함된 경우에도 이를 실행 경로로 사용하지 않는다.
재현할 때는 문서에 적힌 원본 파일과 새 출력 경로를 지정한다. 해시가 고정된 시험 자료는
경로 표기나 줄 끝을 일괄 변경하면 원본과의 바이트 비교가 깨질 수 있다.

## 이전 검증 기록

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
