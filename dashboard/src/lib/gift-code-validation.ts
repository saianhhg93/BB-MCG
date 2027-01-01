export const GIFTCODE_ALLOWED_PREFIXES = ["N", "G", "D", "A", "O"] as const
export const GIFTCODE_MIN_LENGTH = 6
export const GIFTCODE_MAX_LENGTH = 12
export const GIFTCODE_WILDCARD_LENGTH = 9
export const GIFTCODE_DEFAULT_PREFIX = "G"
export const GIFTCODE_DEFAULT_TOTAL_LENGTH = 12
export const GIFTCODE_ALPHABET = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
export const GIFTCODE_MAX_GENERATE_COUNT = 500

export type GiftCodeValidationResult = {
    valid: boolean
    normalized: string
    reason?: string
}

export function normalizeGiftCodeInput(raw: string): string {
    return String(raw || "")
        .trim()
        .toUpperCase()
}

export function isClientAllowedGiftCode(normalized: string): boolean {
    if (!normalized) return false
    if (normalized.length === GIFTCODE_WILDCARD_LENGTH) return true
    return (GIFTCODE_ALLOWED_PREFIXES as readonly string[]).includes(
        normalized[0]
    )
}

export function validateGiftCode(raw: string): GiftCodeValidationResult {
    const normalized = normalizeGiftCodeInput(raw)
    if (!normalized) {
        return {
            valid: false,
            normalized,
            reason: "Mã quà tặng không được để trống.",
        }
    }
    if (!/^[A-Z0-9]+$/.test(normalized)) {
        return {
            valid: false,
            normalized,
            reason: `Mã "${normalized}" chỉ được chứa chữ hoa A–Z và số 0–9 (không dấu, không ký tự đặc biệt).`,
        }
    }
    if (
        normalized.length < GIFTCODE_MIN_LENGTH ||
        normalized.length > GIFTCODE_MAX_LENGTH
    ) {
        return {
            valid: false,
            normalized,
            reason: `Mã "${normalized}" phải dài từ ${GIFTCODE_MIN_LENGTH} đến ${GIFTCODE_MAX_LENGTH} ký tự.`,
        }
    }
    if (!isClientAllowedGiftCode(normalized)) {
        return {
            valid: false,
            normalized,
            reason: `Mã "${normalized}" bị client lọc bỏ: phải bắt đầu bằng N/G/D/A/O hoặc dài đúng ${GIFTCODE_WILDCARD_LENGTH} ký tự.`,
        }
    }
    return { valid: true, normalized }
}

export function validateGiftCodeGenerator(
    rawPrefix: string,
    totalLength: number,
    count: number
): { valid: boolean; prefix: string; reason?: string } {
    const prefix = normalizeGiftCodeInput(rawPrefix)
    if (
        !Number.isInteger(count) ||
        count < 1 ||
        count > GIFTCODE_MAX_GENERATE_COUNT
    ) {
        return {
            valid: false,
            prefix,
            reason: `Số lượng mã tự sinh phải từ 1 đến ${GIFTCODE_MAX_GENERATE_COUNT}.`,
        }
    }
    if (
        !Number.isInteger(totalLength) ||
        totalLength < GIFTCODE_MIN_LENGTH ||
        totalLength > GIFTCODE_MAX_LENGTH
    ) {
        return {
            valid: false,
            prefix,
            reason: `Tổng độ dài mã (gồm cả tiền tố) phải từ ${GIFTCODE_MIN_LENGTH} đến ${GIFTCODE_MAX_LENGTH} ký tự.`,
        }
    }
    if (prefix && !/^[A-Z0-9]+$/.test(prefix)) {
        return {
            valid: false,
            prefix,
            reason: "Tiền tố chỉ được chứa chữ hoa A–Z và số 0–9.",
        }
    }
    if (prefix.length >= totalLength) {
        return {
            valid: false,
            prefix,
            reason: "Tiền tố phải ngắn hơn tổng độ dài mã ít nhất 1 ký tự.",
        }
    }
    if (
        prefix &&
        totalLength !== GIFTCODE_WILDCARD_LENGTH &&
        !(GIFTCODE_ALLOWED_PREFIXES as readonly string[]).includes(prefix[0])
    ) {
        return {
            valid: false,
            prefix,
            reason: `Với tổng độ dài ${totalLength} ký tự, tiền tố phải bắt đầu bằng N/G/D/A/O (hoặc chọn đúng ${GIFTCODE_WILDCARD_LENGTH} ký tự).`,
        }
    }
    return { valid: true, prefix }
}

export function generateGiftCodeWithTotalLength(
    rawPrefix: string,
    totalLength: number,
    randomIntFn: (max: number) => number
): string {
    const prefix = normalizeGiftCodeInput(rawPrefix)
    const remaining = Math.max(0, totalLength - prefix.length)
    let code = prefix
    for (let i = 0; i < remaining; i += 1) {
        if (
            i === 0 &&
            prefix.length === 0 &&
            totalLength !== GIFTCODE_WILDCARD_LENGTH
        ) {
            code +=
                GIFTCODE_ALLOWED_PREFIXES[
                    randomIntFn(GIFTCODE_ALLOWED_PREFIXES.length)
                ]
        } else {
            code += GIFTCODE_ALPHABET[randomIntFn(GIFTCODE_ALPHABET.length)]
        }
    }
    return code
}
