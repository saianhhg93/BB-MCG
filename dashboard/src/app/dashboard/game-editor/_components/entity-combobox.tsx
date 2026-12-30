"use client"

import { useEffect, useState } from "react"
import { Search } from "lucide-react"

import { Input } from "@/components/ui/input"
import { ItemFacts } from "@/components/items/item-facts"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"

import { ItemIconThumb } from "./asset-media-picker"

export type ComboboxOption = {
    id: number
    label: string
    sublabel?: string
    iconCode?: number
    itemType?: number
}

type EntityComboboxProps = {
    placeholder?: string
    selectedLabel?: string
    onSearch: (query: string) => Promise<ComboboxOption[]>
    onSelect: (option: ComboboxOption) => void
    className?: string
}

export function EntityCombobox({
    placeholder = "Nhập ID hoặc tên để tìm...",
    selectedLabel,
    onSearch,
    onSelect,
    className,
}: EntityComboboxProps) {
    const [query, setQuery] = useState("")
    const [open, setOpen] = useState(false)
    const [loading, setLoading] = useState(false)
    const [options, setOptions] = useState<ComboboxOption[]>([])

    useEffect(() => {
        if (!open) return
        let cancelled = false
        const timer = setTimeout(async () => {
            setLoading(true)
            try {
                const results = await onSearch(query.trim())
                if (!cancelled) {
                    setOptions(results)
                }
            } catch {
                if (!cancelled) {
                    setOptions([])
                }
            } finally {
                if (!cancelled) {
                    setLoading(false)
                }
            }
        }, 200)

        return () => {
            cancelled = true
            clearTimeout(timer)
        }
    }, [query, open, onSearch])

    return (
        <div className={cn("relative", className)}>
            <div className="relative">
                <Search className="pointer-events-none absolute top-2.5 left-2.5 h-4 w-4 text-muted-foreground" />
                <Input
                    value={query}
                    onFocus={() => setOpen(true)}
                    onChange={e => {
                        setQuery(e.target.value)
                        if (!open) setOpen(true)
                    }}
                    placeholder={selectedLabel || placeholder}
                    className="pl-8"
                />
            </div>

            {open ? (
                <div className="absolute z-50 mt-1 max-h-80 w-full overflow-y-auto rounded-md border bg-popover p-1 shadow-md">
                    <div className="flex items-center justify-between border-b px-2 py-1 text-[11px] text-muted-foreground">
                        <span>
                            {loading
                                ? "Đang tìm..."
                                : `${options.length} kết quả`}
                        </span>
                        <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            className="h-5 px-1.5 text-[11px]"
                            onClick={() => setOpen(false)}
                        >
                            Đóng
                        </Button>
                    </div>
                    {options.length === 0 && !loading ? (
                        <div className="px-2 py-3 text-center text-xs text-muted-foreground">
                            Không tìm thấy dữ liệu phù hợp
                        </div>
                    ) : (
                        options.map(opt => (
                            <button
                                key={`${opt.itemType ?? 0}-${opt.id}`}
                                type="button"
                                className="flex w-full items-center justify-between rounded-sm px-2 py-1.5 text-left text-xs hover:bg-accent hover:text-accent-foreground"
                                onClick={() => {
                                    onSelect(opt)
                                    setQuery("")
                                    setOpen(false)
                                }}
                            >
                                <span className="flex min-w-0 items-center gap-2">
                                    {opt.iconCode ? (
                                        <ItemIconThumb
                                            iconCode={opt.iconCode}
                                            alt={opt.label}
                                            size={opt.itemType ? 36 : 22}
                                        />
                                    ) : null}
                                    <span className="min-w-0">
                                        <span className="block truncate font-medium">
                                            #{opt.id} — {opt.label}
                                        </span>
                                        {opt.itemType ? (
                                            <ItemFacts type={opt.itemType} id={opt.id} />
                                        ) : null}
                                    </span>
                                </span>
                                {opt.sublabel ? (
                                    <span className="ml-2 shrink-0 text-[11px] text-muted-foreground">
                                        {opt.sublabel}
                                    </span>
                                ) : null}
                            </button>
                        ))
                    )}
                </div>
            ) : null}
        </div>
    )
}
