// Run with: pnpm test
import assert from "node:assert/strict"
import test from "node:test"

const lib = await import(new URL("../src/lib/sky-park.ts", import.meta.url).href)
const open = { ...lib.DEFAULTS, enabled: true, start: "2027-01-10T09:00", end: "2027-01-12T21:00" }

test("it opens only with a period in the right order", () => {
    assert.equal(lib.checkSkyPark(open), null)
    assert.equal(lib.checkSkyPark(lib.DEFAULTS), null)
    assert.match(lib.checkSkyPark({ ...open, start: "" }), /giờ mở/)
    assert.match(lib.checkSkyPark({ ...open, end: open.start }), /sau giờ mở/)
})

test("bad numbers are refused even while it is closed", () => {
    const closed = lib.DEFAULTS
    assert.match(lib.checkSkyPark({ ...closed, tickets: [1, 2, 3] }), /Số vé/)
    assert.match(lib.checkSkyPark({ ...closed, tickets: [Number.NaN, 1, 1, 1, 1, 1] }), /Số vé/)
    assert.match(lib.checkSkyPark({ ...closed, power: 0 }), /Sức mạnh/)
    assert.match(lib.checkSkyPark({ ...closed, drop: 101 }), /Tỉ lệ/)
})
