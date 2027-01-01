import assert from "node:assert/strict"
import test from "node:test"

import {
    GIFTCODE_DEFAULT_PREFIX,
    GIFTCODE_DEFAULT_TOTAL_LENGTH,
    generateGiftCodeWithTotalLength,
    validateGiftCode,
    validateGiftCodeGenerator,
} from "../src/lib/gift-code-validation.ts"

test("giftcode client-filter validation matches Flash/H5 rules", () => {
    assert.equal(GIFTCODE_DEFAULT_PREFIX, "G")
    assert.equal(GIFTCODE_DEFAULT_TOTAL_LENGTH, 12)

    assert.equal(validateGiftCode("G12345678901").valid, true)
    assert.equal(validateGiftCode("n12345").valid, true)
    assert.equal(validateGiftCode("X12345678").valid, true)

    const welcome = validateGiftCode("WELCOME2026")
    assert.equal(welcome.valid, false)
    assert.ok(welcome.reason)

    const tooLong = validateGiftCode("G123456789012")
    assert.equal(tooLong.valid, false)

    const tooShort = validateGiftCode("G1234")
    assert.equal(tooShort.valid, false)

    const badChar = validateGiftCode("G123-456")
    assert.equal(badChar.valid, false)
})

test("giftcode generator counts prefix inside total length", () => {
    let seq = 0
    const rng = (max: number) => seq++ % max

    const okGen = validateGiftCodeGenerator("G", 12, 5)
    assert.equal(okGen.valid, true)

    const generated = generateGiftCodeWithTotalLength("G", 12, rng)
    assert.equal(generated.length, 12)
    assert.equal(generated[0], "G")
    assert.equal(validateGiftCode(generated).valid, true)

    const badPrefix = validateGiftCodeGenerator("W", 12, 1)
    assert.equal(badPrefix.valid, false)

    const wildcard9 = validateGiftCodeGenerator("W", 9, 1)
    assert.equal(wildcard9.valid, true)
    const gen9 = generateGiftCodeWithTotalLength("W", 9, rng)
    assert.equal(gen9.length, 9)
    assert.equal(validateGiftCode(gen9).valid, true)

    const emptyPrefix = generateGiftCodeWithTotalLength("", 10, rng)
    assert.equal(emptyPrefix.length, 10)
    assert.equal(validateGiftCode(emptyPrefix).valid, true)
})
