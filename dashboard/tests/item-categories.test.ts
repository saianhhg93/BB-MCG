import assert from "node:assert/strict"
import test from "node:test"

const lib = await import(
    new URL("../src/lib/item-categories.ts", import.meta.url).href
)

const ALL_DB_TUPLES: Array<[19 | 29, number, number, string]> = [
    [19, 1, 100, "weapon"],
    [19, 1, 101, "weapon"],
    [19, 1, 102, "weapon"],
    [19, 1, 103, "weapon"],
    [19, 1, 104, "weapon"],
    [19, 1, 105, "weapon"],
    [19, 2, 200, "offhand"],
    [19, 2, 201, "offhand"],
    [19, 2, 202, "offhand"],
    [19, 2, 203, "offhand"],
    [19, 2, 204, "offhand"],
    [19, 2, 205, "offhand"],
    [19, 3, 300, "armor"],
    [19, 3, 301, "armor"],
    [19, 3, 302, "armor"],
    [19, 3, 303, "armor"],
    [19, 3, 304, "armor"],
    [19, 3, 305, "armor"],
    [19, 4, 400, "jewelry"],
    [19, 4, 401, "ring"],
    [19, 4, 402, "jewelry"],
    [19, 4, 403, "jewelry"],
    [19, 8, 800, "artifact"],
    [19, 8, 801, "artifact"],
    [19, 9, 900, "petgear"],
    [19, 9, 901, "petgear"],
    [19, 9, 902, "petgear"],
    [19, 9, 903, "petgear"],
    [19, 9, 904, "petgear"],
    [19, 9, 905, "petgear"],
    [19, 9, 906, "petgear"],
    [19, 9, 907, "petgear"],
    [19, 10, 1000, "mount"],
    [19, 11, 1100, "fashion"],
    [19, 12, 1200, "tool"],
    [19, 12, 1201, "tool"],
    [19, 13, 1300, "wing"],
    [29, 5, 500, "other"],
    [29, 5, 501, "potion"],
    [29, 5, 502, "potion"],
    [29, 5, 503, "gem"],
    [29, 5, 504, "upgrade"],
    [29, 5, 505, "skillbook"],
    [29, 5, 506, "skillbook"],
    [29, 5, 507, "upgrade"],
    [29, 5, 508, "quest"],
    [29, 5, 509, "other"],
    [29, 5, 510, "upgrade"],
    [29, 5, 511, "upgrade"],
    [29, 5, 512, "upgrade"],
    [29, 5, 513, "upgrade"],
    [29, 5, 514, "upgrade"],
    [29, 5, 515, "other"],
    [29, 5, 516, "other"],
    [29, 5, 517, "other"],
    [29, 5, 518, "upgrade"],
    [29, 5, 519, "upgrade"],
    [29, 5, 521, "other"],
    [29, 5, 522, "upgrade"],
    [29, 5, 523, "upgrade"],
    [29, 5, 524, "upgrade"],
    [29, 5, 525, "upgrade"],
    [29, 5, 526, "upgrade"],
    [29, 5, 527, "upgrade"],
    [29, 5, 550, "other"],
    [29, 5, 551, "upgrade"],
    [29, 5, 552, "upgrade"],
    [29, 6, 600, "material"],
    [29, 6, 601, "material"],
    [29, 6, 602, "material"],
    [29, 6, 603, "material"],
    [29, 6, 604, "material"],
    [29, 6, 605, "material"],
    [29, 6, 610, "material"],
    [29, 6, 611, "material"],
    [29, 6, 612, "material"],
    [29, 14, 1400, "feather"],
    [29, 14, 1401, "feather"],
    [29, 14, 1402, "feather"],
    [29, 14, 1403, "feather"],
    [29, 14, 1404, "feather"],
]

