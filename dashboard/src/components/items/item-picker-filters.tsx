"use client"

import { Search, X } from "lucide-react"

import { CLASS_OPTIONS } from "@/app/dashboard/game-editor/_lib/constants"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import {
    type ItemCategoryKey,
    getCategoriesForTables,
} from "@/lib/item-categories"
import {
    EMPTY_PICKER_FILTERS,
    type ItemPickerFilterState,
    hasActivePickerFilters,
} from "@/lib/item-picker-query"

export { EMPTY_PICKER_FILTERS, type ItemPickerFilterState, hasActivePickerFilters }

export const LEVEL_PRESETS: ReadonlyArray<{
    label: string
    min: string
    max: string
}> = [
    { label: "1–39", min: "1", max: "39" },
    { label: "40–69", min: "40", max: "69" },
    { label: "70–99", min: "70", max: "99" },
    { label: "100–129", min: "100", max: "129" },
    { label: "130–160", min: "130", max: "160" },
]

type ItemPickerFiltersProps = {
    tables: ReadonlyArray<19 | 29>
    state: ItemPickerFilterState
    disabled?: boolean
    compact?: boolean
    autoFocus?: boolean
    onChange: (next: ItemPickerFilterState) => void
    onReset: () => void
}

export function ItemPickerFilters({
    tables,
    state,
    disabled,
    compact,
    autoFocus,
    onChange,
    onReset,
}: ItemPickerFiltersProps) {
    const categories = getCategoriesForTables(tables)
    const active = hasActivePickerFilters(state)

    const patch = (partial: Partial<ItemPickerFilterState>) => {
        onChange({ ...state, ...partial })
    }

    return (
        <div className="space-y-2">
            <div className="relative">
                <Search className="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                    className="h-9 pl-8 text-xs"
                    placeholder="Tìm theo tên hoặc ID..."
                    value={state.search}
                    onChange={e => patch({ search: e.target.value })}
                    disabled={disabled}
                    autoFocus={autoFocus}
                />
            </div>

            <div
                className={
                    compact
                        ? "grid grid-cols-2 gap-1.5"
                        : "grid grid-cols-2 gap-2 sm:grid-cols-4"
                }
            >
                <Select
                    value={state.category}
                    onValueChange={v =>
                        patch({ category: v as ItemCategoryKey | "all" })
                    }
                    disabled={disabled}
                >
                    <SelectTrigger className="h-8 text-xs">
                        <SelectValue placeholder="Loại" />
                    </SelectTrigger>
                    <SelectContent>
                        <SelectItem value="all">Tất cả loại</SelectItem>
                        {categories.map(cat => (
                            <SelectItem key={cat.key} value={cat.key}>
                                {cat.label}
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>

                <Select
                    value={state.classId}
                    onValueChange={v =>
                        patch({
                            classId: v,
                            classOnly: v === "all" ? false : state.classOnly,
                        })
                    }
                    disabled={disabled}
                >
                    <SelectTrigger className="h-8 text-xs">
                        <SelectValue placeholder="Nghề" />
                    </SelectTrigger>
                    <SelectContent>
                        <SelectItem value="all">Tất cả nghề</SelectItem>
                        {CLASS_OPTIONS.map(opt => (
                            <SelectItem key={opt.id} value={String(opt.id)}>
                                {opt.name}
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>

                <Input
                    type="number"
                    min={0}
                    max={999}
                    className="h-8 text-xs"
                    placeholder="Cấp từ"
                    value={state.levelMin}
                    onChange={e => patch({ levelMin: e.target.value })}
                    disabled={disabled}
                />
                <Input
                    type="number"
                    min={0}
                    max={999}
                    className="h-8 text-xs"
                    placeholder="Cấp đến"
                    value={state.levelMax}
                    onChange={e => patch({ levelMax: e.target.value })}
                    disabled={disabled}
                />
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex flex-wrap items-center gap-1">
                    {LEVEL_PRESETS.map(preset => {
                        const isSelected =
                            state.levelMin === preset.min &&
                            state.levelMax === preset.max
                        return (
                            <Button
                                key={preset.label}
                                type="button"
                                size="sm"
                                variant={isSelected ? "default" : "outline"}
                                className="h-6 px-2 text-[11px]"
                                disabled={disabled}
                                onClick={() =>
                                    patch({
                                        levelMin: preset.min,
                                        levelMax: preset.max,
                                    })
                                }
                            >
                                {preset.label}
                            </Button>
                        )
                    })}
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <label className="flex cursor-pointer items-center gap-1.5 text-[11px] text-muted-foreground">
                        <Switch
                            checked={state.classOnly}
                            disabled={disabled || state.classId === "all"}
                            onCheckedChange={checked =>
                                patch({ classOnly: checked })
                            }
                        />
                        <span>Chỉ đồ riêng nghề này</span>
                    </label>

                    <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="h-6 gap-1 px-2 text-[11px]"
                        disabled={disabled || !active}
                        onClick={onReset}
                    >
                        <X className="h-3 w-3" />
                        Xóa bộ lọc
                    </Button>
                </div>
            </div>
        </div>
    )
}
