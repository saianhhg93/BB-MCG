"use client"

import { useMemo, useState } from "react"
import { Minus, Plus, Search, Trash2 } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"

export type HeartCatalogItem = {
    id: number
    name: string
    type: number
    color: number
    iconCode: number
}

const BAG_CATEGORIES = [
    { key: "ren", label: "Nhân (ren)", heartType: 1 },
    { key: "shou", label: "Thú (shou)", heartType: 2 },
    { key: "zhi", label: "Trí (zhi)", heartType: 3 },
    { key: "ji", label: "Cơ (ji)", heartType: 4 },
    { key: "mo", label: "Ma (mo)", heartType: 5 },
    { key: "lon", label: "Long (lon)", heartType: 6 },
    { key: "te", label: "Đặc (te)", heartType: 7 },
] as const

type BagCategoryKey = (typeof BAG_CATEGORIES)[number]["key"]

function resolveCategoryByType(typeVal: number): BagCategoryKey {
    const found = BAG_CATEGORIES.find(c => c.heartType === typeVal)
    return found ? found.key : "te"
}

function asObject(val: unknown): Record<string, unknown> {
    if (val && typeof val === "object" && !Array.isArray(val)) {
        return val as Record<string, unknown>
    }
    return {}
}

export function MonsterHeartEditor({
    state,
    onChange,
    hearts,
}: {
    state: Record<string, unknown>
    onChange: (nextState: Record<string, unknown>) => void
    hearts: HeartCatalogItem[]
}) {
    const [activeCat, setActiveCat] = useState<BagCategoryKey>("ji")
    const [searchTerm, setSearchTerm] = useState("")
    const [selectedNewHeartId, setSelectedNewHeartId] = useState("")
    const [newQuantity, setNewQuantity] = useState("1")

    const heartMap = useMemo(() => {
        const m = new Map<number, HeartCatalogItem>()
        for (const h of hearts) m.set(h.id, h)
        return m
    }, [hearts])

    const bagObj = useMemo(() => asObject(state.bag), [state.bag])
    const dataObj = useMemo(() => asObject(state.data), [state.data])
    const heartBoxLev = useMemo(
        () => asObject(dataObj.heartBoxLev),
        [dataObj.heartBoxLev]
    )

    const countsByCat = useMemo(() => {
        const counts: Record<string, number> = {}
        for (const cat of BAG_CATEGORIES) {
            const catMap = asObject(bagObj[cat.key])
            counts[cat.key] = Object.keys(catMap).length
        }
        return counts
    }, [bagObj])

    const currentCatEntries = useMemo(() => {
        const catMap = asObject(bagObj[activeCat])
        return Object.entries(catMap)
            .map(([key, rawVal]) => {
                const entry = asObject(rawVal)
                const itemId = Number(entry.itemId ?? key)
                const n = Number(entry.n ?? 0)
                const meta = heartMap.get(itemId)
                return {
                    key,
                    itemId,
                    n,
                    name: meta?.name || `Ma Năng #${itemId}`,
                }
            })
            .sort((a, b) => a.itemId - b.itemId)
    }, [bagObj, activeCat, heartMap])

    const filteredCatalog = useMemo(() => {
        const q = searchTerm.trim().toLowerCase()
        return hearts
            .filter(h => {
                if (!q) return resolveCategoryByType(h.type) === activeCat
                return (
                    String(h.id).includes(q) ||
                    h.name.toLowerCase().includes(q)
                )
            })
            .slice(0, 60)
    }, [hearts, searchTerm, activeCat])

    const updateCategoryBag = (
        catKey: BagCategoryKey,
        updater: (prev: Record<string, unknown>) => Record<string, unknown>
    ) => {
        const prevCat = { ...asObject(bagObj[catKey]) }
        const nextCat = updater(prevCat)
        onChange({
            ...state,
            bag: {
                ...bagObj,
                [catKey]: nextCat,
            },
        })
    }

    const handleSetQuantity = (
        catKey: BagCategoryKey,
        entryKey: string,
        itemId: number,
        nextQty: number
    ) => {
        if (nextQty <= 0) {
            updateCategoryBag(catKey, prev => {
                const copy = { ...prev }
                delete copy[entryKey]
                return copy
            })
            return
        }
        updateCategoryBag(catKey, prev => ({
            ...prev,
            [entryKey]: { itemId, n: Math.trunc(nextQty) },
        }))
    }

    const handleAddHeart = () => {
        const parsedId = Number.parseInt(selectedNewHeartId, 10)
        const parsedQty = Math.max(1, Number.parseInt(newQuantity, 10) || 1)
        if (!Number.isFinite(parsedId) || parsedId <= 0) return

        const meta = heartMap.get(parsedId)
        const targetCat = meta ? resolveCategoryByType(meta.type) : activeCat
        const prevCat = asObject(bagObj[targetCat])
        const existing = asObject(prevCat[String(parsedId)])
        const existingN = Number(existing.n ?? 0)

        handleSetQuantity(
            targetCat,
            String(parsedId),
            parsedId,
            existingN + parsedQty
        )
        setActiveCat(targetCat)
    }

    const handleBoxLevChange = (boxKey: string, nextVal: number) => {
        const clamped = Math.max(0, Math.min(6, Math.trunc(nextVal)))
        onChange({
            ...state,
            data: {
                ...dataObj,
                heartBoxLev: {
                    ...heartBoxLev,
                    [boxKey]: clamped,
                },
            },
        })
    }

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap gap-1.5">
                {BAG_CATEGORIES.map(cat => (
                    <Button
                        key={cat.key}
                        type="button"
                        size="sm"
                        variant={activeCat === cat.key ? "default" : "outline"}
                        onClick={() => setActiveCat(cat.key)}
                        className="gap-1.5"
                    >
                        <span>{cat.label}</span>
                        <Badge
                            variant={activeCat === cat.key ? "secondary" : "outline"}
                            className="px-1.5 py-0 text-[11px]"
                        >
                            {countsByCat[cat.key] || 0}
                        </Badge>
                    </Button>
                ))}
            </div>

            <div className="rounded-lg border">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-24">ID</TableHead>
                            <TableHead>Tên Ma Năng</TableHead>
                            <TableHead className="w-48">Số lượng (n)</TableHead>
                            <TableHead className="w-16 text-right">Xóa</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {currentCatEntries.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={4}
                                    className="py-6 text-center text-xs text-muted-foreground"
                                >
                                    Chưa có Ma Năng nào trong nhóm {activeCat}.
                                </TableCell>
                            </TableRow>
                        ) : (
                            currentCatEntries.map(entry => (
                                <TableRow key={entry.key}>
                                    <TableCell className="font-mono text-xs">
                                        #{entry.itemId}
                                    </TableCell>
                                    <TableCell className="text-sm font-medium">
                                        {entry.name}
                                    </TableCell>
                                    <TableCell>
                                        <div className="flex items-center gap-1">
                                            <Button
                                                type="button"
                                                size="icon"
                                                variant="outline"
                                                className="h-7 w-7"
                                                onClick={() =>
                                                    handleSetQuantity(
                                                        activeCat,
                                                        entry.key,
                                                        entry.itemId,
                                                        entry.n - 1
                                                    )
                                                }
                                            >
                                                <Minus className="h-3 w-3" />
                                            </Button>
                                            <Input
                                                type="number"
                                                min={0}
                                                value={entry.n}
                                                onChange={e =>
                                                    handleSetQuantity(
                                                        activeCat,
                                                        entry.key,
                                                        entry.itemId,
                                                        Number.parseInt(
                                                            e.target.value,
                                                            10
                                                        ) || 0
                                                    )
                                                }
                                                className="h-7 w-20 text-center text-xs"
                                            />
                                            <Button
                                                type="button"
                                                size="icon"
                                                variant="outline"
                                                className="h-7 w-7"
                                                onClick={() =>
                                                    handleSetQuantity(
                                                        activeCat,
                                                        entry.key,
                                                        entry.itemId,
                                                        entry.n + 1
                                                    )
                                                }
                                            >
                                                <Plus className="h-3 w-3" />
                                            </Button>
                                        </div>
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <Button
                                            type="button"
                                            size="icon"
                                            variant="ghost"
                                            className="h-7 w-7 text-destructive"
                                            onClick={() =>
                                                handleSetQuantity(
                                                    activeCat,
                                                    entry.key,
                                                    entry.itemId,
                                                    0
                                                )
                                            }
                                        >
                                            <Trash2 className="h-3.5 w-3.5" />
                                        </Button>
                                    </TableCell>
                                </TableRow>
                            ))
                        )}
                    </TableBody>
                </Table>
            </div>

            <div className="space-y-2 rounded-lg border bg-muted/30 p-3">
                <Label className="text-xs font-semibold">
                    Thêm / Cộng thêm Ma Năng vào túi
                </Label>
                <div className="grid gap-2 md:grid-cols-12">
                    <div className="relative md:col-span-4">
                        <Search className="pointer-events-none absolute top-2.5 left-2.5 h-3.5 w-3.5 text-muted-foreground" />
                        <Input
                            value={searchTerm}
                            onChange={e => setSearchTerm(e.target.value)}
                            placeholder="Tìm ID hoặc tên Ma Năng..."
                            className="h-8 pl-8 text-xs"
                        />
                    </div>
                    <div className="md:col-span-5">
                        <Select
                            value={selectedNewHeartId}
                            onValueChange={setSelectedNewHeartId}
                        >
                            <SelectTrigger className="h-8 text-xs">
                                <SelectValue placeholder="Chọn Ma Năng từ danh mục..." />
                            </SelectTrigger>
                            <SelectContent>
                                {filteredCatalog.map(h => (
                                    <SelectItem key={h.id} value={String(h.id)}>
                                        #{h.id} — {h.name} ({resolveCategoryByType(h.type)})
                                    </SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                    </div>
                    <div className="md:col-span-1">
                        <Input
                            type="number"
                            min={1}
                            value={newQuantity}
                            onChange={e => setNewQuantity(e.target.value)}
                            className="h-8 text-center text-xs"
                            title="Số lượng cộng thêm"
                        />
                    </div>
                    <div className="md:col-span-2">
                        <Button
                            type="button"
                            size="sm"
                            variant="secondary"
                            onClick={handleAddHeart}
                            className="h-8 w-full gap-1"
                        >
                            <Plus className="h-3.5 w-3.5" />
                            Cộng thêm
                        </Button>
                    </div>
                </div>
            </div>

            <div className="space-y-2 rounded-lg border p-3">
                <Label className="text-xs font-semibold">
                    Cấp ô Ma Năng (heartBoxLev — từ 0 đến 6)
                </Label>
                <div className="grid grid-cols-2 gap-2 sm:grid-cols-5">
                    {["1", "2", "3", "4", "5"].map(boxKey => (
                        <div key={boxKey} className="space-y-1">
                            <Label className="text-[11px] text-muted-foreground">
                                Ô hộp #{boxKey}
                            </Label>
                            <Input
                                type="number"
                                min={0}
                                max={6}
                                value={Number(heartBoxLev[boxKey] ?? 0)}
                                onChange={e =>
                                    handleBoxLevChange(
                                        boxKey,
                                        Number.parseInt(e.target.value, 10) || 0
                                    )
                                }
                                className="h-8 text-xs"
                            />
                        </div>
                    ))}
                </div>
            </div>
        </div>
    )
}
