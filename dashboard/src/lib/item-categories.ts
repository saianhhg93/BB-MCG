export type ItemCategoryKey =
    | "weapon"
    | "offhand"
    | "armor"
    | "ring"
    | "jewelry"
    | "artifact"
    | "petgear"
    | "mount"
    | "fashion"
    | "tool"
    | "wing"
    | "box"
    | "feather"
    | "material"
    | "gem"
    | "skillbook"
    | "upgrade"
    | "potion"
    | "quest"
    | "other"

export type ItemCategoryDefinition = {
    key: ItemCategoryKey
    label: string
    tableId: 19 | 29 | null
}

export const ITEM_CATEGORIES: ReadonlyArray<ItemCategoryDefinition> = [
    { key: "weapon", label: "Vũ khí", tableId: 19 },
    { key: "offhand", label: "Trợ thủ", tableId: 19 },
    { key: "armor", label: "Giáp", tableId: 19 },
    { key: "ring", label: "Nhẫn", tableId: 19 },
    { key: "jewelry", label: "Trang sức khác", tableId: 19 },
    { key: "artifact", label: "Thần khí", tableId: 19 },
    { key: "petgear", label: "Đồ pet", tableId: 19 },
    { key: "mount", label: "Thú cưỡi / Phi hành", tableId: 19 },
    { key: "fashion", label: "Thời trang", tableId: 19 },
    { key: "tool", label: "Dụng cụ", tableId: 19 },
    { key: "wing", label: "Cánh", tableId: 19 },
    { key: "box", label: "Túi quà", tableId: 29 },
    { key: "feather", label: "Lông vũ", tableId: 29 },
    { key: "material", label: "Nguyên liệu", tableId: 29 },
    { key: "gem", label: "Bảo thạch", tableId: 29 },
    { key: "skillbook", label: "Sách skill", tableId: 29 },
    { key: "upgrade", label: "Đá nâng cấp", tableId: 29 },
    { key: "potion", label: "Thuốc / Thức ăn", tableId: 29 },
    { key: "quest", label: "Nhiệm vụ", tableId: 29 },
    { key: "other", label: "Khác", tableId: null },
]

export const ITEM_CATEGORY_LABELS: Record<ItemCategoryKey, string> =
    Object.fromEntries(
        ITEM_CATEGORIES.map(c => [c.key, c.label])
    ) as Record<ItemCategoryKey, string>

const ITEM_CATEGORY_KEY_SET = new Set<string>(ITEM_CATEGORIES.map(c => c.key))

export const JEWELRY_OTHER_TYPES = [400, 402, 403] as const
export const SKILLBOOK_TYPES = [505, 506] as const
export const UPGRADE_TYPES = [
    504, 507, 510, 511, 512, 513, 514, 518, 519, 522, 523, 524, 525, 526, 527,
    551, 552,
] as const
export const POTION_TYPES = [501, 502] as const

const JEWELRY_OTHER_TYPE_SET = new Set<number>(JEWELRY_OTHER_TYPES)
const SKILLBOOK_TYPE_SET = new Set<number>(SKILLBOOK_TYPES)
const UPGRADE_TYPE_SET = new Set<number>(UPGRADE_TYPES)
const POTION_TYPE_SET = new Set<number>(POTION_TYPES)

