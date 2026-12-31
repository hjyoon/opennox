"""Original game stream delivery, send and lobby discovery scenarios."""

from itertools import product
import struct

from unicorn import UC_HOOK_CODE

from game_exe_x86 import CallbackFixture


OWNER, PEER, OUT, IN, ENDPOINT, CALLBACK, HEADER = (
    CallbackFixture.scratch + i * 0x1000 for i in range(1, 8)
)
TABLE, CLOCK, OWNER_SLOT, PEER_SLOT = 0x97EC60, 0x835B44, 1, 9
OWNER_CONTEXT, PEER_CONTEXT, SOCKET = 0x1234, 0x5678, 48
ADDRESS = struct.pack("<HHI8x", 2, 0x9E48, 0x110200C0)

STREAM_VISITS = {
    0x551F6B: 1, 0x5529AC: 3, 0x552DB2: 2, 0x552E0D: 2,
    0x553338: 1, 0x553371: 1, 0x5533FA: 2, 0x553507: 1,
    0x553522: 1, 0x553C14: 1, 0x553C85: 1, 0x554EC5: 5,
}


def common(cpu):
    cpu.putwords(TABLE + OWNER_SLOT * 4, OWNER)
    cpu.putwords(TABLE + PEER_SLOT * 4, PEER)
    cpu.putwords(OWNER, SOCKET)
    cpu.putwords(OWNER + 0x78, OWNER_CONTEXT)
    cpu.putwords(PEER + 0x78, PEER_CONTEXT)
    cpu.putwords(OWNER + 0x30, HEADER)
    cpu.putwords(PEER + 0x30, HEADER + 16)
    cpu.put(HEADER, b"\x01\x13")
    cpu.put(HEADER + 16, b"\x09\x17")
    cpu.put(ENDPOINT, ADDRESS)
    cpu.put(PEER + 4, ADDRESS)


def process_messages(fixture):
    for label, opcode, data, listening, site, notice, context, expected_return in (
        ("accept notification", 31, b"\x13", False, 0x553338, b"\x26\x13", PEER_CONTEXT, 0),
        ("ping", 6, struct.pack("<I", 100), False, 0x553371, b"\x25", PEER_CONTEXT, 7),
        ("pong from client", 8, struct.pack("<I", 100), True, 0x5533FA, b"\x24" + struct.pack("<I", 150), PEER_CONTEXT, 7),
        ("pong from server", 8, struct.pack("<I", 100), False, 0x5533FA, b"\x24" + struct.pack("<I", 150), OWNER_CONTEXT, 7),
        ("speed from peer", 7, b"", True, 0x553507, b"\x23" + struct.pack("<I", 2560), PEER_CONTEXT, 0),
        ("speed from stream", 7, b"", False, 0x553522, b"\x23" + struct.pack("<I", 2560), OWNER_CONTEXT, 0),
        ("client close", 10, b"", True, 0x553C14, b"\x22", PEER_CONTEXT, 0),
        ("server close", 11, b"", False, 0x553C85, b"\x21", PEER_CONTEXT, 0),
    ):
        seen = []
        dispatched = []
        closed = []

        def mark_site(*_):
            dispatched.append(site)

        def receive(cpu, stack):
            peer, buffer, length, userdata = cpu.words(stack, 4)
            assert (peer, length, userdata) == (PEER_SLOT, len(notice), context), (label, peer, length, userdata)
            assert cpu.read(buffer, length) == notice, (label, cpu.read(buffer, length), notice)
            seen.append(label)
            return 0

        def close_peer(cpu, stack):
            closed.append(cpu.words(stack, 1)[0])
            return 0

        cpu = fixture({CALLBACK: (receive, 0), 0x5551F0: (lambda cpu, sp: 0, 0),
                       0x555360: (lambda cpu, sp: 0, 0), 0x5541D0: (lambda cpu, sp: 0, 0),
                       0x5545B0: (close_peer, 0), 0x554A50: (close_peer, 0)})
        common(cpu)
        cpu.putwords(OWNER + 0x14, -1 if listening else OWNER_SLOT)
        cpu.putwords(OWNER + 0x90, CALLBACK)
        cpu.putwords(PEER + 0x58, 100, 50, 25, 1, 125)
        cpu.putwords(PEER + 0x98, 2)
        cpu.putwords(CLOCK, 200 if opcode == 8 else 250)
        packet = bytes([PEER_SLOT, 0x13, opcode]) + data
        cpu.put(IN, packet)
        cpu.uc.hook_add(UC_HOOK_CODE, mark_site, begin=site, end=site)
        assert cpu.execute(0x553210, OWNER_SLOT, IN, len(packet), OUT) == expected_return, label
        assert seen == [label] and dispatched == [site], (label, dispatched, seen)
        if opcode in (10, 11):
            assert closed == [PEER_SLOT if opcode == 10 else OWNER_SLOT], closed


