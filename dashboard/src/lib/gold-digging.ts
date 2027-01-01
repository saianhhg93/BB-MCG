/** Đào Kim Ma Lực: the opening setting and the goods. The rules match internal/domain/golddigging. */

export type GoldDiggingSetting = { enabled: boolean; start: string; end: string }

export type GoldDiggingGood = {
    itemId: number
    name: string
    amount: number
    price: number
    weight: number
    enabled: boolean
}

export const GOLD_DIGGING_KEY = "gold_digging"
export const SEATS = 4
export const MAX_AMOUNT = 999
export const MAX_PRICE = 1_000_000

const TIME = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/

export const isSold = (good: GoldDiggingGood) => good.enabled && good.price > 0

export function checkSetting(
    setting: GoldDiggingSetting,
    sold: number
): string | null {
    if (!setting.enabled) return null
    if (sold < SEATS) return `Cần ít nhất ${SEATS} món đang bán và đã có giá`
    if (!TIME.test(setting.start) || !TIME.test(setting.end)) {
        return "Hãy nhập giờ mở và giờ đóng"
    }
    if (setting.end <= setting.start) return "Giờ đóng phải sau giờ mở"
    return null
}

export function checkGood(
    good: Pick<GoldDiggingGood, "amount" | "price" | "weight">
): string | null {
    if (!Number.isInteger(good.amount) || good.amount < 1 || good.amount > MAX_AMOUNT) {
        return `Số lượng phải từ 1 đến ${MAX_AMOUNT}`
    }
    if (!Number.isInteger(good.price) || good.price < 0 || good.price > MAX_PRICE) {
        return "Giá phải là số nguyên từ 0 đến 1.000.000 vàng"
    }
    if (!Number.isFinite(good.weight) || good.weight <= 0) {
        return "Tỉ trọng phải lớn hơn 0"
    }
    return null
}

/** How often the good comes up in one seat, in percent, among the goods on sale. */
export function chanceOf(good: GoldDiggingGood, goods: GoldDiggingGood[]): number {
    if (!isSold(good)) return 0
    const total = goods.filter(isSold).reduce((sum, item) => sum + item.weight, 0)
    return (good.weight / total) * 100
}
