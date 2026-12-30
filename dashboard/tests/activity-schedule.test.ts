// Run with: pnpm test
import assert from "node:assert/strict"
import test from "node:test"

const lib = await import(new URL("../src/lib/activity-schedule.ts", import.meta.url).href)
const find = (key: string) => lib.ACTIVITIES.find((def: any) => def.key === key)

test("original times are valid and leave nothing in the saved schedule", () => {
    for (const def of lib.ACTIVITIES) {
        const time = lib.currentTime(def, {})
        assert.equal(lib.checkTime(def, time), null, def.key)
        assert.deepEqual(lib.withTime({}, def, time), {})
    }
})

test("changes are kept per activity and can be taken back", () => {
    const def = find("achilles")
    const moved = lib.withTime({ fishing: { start: "15:00" } }, def, { start: "20:30", day: 7, enabled: true })
    assert.deepEqual(moved, { fishing: { start: "15:00" }, achilles: { start: "20:30", day: 7 } })
    assert.deepEqual(lib.currentTime(def, moved), { start: "20:30", day: 7, enabled: true })
    assert.deepEqual(lib.withTime(moved, def, { start: "19:00", day: 6, enabled: true }), { fishing: { start: "15:00" } })
})

test("an activity must end before midnight", () => {
    const def = find("achilles")
    assert.match(lib.checkTime(def, { start: "21:00", day: 6, enabled: true }), /20:59/)
    assert.equal(lib.checkTime(def, { start: "20:59", day: 6, enabled: true }), null)
    assert.match(lib.checkTime(def, { start: "", day: 6, enabled: true }), /giờ bắt đầu/)
})
