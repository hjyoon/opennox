#!/bin/sh
set -eu

portable_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P)
exec "$portable_dir/OpenNox-Diagnostics.sh" "$@"
