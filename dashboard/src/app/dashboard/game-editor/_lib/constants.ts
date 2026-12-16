export const ITEM_GROUP_OPTIONS = [
    { value: "all", label: "Tất cả" },
    { value: "equipment", label: "Trang bị" },
    { value: "consumable", label: "Dược phẩm" },
    { value: "gem", label: "Bảo thạch" },
    { value: "box", label: "Túi quà" },
    { value: "material", label: "Nguyên liệu" },
    { value: "skillbook", label: "Sách kỹ năng" },
    { value: "other", label: "Khác" },
] as const

export const ITEM_TRANSFER_TARGETS = [
    {
        group: "consumable",
        label: "Dược phẩm",
        kind: 5,
        type: 501,
    },
    {
        group: "gem",
        label: "Bảo thạch",
        kind: 5,
        type: 503,
    },
    {
        group: "box",
        label: "Túi quà",
        kind: 5,
        type: 550,
        use_type: 1,
    },
    {
        group: "material",
        label: "Nguyên liệu",
        kind: 6,
        type: 612,
    },
    {
        group: "skillbook",
        label: "Sách kỹ năng",
        kind: 5,
        type: 505,
    },
    {
        group: "other",
        label: "Khác",
        kind: 5,
        type: 500,
    },
] as const

export const COLOR_QUALITY_LABELS: Record<number, string> = {
    [-1]: "Mặc định (-1)",
    0: "Trắng (0)",
    1: "Xanh lá (1)",
    2: "Xanh dương (2)",
    3: "Tím (3)",
    4: "Cam (4)",
    5: "Đỏ / Hoàng kim (5)",
}

export const COLOR_BADGE_CLASSES: Record<number, string> = {
    0: "bg-slate-100 text-slate-800 border-slate-300",
    1: "bg-emerald-100 text-emerald-800 border-emerald-300",
    2: "bg-sky-100 text-sky-800 border-sky-300",
    3: "bg-purple-100 text-purple-800 border-purple-300",
    4: "bg-amber-100 text-amber-800 border-amber-300",
    5: "bg-rose-100 text-rose-800 border-rose-300",
}

export const ELEMENT_LABELS: Record<number, string> = {
    0: "Vô hệ (0)",
    1: "Kim (1)",
    2: "Mộc (2)",
    3: "Thủy (3)",
    4: "Hỏa (4)",
    5: "Thổ (5)",
}

export const BUFF_PROP_LABELS: Record<number, string> = {
    0: "Không (0)",
    1: "Sức mạnh / Công vật lý (1)",
    2: "Thân pháp / Né (2)",
    3: "Thể lực / HP (3)",
    4: "Trí lực / Công phép (4)",
    5: "Tinh thần / MP (5)",
    6: "Công vật lý (6)",
    7: "Thủ vật lý (7)",
    8: "Công phép (8)",
    9: "Thủ phép (9)",
    10: "Tốc độ (10)",
    11: "HP tối đa (11)",
    12: "MP tối đa (12)",
    13: "Chính xác (13)",
    14: "Né tránh (14)",
    15: "Bạo kích (15)",
    27: "Tăng sát thương % (27)",
}

export const CLASS_LABELS: Record<number, string> = {
    1: "Chiến Binh",
    2: "Nhạc Công",
    3: "Danh Y",
    4: "Xạ Thủ",
    5: "Thợ Săn",
    6: "Hiệp Sĩ",
}

export const CLASS_OPTIONS = [
    { id: 1, name: "Chiến Binh" },
    { id: 6, name: "Hiệp Sĩ" },
    { id: 5, name: "Thợ Săn" },
    { id: 3, name: "Danh Y" },
    { id: 4, name: "Xạ Thủ" },
    { id: 2, name: "Nhạc Công" },
] as const

export function parseReqClass(raw: string | null | undefined): {
    classIds: number[]
    extraTokens: string[]
} {
    const str = String(raw ?? "").trim()
    if (!str) return { classIds: [], extraTokens: [] }

    const tokens = str
        .split(/[|,;\s]+/)
        .map(t => t.trim())
        .filter(Boolean)

    const classSet = new Set<number>()
    const extraTokens: string[] = []

    for (const tok of tokens) {
        const num = Number.parseInt(tok, 10)
        if (String(num) === tok && num >= 1 && num <= 6) {
            classSet.add(num)
        } else {
            extraTokens.push(tok)
        }
    }

    return {
        classIds: Array.from(classSet),
        extraTokens,
    }
}

export function serializeReqClass(
    classIds: number[],
    extraTokens: string[] = []
): string {
    const uniqueIds = Array.from(
        new Set(classIds.filter(id => id >= 1 && id <= 6))
    ).sort((a, b) => a - b)
    const parts = [
        ...uniqueIds.map(id => String(id)),
        ...extraTokens.filter(Boolean),
    ]
    if (parts.length === 0) return ""
    return `|${parts.join("|")}|`
}

export function formatReqClassNames(raw: string | null | undefined): string {
    const { classIds, extraTokens } = parseReqClass(raw)
    if (classIds.length === 0 && extraTokens.length === 0) {
        return "Tất cả nghề"
    }
    if (classIds.length === 6 && extraTokens.length === 0) {
        return "Tất cả 6 nghề"
    }
    const names = classIds.map(id => CLASS_LABELS[id] || `Nghề ${id}`)
    return [...names, ...extraTokens].join(", ")
}

export function formatColorLabel(color: number | null | undefined): string {
    const val = Number(color ?? 0)
    return COLOR_QUALITY_LABELS[val] || `Màu ${val}`
}
