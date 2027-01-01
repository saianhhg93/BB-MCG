"use client"

import type { DragEvent, ReactNode } from "react"

import { formatReqClassNames } from "@/app/dashboard/game-editor/_lib/constants"
import { Badge } from "@/components/ui/badge"
import { ITEM_CATEGORY_LABELS } from "@/lib/item-categories"
import { cn } from "@/lib/utils"
import type { ItemBrowserRow } from "@/services/item.service"

import { ItemFacts } from "./item-facts"

type ItemPickerRowProps = {
    item: ItemBrowserRow
    selected?: boolean
    disabled?: boolean
    draggable?: boolean
    action?: ReactNode
    onSelect: (item: ItemBrowserRow) => void
    onDragStart?: (item: ItemBrowserRow) => (event: DragEvent<HTMLDivElement>) => void
    onDragEnd?: () => void
}

export function ItemPickerRow({
    item,
    selected,
    disabled,
    draggable,
    action,
    onSelect,
    onDragStart,
    onDragEnd,
}: ItemPickerRowProps) {
    const classLabel = formatReqClassNames(item.reqClass)
    const categoryLabel = ITEM_CATEGORY_LABELS[item.category] || "Khác"

    const inner = (
        <>
            {item.iconDataUrl ? (
                // eslint-disable-next-line @next/next/no-img-element
                <img
                    src={item.iconDataUrl}
                    alt={item.name}
                    className="h-9 w-9 shrink-0 rounded border border-border/50 object-contain"
                />
            ) : (
                <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded border border-border/50 bg-muted text-[10px] font-mono text-muted-foreground">
                    #{item.itemId}
                </div>
            )}

            <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-1.5">
                    <span className="truncate text-sm font-medium">
                        {item.name || `#${item.itemId}`}
                    </span>
                    <Badge variant="outline" className="px-1 py-0 font-mono text-[10px]">
                        #{item.itemId}
                    </Badge>
                    {item.requiredLevel > 0 ? (
                        <Badge variant="outline" className="px-1 py-0 text-[10px]">
                            Lv {item.requiredLevel}
                        </Badge>
                    ) : null}
                </div>

                <div className="mt-0.5 flex flex-wrap items-center gap-1.5 text-[11px] text-muted-foreground">
                    <span>{categoryLabel}</span>
                    <span>·</span>
                    <span>{classLabel}</span>
                </div>

                <ItemFacts
                    type={item.templateTableId}
                    id={item.itemId}
                    hideId
                />
            </div>

            <div className="flex shrink-0 flex-col items-end gap-1">
                <Badge
                    variant={item.templateTableId === 19 ? "default" : "secondary"}
                    className="text-[10px]"
                >
                    {item.templateTableId === 19 ? "Trang bị" : "Vật phẩm"}
                </Badge>
                {action}
            </div>
        </>
    )

    if (draggable) {
        return (
            <div
                draggable={!disabled}
                onDragStart={onDragStart ? onDragStart(item) : undefined}
                onDragEnd={onDragEnd}
                className={cn(
                    "flex w-full items-center gap-2.5 rounded-md border border-border/60 bg-background px-2.5 py-2 text-left transition hover:bg-muted/60",
                    selected && "border-primary bg-primary/10"
                )}
            >
                {inner}
            </div>
        )
    }

    return (
        <button
            type="button"
            disabled={disabled}
            onClick={() => onSelect(item)}
            className={cn(
                "flex w-full items-center gap-2.5 rounded-md border border-transparent px-2.5 py-2 text-left transition hover:bg-muted/60",
                selected && "border-primary bg-primary/10"
            )}
        >
            {inner}
        </button>
    )
}
