"""Exercise GAME.EXE's UTF-16 command lookup with fixed text vectors."""

import hashlib
import sys
from pathlib import Path

from game_exe_x86 import OriginalX86


def check(vm):
    source, target = vm.data, vm.data + 1024
    vectors = (
        ("", ""), ("a", "0"), ("racoiaws", "0YAKikQs"), ("a b", "0V8"), ("1test", "0rEWQ"),
        ("ABC", "038"), ("abcdefg", "0ZAnS9s"), ("한글", "0R"), ("한ab", "0Y8"), ("a한b", "0x8"),
        ("a😀b", "0qGh"), ("é😀한!", "0qGr4"), ("abc\0def", "0ZA"), ("\0tail", ""),
        ("a\0b", "0"), ("a\u0001z", "00u"),
    )
    for text, expected in vectors:
        vm.cpu.mem_write(source, (text + "\0").encode("utf-16-le"))
        vm.cpu.mem_write(target, b"\xFF" * 64)
        vm.run(0x443BF0, source, target)
        encoded = (expected + "\0").encode("utf-16-le")
        assert vm.cpu.mem_read(target, len(encoded)) == encoded, repr(text)
    print(f"{len(vectors)} console command tokens including surrogate pairs and NUL")


if __name__ == "__main__":
    image = Path(sys.argv[1]).read_bytes()
    if hashlib.sha256(image).hexdigest() != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a":
        raise ValueError("unexpected GAME.EXE")
    check(OriginalX86(image, {}))