export function classifyItemCategory(row: {
    templateTableId: number
    kind: number
    templateType: number
    isBox: boolean
}): ItemCategoryKey {
    if (row.templateTableId === 19) {
        switch (row.kind) {
            case 1:
                return "weapon"
            case 2:
                return "offhand"
            case 3:
                return "armor"
            case 4:
                if (row.templateType === 401) return "ring"
                if (JEWELRY_OTHER_TYPE_SET.has(row.templateType)) return "jewelry"
                return "other"
            case 8:
                return "artifact"
            case 9:
                return "petgear"
            case 10:
                return "mount"
            case 11:
                return "fashion"
            case 12:
                return "tool"
            case 13:
                return "wing"
            default:
                return "other"
        }
    }

    if (row.templateTableId === 29) {
        if (row.isBox) return "box"
        if (row.kind === 14) return "feather"
        if (row.kind === 6) return "material"
        if (row.templateType === 503) return "gem"
        if (SKILLBOOK_TYPE_SET.has(row.templateType)) return "skillbook"
        if (UPGRADE_TYPE_SET.has(row.templateType)) return "upgrade"
        if (POTION_TYPE_SET.has(row.templateType)) return "potion"
        if (row.templateType === 508) return "quest"
        return "other"
    }

    return "other"
}

export function getCategoriesForTables(
    tables: ReadonlyArray<19 | 29>
): ItemCategoryDefinition[] {
    const allowed = new Set<number>(tables)
    return ITEM_CATEGORIES.filter(
        cat => cat.tableId === null || allowed.has(cat.tableId)
    )
}

export function matchesClassFilter(
    reqClass: string | null | undefined,
    classId: number,
    classOnly: boolean
): boolean {
    const value = String(reqClass ?? "").trim()
    const token = `|${classId}|`
    if (classOnly) {
        return value === token
    }
    if (!value) {
        return true
    }
    return value.includes(token)
}

export type ParsedItemSearchFilters = {
    tableId: 19 | 29 | null
    classId: number | null
    classOnly: boolean
    levelMin: number | null
    levelMax: number | null
    category: ItemCategoryKey | null
}

function parseStrictInt(raw: string): number | null {
    if (!/^\d+$/.test(raw)) return null
    const parsed = Number.parseInt(raw, 10)
    return Number.isSafeInteger(parsed) ? parsed : null
}

export function parseItemSearchFilters(
    searchParams: URLSearchParams
): { ok: true; filters: ParsedItemSearchFilters } | { ok: false; error: string } {
    const tableIdRaw = (searchParams.get("tableId") || "").trim()
    let tableId: 19 | 29 | null = null
    if (tableIdRaw !== "") {
        const parsed = parseStrictInt(tableIdRaw)
        if (parsed !== 19 && parsed !== 29) {
            return {
                ok: false,
                error: "Tham số tableId chỉ nhận 19 hoặc 29",
            }
        }
        tableId = parsed
    }

    const classIdRaw = (searchParams.get("classId") || "").trim()
    let classId: number | null = null
    if (classIdRaw !== "") {
        const parsed = parseStrictInt(classIdRaw)
        if (parsed === null || parsed < 1 || parsed > 6) {
            return {
                ok: false,
                error: "Tham số classId chỉ nhận từ 1 đến 6",
            }
        }
        classId = parsed
    }

    const classOnlyRaw = (searchParams.get("classOnly") || "").trim().toLowerCase()
    let classOnly = false
    if (classOnlyRaw !== "") {
        if (classOnlyRaw === "1" || classOnlyRaw === "true") {
            classOnly = true
        } else if (classOnlyRaw === "0" || classOnlyRaw === "false") {
            classOnly = false
        } else {
            return {
                ok: false,
                error: "Tham số classOnly chỉ nhận 0 hoặc 1",
            }
        }
    }
    if (classOnly && classId === null) {
        return {
            ok: false,
            error: "Tham số classOnly=1 yêu cầu có classId",
        }
    }

    const levelMinRaw = (searchParams.get("levelMin") || "").trim()
    let levelMin: number | null = null
    if (levelMinRaw !== "") {
        const parsed = parseStrictInt(levelMinRaw)
        if (parsed === null || parsed > 999) {
            return {
                ok: false,
                error: "Tham số levelMin phải là số nguyên từ 0 đến 999",
            }
        }
        levelMin = parsed
    }

    const levelMaxRaw = (searchParams.get("levelMax") || "").trim()
    let levelMax: number | null = null
    if (levelMaxRaw !== "") {
        const parsed = parseStrictInt(levelMaxRaw)
        if (parsed === null || parsed > 999) {
            return {
                ok: false,
                error: "Tham số levelMax phải là số nguyên từ 0 đến 999",
            }
        }
        levelMax = parsed
    }

    if (levelMin !== null && levelMax !== null && levelMin > levelMax) {
        return {
            ok: false,
            error: "levelMin không được lớn hơn levelMax",
        }
    }

    const categoryRaw = (searchParams.get("category") || "").trim()
    let category: ItemCategoryKey | null = null
    if (categoryRaw !== "" && categoryRaw !== "all") {
        if (!ITEM_CATEGORY_KEY_SET.has(categoryRaw)) {
            return {
                ok: false,
                error: `Tham số category không hợp lệ: ${categoryRaw}`,
            }
        }
        category = categoryRaw as ItemCategoryKey
    }

    return {
        ok: true,
        filters: {
            tableId,
            classId,
            classOnly,
            levelMin,
            levelMax,
            category,
        },
    }
}

