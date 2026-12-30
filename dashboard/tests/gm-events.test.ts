// Run with: pnpm test
import assert from "node:assert/strict"
import test from "node:test"

const lib = await import(new URL("../src/lib/gm-events.ts", import.meta.url).href)

const base = {
    name: "Cuối tuần x2",
    starts_at: "2027-01-02T00:00:00+07:00",
    ends_at: "2027-01-04T00:00:00+07:00",
    repeat_days: 7,
    exp_multiplier: 2,
}
const event = { ...lib.parseGMEvent(base), id: 1 }
const at = (text: string) => Date.parse(`${text}+07:00`)

test("bad events are refused with a readable reason", () => {
    for (const [change, reason] of [
        [{ name: " " }, /Tên/],
        [{ starts_at: "" }, /bắt đầu/],
        [{ ends_at: base.starts_at }, /sau giờ bắt đầu/],
        [{ repeat_days: 1 }, /chu kỳ/],
        [{ repeat_days: 3 }, /lặp lại/],
        [{ exp_multiplier: 11 }, /kinh nghiệm/],
        [{ exp_multiplier: Number.NaN }, /kinh nghiệm/],
        [{ upgrade_multiplier: 3.5 }, /cường hoá/],
        [{ shop_discount: 91 }, /Giảm giá/],
        [{ exp_multiplier: 1 }, /ít nhất một hiệu ứng/],
    ] as const) {
        assert.throws(() => lib.parseGMEvent({ ...base, ...change }), reason)
    }
    assert.throws(() => lib.parseGMEvent(null), /Thiếu/)
})

test("weekly events come back, once-only events do not", () => {
    const status = (e: object, text: string) => lib.eventStatus(e, at(text))
    assert.equal(status(event, "2027-01-01T23:59:59"), "scheduled")
    assert.equal(status(event, "2027-01-02T00:00:00"), "running")
    assert.equal(status(event, "2027-01-04T00:00:00"), "scheduled")
    assert.equal(status(event, "2027-06-05T12:00:00"), "running")
    const once = { ...event, repeat_days: 0 }
    assert.equal(status(once, "2027-01-04T00:00:00"), "ended")
    const until = { ...event, repeat_until: "2027-01-09T01:00:00+07:00" }
    assert.equal(status(until, "2027-01-09T00:30:00"), "running")
    assert.equal(status(until, "2027-01-09T01:00:00"), "ended")
    assert.equal(status({ ...event, enabled: false }, "2027-01-02T00:00:00"), "disabled")
})

test("the calendar week starts on Monday in Vietnam", () => {
    const monday = at("2026-12-28T00:00:00")
    assert.equal(lib.startOfGameWeek(at("2027-01-03T23:59:59")), monday)
    assert.equal(lib.startOfGameWeek(monday), monday)
    const week = lib.occurrences([event], monday, monday + 7 * lib.DAY_MS)
    assert.equal(week.length, 1)
    assert.equal(week[0].start, at("2027-01-02T00:00:00"))
})

test("form times survive the trip through Vietnam time", () => {
    assert.equal(lib.toGameInput(event.starts_at), "2027-01-02T00:00")
    assert.equal(Date.parse(lib.fromGameInput("2027-01-02T00:00")), Date.parse(event.starts_at))
})
