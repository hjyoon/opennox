#!/bin/sh
set -eu

portable_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P)
cd -- "$portable_dir"
case "$(uname -s)" in
	Darwin)
		binary=./opennox
		export DYLD_LIBRARY_PATH="$portable_dir/lib"
		;;
	Linux) binary=./opennox-linux-amd64 ;;
	*) printf 'OpenNox portable diagnostics supports macOS and Linux.\n' >&2; exit 1 ;;
esac

launch_log=$(mktemp "${TMPDIR:-/tmp}/OpenNox-launch.XXXXXXXX")
printf 'Diagnostic sessions are saved under %s/logs/diagnostics.\n' "$portable_dir"
exit_code=0
"$binary" -diagnostics -data "$portable_dir" -config "$portable_dir/opennox.yml" "$@" >"$launch_log" 2>&1 || exit_code=$?
cat "$launch_log"
if [ "$exit_code" -eq 0 ]; then
	rm -f "$launch_log"
else
	printf 'Launcher exit code: %s\n' "$exit_code" >>"$launch_log"
	printf 'Launcher log: %s\n' "$launch_log"
fi
exit "$exit_code"
