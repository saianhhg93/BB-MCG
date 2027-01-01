"use client"

import {
    useMemo,
    useState,
    type DragEvent,
    type ReactNode,
} from "react"
import { useInfiniteQuery } from "@tanstack/react-query"
import { ChevronDown, RefreshCcw } from "lucide-react"

import { Button } from "@/components/ui/button"
import { useDebounce } from "@/hooks/use-common"
import {
    EMPTY_PICKER_FILTERS,
    type ItemPickerFilterState,
    buildItemPickerQueryParams,
    getItemPickerQueryKey,
} from "@/lib/item-picker-query"
import { cn } from "@/lib/utils"
import { itemService, type ItemBrowserRow } from "@/services/item.service"

import { ItemPickerFilters } from "./item-picker-filters"
import { ItemPickerRow } from "./item-picker-row"

export type ItemPickerValue = {
    itemId: number
    templateTableId?: number
} | null

type ItemPickerProps = {
    tables: ReadonlyArray<19 | 29>
    value?: ItemPickerValue
    selectedLabel?: string
    onSelect: (row: ItemBrowserRow) => void
    layout?: "inline" | "popover"
    placeholder?: string
    disabled?: boolean
    autoFocus?: boolean
    pageSize?: number
    listHeightClassName?: string
    className?: string
    draggable?: boolean
    onItemDragStart?: (item: ItemBrowserRow) => (event: DragEvent<HTMLDivElement>) => void
    onItemDragEnd?: () => void
    renderRowAction?: (item: ItemBrowserRow) => ReactNode
}

