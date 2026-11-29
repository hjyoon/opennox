import argparse
import ctypes
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import zipfile


def find_debugger(arch):
    target = {"amd64": "x64", "arm64": "arm64"}[arch]
    for variable in ("ProgramFiles(x86)", "ProgramFiles"):
        root = os.environ.get(variable)
        if root:
            candidate = Path(root, "Windows Kits", "10", "Debuggers", target, "cdb.exe")
            if candidate.is_file():
                return candidate
    return shutil.which("cdb.exe")


def inspect_timeout(pid, directory, debugger):
    if debugger:
        command = [
            str(debugger), "-pv", "-p", str(pid), "-y", str(directory),
            "-netsyms:no", "-c", "~* kb; lm; q",
        ]
    else:
        print("CDB unavailable. Reporting loaded modules and thread states.", flush=True)
        command = [
            "pwsh", "-NoProfile", "-Command",
            f"Get-Process -Id {pid} -Module | Format-Table ModuleName, BaseAddress; "
            f"(Get-Process -Id {pid}).Threads | "
            "Select-Object Id, StartAddress, ThreadState, "
            "@{Name='WaitReason'; Expression={if ($_.ThreadState -eq 'Wait') {$_.WaitReason}}} | Format-Table",
        ]
    try:
        result = subprocess.run(
            command, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT, timeout=20,
        )
        print(result.stdout.decode(errors="replace"), flush=True)
        if result.returncode:
            print(f"Startup diagnostic exited with {result.returncode:#x}", flush=True)
    except subprocess.TimeoutExpired as err:
        print((err.stdout or b"").decode(errors="replace"), flush=True)
        print("Startup diagnostic timed out after 20 seconds", flush=True)
    except OSError as err:
        print(f"Could not run the startup diagnostic: {err}", flush=True)


def run_help(product, environment, on_timeout=None, timeout=25):
    with tempfile.TemporaryFile() as log:
        try:
            with subprocess.Popen(
                [str(product), "-h"], cwd=product.parent, env=environment,
                stdin=subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT,
                creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0),
            ) as process:
                try:
                    code = process.wait(timeout=timeout)
                    if code == 0:
                        return None, False
                    status = f"exit {code:#x}"
                    timed_out = False
                except subprocess.TimeoutExpired:
                    try:
                        if on_timeout:
                            on_timeout(process.pid)
                    finally:
                        process.kill()
                    status = f"timed out after {timeout} seconds"
                    timed_out = True
        except OSError as err:
            status = str(err)
            timed_out = False
        log.seek(0, os.SEEK_END)
        log.seek(max(0, log.tell() - 8000))
        print(log.read().decode(errors="replace"), flush=True)
        return status, timed_out


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("archive", type=Path)
    parser.add_argument("--arch", choices=("amd64", "arm64"), required=True)
    parser.add_argument("--toolchain-bin", type=Path)
    args = parser.parse_args()

    # Children inherit SEM_FAILCRITICALERRORS and SEM_NOGPFAULTERRORBOX.
    kernel = ctypes.WinDLL("kernel32", use_last_error=True)
    kernel.SetErrorMode(kernel.GetErrorMode() | 0x0003)
    environment = dict(os.environ)
    if args.toolchain_bin:
        environment["PATH"] = os.pathsep.join(
            entry for entry in environment["PATH"].split(os.pathsep)
            if Path(entry) != args.toolchain_bin
        )
    environment["GODEBUG"] = ",".join(
        setting for setting in (environment.get("GODEBUG"), "inittrace=1") if setting
    )

    failures = []
    with tempfile.TemporaryDirectory(dir=os.environ.get("RUNNER_TEMP")) as extracted:
        directory = Path(extracted)
        with zipfile.ZipFile(args.archive) as bundle:
            bundle.extractall(directory)
        products = sorted(directory.glob("opennox*.exe"))
        if len(products) != 6:
            raise SystemExit(f"Expected six Windows products, found {len(products)}")
        debugger = find_debugger(args.arch)
        diagnosed = False
        for product in products:
            print(f"Starting {product.name} -h", flush=True)
            status, timed_out = run_help(
                product, environment,
                None if diagnosed else lambda pid: inspect_timeout(pid, directory, debugger),
            )
            diagnosed |= timed_out
            if status is None:
                print(f"{product.name} help passed", flush=True)
            else:
                print(f"{product.name} help failed: {status}", flush=True)
                failures.append(product.name)
    if failures:
        raise SystemExit(f"Windows startup failed for {', '.join(failures)}")


if __name__ == "__main__":
    main()