test("every DB (table, kind, type) tuple maps to exactly one valid category", () => {
    const validKeys = new Set(lib.ITEM_CATEGORIES.map((c: { key: string }) => c.key))
    assert.equal(validKeys.size, 20)
    for (const [templateTableId, kind, templateType, expected] of ALL_DB_TUPLES) {
        const got = lib.classifyItemCategory({
            templateTableId,
            kind,
            templateType,
            isBox: false,
        })
        assert.equal(validKeys.has(got), true, `invalid category ${got}`)
        assert.equal(
            got,
            expected,
            `(${templateTableId}, ${kind}, ${templateType}) => ${got}, want ${expected}`
        )
    }
})

test("key 509 and skillbook 505 are not classified as box", () => {
    assert.equal(
        lib.classifyItemCategory({
            templateTableId: 29,
            kind: 5,
            templateType: 509,
            isBox: false,
        }),
        "other"
    )
    assert.equal(
        lib.classifyItemCategory({
            templateTableId: 29,
            kind: 5,
            templateType: 505,
            isBox: false,
        }),
        "skillbook"
    )
    assert.equal(
        lib.classifyItemCategory({
            templateTableId: 29,
            kind: 5,
            templateType: 550,
            isBox: true,
        }),
        "box"
    )
})

test("class filter matches |4| precisely and never matches |40| or |14|", () => {
    assert.equal(lib.matchesClassFilter("|4|", 4, false), true)
    assert.equal(lib.matchesClassFilter("|1|4|6|", 4, false), true)
    assert.equal(lib.matchesClassFilter("", 4, false), true)
    assert.equal(lib.matchesClassFilter("|40|", 4, false), false)
    assert.equal(lib.matchesClassFilter("|14|", 4, false), false)
    assert.equal(lib.matchesClassFilter("|1|2|", 4, false), false)

    assert.equal(lib.matchesClassFilter("|4|", 4, true), true)
    assert.equal(lib.matchesClassFilter("|1|4|", 4, true), false)
    assert.equal(lib.matchesClassFilter("", 4, true), false)
})

test("parseItemSearchFilters validates tableId, classId, classOnly, level range, and category", () => {
    const valid = lib.parseItemSearchFilters(
        new URLSearchParams("tableId=19&classId=3&classOnly=1&levelMin=40&levelMax=99&category=weapon")
    )
    assert.equal(valid.ok, true)
    assert.deepEqual(valid.filters, {
        tableId: 19,
        classId: 3,
        classOnly: true,
        levelMin: 40,
        levelMax: 99,
        category: "weapon",
    })

    const badLevel = lib.parseItemSearchFilters(
        new URLSearchParams("levelMin=100&levelMax=50")
    )
    assert.equal(badLevel.ok, false)

    const badTable = lib.parseItemSearchFilters(new URLSearchParams("tableId=18"))
    assert.equal(badTable.ok, false)

    const badClass = lib.parseItemSearchFilters(new URLSearchParams("classId=7"))
    assert.equal(badClass.ok, false)

    const badClassOnly = lib.parseItemSearchFilters(new URLSearchParams("classOnly=1"))
    assert.equal(badClassOnly.ok, false)

    const badCategory = lib.parseItemSearchFilters(new URLSearchParams("category=unknown"))
    assert.equal(badCategory.ok, false)

    const empty = lib.parseItemSearchFilters(new URLSearchParams(""))
    assert.equal(empty.ok, true)
    assert.equal(empty.filters.tableId, null)
    assert.equal(empty.filters.classId, null)
    assert.equal(empty.filters.classOnly, false)
    assert.equal(empty.filters.levelMin, null)
    assert.equal(empty.filters.levelMax, null)
    assert.equal(empty.filters.category, null)
})

test("item picker query key normalizes trailing spaces and leading zeros", async () => {
    const picker = await import(
        new URL("../src/lib/item-picker-query.ts", import.meta.url).href
    )
    const key1 = picker.getItemPickerQueryKey(
        [19, 29],
        { ...picker.EMPTY_PICKER_FILTERS, search: "kiếm", levelMin: "1" },
        20
    )
    const key2 = picker.getItemPickerQueryKey(
        [19, 29],
        { ...picker.EMPTY_PICKER_FILTERS, search: "kiếm ", levelMin: "01" },
        20
    )
    assert.deepEqual(key1, key2)
})
