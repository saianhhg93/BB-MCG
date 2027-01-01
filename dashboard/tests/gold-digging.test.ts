// Run with: pnpm test
import assert from "node:assert/strict"
import test from "node:test"

const lib = await import(new URL("../src/lib/gold-digging.ts", import.meta.url).href)
const good = (price: number, weight: number, enabled = true) => ({ itemId: 1, name: "", amount: 1, price, weight, enabled })
const open = { enabled: true, start: "2027-01-10T09:00", end: "2027-01-12T21:00" }

test("it opens only with four goods on sale and a period", () => {
    assert.equal(lib.checkSetting(open, 4), null)
    assert.match(lib.checkSetting(open, 3), /4 món/)
    assert.match(lib.checkSetting({ ...open, end: open.start }, 4), /sau giờ mở/)
    assert.match(lib.checkSetting({ ...open, start: "" }, 4), /giờ mở/)
    assert.equal(lib.checkSetting({ enabled: false, start: "", end: "" }, 0), null)
})

test("goods without a price or switched off never come up", () => {
    const goods = [good(10, 1), good(10, 3), good(0, 50), good(10, 50, false)]
    assert.deepEqual(goods.map(item => lib.chanceOf(item, goods)), [25, 75, 0, 0])
})

test("bad numbers are refused", () => {
    assert.equal(lib.checkGood(good(0, 0.5)), null)
    assert.match(lib.checkGood(good(Number.NaN, 1)), /Giá/)
    assert.match(lib.checkGood(good(1.5, 1)), /Giá/)
    assert.match(lib.checkGood(good(1, 0)), /Tỉ trọng/)
    assert.match(lib.checkGood({ amount: 1000, price: 1, weight: 1 }), /Số lượng/)
})