def receive_datagram(fixture):
    for changed, control_only in ((False, False), (True, False), (True, True)):
        events = []
        # A valid in-session timestamp request is enough to exercise delivery.
        packet = bytes([PEER_SLOT, 19 if changed else 18, 0x29])
        context = PEER_CONTEXT

        def fill(cpu, stack):
            sock, dst, available, flags, endpoint, length = cpu.words(stack, 6)
            assert (sock, dst, flags) == (SOCKET, IN, 0)
            assert available >= len(packet) and cpu.words(length, 1) == (len(ADDRESS),)
            cpu.put(dst, packet)
            cpu.put(endpoint, ADDRESS)
            return len(packet)

        def receive(cpu, stack):
            peer, buffer, size, userdata = cpu.words(stack, 4)
            assert (peer, userdata) == (PEER_SLOT, context)
            events.append(cpu.read(buffer, size))
            return 0

        cpu = fixture({
            0x552020: (fill, 0), 0x553FC0: (lambda vm, sp: 0, 0),
            0x5551F0: (lambda vm, sp: 0, 0), 0x555360: (lambda vm, sp: 0, 0), CALLBACK: (receive, 0),
        })
        common(cpu)
        # The listener supplies the callback; the verified peer supplies context.
        cpu.putwords(OWNER + 0x14, -1)
        cpu.putwords(OWNER + 0x20, IN, IN, IN, IN + 512)
        cpu.putwords(OWNER + 0x90, CALLBACK)
        cpu.putwords(PEER + 0x98, 2)
        cpu.put(PEER + 0x71, b"\x12")
        result = cpu.execute(0x552A80, OWNER_SLOT, 0 if not control_only else 2)
        assert result == len(packet)
        expected = ([b"\x26\x13"] if changed else []) + ([] if control_only else [packet[2:]])
        assert events == expected, (changed, control_only, events, expected)
        assert cpu.words(OWNER + 0x24, 2) == (IN, IN)


def poll_send(fixture):
    for count, flags in ((3, 0), (0, 0), (6, 0), (3, 1)):
        events = []

        def poll(cpu, stack):
            peer, buffer, remaining, context = cpu.words(stack, 4)
            assert (peer, buffer, remaining, context) == (OWNER_SLOT, OUT + 2, 6, OWNER_CONTEXT)
            events.append("poll")
            cpu.put(buffer, b"A" * count)
            return count

        def send(cpu, stack):
            sock, base, length, flags, address, address_length = cpu.words(stack, 6)
            assert (sock, base, length, flags, address, address_length) == (SOCKET, OUT, 5, 0, OWNER + 4, 16)
            assert cpu.read(base, length) == b"\x01\x13AAA"
            events.append("send")
            return length

        release = CALLBACK + 0x10
        wait = CALLBACK + 0x20
        cpu = fixture({CALLBACK: (poll, 0)})
        cpu.callbacks.update({
            wait: (lambda vm, sp: 0, 8), release: (lambda vm, sp: 1, 4),
            0x5552D0: (lambda vm, sp: 0, 0), 0x553F40: (lambda vm, sp: 0, 0),
            0x554030: (lambda vm, sp: 0, 0), 0x551F90: (send, 0),
        })
        common(cpu)
        cpu.putwords(OWNER + 0x14, OWNER_SLOT)
        cpu.putwords(OWNER + 0x30, OUT, OUT + 2, OUT + 2, OUT + 8)
        cpu.putwords(OWNER + 0x80, 123)
        cpu.putwords(OWNER + 0x8C, CALLBACK)
        cpu.putwords(0x5811A0, wait)
        cpu.putwords(0x5811B4, release)
        cpu.put(OUT, b"\x01\x13")
        cpu.execute(0x5528B0, OWNER_SLOT, flags)
        expected = [] if flags else ["poll", "send"] if count == 3 else ["poll"]
        assert events == expected, (count, flags, events)
        assert cpu.words(OWNER + 0x34, 1) == (OUT + 2,)


