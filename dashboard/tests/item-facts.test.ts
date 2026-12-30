// Run with: pnpm test
import assert from "node:assert/strict"
import test from "node:test"

const lib = await import(new URL("../src/lib/item-facts.ts", import.meta.url).href)

test("only item and equipment keys are read", () => {
    assert.deepEqual([...lib.parseFactKeys("29-1,19-2,29-3,12-5,x,29-")], [[29, [1, 3]], [19, [2]]])
    assert.equal(lib.parseFactKeys("").size, 0)
})

test("equipment shows its stats with the names of the game", () => {
    const facts = lib.toFacts(19, { id: 2, name: "Mũ", color: 3, kind: 3, type: 300, req_level: 10, main_prop1: 6, main_prop_num1: 14, main_prop2: 0, main_prop_num2: 5, prop1: 11, prop_num1: -2, description: "Mũ <b>đồng</b>\r\n tốt", info: "" })
    assert.deepEqual(facts.stats, ["Thủ vật lý +14", "Tốc độ -2"])
    assert.equal(facts.description, "Mũ đồng tốt")
})
