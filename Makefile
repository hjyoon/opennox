GO_WRAPPER := ../scripts/go.sh
NOX_ORACLE_ROOT ?= ../nox
NOX_ORACLE_MANIFEST ?= toolchain/oracle/nox-2023-1003-01.json
NOX_CODE_MANIFEST ?= toolchain/oracle/game-exe-functions.json
LOCAL_TEST_PYTHON ?= python3

.PHONY: oracle-verify oracle-code-verify oracle-test test-linux-pie test-linux-386 test-linux-arm64 test-darwin-amd64 test-darwin-amd64-server test-darwin-arm64 test-darwin-arm64-server build-darwin-arm64 format-go

# Linux non-PIE executables may place the C heap below 4 GiB. The native-width
# CGo tests intentionally require high addresses, so run their full gate as PIE.
test-linux-pie:
	./scripts/go.sh -C src test -buildmode=pie . ./server ./legacy -count=1

# Requires a Linux builder with i386 multilib and 32-bit OpenAL/ALSA/SDL2.
test-linux-386:
	CGO_CFLAGS_ALLOW='-f.*' GOOS=linux GOARCH=386 CGO_ENABLED=1 CC='gcc -m32' \
		PKG_CONFIG_LIBDIR='/usr/lib/i386-linux-gnu/pkgconfig:/usr/share/pkgconfig' \
		./scripts/go.sh -C src test . ./server ./legacy -count=1

# Requires a Linux ARM64 builder with OpenAL and SDL2.
test-linux-arm64:
	CGO_CFLAGS_ALLOW='-f.*' GOOS=linux GOARCH=arm64 CGO_ENABLED=1 \
		./scripts/go.sh -C src test -buildmode=pie . ./server ./legacy -count=1

# Requires macOS with an x86_64 Clang target; Apple Silicon also needs Rosetta.
# Server-tag root/server/legacy tests do not require client-side OpenAL.
test-darwin-amd64-server:
	CGO_CFLAGS_ALLOW='-f.*' GOOS=darwin GOARCH=amd64 CGO_ENABLED=1 \
		CC='clang -arch x86_64' ./scripts/go.sh -C src test -tags server . ./server ./legacy -count=1

# Default-tag client tests require x86_64 SDL2 and OpenAL development libraries.
# Set PKG_CONFIG_LIBDIR/CGO_LDFLAGS if they live outside the system search paths.
test-darwin-amd64:
	CGO_CFLAGS_ALLOW='-f.*' GOOS=darwin GOARCH=amd64 CGO_ENABLED=1 \
		CC='clang -arch x86_64' ./scripts/go.sh -C src test . ./server ./legacy -count=1

# Native Apple Silicon server tests do not require client-side SDL2 or OpenAL.
test-darwin-arm64-server:
	CGO_CFLAGS_ALLOW='-f.*' GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 \
		CC='clang -arch arm64' "$(LOCAL_TEST_PYTHON)" ./scripts/run-prepared-go-tests.py \
			--label make-darwin-arm64-server --expected-mains 3 -- -tags server . ./server ./legacy -count=1

# Native Apple Silicon client tests require ARM64 SDL2 and OpenAL libraries.
test-darwin-arm64:
	CGO_CFLAGS_ALLOW='-f.*' GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 \
		CC='clang -arch arm64' "$(LOCAL_TEST_PYTHON)" ./scripts/run-prepared-go-tests.py \
			--label make-darwin-arm64 --expected-mains 3 -- . ./server ./legacy -count=1

oracle-verify:
	./scripts/go.sh -C src run ./internal/noxoracle verify \
		-root "$(abspath $(NOX_ORACLE_ROOT))" \
		-manifest "$(abspath $(NOX_ORACLE_MANIFEST))"

oracle-code-verify: oracle-verify
	./scripts/go.sh -C src run ./internal/noxoracle code-verify \
		-root "$(abspath $(NOX_ORACLE_ROOT))" \
		-manifest "$(abspath $(NOX_CODE_MANIFEST))" \
		-oracle-manifest "$(abspath $(NOX_ORACLE_MANIFEST))"

oracle-test: oracle-code-verify
	NOX_DATA="$(abspath $(NOX_ORACLE_ROOT))" NOX_ORACLE_STRICT=1 \
		./scripts/go.sh -C src test ./legacy/cnxz -run 'Test(Decompress|Compress)$$' -count=1
	./scripts/go.sh -C src run ./internal/noxoracle verify \
		-root "$(abspath $(NOX_ORACLE_ROOT))" \
		-manifest "$(abspath $(NOX_ORACLE_MANIFEST))"
	./scripts/go.sh -C src run ./internal/noxoracle code-verify \
		-root "$(abspath $(NOX_ORACLE_ROOT))" \
		-manifest "$(abspath $(NOX_CODE_MANIFEST))" \
		-oracle-manifest "$(abspath $(NOX_ORACLE_MANIFEST))"

format:
	clang-format --verbose --style=file -i ./src/*.c ./src/*.h ./src/*/*.c ./src/*/*.h ./src/*/*/*.c ./src/*/*/*.h  ./src/*/*/*/*.c ./src/*/*/*/*.h

format-go:
	@go_root=$$(./scripts/go.sh env GOROOT) && \
		git ls-files -z -- 'src/*.go' ':!:**/testdata/**' | xargs -0 "$$go_root/bin/gofmt" -s -w

build-server:
	cd ./src; \
	$(GO_WRAPPER) run ./internal/noxbuild -go=$(GO_WRAPPER) server

build-client:
	cd ./src; \
	$(GO_WRAPPER) run ./internal/noxbuild -go=$(GO_WRAPPER) client client-hd

build-client-win:
	cd ./src; \
	$(GO_WRAPPER) run ./internal/noxbuild -go=$(GO_WRAPPER) -os=windows -arch=amd64 client client-hd

# Build the native Apple Silicon clients and dedicated server products together.
build-darwin-arm64:
	cd ./src; \
	$(GO_WRAPPER) run ./internal/noxbuild -go=$(GO_WRAPPER) -os=darwin -arch=arm64 \
		-o=../build/darwin-arm64 client client-hd opennox-server

build-server-docker:
	GIT_SHA=$$(git rev-parse --short HEAD); \
	GIT_TAG=$$(git name-rev --tags --name-only $$GIT_SHA); \
	docker build -t ghcr.io/opennox/opennox:dev -f ./docker/Dockerfile_server --target=server --build-arg GIT_SHA=$$GIT_SHA  --build-arg GIT_TAG=$$GIT_TAG ./src

build-server-demo-docker:
	GIT_SHA=$$(git rev-parse --short HEAD); \
	GIT_TAG=$$(git name-rev --tags --name-only $$GIT_SHA); \
	docker build -t ghcr.io/opennox/opennox:dev-demo -f ./docker/Dockerfile_server --target=demo --build-arg GIT_SHA=$$GIT_SHA  --build-arg GIT_TAG=$$GIT_TAG ./src

build-client-docker:
	GIT_SHA=$$(git rev-parse --short HEAD); \
	GIT_TAG=$$(git name-rev --tags --name-only $$GIT_SHA); \
	docker build -t ghcr.io/opennox/opennox-client:dev -f ./docker/Dockerfile_client --build-arg GIT_SHA=$$GIT_SHA  --build-arg GIT_TAG=$$GIT_TAG ./src
	mkdir -p ./build
	ID=$$(docker create ghcr.io/opennox/opennox-client:dev) && \
	docker cp $$ID:/home/runner/opennox/opennox ./build/ && \
	docker cp $$ID:/home/runner/opennox/opennox-hd ./build/ && \
	docker rm -f $$ID
