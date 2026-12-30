/** What tells one item from another: quality, kind, level, stats and description. Type 19 is equipment, 29 is any other item. */

import { EQUIPMENT_STAT_NAMES } from "./stat-names.ts"

export type ItemFactRow = Record<string, string | number | null>

export type ItemFactsData = {
    type: number
    id: number
    name: string
    iconCode: number
    quality: number
    kind: number
    itemType: number
    level: number
    stats: string[]
    description: string
}

const SHARED_COLUMNS = "id,name,icon_code,color,kind,type,req_level,description,info"

export const ITEM_TABLES: Record<number, { name: string; columns: string }> = {
    19: {
        name: "data_tbl_equipt_template",
        columns: `${SHARED_COLUMNS},main_prop1,main_prop_num1,main_prop2,main_prop_num2,prop1,prop_num1,prop2,prop_num2`,
    },
    29: { name: "data_tbl_item_template", columns: SHARED_COLUMNS },
}

export const MAX_FACT_KEYS = 200

export function factKey(type: number, id: number): string {
    return `${type}-${id}`
}

export function parseFactKeys(raw: string): Map<number, number[]> {
    const wanted = new Map<number, number[]>()
    for (const key of raw.split(",").slice(0, MAX_FACT_KEYS)) {
        const match = /^(\d+)-(\d+)$/.exec(key)
        if (!match || !ITEM_TABLES[Number(match[1])]) continue
        const type = Number(match[1])
        wanted.set(type, [...(wanted.get(type) ?? []), Number(match[2])])
    }
    return wanted
}

export function plainText(text: unknown): string {
    return String(text ?? "")
        .replace(/<[^>]*>/g, "")
        .replace(/\s+/g, " ")
        .trim()
}

export function toFacts(type: number, row: ItemFactRow): ItemFactsData {
    const number = (key: string) => Number(row[key] ?? 0)
    const stats = [
        ["main_prop1", "main_prop_num1"],
        ["main_prop2", "main_prop_num2"],
        ["prop1", "prop_num1"],
        ["prop2", "prop_num2"],
    ]
        .filter(([prop, value]) => number(prop) > 0 && number(value) !== 0)
        .map(([prop, value]) => {
            const name = EQUIPMENT_STAT_NAMES[number(prop)] ?? `Chỉ số ${number(prop)}`
            return `${name} ${number(value) > 0 ? "+" : ""}${number(value)}`
        })
    return {
        type,
        id: number("id"),
        name: String(row.name ?? ""),
        iconCode: number("icon_code"),
        quality: number("color"),
        kind: number("kind"),
        itemType: number("type"),
        level: number("req_level"),
        stats,
        description: [plainText(row.description), plainText(row.info)]
            .filter(Boolean)
            .join(" · "),
    }
}
