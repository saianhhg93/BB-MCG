import assert from "node:assert/strict"
import test from "node:test"

const lib = await import(
    new URL("../src/lib/item-options.ts", import.meta.url).href
)

const makeItem = (overrides: Record<string, unknown> = {}) => ({
    itemId: 1001,
    templateTableId: 19,
    kind: 1,
    templateType: 103,
    maxStack: 1,
    meta: {
        color: 3,
        equipPosition: 3,
        socketCount: 3,
        bindPropNum: 10,
        expireMinutes: 0,
        activeEquipId: 0,
        stats: [],
    },
    ...overrides,
})

test("option visibility matrix matches item type rules", () => {
    const weapon = lib.getItemOptionProfile(makeItem({ kind: 1 }))
    assert.equal(weapon.colorScale, "equipment")
    assert.equal(weapon.showPrefix, true)
    assert.equal(weapon.maxStar, 10)
    assert.equal(weapon.holeMode, "equipment")
    assert.equal(weapon.showMaker, true)
    assert.equal(weapon.showElement, true)
    assert.equal(weapon.showSoul, true)
    assert.equal(weapon.showWingLevel, false)

    const tool = lib.getItemOptionProfile(makeItem({ kind: 12 }))
    assert.equal(tool.colorScale, "equipment")
    assert.equal(tool.showPrefix, true)
    assert.equal(tool.maxStar, 10)
    assert.equal(tool.holeMode, "none")
    assert.equal(tool.showMaker, true)
    assert.equal(tool.showElement, false)
    assert.equal(tool.showSoul, false)

    const petgear = lib.getItemOptionProfile(makeItem({ kind: 9 }))
    assert.equal(petgear.colorScale, "equipment")
    assert.equal(petgear.showPrefix, true)
    assert.equal(petgear.maxStar, 10)
    assert.equal(petgear.holeMode, "none")
    assert.equal(petgear.showMaker, true)
    assert.equal(petgear.showElement, true)
    assert.equal(petgear.showSoul, false)

    const artifact = lib.getItemOptionProfile(makeItem({ kind: 8 }))
    assert.equal(artifact.colorScale, "none")
    assert.equal(artifact.showPrefix, false)
    assert.equal(artifact.maxStar, 20)
    assert.equal(artifact.holeMode, "none")
    assert.equal(artifact.showMaker, false)
    assert.equal(artifact.showElement, false)
    assert.equal(artifact.showSoul, false)

    const wing = lib.getItemOptionProfile(makeItem({ kind: 13 }))
    assert.equal(wing.colorScale, "wing")
    assert.equal(wing.showPrefix, false)
    assert.equal(wing.maxStar, 10)
    assert.equal(wing.holeMode, "wing")
    assert.equal(wing.showWingLevel, true)
    assert.equal(wing.showMaker, false)

    const fashion = lib.getItemOptionProfile(makeItem({ kind: 11 }))
    assert.equal(fashion.colorScale, "none")
    assert.equal(fashion.maxStar, 0)
    assert.equal(fashion.showExpiry, true)

    const mat = lib.getItemOptionProfile(
        makeItem({ templateTableId: 29, kind: 6, templateType: 601, maxStack: 99 })
    )
    assert.equal(mat.colorScale, "material")
    assert.equal(mat.showExpiry, false)

    const singleUse = lib.getItemOptionProfile(
        makeItem({ templateTableId: 29, kind: 5, templateType: 500, maxStack: 1 })
    )
    assert.equal(singleUse.colorScale, "none")
    assert.equal(singleUse.showExpiry, true)
})

test("wing color labels differ from equipment and material scales", () => {
    const equipOrange = lib.EQUIP_COLOR_OPTIONS.find((o: { value: string }) => o.value === "5")
    const wingOrange = lib.WING_COLOR_OPTIONS.find((o: { value: string }) => o.value === "4")
    const matLvl6 = lib.MATERIAL_LEVEL_OPTIONS.find((o: { value: string }) => o.value === "5")
    assert.equal(equipOrange?.label, "Cam")
    assert.equal(wingOrange?.label, "Cam")
    assert.equal(matLvl6?.label, "Cấp 6")
    assert.equal(
        lib.WING_COLOR_OPTIONS.find((o: { value: string }) => o.value === "5"),
        undefined
    )
})

