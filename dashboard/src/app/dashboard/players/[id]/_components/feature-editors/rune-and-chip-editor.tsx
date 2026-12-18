"use client"

import { useMemo, useState } from "react"
import { Minus, Plus, Search, Trash2 } from "lucide-react"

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

export type RuneCatalogItem = {
    id: number
    name: string
    kind: number
    level: number
    iconCode: number
}

export type RuneChipCatalogItem = {
    id: number
    name: string
    kind: number
    rid: number
    iconCode: number
}

function asObject(val: unknown): Record<string, unknown> {
    if (val && typeof val === "object" && !Array.isArray(val)) {
        return val as Record<string, unknown>
    }
    return {}
}

export function RuneEditor({
    state,
    onChange,
    runes,
}: {
    state: Record<string, unknown>
    onChange: (nextState: Record<string, unknown>) => void
    runes: RuneCatalogItem[]
}) {
    const [activeBag, setActiveBag] = useState<"chaBag" | "petBag">("chaBag")
    const [searchTerm, setSearchTerm] = useState("")
    const [selectedRuneId, setSelectedRuneId] = useState("")
    const [addQty, setAddQty] = useState("1")

    const runeMap = useMemo(() => {
        const m = new Map<number, RuneCatalogItem>()
        for (const r of runes) m.set(r.id, r)
        return m
    }, [runes])

    const upLvlHole = Number(state.upLvlHole ?? 0)
    const bagObj = useMemo(() => asObject(state[activeBag]), [state, activeBag])

    const entries = useMemo(() => {
        return Object.entries(bagObj)
            .map(([slotKey, rawVal]) => {
                const entry = asObject(rawVal)
                const runeId = Number(entry.r ?? 0)
                const n = Number(entry.n ?? 0)
                const meta = runeMap.get(runeId)
                return {
                    slotKey,
                    runeId,
                    n,
                    name: meta?.name || `Phù Văn #${runeId}`,
                }
            })
            .sort((a, b) => Number(a.slotKey) - Number(b.slotKey))
    }, [bagObj, runeMap])

    const filteredRunes = useMemo(() => {
        const q = searchTerm.trim().toLowerCase()
        return runes
            .filter(
                r =>
                    !q ||
                    String(r.id).includes(q) ||
                    r.name.toLowerCase().includes(q)
            )
            .slice(0, 60)
    }, [runes, searchTerm])

    const setUpLvlHole = (nextVal: number) => {
        const clamped = Math.max(0, Math.min(99, Math.trunc(nextVal)))
        onChange({ ...state, upLvlHole: clamped })
    }

    const updateSlot = (slotKey: string, runeId: number, nextN: number) => {
        const nextBag = { ...bagObj }
        if (nextN <= 0) {
            delete nextBag[slotKey]
        } else {
            nextBag[slotKey] = { r: runeId, n: Math.trunc(nextN) }
        }
        onChange({ ...state, [activeBag]: nextBag })
    }

    const handleAddRune = () => {
        const parsedId = Number.parseInt(selectedRuneId, 10)
        const qty = Math.max(1, Number.parseInt(addQty, 10) || 1)
        if (!Number.isFinite(parsedId) || parsedId <= 0) return

        const existing = entries.find(e => e.runeId === parsedId)
        if (existing) {
            updateSlot(existing.slotKey, parsedId, existing.n + qty)
            return
        }
        let nextSlot = 0
        while (bagObj[String(nextSlot)] !== undefined) {
            nextSlot++
        }
        updateSlot(String(nextSlot), parsedId, qty)
    }

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-muted/20 p-3">
                <div>
                    <Label className="text-sm font-medium">
                        Cấp lỗ phù văn (upLvlHole)
                    </Label>
                    <p className="text-xs text-muted-foreground">
                        Giới hạn hợp lệ từ 0 đến 99
                    </p>
                </div>
                <div className="flex items-center gap-1.5">
                    <Button
                        type="button"
                        size="icon"
                        variant="outline"
                        className="h-8 w-8"
                        onClick={() => setUpLvlHole(upLvlHole - 1)}
                    >
                        <Minus className="h-3.5 w-3.5" />
                    </Button>
                    <Input
                        type="number"
                        min={0}
                        max={99}
                        value={upLvlHole}
                        onChange={e =>
                            setUpLvlHole(Number.parseInt(e.target.value, 10) || 0)
                        }
                        className="h-8 w-20 text-center"
                    />
                    <Button
                        type="button"
                        size="icon"
                        variant="outline"
                        className="h-8 w-8"
                        onClick={() => setUpLvlHole(upLvlHole + 1)}
                    >
                        <Plus className="h-3.5 w-3.5" />
                    </Button>
                </div>
            </div>

            <div className="flex gap-2">
                <Button
                    type="button"
                    size="sm"
                    variant={activeBag === "chaBag" ? "default" : "outline"}
                    onClick={() => setActiveBag("chaBag")}
                >
                    Túi Phù Văn Nhân Vật (chaBag)
                </Button>
                <Button
                    type="button"
                    size="sm"
                    variant={activeBag === "petBag" ? "default" : "outline"}
                    onClick={() => setActiveBag("petBag")}
                >
                    Túi Phù Văn Thú Cưng (petBag)
                </Button>
            </div>

            <div className="rounded-lg border">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-20">Ô slot</TableHead>
                            <TableHead className="w-24">ID Phù Văn</TableHead>
                            <TableHead>Tên Phù Văn</TableHead>
                            <TableHead className="w-44">Số lượng (n)</TableHead>
                            <TableHead className="w-16 text-right">Xóa</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {entries.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={5}
                                    className="py-6 text-center text-xs text-muted-foreground"
                                >
                                    Túi {activeBag === "chaBag" ? "Nhân Vật" : "Thú Cưng"} đang trống.
                                </TableCell>
                            </TableRow>
                        ) : (
                            entries.map(entry => (
                                <TableRow key={entry.slotKey}>
                                    <TableCell className="font-mono text-xs">
                                        #{entry.slotKey}
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        {entry.runeId}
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
                                                    updateSlot(
                                                        entry.slotKey,
                                                        entry.runeId,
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
                                                    updateSlot(
                                                        entry.slotKey,
                                                        entry.runeId,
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
                                                    updateSlot(
                                                        entry.slotKey,
                                                        entry.runeId,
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
                                                updateSlot(
                                                    entry.slotKey,
                                                    entry.runeId,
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

            <div className="grid gap-2 rounded-lg border bg-muted/30 p-3 md:grid-cols-12">
                <div className="relative md:col-span-4">
                    <Search className="pointer-events-none absolute top-2.5 left-2.5 h-3.5 w-3.5 text-muted-foreground" />
                    <Input
                        value={searchTerm}
                        onChange={e => setSearchTerm(e.target.value)}
                        placeholder="Tìm ID hoặc tên Phù Văn..."
                        className="h-8 pl-8 text-xs"
                    />
                </div>
                <div className="md:col-span-5">
                    <Select value={selectedRuneId} onValueChange={setSelectedRuneId}>
                        <SelectTrigger className="h-8 text-xs">
                            <SelectValue placeholder="Chọn Phù Văn để thêm..." />
                        </SelectTrigger>
                        <SelectContent>
                            {filteredRunes.map(r => (
                                <SelectItem key={r.id} value={String(r.id)}>
                                    #{r.id} — {r.name} (Lv.{r.level})
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                </div>
                <div className="md:col-span-1">
                    <Input
                        type="number"
                        min={1}
                        value={addQty}
                        onChange={e => setAddQty(e.target.value)}
                        className="h-8 text-center text-xs"
                    />
                </div>
                <div className="md:col-span-2">
                    <Button
                        type="button"
                        size="sm"
                        variant="secondary"
                        onClick={handleAddRune}
                        className="h-8 w-full gap-1"
                    >
                        <Plus className="h-3.5 w-3.5" />
                        Thêm Phù Văn
                    </Button>
                </div>
            </div>
        </div>
    )
}

export function RuneChipEditor({
    state,
    onChange,
    runeChips,
}: {
    state: Record<string, unknown>
    onChange: (nextState: Record<string, unknown>) => void
    runeChips: RuneChipCatalogItem[]
}) {
    const [searchTerm, setSearchTerm] = useState("")
    const [selectedChipId, setSelectedChipId] = useState("")
    const [addQty, setAddQty] = useState("1")

    const chipMap = useMemo(() => {
        const m = new Map<number, RuneChipCatalogItem>()
        for (const c of runeChips) m.set(c.id, c)
        return m
    }, [runeChips])

    const bagObj = useMemo(() => asObject(state.bag), [state.bag])

    const entries = useMemo(() => {
        return Object.entries(bagObj)
            .map(([slotKey, rawVal]) => {
                const entry = asObject(rawVal)
                const chipId = Number.parseInt(String(entry.chipId ?? "0"), 10) || 0
                const num = Number(entry.num ?? 0)
                const meta = chipMap.get(chipId)
                return {
                    slotKey,
                    chipId,
                    num,
                    name: meta?.name || `Mảnh Phù Văn #${chipId}`,
                }
            })
            .sort((a, b) => Number(a.slotKey) - Number(b.slotKey))
    }, [bagObj, chipMap])

    const filteredChips = useMemo(() => {
        const q = searchTerm.trim().toLowerCase()
        return runeChips
            .filter(
                c =>
                    !q ||
                    String(c.id).includes(q) ||
                    c.name.toLowerCase().includes(q)
            )
            .slice(0, 60)
    }, [runeChips, searchTerm])

    const updateSlot = (slotKey: string, chipId: number, nextNum: number) => {
        const nextBag = { ...bagObj }
        if (nextNum <= 0) {
            delete nextBag[slotKey]
        } else {
            nextBag[slotKey] = {
                chipId: String(chipId),
                num: Math.max(0, Math.min(99999, Math.trunc(nextNum))),
            }
        }
        onChange({ ...state, bag: nextBag })
    }

    const handleAddChip = () => {
        const parsedId = Number.parseInt(selectedChipId, 10)
        const qty = Math.max(1, Number.parseInt(addQty, 10) || 1)
        if (!Number.isFinite(parsedId) || parsedId <= 0) return

        const existing = entries.find(e => e.chipId === parsedId)
        if (existing) {
            updateSlot(existing.slotKey, parsedId, existing.num + qty)
            return
        }
        let nextSlot = 0
        while (bagObj[String(nextSlot)] !== undefined && nextSlot < 100) {
            nextSlot++
        }
        updateSlot(String(nextSlot), parsedId, qty)
    }

    return (
        <div className="space-y-4">
            <div className="rounded-lg border">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-20">Ô slot</TableHead>
                            <TableHead className="w-24">ID Mảnh</TableHead>
                            <TableHead>Tên Mảnh Phù Văn</TableHead>
                            <TableHead className="w-44">Số lượng (num)</TableHead>
                            <TableHead className="w-16 text-right">Xóa</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {entries.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={5}
                                    className="py-6 text-center text-xs text-muted-foreground"
                                >
                                    Chưa có Mảnh Phù Văn nào trong túi.
                                </TableCell>
                            </TableRow>
                        ) : (
                            entries.map(entry => (
                                <TableRow key={entry.slotKey}>
                                    <TableCell className="font-mono text-xs">
                                        #{entry.slotKey}
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        {entry.chipId}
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
                                                    updateSlot(
                                                        entry.slotKey,
                                                        entry.chipId,
                                                        entry.num - 1
                                                    )
                                                }
                                            >
                                                <Minus className="h-3 w-3" />
                                            </Button>
                                            <Input
                                                type="number"
                                                min={0}
                                                value={entry.num}
                                                onChange={e =>
                                                    updateSlot(
                                                        entry.slotKey,
                                                        entry.chipId,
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
                                                    updateSlot(
                                                        entry.slotKey,
                                                        entry.chipId,
                                                        entry.num + 1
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
                                                updateSlot(
                                                    entry.slotKey,
                                                    entry.chipId,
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

            <div className="grid gap-2 rounded-lg border bg-muted/30 p-3 md:grid-cols-12">
                <div className="relative md:col-span-4">
                    <Search className="pointer-events-none absolute top-2.5 left-2.5 h-3.5 w-3.5 text-muted-foreground" />
                    <Input
                        value={searchTerm}
                        onChange={e => setSearchTerm(e.target.value)}
                        placeholder="Tìm ID hoặc tên Mảnh..."
                        className="h-8 pl-8 text-xs"
                    />
                </div>
                <div className="md:col-span-5">
                    <Select value={selectedChipId} onValueChange={setSelectedChipId}>
                        <SelectTrigger className="h-8 text-xs">
                            <SelectValue placeholder="Chọn Mảnh Phù Văn..." />
                        </SelectTrigger>
                        <SelectContent>
                            {filteredChips.map(c => (
                                <SelectItem key={c.id} value={String(c.id)}>
                                    #{c.id} — {c.name}
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                </div>
                <div className="md:col-span-1">
                    <Input
                        type="number"
                        min={1}
                        value={addQty}
                        onChange={e => setAddQty(e.target.value)}
                        className="h-8 text-center text-xs"
                    />
                </div>
                <div className="md:col-span-2">
                    <Button
                        type="button"
                        size="sm"
                        variant="secondary"
                        onClick={handleAddChip}
                        className="h-8 w-full gap-1"
                    >
                        <Plus className="h-3.5 w-3.5" />
                        Thêm Mảnh
                    </Button>
                </div>
            </div>
        </div>
    )
}