export function buildCategoryPostgrestExpression(
    category: ItemCategoryKey
): string {
    switch (category) {
        case "weapon":
            return "and(template_table_id.eq.19,kind.eq.1)"
        case "offhand":
            return "and(template_table_id.eq.19,kind.eq.2)"
        case "armor":
            return "and(template_table_id.eq.19,kind.eq.3)"
        case "ring":
            return "and(template_table_id.eq.19,kind.eq.4,template_type.eq.401)"
        case "jewelry":
            return `and(template_table_id.eq.19,kind.eq.4,template_type.in.(${JEWELRY_OTHER_TYPES.join(",")}))`
        case "artifact":
            return "and(template_table_id.eq.19,kind.eq.8)"
        case "petgear":
            return "and(template_table_id.eq.19,kind.eq.9)"
        case "mount":
            return "and(template_table_id.eq.19,kind.eq.10)"
        case "fashion":
            return "and(template_table_id.eq.19,kind.eq.11)"
        case "tool":
            return "and(template_table_id.eq.19,kind.eq.12)"
        case "wing":
            return "and(template_table_id.eq.19,kind.eq.13)"
        case "box":
            return "and(template_table_id.eq.29,is_box.eq.true)"
        case "feather":
            return "and(template_table_id.eq.29,is_box.eq.false,kind.eq.14)"
        case "material":
            return "and(template_table_id.eq.29,is_box.eq.false,kind.eq.6)"
        case "gem":
            return "and(template_table_id.eq.29,is_box.eq.false,kind.not.in.(6,14),template_type.eq.503)"
        case "skillbook":
            return `and(template_table_id.eq.29,is_box.eq.false,kind.not.in.(6,14),template_type.in.(${SKILLBOOK_TYPES.join(",")}))`
        case "upgrade":
            return `and(template_table_id.eq.29,is_box.eq.false,kind.not.in.(6,14),template_type.in.(${UPGRADE_TYPES.join(",")}))`
        case "potion":
            return `and(template_table_id.eq.29,is_box.eq.false,kind.not.in.(6,14),template_type.in.(${POTION_TYPES.join(",")}))`
        case "quest":
            return "and(template_table_id.eq.29,is_box.eq.false,kind.not.in.(6,14),template_type.eq.508)"
        case "other": {
            const matched29Types = [
                503,
                ...SKILLBOOK_TYPES,
                ...UPGRADE_TYPES,
                ...POTION_TYPES,
                508,
            ].join(",")
            return `or(and(template_table_id.eq.19,or(kind.not.in.(1,2,3,4,8,9,10,11,12,13),and(kind.eq.4,template_type.not.in.(400,401,402,403)))),and(template_table_id.eq.29,is_box.eq.false,kind.not.in.(6,14),template_type.not.in.(${matched29Types})))`
        }
    }
}
