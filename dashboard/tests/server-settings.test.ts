// Run with: pnpm test
import assert from "node:assert/strict"
import test from "node:test"

const lib = await import(new URL("../src/lib/server-settings.ts", import.meta.url).href)
const all = [...lib.OPERATION_SECTIONS, ...lib.FEATURE_SECTIONS].flatMap(
    (section: { settings: unknown[] }) => section.settings
)
const find = (key: string) => all.find((def: any) => def.key === key)

test("every setting appears once and its default is valid", () => {
    assert.equal(new Set(all.map((def: any) => def.key)).size, all.length)
    for (const def of all as any[]) {
        if (def.kind !== "date") assert.equal(lib.checkSetting(def, def.fallback), null, def.key)
    }
})

test("wrong values are refused before they are sent", () => {
    const players = find("global_max_players")
    assert.match(lib.checkSetting(players, Number.NaN), /số nguyên/)
    assert.match(lib.checkSetting(players, -1), /Phải từ/)
    assert.match(lib.checkSetting(find("server_open_date"), ""), /ngày/)
    const notices = find("repeat_sys_msgs")
    assert.match(lib.checkSetting(notices, [lib.newNotice(" ", 300)]), /để trống/)
    assert.match(lib.checkSetting(notices, [lib.newNotice("Chào", 5)]), /10 giây/)
    assert.equal(lib.checkSetting(notices, [lib.newNotice("Chào", 300)]), null)
})