export function ItemPicker({
    tables,
    value,
    selectedLabel,
    onSelect,
    layout = "inline",
    placeholder = "Chọn vật phẩm...",
    disabled,
    autoFocus,
    pageSize = 20,
    listHeightClassName = "h-64",
    className,
    draggable,
    onItemDragStart,
    onItemDragEnd,
    renderRowAction,
}: ItemPickerProps) {
    const [open, setOpen] = useState(layout === "inline")
    const [filters, setFilters] = useState<ItemPickerFilterState>(
        EMPTY_PICKER_FILTERS
    )

    const debouncedSearch = useDebounce(filters.search, 300)
    const effectiveFilters = useMemo<ItemPickerFilterState>(
        () => ({ ...filters, search: debouncedSearch }),
        [filters, debouncedSearch]
    )

    const queryKey = useMemo(
        () => getItemPickerQueryKey(tables, effectiveFilters, pageSize),
        [tables, effectiveFilters, pageSize]
    )
    const baseQueryParams = useMemo(
        () => buildItemPickerQueryParams(tables, effectiveFilters, pageSize),
        [tables, effectiveFilters, pageSize]
    )

    const isActive = layout === "inline" || open

    const {
        data,
        isLoading,
        isFetchingNextPage,
        hasNextPage,
        fetchNextPage,
        isError,
        error,
        refetch,
    } = useInfiniteQuery({
        queryKey,
        initialPageParam: 1,
        queryFn: ({ pageParam }) =>
            itemService.search({ ...baseQueryParams, page: pageParam }),
        getNextPageParam: lastPage =>
            lastPage.page < lastPage.totalPages ? lastPage.page + 1 : undefined,
        enabled: isActive && !disabled,
        staleTime: 10_000,
    })

    const rows = useMemo<ItemBrowserRow[]>(() => {
        if (!data) return []
        const seen = new Set<string>()
        const merged: ItemBrowserRow[] = []
        for (const pageData of data.pages) {
            for (const row of pageData.items) {
                const key = `${row.templateTableId}-${row.itemId}`
                if (!seen.has(key)) {
                    seen.add(key)
                    merged.push(row)
                }
            }
        }
        return merged
    }, [data])

    const total = data?.pages[0]?.total ?? 0

    const handleReset = () => {
        setFilters(EMPTY_PICKER_FILTERS)
    }

    const handlePick = (row: ItemBrowserRow) => {
        onSelect(row)
        if (layout === "popover") {
            setOpen(false)
        }
    }

    const panel = (
        <div className="space-y-2.5">
            <ItemPickerFilters
                tables={tables}
                state={filters}
                disabled={disabled}
                compact={layout === "popover"}
                autoFocus={autoFocus}
                onChange={setFilters}
                onReset={handleReset}
            />

            <div className="flex items-center justify-between text-[11px] text-muted-foreground">
                <span>
                    {isLoading
                        ? "Đang tìm kiếm..."
                        : isError
                          ? "Không tải được danh sách"
                          : `Tìm thấy ${total.toLocaleString("vi-VN")} kết quả`}
                </span>
                {layout === "popover" ? (
                    <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="h-6 px-2 text-[11px]"
                        onClick={() => setOpen(false)}
                    >
                        Đóng
                    </Button>
                ) : null}
            </div>

            <div
                className={cn(
                    "overflow-y-auto rounded-md border border-border/60 bg-muted/15 p-1.5",
                    listHeightClassName
                )}
            >
                {isLoading && rows.length === 0 ? (
                    <p className="py-8 text-center text-sm text-muted-foreground">
                        Đang tìm kiếm…
                    </p>
                ) : isError ? (
                    <div className="flex flex-col items-center justify-center gap-2 py-8 text-center">
                        <p className="text-sm text-destructive">
                            Lỗi tải vật phẩm:{" "}
                            {error instanceof Error
                                ? error.message
                                : "Không rõ lỗi"}
                        </p>
                        <Button
                            type="button"
                            size="sm"
                            variant="outline"
                            onClick={() => void refetch()}
                        >
                            <RefreshCcw className="mr-1.5 h-3.5 w-3.5" />
                            Thử lại
                        </Button>
                    </div>
                ) : rows.length === 0 ? (
                    <p className="py-8 text-center text-sm text-muted-foreground">
                        Không có kết quả.
                    </p>
                ) : (
                    <div className="space-y-1">
                        {rows.map(item => {
                            const isSelected = Boolean(
                                value &&
                                    value.itemId === item.itemId &&
                                    (value.templateTableId === undefined ||
                                        value.templateTableId ===
                                            item.templateTableId)
                            )
                            return (
                                <ItemPickerRow
                                    key={`${item.templateTableId}-${item.itemId}`}
                                    item={item}
                                    selected={isSelected}
                                    disabled={disabled}
                                    draggable={draggable}
                                    onSelect={handlePick}
                                    onDragStart={onItemDragStart}
                                    onDragEnd={onItemDragEnd}
                                    action={
                                        renderRowAction
                                            ? renderRowAction(item)
                                            : undefined
                                    }
                                />
                            )
                        })}
                        {hasNextPage ? (
                            <div className="pt-1 text-center">
                                <Button
                                    type="button"
                                    size="sm"
                                    variant="outline"
                                    disabled={isFetchingNextPage}
                                    onClick={() => void fetchNextPage()}
                                >
                                    {isFetchingNextPage
                                        ? "Đang tải..."
                                        : `Tải thêm (${rows.length}/${total})`}
                                </Button>
                            </div>
                        ) : null}
                    </div>
                )}
            </div>
        </div>
    )

    if (layout === "inline") {
        return <div className={cn("space-y-2", className)}>{panel}</div>
    }

    return (
        <div className={cn("relative", className)}>
            <Button
                type="button"
                variant="outline"
                disabled={disabled}
                onClick={() => setOpen(prev => !prev)}
                className="w-full justify-between text-left font-normal"
            >
                <span className="truncate">
                    {selectedLabel || placeholder}
                </span>
                <ChevronDown className="ml-2 h-4 w-4 shrink-0 opacity-60" />
            </Button>

            {open ? (
                <div className="absolute left-0 z-50 mt-1 w-full min-w-[340px] max-w-[640px] rounded-md border bg-popover p-3 shadow-lg">
                    {panel}
                </div>
            ) : null}
        </div>
    )
}
