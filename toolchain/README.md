# Go 도구체인과 빌드 검증

`port/go1.27-multiarch`의 제품은 Go 1.27.5와 `CGO_ENABLED=0`으로 빌드한다.
[포팅 대상과 제품별 명령](../README.md#supported-platforms)은 Linux amd64,
Windows amd64, macOS arm64 기준이다. [검증 현황](../docs/porting-completion.md)에서
빌드와 실행 결과를 따로 확인할 수 있다.

## Go 버전

[go-version.txt](go-version.txt)가 실행 스크립트의 기준이다. 버전을 바꿀 때는
[.go-version](../.go-version), [go.work](../go.work), [src/go.mod](../src/go.mod),
[번들 모듈](../src/third_party)의 `go.mod`와 [제품 검증기](../src/internal/noxbuild/main.go)를 함께 대조한다.

- macOS와 Linux에서 [go.sh](../scripts/go.sh)는 `GO`로 지정한 실행 파일,
  goenv에 설치된 지정 버전, `PATH`의 `go` 순으로 찾는다. 전역 goenv 설정은 유지한다.
- Windows에서 [go.ps1](../scripts/go.ps1)은 `GO` 또는 `PATH`의 `go`를 쓴다.
- 두 스크립트 모두 `GOROOT`를 해제하고 `GOTOOLCHAIN`을 고정하며
  `GOEXPERIMENT`를 비운다. 저장소 루트에서 `./scripts/go.sh env GOVERSION` 또는
  `.\scripts\go.ps1 env GOVERSION`으로 `go1.27.5`를 확인한다.

## 빌드 검증

제품 빌드와 `noxbuild -verify`에는 같은 커밋의 깨끗한 Git 체크아웃을 사용한다.
`noxbuild`는 두 명령 모두에서 별도 Go 프로세스로 버전을 확인한다. macOS와 Linux에서는
`-C src`로 이동한 뒤에도 같은 실행기를 쓰도록 `-go=../scripts/go.sh`를 지정한다.
Windows에서는 지정 버전의 `go.exe`를 `PATH`에 둔다.
검증기는 실행 파일에서 명령 패키지, Go 버전, OS와 아키텍처, Git 리비전,
수정 여부, cgo 설정과 저장소의 [XWIS 대체 모듈](../src/third_party/xwis)을 확인한다.
출력의 OS와 아키텍처를 의도한 대상과 대조한다. 실제 시작은 해당 환경에서
각 실행 파일의 `-h`로, 게임 동작은 [회귀 시험](../docs/refactoring.md#go-regression-tests)과
[원본 대조](oracle/README.md)로 확인한다.

ABI 비교용 빌드는 빌드와 검증 모두에 `-cgo`를 준다. `-safe`는 C 진단용
할당자를 사용한다. [Linux 네이티브 비교](linux-native-ci.md)와 다른 아키텍처의
호환성 시험은 제품 포팅 집계에서 분리한다.

## 기준 자료

- [포팅 시작 시점의 소스](SOURCE.md)와 [이전 Linux 386 기준선](BASELINE-linux-386.md)
- [이전 도구체인별 검증 기록](https://github.com/hjyoon/opennox/blob/7336abd69dad43a4292b3bfd7d842805f7347722/toolchain/README.md)
