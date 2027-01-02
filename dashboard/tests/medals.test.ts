// Run with: pnpm test
import assert from "node:assert/strict"
import { readFileSync } from "node:fs"
import test from "node:test"

import {
    filterEquippableMedalCatalog,
    filterMedalBag,
    filterMedalCatalog,
    formatMedalProp,
    formatMedalPropValue,
    isEquippableMedalSid,
    medalDeliveryNotice,
    medalPropName,
    medalSlotName,
    type MedalCatalogItem,
    type PlayerMedalEntry,
} from "../src/lib/medal-helpers.ts"

test("formatMedalPropValue divides by 100 and appends % only when preflag=1", () => {
    assert.equal(formatMedalPropValue(55400, 0), "554")
    assert.equal(formatMedalPropValue(1174, 0), "11.74")
    assert.equal(formatMedalPropValue(2000, 1), "20%")
    assert.equal(formatMedalPropValue(1200, 1), "12%")
    assert.equal(formatMedalPropValue(1336, 1), "13.36%")
})

test("formatMedalProp uses exact Vietnamese labels for medal stats", () => {
    assert.equal(formatMedalProp(13, 1174, 0), "Bạo Kích +11.74")
    assert.equal(formatMedalProp(14, 489, 0), "XPN +4.89")
    assert.equal(formatMedalProp(31, 1174, 0), "Kháng Bạo +11.74")
    assert.equal(formatMedalProp(32, 1174, 0), "Debuff Chính Xác +11.74")
    assert.equal(formatMedalProp(34, 1174, 0), "Miễn Tử +11.74")
    assert.equal(formatMedalProp(58, 1174, 0), "Kháng Debuff +11.74")
    assert.equal(formatMedalProp(59, 1200, 1), "Giảm ST Cuối (Vật lý) +12%")
    assert.equal(formatMedalProp(60, 1200, 1), "Giảm ST Cuối (Ma pháp) +12%")
    assert.equal(formatMedalProp(61, 490, 0), "Kháng Xuyên +4.9")
    assert.equal(formatMedalProp(62, 1336, 1), "Tăng ST Cuối (Vật lý) +13.36%")
    assert.equal(formatMedalProp(63, 1336, 1), "Tăng ST Cuối (Ma pháp) +13.36%")
    assert.equal(medalPropName(6), "Phòng vật lý")
})

test("slot names match MEDAL_P[16..20] and delivery notices match contract", () => {
    assert.equal(medalSlotName(1001), "Cuồng Chiến Sĩ")
    assert.equal(medalSlotName(1002), "Thánh Kỵ Sĩ")
    assert.equal(medalSlotName(1003), "Ma Đạo Sĩ")
    assert.equal(medalSlotName(1004), "Đại Tế Tự")
    assert.equal(medalSlotName(1005), "Ẩn Giả")
    assert.equal(medalSlotName(2005), "Ẩn Giả")
    assert.equal(
        medalDeliveryNotice("live_session"),
        "đã đồng bộ tới người chơi đang online"
    )
    assert.equal(
        medalDeliveryNotice("database_only"),
        "đã lưu, áp dụng khi đăng nhập"
    )
})

test("catalog filter excludes engrave rows (1006/2006) and placeholders (256-295) on real TBL_MEDAL", () => {
    const raw = JSON.parse(
        readFileSync(
            new URL("../../docs/database/game_data/TBL_MEDAL.json", import.meta.url),
            "utf8"
        )
    ) as { records: Array<Record<string, string>> }

    const all: MedalCatalogItem[] = raw.records.map(r => ({
        id: Number(r.id),
        name: r.name,
        sid: Number(r.sid || 0),
        level: Number(r.level || 0),
        q: Number(r.q || 0),
        clevel: Number(r.clevel || 0),
        propType: Number(r.propType || 0),
        propVal: Number(r.propVal || 0),
        preflag: Number(r.preflag || 0),
        iconCode: Number(r.iconCode || 0),
        basicTid: Number(r.basicTid || 0),
    }))

    const catalog = filterEquippableMedalCatalog(all)
    assert.equal(catalog.length, 373)
    for (const item of catalog) {
        assert.ok(isEquippableMedalSid(item.sid), `unexpected sid ${item.sid}`)
        assert.ok(
            !(item.id >= 176 && item.id <= 305),
            `engrave/placeholder id ${item.id} leaked`
        )
        assert.ok(
            !(item.id >= 482 && item.id <= 541),
            `char engrave id ${item.id} leaked`
        )
        assert.ok(
            !(item.id >= 564 && item.id <= 573),
            `char engrave id ${item.id} leaked`
        )
    }

    const lucQuanLv10 = filterMedalCatalog(catalog, {
        query: "Lục Quân",
        target: "pet",
        position: 2,
        level: 10,
        quality: 4,
        propType: 6,
    })
    assert.equal(lucQuanLv10.length, 1)
    assert.equal(lucQuanLv10[0].id, 11)

    const byId = filterMedalCatalog(catalog, { query: "155" })
    assert.ok(byId.some(m => m.id === 155))
})

test("filterMedalBag matches Vietnamese name and medalId", () => {
    const bag: PlayerMedalEntry[] = [
        {
            slot: 1,
            medalId: 1,
            count: 2,
            name: "Ấn Chương Lục Quân",
            level: 0,
            sid: 1002,
            quality: 0,
            propType: 6,
            propVal: 55400,
            preflag: 0,
            iconCode: 4030200180538,
        },
        {
            slot: 2,
            medalId: 155,
            count: 1,
            name: "Ấn Chương Quang Huy",
            level: 0,
            sid: 1001,
            quality: 0,
            propType: 4,
            propVal: 17300,
            preflag: 0,
            iconCode: 0,
        },
    ]
    assert.equal(filterMedalBag(bag, "quang huy").length, 1)
    assert.equal(filterMedalBag(bag, "155")[0].slot, 2)
    assert.equal(filterMedalBag(bag, "").length, 2)
})
