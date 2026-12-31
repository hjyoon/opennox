"""Original DirectInput initialization, buffered polling and device lifetime."""

from uuid import UUID

from game_exe_x86 import CallbackFixture


DIRECTINPUT_VISITS = {
    0x0047D8B8: 1, 0x0047D8C8: 1, 0x0047D915: 8, 0x0047D946: 7, 0x0047D998: 6,
    0x0047D9BC: 5, 0x0047D9DE: 4, 0x0047DA1F: 3, 0x0047DB66: 24, 0x0047DB9F: 8,
    0x0047FAB4: 19, 0x0047FAF6: 4, 0x0047FB65: 7, 0x0047FB9C: 6, 0x0047FBDD: 5,
    0x0047FC3F: 4, 0x0047FC71: 3, 0x0047FCC8: 1, 0x0047FCD3: 1,
}


S = CallbackFixture.scratch
IAT_CREATE = 0x581024
IAT_GET_KEY_STATE = 0x5812F8
ERR = 0x80004005
MOUSE = 0x6F7A34
KEYBOARD = 0x6F7A38
MOUSE_FACTORY = 0x6F7A2C
KEYBOARD_FACTORY = 0x6F7A30


def attach(machine, offset, methods):
    obj, table = S + offset, S + offset + 0x40
    machine.putwords(obj, table)
    for index, (slot, argc, callback) in enumerate(methods):
        stub = table + 0x100 + index * 4
        machine.callbacks[stub] = (callback, argc * 4)
        machine.putwords(table + slot, stub)
    return obj


def check_init(fixture, mouse, result=0, fails_at=None, caps=0, lock=0):
    events = []
    m = fixture()
    slot = MOUSE if mouse else KEYBOARD
    factory_slot = MOUSE_FACTORY if mouse else KEYBOARD_FACTORY
    hwnd = 0xCBCB0001
    module = 0xABAB0002

    def status(site):
        events.append(site)
        return ERR if fails_at == site else result

    def create(m, sp):
        assert m.words(sp, 4) == (module, 0x300, factory_slot, 0)
        m.putwords(factory_slot, factory)
        return status("factory")

    def create_device(m, sp):
        owner, guid, output, aggregate = m.words(sp, 4)
        assert (owner, output, aggregate) == (factory, slot, 0)
        guid_type = 0x6F1D2B60 if mouse else 0x6F1D2B61
        assert UUID(bytes_le=m.read(guid, 16)) == UUID(f"{guid_type:x}-d5a0-11cf-bfc7-444553540000")
        m.putwords(output, device)
        return status("device")

    def cooperative(m, sp):
        assert m.words(sp, 3) == (device, hwnd, 5 if mouse else 0xA)
        return status("cooperative")

    def prop(m, sp):
        obj, prop_id, value = m.words(sp, 3)
        assert (obj, prop_id) == (device, 1)
        assert m.words(value, 5) == (20, 16, 0, 0, 256)
        return status("property")

    def data_format(m, sp):
        obj, fmt = m.words(sp, 2)
        assert (obj, fmt) == (device, 0x583FF0 if mouse else 0x584008)
        assert m.words(fmt, 5) == (24, 16, 2, 16 if mouse else 256, 7 if mouse else 256)
        return status("format")

    def acquire(m, sp):
        assert m.words(sp, 1) == (device,)
        return status("acquire")

    def capabilities(m, sp):
        obj, data = m.words(sp, 2)
        assert mouse and obj == device and m.words(data, 1) == (24,)
        m.putwords(data + 0x10, 0x104)
        events.append("capabilities")
        return caps

    def focus_callback(m, sp):
        kind, callback, data, _ = m.words(sp, 4)
        assert (kind, callback, data) in ((2, 0x47D890, 0), (1, 0x47D8A0, 0))
        events.append("focus loss" if kind == 2 else "focus gain")
        return 0

    def caps_lock(m, sp):
        assert m.words(sp, 1) == (0x14,)
        events.append("get caps lock")
        return lock

    def scan_code_layout(m, _):
        events.append("text layout")
        assert m.words(0x6F7A40, 1) == (lock & 1,)
        return 0

    def error_text(_, _sp):
        events.append("error text")
        return S + 0x5000

    def show_error(m, sp):
        assert m.words(sp, 1) == (S + 0x5000,)
        events.append("show error")
        return 0

    factory = attach(m, 0x1000, [(0x0C, 4, create_device)])
    device = attach(m, 0x2000, [
        (0x0C, 2, capabilities), (0x18, 3, prop), (0x1C, 1, acquire),
        (0x2C, 2, data_format), (0x34, 3, cooperative),
    ])
    m.putwords(IAT_CREATE, S + 0x6000)
    m.putwords(IAT_GET_KEY_STATE, S + 0x6004)
    m.putwords(0x69D77C, module)
    m.putwords(0x6F7A28, 0)
    m.put(0x6F7A3C, b"\xaa")
    m.callbacks.update({
        S + 0x6000: (create, 16), S + 0x6004: (caps_lock, 4),
        0x401FD0: (lambda *_: hwnd, 0), 0x42EBB0: (focus_callback, 0),
        0x47DBD0: (scan_code_layout, 0), 0x40F1D0: (error_text, 0),
        0x4516C0: (show_error, 0),
    })
    actual = m.execute(0x47D8D0 if mouse else 0x47FB10)
    expected = ["factory", "device"]
    expected += ["cooperative", "property", "format"] if mouse else ["format", "cooperative", "property"]
    expected += ["acquire"]
    if fails_at:
        expected = expected[:expected.index(fails_at) + 1] + ["error text", "show error"]
    elif mouse:
        expected += ["capabilities", "focus loss", "focus gain"]
    else:
        expected += ["get caps lock", "text layout"]
    assert events == expected, (events, expected)
    if mouse:
        assert actual == int(not fails_at)
        assert m.words(0x6F7A28, 1) == (int(not fails_at),)
        assert m.read(0x6F7A3C, 1) == (b"\x04" if not fails_at and caps < 0x80000000 else b"\xaa")


