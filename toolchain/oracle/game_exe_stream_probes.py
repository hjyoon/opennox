"""Check the stock stream probe at its socket boundary using in-memory peers."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86

SHA256 = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"


def verify_speed(vm):
    conn, header, tx, rx, out = (vm.data + 1024 * i for i in range(5))
    vm.write(0x97EC60 + 4, conn)
    vm.write(conn + 0x14, 1)
    vm.write(conn + 0x30, header, tx, 0, tx + 1024)
    vm.write(header, 0x2501)
    wait, release, receive = vm.data + 0x2000, vm.data + 0x2010, vm.data + 0x2020
    vm.write(0x5811A0, wait)
    vm.write(0x5811B4, release)
    vm.write(conn + 0x90, receive)
    packets, speeds = [], []

    def send():
        length = vm.arg(2)
        packets.append(bytes(vm.cpu.mem_read(vm.arg(1), length)))
        vm.ret(length)

    def on_receive():
        assert vm.arg(0) == 1 and vm.arg(2) == 5
        assert vm.cpu.mem_read(vm.arg(1), 1) == b"\x23"
        speeds.append(vm.read(vm.arg(1) + 1)[0])
        vm.ret()

    vm.callbacks.update({
        wait: lambda: vm.ret(0, pop=2), release: lambda: vm.ret(1, pop=1),
        0x551F90: send, 0x553F40: vm.ret, 0x554030: vm.ret, receive: on_receive,
    })
    vm.write(0x835B44, 1000)
    vm.write(conn + 0x64, 0x12345677)
    # Two deterministic patterns identify which bytes the sender writes.
    for marker in (0xAA, 0x55):
        vm.cpu.mem_write(vm.stack - 256, bytes([marker]) * 256)
        assert vm.run(0x552F20, 1) == 0
        sequence = 0x12345677 + len(packets)
        assert vm.read(conn + 0x64, 2) == [sequence, 1000]
        payload = b"\x05" + sequence.to_bytes(4, "little")
        assert packets[-1] == b"\x01\x25" + payload + bytes([marker]) * 251
        vm.cpu.mem_write(rx, packets[-1])
        vm.write(out, 2)  # IPv4 address family at the start of the reply buffer.
        assert vm.run(0x553210, 1, rx, len(packets[-1]), out) == 7
        ack = b"\x01\x00\x07" + payload[1:]
        assert vm.cpu.mem_read(out, 7) == ack

    vm.cpu.mem_write(rx, ack)
    vm.write(conn + 0x64, 0)
    assert vm.run(0x553210, 1, rx, 7, out) == 0 and not speeds
    for start, now, rtt, expected in (
        (1000, 1030, 10, 12800), (1000, 1011, 10, 256000),
        (1000, 1010, 10, -1), (1000, 1009, 10, -1),
        (0xFFFFFFFC, 12, 6, 25600),
    ):
        vm.write(conn + 0x60, rtt, 1, start)
        vm.write(0x835B44, now)
        speeds.clear()
        assert vm.run(0x553210, 1, rx, 7, out) == 0
        assert speeds == [expected & 0xFFFFFFFF], speeds


if __name__ == "__main__":
    data = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(data).hexdigest() != SHA256:
        raise ValueError("unexpected GAME.EXE")
    verify_speed(OriginalX86(data, {}))
    print("2 speed probes of 258 bytes, 2 replies and 6 speed notifications checked")
