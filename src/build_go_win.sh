#!/bin/bash
set -e
cd "$(dirname "$0")"
../scripts/go.sh run ./internal/noxbuild -os=windows -arch=amd64 "$@"