def client_accept(fixture):
    for phase, message, expected_return, notify in (
        (1, 0x20, 1, True), (1, 0x21, 1, False), (2, 0x20, 0, False),
    ):
        events = []
        notice = bytes((message, 0x17, 0x39))

        def receive(cpu, stack):
            peer, payload, size, context = cpu.words(stack, 4)
            assert (peer, payload, size, context) == (PEER_SLOT, IN + 4, len(notice), PEER_CONTEXT)
            assert cpu.read(payload, size) == notice
            assert cpu.words(PEER + 0x98, 3) == (2, 0xff, 0)
            events.append(notice)
            return 7

        cpu = fixture({CALLBACK: (receive, 0), 0x409FA0: (lambda *_: 13, 0)})
        common(cpu)
        cpu.putwords(OWNER + 0x54, 12)
        cpu.putwords(OWNER + 0x90, CALLBACK)
        cpu.putwords(PEER + 0x98, phase, 1, 99)
        packet = b"\x09\x17\x00\x00" + notice
        cpu.put(IN, packet)
        assert cpu.execute(0x551EB0, OWNER_SLOT, PEER_SLOT, 2, IN, len(packet)) == expected_return
        assert events == ([notice] if notify else [])


def lobby_listings(fixture):
    active_slot, socket_slot, handler_slot = 0x83A190, 0x83A194, 0x83A19C
    host = CallbackFixture.scratch + 0x8800
    for result, flags in product((0, 1), (1, 5)):
        events = []
        pending = 2
        readable, read_socket, address_text, port_number = (CALLBACK + offset for offset in (16, 32, 48, 64))

        def can_read(cpu, stack):
            sock, request, output = cpu.words(stack, 3)
            assert (sock, request) == (SOCKET, 0x4004667F)
            cpu.putwords(output, 98 if pending else 0)
            return 0

        def receive(cpu, stack):
            nonlocal pending
            sock, dest, capacity, flags_arg, endpoint, endpoint_length = cpu.words(stack, 6)
            assert (sock, capacity, flags_arg) == (SOCKET, 256, 0)
            assert pending > 0 and cpu.words(endpoint_length, 1) == (16,)
            packet = bytearray(98)
            packet[2] = 0x0d
            packet[0x48:0x4c] = b"game"
            cpu.put(dest, bytes(packet))
            cpu.put(endpoint, ADDRESS)
            pending -= 1
            return len(packet)

        def format_address(cpu, stack):
            assert cpu.words(stack, 1) == (0x110200c0,)
            return host

        def decode_port(cpu, stack):
            assert cpu.words(stack, 1)[0] & 0xffff == 0x9e48
            return 18590

        def deliver(cpu, stack):
            address, port, name, datagram = cpu.words(stack, 4)
            assert (address, port) == (host, 18590)
            assert cpu.read(datagram + 2, 1) == b"\x0d" and cpu.read(name, 4) == b"game"
            events.append(cpu.read(name, 4))
            return result

        cpu = fixture({readable: (can_read, 12), read_socket: (receive, 24), address_text: (format_address, 4),
                       port_number: (decode_port, 4), CALLBACK: (deliver, 0)})
        for address, value in ((0x581350, readable), (0x581354, read_socket), (0x581360, address_text),
                               (0x581384, port_number), (active_slot, 1), (socket_slot, SOCKET)):
            cpu.putwords(address, value)
        # The real setter is also used when the callback requests removal.
        cpu.execute(0x555000, CALLBACK)
        assert cpu.execute(0x554D70, flags) == 98
        expected = 2 if result == 0 and flags == 1 else 1
        assert events == [b"game"] * expected and cpu.words(handler_slot, 1) == ((0 if result else CALLBACK),)


def verify_game_stream(fixture):
    process_messages(fixture)
    receive_datagram(fixture)
    poll_send(fixture)
    client_accept(fixture)
    lobby_listings(fixture)
    print("Game stream and discovery: 22 accept, receive, send, close and listing cases.")

