export type MedalTarget = "pet" | "char"

export type MedalCatalogItem = {
    id: number
    name: string
    sid: number
    level: number
    q: number
    clevel: number
    propType: number
    propVal: number
    preflag: number
    iconCode: number
    basicTid: number
}

export type PlayerMedalEntry = {
    slot: number
    medalId: number
    count: number
    name: string
    level: number
    sid: number
    quality: number
    propType: number
    propVal: number
    preflag: number
    iconCode: number
}

export type PlayerMedalEngrave = {
    medalId: number
    name: string
    level: number
    propType: number
    propVal: number
    preflag: number
    iconCode: number
}

export type PlayerMedalsSnapshot = {
    medalExp: number
    bag: PlayerMedalEntry[]
    petEquipped: PlayerMedalEntry[]
    charEquipped: PlayerMedalEntry[]
    petEngrave: PlayerMedalEngrave | null
    charEngrave: PlayerMedalEngrave | null
}

export type MedalCatalogFilter = {
    query?: string
    target?: "all" | MedalTarget
    position?: "all" | number
    level?: "all" | number
    quality?: "all" | number
    propType?: "all" | number
}

export const EQUIPPABLE_MEDAL_SIDS = [
    1001, 1002, 1003, 1004, 1005, 2001, 2002, 2003, 2004, 2005,
] as const

const EQUIPPABLE_SID_SET = new Set<number>(EQUIPPABLE_MEDAL_SIDS)

export const MEDAL_SLOT_NAMES: Record<number, string> = {
    1: "Cuồng Chiến Sĩ",
    2: "Thánh Kỵ Sĩ",
    3: "Ma Đạo Sĩ",
    4: "Đại Tế Tự",
    5: "Ẩn Giả",
}

export const MEDAL_QUALITY_LABELS: Record<number, string> = {
    0: "Thường",
    1: "Tốt",
    2: "Tinh Xảo",
    3: "Hoàn Mỹ",
    4: "Truyền Thuyết",
}

export const MEDAL_PROP_LABELS: Record<number, string> = {
    1: "Giới hạn HP",
    2: "Giới hạn MP",
    3: "Năng Lượng",
    4: "Công vật lý",
    5: "Công ma pháp",
    6: "Phòng vật lý",
    7: "Phòng ma pháp",
    8: "Chính xác",
    9: "Né tránh",
    10: "Phản kích",
    11: "Tốc độ",
    12: "Liên kích",
    13: "Bạo Kích",
    14: "XPN",
    15: "Miễn ST vật lý",
    16: "Miễn ST ma pháp",
    17: "Kháng choáng",
    18: "Kháng loạn",
    19: "Kháng hôn mê",
    20: "Kháng trúng độc",
    21: "Kháng thiêu đốt",
    22: "Kháng đóng băng",
    23: "Kháng tê liệt",
    31: "Kháng Bạo",
    32: "Debuff Chính Xác",
    34: "Miễn Tử",
    58: "Kháng Debuff",
    59: "Giảm ST Cuối (Vật lý)",
    60: "Giảm ST Cuối (Ma pháp)",
    61: "Kháng Xuyên",
    62: "Tăng ST Cuối (Vật lý)",
    63: "Tăng ST Cuối (Ma pháp)",
}

export function isEquippableMedalSid(sid: number): boolean {
    return EQUIPPABLE_SID_SET.has(sid)
}

export function filterEquippableMedalCatalog<T extends { sid: number }>(
    rows: T[]
): T[] {
    return rows.filter(row => isEquippableMedalSid(Number(row.sid)))
}

export function medalTargetOfSid(sid: number): MedalTarget | null {
    if (sid >= 1001 && sid <= 1005) return "pet"
    if (sid >= 2001 && sid <= 2005) return "char"
    return null
}

export function medalPositionOfSid(sid: number): number {
    if (sid >= 1001 && sid <= 1005) return sid - 1000
    if (sid >= 2001 && sid <= 2005) return sid - 2000
    return 0
}

export function medalSlotName(sid: number): string {
    const pos = medalPositionOfSid(sid)
    return MEDAL_SLOT_NAMES[pos] ?? `Ô ${sid}`
}

export function medalPropName(propType: number): string {
    return MEDAL_PROP_LABELS[propType] ?? `Thuộc tính #${propType}`
}

export function formatMedalPropValue(propVal: number, preflag: number): string {
    const scaled = propVal / 100
    const formatted = Number.isInteger(scaled)
        ? String(scaled)
        : Number(scaled.toFixed(2)).toString()
    return preflag === 1 ? `${formatted}%` : formatted
}

export function formatMedalProp(
    propType: number,
    propVal: number,
    preflag: number
): string {
    const name = medalPropName(propType)
    const val = formatMedalPropValue(propVal, preflag)
    return `${name} +${val}`
}

export function filterMedalCatalog(
    items: MedalCatalogItem[],
    filter: MedalCatalogFilter
): MedalCatalogItem[] {
    const q = (filter.query ?? "").trim().toLowerCase()
    return items.filter(item => {
        if (!isEquippableMedalSid(item.sid)) return false
        if (q) {
            const matchId = String(item.id).includes(q)
            const matchName = item.name.toLowerCase().includes(q)
            if (!matchId && !matchName) return false
        }
        if (filter.target && filter.target !== "all") {
            if (medalTargetOfSid(item.sid) !== filter.target) return false
        }
        if (
            filter.position !== undefined &&
            filter.position !== "all" &&
            medalPositionOfSid(item.sid) !== filter.position
        ) {
            return false
        }
        if (
            filter.level !== undefined &&
            filter.level !== "all" &&
            item.level !== filter.level
        ) {
            return false
        }
        if (
            filter.quality !== undefined &&
            filter.quality !== "all" &&
            item.q !== filter.quality
        ) {
            return false
        }
        if (
            filter.propType !== undefined &&
            filter.propType !== "all" &&
            item.propType !== filter.propType
        ) {
            return false
        }
        return true
    })
}

export function filterMedalBag(
    entries: PlayerMedalEntry[],
    query: string
): PlayerMedalEntry[] {
    const q = query.trim().toLowerCase()
    if (!q) return entries
    return entries.filter(
        entry =>
            entry.name.toLowerCase().includes(q) ||
            String(entry.medalId).includes(q)
    )
}

export function medalDeliveryNotice(deliveryMode?: string): string {
    if (deliveryMode === "live_session") {
        return "đã đồng bộ tới người chơi đang online"
    }
    return "đã lưu, áp dụng khi đăng nhập"
}