test("wing holes encode char*10+pet and reject invalid differences or color caps", () => {
    assert.deepEqual(lib.encodeWingHoles(3, 2, 4), { ok: true, value: 32 })
    assert.deepEqual(lib.encodeWingHoles(5, 5, 4), { ok: true, value: 55 })
    assert.equal(lib.encodeWingHoles(2, 0, 4).ok, false)
    assert.equal(lib.encodeWingHoles(4, 4, 3).ok, false)
    assert.equal(lib.encodeWingHoles(2, 3, 4).ok, false)
})

test("expiry conversion handles template, permanent, hours, days, and overflow", () => {
    assert.deepEqual(lib.computeExpiryMinutes("template", ""), { ok: true, value: undefined })
    assert.deepEqual(lib.computeExpiryMinutes("permanent", ""), { ok: true, value: 0 })
    assert.deepEqual(lib.computeExpiryMinutes("hours", "2"), { ok: true, value: 120 })
    assert.deepEqual(lib.computeExpiryMinutes("days", "3"), { ok: true, value: 4320 })
    assert.equal(lib.computeExpiryMinutes("days", "99999").ok, false)
})

test("default unmodified options produce clean payload with no unexpected fields", () => {
    const weapon = makeItem({ kind: 1 })
    const payload = lib.buildSendItemOptionsPayload(weapon, lib.createDefaultItemOptionsState())
    assert.deepEqual(payload, { maker: "" })
})

test("equipment holeNum sends 0 explicitly and omits template choice", () => {
    const weapon = makeItem({ kind: 1 })
    const zeroHoles = lib.buildSendItemOptionsPayload(weapon, {
        ...lib.createDefaultItemOptionsState(),
        holeNum: "0",
    })
    assert.deepEqual(zeroHoles, { holeNum: 0, maker: "" })

    const tplHoles = lib.buildSendItemOptionsPayload(weapon, {
        ...lib.createDefaultItemOptionsState(),
        holeNum: "",
    })
    assert.equal("holeNum" in tplHoles, false)
})

test("soul options split offhand position 7 by templateType and use uncapped maxes", () => {
    const shieldOpts = lib.getSoulOptionsForItem(7, 200, 0)
    assert.deepEqual(
        shieldOpts.map((o: { type: number; max: number }) => [o.type, o.max]),
        [
            [5, 14],
            [6, 14],
            [7, 8],
            [8, 16],
        ]
    )

    const daggerOpts = lib.getSoulOptionsForItem(7, 203, 0)
    assert.deepEqual(
        daggerOpts.map((o: { type: number; max: number }) => [o.type, o.max]),
        [
            [1, 14],
            [2, 14],
            [3, 6],
            [4, 6],
        ]
    )

    const shield = makeItem({
        templateType: 200,
        meta: {
            color: 3,
            equipPosition: 7,
            socketCount: 3,
            bindPropNum: 10,
            expireMinutes: 0,
            activeEquipId: 0,
            stats: [{ type: 1, value: 1 }, { type: 1, value: 1 }, { type: 1, value: 1 }, { type: 1, value: 1 }, { type: 3, value: 2 }],
        },
    })
    assert.equal(
        lib.validateItemOptionsForm(shield, {
            ...lib.createDefaultItemOptionsState(),
            soulType: "5",
            soulValue: "14",
        }),
        null
    )
    assert.notEqual(
        lib.validateItemOptionsForm(shield, {
            ...lib.createDefaultItemOptionsState(),
            soulType: "1",
            soulValue: "2",
        }),
        null
    )
    assert.equal(
        lib.validateItemOptionsForm(shield, {
            ...lib.createDefaultItemOptionsState(),
            soulType: "3",
            soulValue: "2",
        }),
        null
    )
})
