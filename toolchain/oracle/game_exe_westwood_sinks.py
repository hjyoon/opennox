"""Original Westwood COM subscriptions and event interface lookup."""

from itertools import product
from uuid import UUID

from game_exe_x86 import CallbackFixture


WESTWOOD_SINK_VISITS = {
    0x0040E29E: 15, 0x0040E2B7: 12, 0x0040E2D1: 9, 0x0040E2E5: 9, 0x0040E2FB: 12,
    0x0040E35E: 15, 0x0040E377: 12, 0x0040E38C: 9, 0x0040E3A0: 9, 0x0040E3B6: 12,
    0x0040E546: 1, 0x0040E5A5: 1, 0x0040E5D5: 1, 0x0040E716: 1, 0x0040E775: 1,
    0x0040E7A5: 1, 0x0040E8E6: 1, 0x0040E945: 1, 0x0040E975: 1,
}


S = CallbackFixture.scratch
FAIL = 0x80004005
OUTGOING = (
    (0x40E4F0, 0x582B58, 0x582A58),
    (0x40E6C0, 0x582B40, 0x582A78),
    (0x40E890, 0x582B28, 0x582A98),
)


def method_table(m, obj, methods):
    table = obj + 0x80
    m.putwords(obj, table)
    for offset, argc, callback in methods:
        target = table + 0x100 + offset
        m.putwords(table + offset, target)
        m.callbacks[target] = (callback, argc * 4)


def subscription(fixture, join, event, fail, status):
    m = fixture()
    source, container, point, sink, cookie_out = (S + i * 0x1000 for i in range(1, 6))
    cookie = 0xC007E
    m.putwords(cookie_out, 0xBADF00D)
    calls = []

    def query(m, sp):
        obj, guid, output = m.words(sp, 3)
        assert obj == source
        assert UUID(bytes_le=m.read(guid, 16)) == UUID("b196b284-bab4-101a-b69c-00aa00341d07")
        assert m.words(output, 1) == (0,)
        calls.append("query")
        if fail == "query":
            return FAIL
        m.putwords(output, container)
        return status

    def find(m, sp):
        obj, guid, output = m.words(sp, 3)
        assert (obj, guid) == (container, event)
        assert m.words(output, 1) == (0,)
        calls.append("find")
        if fail == "find":
            return FAIL
        m.putwords(output, point)
        return status

    def advise(m, sp):
        assert m.words(sp, 3) == (point, sink, cookie_out)
        calls.append("advise")
        if fail == "operation":
            return FAIL
        m.putwords(cookie_out, cookie)
        return status

    def unadvise(m, sp):
        assert m.words(sp, 2) == (point, cookie)
        calls.append("unadvise")
        return FAIL if fail == "operation" else status

    def release(obj, label):
        def run(m, sp):
            assert m.words(sp, 1) == (obj,)
            calls.append(label)
            return 1
        return run

    method_table(m, source, [(0x00, 3, query)])
    method_table(m, container, [(0x08, 1, release(container, "release container")), (0x10, 3, find)])
    method_table(m, point, [
        (0x08, 1, release(point, "release point")), (0x14, 3, advise), (0x18, 2, unadvise),
    ])
    entry = 0x40E260 if join else 0x40E320
    args = (source, sink, event, cookie_out) if join else (source, event, cookie)
    assert m.execute(entry, *args) == (FAIL if fail else status)
    if fail == "query":
        expected = ["query"]
    elif fail == "find":
        expected = ["query", "find", "release container"]
    else:
        expected = ["query", "find", "advise" if join else "unadvise", "release point", "release container"]
    assert calls == expected
    assert m.words(cookie_out, 1) == (cookie if join and not fail else 0xBADF00D,)
    assert m.words(0, 1) == (m.thread_head,)


def sink_query(fixture, entry, mapping, event, label):
    m = fixture()
    sink, output, guid, hook = (S + i * 0x1000 for i in range(1, 5))
    m.putwords(output, 0xBADF00D)
    iid, offset, handler = m.words(mapping, 3)
    assert m.words(mapping + 12, 3) == (0, 0, 0)
    assert (offset, handler) == (0, 1) and m.read(iid, 16) == m.read(event, 16)
    calls = []

    def add_ref(m, sp):
        assert m.words(sp, 1) == (sink,)
        calls.append("add ref")
        return 2

    def custom_query(m, sp):
        assert m.words(sp, 4) == (sink, event, output, 0x7E571123)
        m.putwords(output, sink)
        calls.append("custom query")
        return 0

    method_table(m, sink, [(4, 1, add_ref)])
    if label == "null output":
        assert m.execute(entry, sink, event, 0) == 0x80004003
        assert m.words(output, 1) == (0xBADF00D,) and calls == []
        return
    if label == "IUnknown":
        m.put(guid, UUID("00000000-0000-0000-c000-000000000046").bytes_le)
    elif label == "unrelated":
        m.put(guid, UUID("a6a88787-6d07-48ea-bd74-83e6dec26711").bytes_le)
    else:
        guid = event
    if label == "synthetic callback":
        m.putwords(mapping + 4, 0x7E571123, hook)
        m.callbacks[hook] = (custom_query, 16)
    if label == "unrelated":
        assert m.execute(entry, sink, guid, output) == 0x80004002
        assert m.words(output, 1) == (0,) and calls == []
    else:
        assert m.execute(entry, sink, guid, output) == 0
        assert m.words(output, 1) == (sink,)
        assert calls == ["custom query" if label == "synthetic callback" else "add ref"]


def verify_westwood_sinks(fixture):
    subscription_count = 0
    for join, (_, _, event) in product((False, True), OUTGOING):
        for fail, status in ((None, 0), (None, 1), ("query", 0), ("find", 0), ("operation", 0)):
            subscription(fixture, join, event, fail, status)
            subscription_count += 1

    query_count = 0
    for entry, mapping, event in OUTGOING:
        for label in ("IUnknown", "event interface", "unrelated", "null output", "synthetic callback"):
            sink_query(fixture, entry, mapping, event, label)
            query_count += 1
    print(f"Westwood COM x86: {subscription_count} connection tests and {query_count} interface map tests passed")