def check_poll(fixture, mouse, event=(0, 0, 0, 0), count=1, hr=0, acquire_hr=0, present=True):
    m = fixture()
    calls = []
    out = S + 0x5000
    slot = MOUSE if mouse else KEYBOARD
    size = 56 if mouse else 8

    def data(m, sp):
        obj, record_size, record, count_ptr, flags = m.words(sp, 5)
        assert (obj, record_size, m.words(count_ptr, 1), flags) == (device, 16, (1,), 0)
        m.putwords(record, *event)
        m.putwords(count_ptr, count)
        calls.append("data")
        return hr

    def acquire(m, sp):
        assert m.words(sp, 1) == (device,)
        calls.append("acquire")
        return acquire_hr

    device = attach(m, 0x2000, [(0x1C, 1, acquire), (0x28, 5, data)])
    m.putwords(slot, device if present else 0)
    m.put(out, b"\xaa" * size)
    result = m.execute(0x47DB20 if mouse else 0x47FA80, out) & 0xFF
    retry = present and (hr == 0x8007001E or mouse and hr == 0x8007000C)
    mark = retry and acquire_hr in (0, 1)
    received = present and hr == 0 and count != 0
    assert calls == ((["data", "acquire"] if retry else ["data"]) if present else [])
    offset, data, _, sequence = event
    if mouse:
        assert result == (0xFF if mark else int(received))
        output = [0xAAAAAAAA] * 14
        for index in (0, 1, 2, 5, 7, 8, 10, 11, 13):
            output[index] = 0
        if received:
            if offset in (0, 4, 8):
                output[offset // 4] = data
            if 12 <= offset <= 14:
                first = 5 + 3 * (offset - 12)
                output[first], output[first + 2] = (data >> 7) & 1, sequence
        assert m.words(out, 14) == tuple(output), (event, m.words(out, 14), output)
    elif received:
        assert m.read(out, 4) == bytes((offset & 0xFF, 1 + bool(data & 0x80), 0, 0xAA))
        assert m.words(out + 4, 1) == (sequence,)
    else:
        assert m.read(out, 4) == bytes((0xFF if mark else 0, 0xAA, 0xAA, 0xAA))
        assert m.words(out + 4, 1) == (0,)


def check_lifecycle(fixture):
    m = fixture()
    calls = []

    def cb(name, receiver):
        def run(m, sp):
            assert m.words(sp, 1) == (receiver,)
            calls.append(name)
            return 0
        return run

    mf, kf = S + 0x2000, S + 0x3000
    mouse = attach(m, 0x2000, [(0x1C, 1, cb("acquire mouse", mf)), (0x20, 1, cb("unacquire mouse", mf))])
    keyboard = attach(m, 0x3000, [(0x20, 1, cb("unacquire keyboard", kf))])
    factory = attach(m, 0x1000, [(0x08, 1, cb("release keyboard factory", S + 0x1000))])
    m.putwords(MOUSE, mouse)
    m.putwords(KEYBOARD, keyboard)
    m.putwords(KEYBOARD_FACTORY, factory)
    for entry in (0x47D8B0, 0x47D8C0, 0x47FCC0):
        m.execute(entry)
    assert calls == ["unacquire mouse", "acquire mouse", "unacquire keyboard", "release keyboard factory"]


def verify_directinput(fixture):
    for mouse in (True, False):
        check_init(fixture, mouse)
        check_init(fixture, mouse, 1, caps=1, lock=0x8001)
        for fail in ("factory", "device", "cooperative", "property", "format", "acquire"):
            check_init(fixture, mouse, fails_at=fail)
    check_init(fixture, True, caps=ERR)

    for mouse in (True, False):
        for hr in (0x8007000C, 0x8007001E, ERR, 1):
            for acquire in (0, 1, 2, ERR):
                check_poll(fixture, mouse, (0x1E, 0x80, 0x1234, 0x5678), hr=hr, acquire_hr=acquire)
        check_poll(fixture, mouse, present=False)
        check_poll(fixture, mouse, count=0)
    for offset in (0, 4, 8, 12, 13, 14, 15):
        check_poll(fixture, True, (offset, 0xFFFFFF80, 0x1234, 0x5678))
    for value in (0, 0x80):
        check_poll(fixture, False, (0x11E, value, 0x1234, 0x5678))
    check_lifecycle(fixture)
    print("DirectInput x86: 17 initialization, 45 polling, 3 lifecycle entry executions passed")
