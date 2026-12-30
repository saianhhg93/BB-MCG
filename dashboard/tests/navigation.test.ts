// Run with: pnpm test
import assert from "node:assert/strict"
import { existsSync } from "node:fs"
import test from "node:test"

const { NAV_GROUPS, activeNavItem } = await import(new URL("../src/lib/navigation.ts", import.meta.url).href)

test("every menu entry leads to a page and appears once", () => {
    const links = NAV_GROUPS.flatMap((group: any) => group.items.map((item: any) => item.href))
    assert.equal(new Set(links).size, links.length)
    for (const href of links) {
        const page = new URL(`../src/app${href.split("?")[0]}/page.tsx`, import.meta.url)
        assert.ok(existsSync(page), href)
    }
})

test("the open page is the one that is marked", () => {
    assert.equal(activeNavItem("/dashboard", null).title, "Kênh / Line")
    assert.equal(activeNavItem("/dashboard/players/12", null).title, "Nhân vật")
    assert.equal(activeNavItem("/dashboard/game-editor", "shops").title, "Shop & NPC bán hàng")
    assert.equal(activeNavItem("/dashboard/game-editor", null).title, "Vật phẩm & trang bị")
    assert.equal(activeNavItem("/dashboard/map-viewer", null), null)
})
