import type { ItemCategoryKey } from "./item-categories"
import type { ItemSearchQuery } from "../services/item.service"

export type ItemPickerFilterState = {
    search: string
    category: ItemCategoryKey | "all"
    classId: string
    classOnly: boolean
    levelMin: string
    levelMax: string
}

export const EMPTY_PICKER_FILTERS: ItemPickerFilterState = {
    search: "",
    category: "all",
    classId: "all",
    classOnly: false,
    levelMin: "",
    levelMax: "",
}

export function hasActivePickerFilters(state: ItemPickerFilterState): boolean {
    return (
        state.search.trim() !== "" ||
        state.category !== "all" ||
        state.classId !== "all" ||
        state.classOnly ||
        state.levelMin.trim() !== "" ||
        state.levelMax.trim() !== ""
    )
}

export function buildItemPickerQueryParams(
    tables: ReadonlyArray<19 | 29>,
    filters: ItemPickerFilterState,
    pageSize: number
): Omit<ItemSearchQuery, "page"> {
    const params: Omit<ItemSearchQuery, "page"> = {
        pageSize,
        sortBy: "item_id",
        sortDir: "asc",
    }
    if (tables.length === 1) {
        params.tableId = tables[0]
    }
    const trimmedSearch = filters.search.trim()
    if (trimmedSearch) {
        params.search = trimmedSearch
    }
    if (filters.category !== "all") {
        params.category = filters.category
    }
    if (filters.classId !== "all") {
        const parsedClass = Number.parseInt(filters.classId, 10)
        if (Number.isFinite(parsedClass)) {
            params.classId = parsedClass
            if (filters.classOnly) params.classOnly = 1
        }
    }
    if (filters.levelMin.trim()) {
        const min = Number.parseInt(filters.levelMin.trim(), 10)
        if (Number.isFinite(min)) params.levelMin = min
    }
    if (filters.levelMax.trim()) {
        const max = Number.parseInt(filters.levelMax.trim(), 10)
        if (Number.isFinite(max)) params.levelMax = max
    }
    return params
}

export function getItemPickerQueryKey(
    tables: ReadonlyArray<19 | 29>,
    filters: ItemPickerFilterState,
    pageSize: number
): readonly ["shared-item-picker", string, Omit<ItemSearchQuery, "page">] {
    const tablesKey = [...tables].sort((a, b) => a - b).join(",")
    return [
        "shared-item-picker",
        tablesKey,
        buildItemPickerQueryParams(tables, filters, pageSize),
    ] as const
}
