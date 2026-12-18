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
import { Switch } from "@/components/ui/switch"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"

export type MystreCatalogItem = {
    id: number
    name: string
    kind: number
    level: number
    iconCode: number
}

export type DecoShowCatalogItem = {
    id: number
    name: string
    position: number
    iconCode: number
}

export type FeatureCatalogData = {
    hearts: Array<{ id: number; name: string; type: number; color: number; iconCode: number }>
    runes: Array<{ id: number; name: string; kind: number; level: number; iconCode: number }>
    runeChips: Array<{ id: number; name: string; kind: number; rid: number; iconCode: number }>
    decoShows: DecoShowCatalogItem[]
    decoHoles: Array<{ id: number; position: number; level: number; rate: number }>
    mystres: MystreCatalogItem[]
    mystreRecipes: Array<{ id: number; name: string; level: number; iconCode: number }>
    medals: Array<{ id: number; name: string; cost: number; costGold: number }>
}

function asObject(val: unknown): Record<string, unknown> {
    if (val && typeof val === "object" && !Array.isArray(val)) {
        return val as Record<string, unknown>
    }
    return {}
}

function NumberCounterRow({
    label,
    value,
    min = 0,
    max,
    onChange,
}: {
    label: string
    value: number
    min?: number
    max?: number
    onChange: (nextVal: number) => void
}) {
    const clamp = (v: number) => {
        let out = Math.max(min, Math.trunc(v))
        if (max !== undefined) out = Math.min(max, out)
        return out
    }
    return (
        <div className="space-y-1">
            <Label className="text-xs">{label}</Label>
            <div className="flex items-center gap-1">
                <Button
                    type="button"
                    size="icon"
                    variant="outline"
                    className="h-8 w-8"
                    onClick={() => onChange(clamp(value - 1))}
                >
                    <Minus className="h-3 w-3" />
                </Button>
                <Input
                    type="number"
                    min={min}
                    max={max}
                    value={value}
                    onChange={e =>
                        onChange(clamp(Number.parseInt(e.target.value, 10) || 0))
                    }
                    className="h-8 text-center text-xs"
                />
                <Button
                    type="button"
                    size="icon"
                    variant="outline"
                    className="h-8 w-8"
                    onClick={() => onChange(clamp(value + 1))}
                >
                    <Plus className="h-3 w-3" />
                </Button>
            </div>
        </div>
    )
}

export function MagicArrayEditor({
    state,
    onChange,
}: {
    state: Record<string, unknown>
    onChange: (nextState: Record<string, unknown>) => void
}) {
    const starsCollected = Array.isArray(state.starsCollected)
        ? (state.starsCollected as number[])
        : []

    return (
        <div className="space-y-4">
            <div className="grid gap-3 md:grid-cols-3">
                <NumberCounterRow
                    label="Số lượt đã hái sao (pickCount)"
                    value={Number(state.pickCount ?? 0)}
                    min={0}
                    max={12}
                    onChange={v => onChange({ ...state, pickCount: v })}
                />
                <NumberCounterRow
                    label="Số lượt làm mới (refreshCount)"
                    value={Number(state.refreshCount ?? 0)}
                    min={0}
                    max={10}
                    onChange={v => onChange({ ...state, refreshCount: v })}
                />
                <NumberCounterRow
                    label="Lượt mua thêm (buyPickCount)"
                    value={Number(state.buyPickCount ?? 0)}
                    min={0}
                    onChange={v => onChange({ ...state, buyPickCount: v })}
                />
            </div>

            <div className="grid gap-3 md:grid-cols-2">
                <div className="space-y-1">
                    <Label className="text-xs">Ngày reset (resetDate)</Label>
                    <Input
                        value={String(state.resetDate ?? "")}
                        onChange={e =>
                            onChange({ ...state, resetDate: e.target.value })
                        }
                        placeholder="YYYY-MM-DD"
                        className="h-8 text-xs"
                    />
                </div>
                <div className="space-y-1">
                    <Label className="text-xs">
                        Sao đã thu thập (danh sách ID cách nhau bởi dấu phẩy)
                    </Label>
                    <Input
                        value={starsCollected.join(", ")}
                        onChange={e => {
                            const nums = e.target.value
                                .split(",")
                                .map(s => Number.parseInt(s.trim(), 10))
                                .filter(n => Number.isFinite(n) && n > 0)
                            onChange({ ...state, starsCollected: nums })
                        }}
                        placeholder="1, 2, 3"
                        className="h-8 text-xs"
                    />
                </div>
            </div>
        </div>
    )
}

export function MysteryTreasureEditor({
    state,
    onChange,
    mystres,
}: {
    state: Record<string, unknown>
    onChange: (nextState: Record<string, unknown>) => void
    mystres: MystreCatalogItem[]
}) {
    const [searchTerm, setSearchTerm] = useState("")
    const [selectedMid, setSelectedMid] = useState("")
    const [addQty, setAddQty] = useState("1")

    const mystreMap = useMemo(() => {
        const m = new Map<number, MystreCatalogItem>()
        for (const item of mystres) m.set(item.id, item)
        return m
    }, [mystres])

    const bagObj = useMemo(() => asObject(state.bag), [state.bag])
    const entries = useMemo(() => {
        return Object.entries(bagObj)
            .map(([slotKey, rawVal]) => {
                const entry = asObject(rawVal)
                const mid = Number(entry.mid ?? 0)
                const num = Number(entry.num ?? 0)
                return {
                    slotKey,
                    mid,
                    num,
                    name: mystreMap.get(mid)?.name || `Bí Bảo #${mid}`,
                }
            })
            .sort((a, b) => Number(a.slotKey) - Number(b.slotKey))
    }, [bagObj, mystreMap])

    const filteredMystres = useMemo(() => {
        const q = searchTerm.trim().toLowerCase()
        return mystres
            .filter(
                m =>
                    !q ||
                    String(m.id).includes(q) ||
                    m.name.toLowerCase().includes(q)
            )
            .slice(0, 60)
    }, [mystres, searchTerm])

    const updateSlot = (slotKey: string, mid: number, nextNum: number) => {
        const nextBag = { ...bagObj }
        if (nextNum <= 0) {
            delete nextBag[slotKey]
        } else {
            nextBag[slotKey] = { mid, num: Math.trunc(nextNum) }
        }
        onChange({ ...state, bag: nextBag })
    }

    const handleAddMystre = () => {
        const parsedId = Number.parseInt(selectedMid, 10)
        const qty = Math.max(1, Number.parseInt(addQty, 10) || 1)
        if (!Number.isFinite(parsedId) || parsedId <= 0) return

        const existing = entries.find(e => e.mid === parsedId)
        if (existing) {
            updateSlot(existing.slotKey, parsedId, existing.num + qty)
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
            <div className="grid gap-3 md:grid-cols-2">
                <NumberCounterRow
                    label="Cấp kỹ năng Bí Bảo (skiLvl)"
                    value={Number(state.skiLvl ?? 0)}
                    min={0}
                    onChange={v => onChange({ ...state, skiLvl: v })}
                />
                <NumberCounterRow
                    label="Điểm kỹ năng Bí Bảo (skiPt)"
                    value={Number(state.skiPt ?? 0)}
                    min={0}
                    onChange={v => onChange({ ...state, skiPt: v })}
                />
            </div>

            <div className="rounded-lg border">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-20">Ô slot</TableHead>
                            <TableHead className="w-24">ID Bí Bảo</TableHead>
                            <TableHead>Tên Bí Bảo</TableHead>
                            <TableHead className="w-44">Số lượng (num)</TableHead>
                            <TableHead className="w-16 text-right">Xóa</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {entries.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={5}
                                    className="py-5 text-center text-xs text-muted-foreground"
                                >
                                    Túi Bí Bảo đang trống.
                                </TableCell>
                            </TableRow>
                        ) : (
                            entries.map(entry => (
                                <TableRow key={entry.slotKey}>
                                    <TableCell className="font-mono text-xs">
                                        #{entry.slotKey}
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        {entry.mid}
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
                                                        entry.mid,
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
                                                        entry.mid,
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
                                                        entry.mid,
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
                                                    entry.mid,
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
                        placeholder="Tìm ID hoặc tên Bí Bảo..."
                        className="h-8 pl-8 text-xs"
                    />
                </div>
                <div className="md:col-span-5">
                    <Select value={selectedMid} onValueChange={setSelectedMid}>
                        <SelectTrigger className="h-8 text-xs">
                            <SelectValue placeholder="Chọn Bí Bảo..." />
                        </SelectTrigger>
                        <SelectContent>
                            {filteredMystres.map(m => (
                                <SelectItem key={m.id} value={String(m.id)}>
                                    #{m.id} — {m.name} (Lv.{m.level})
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
                        onClick={handleAddMystre}
                        className="h-8 w-full gap-1"
                    >
                        <Plus className="h-3.5 w-3.5" />
                        Thêm Bí Bảo
                    </Button>
                </div>
            </div>
        </div>
    )
}

export function DecoHoleEditor({
    state,
    onChange,
    decoShows,
}: {
    state: Record<string, unknown>
    onChange: (nextState: Record<string, unknown>) => void
    decoShows: DecoShowCatalogItem[]
}) {
    const positions = useMemo(
        () => asObject(state.positions),
        [state.positions]
    )

    const decoShowMap = useMemo(() => {
        const m = new Map<number, DecoShowCatalogItem>()
        for (const ds of decoShows) m.set(ds.id, ds)
        return m
    }, [decoShows])

    const updatePos = (posKey: string, patch: Record<string, unknown>) => {
        const prev = asObject(positions[posKey])
        onChange({
            ...state,
            positions: {
                ...positions,
                [posKey]: {
                    id: 0,
                    hid: Number(posKey),
                    did: 0,
                    isShow: 0,
                    n: 0,
                    showLvl: 0,
                    ...prev,
                    ...patch,
                },
            },
        })
    }

    return (
        <div className="grid gap-3 md:grid-cols-2">
            {["1", "2", "3", "4"].map(posKey => {
                const pos = asObject(positions[posKey])
                const did = Number(pos.did ?? 0)
                const isShow = Number(pos.isShow ?? 0) === 1
                const showLvl = Number(pos.showLvl ?? 0)
                const n = Number(pos.n ?? 0)
                const showName = did > 0 ? decoShowMap.get(did)?.name : null
                return (
                    <div
                        key={posKey}
                        className="space-y-3 rounded-lg border bg-muted/20 p-3"
                    >
                        <div className="flex items-center justify-between">
                            <div>
                                <p className="text-sm font-semibold">
                                    Vị trí trang trí #{posKey}
                                </p>
                                <p className="text-xs text-muted-foreground">
                                    {showName || (did > 0 ? `ID mẫu #${did}` : "Chưa gắn mẫu")}
                                </p>
                            </div>
                            <label className="flex items-center gap-1.5 text-xs">
                                <Switch
                                    checked={isShow}
                                    onCheckedChange={checked =>
                                        updatePos(posKey, { isShow: checked ? 1 : 0 })
                                    }
                                />
                                Hiển thị
                            </label>
                        </div>

                        <div className="grid grid-cols-3 gap-2">
                            <div className="space-y-1">
                                <Label className="text-[11px]">ID Trang Trí (did)</Label>
                                <Input
                                    type="number"
                                    min={0}
                                    value={did}
                                    onChange={e =>
                                        updatePos(posKey, {
                                            did: Number.parseInt(e.target.value, 10) || 0,
                                        })
                                    }
                                    className="h-8 text-xs"
                                />
                            </div>
                            <div className="space-y-1">
                                <Label className="text-[11px]">Cấp hiển thị</Label>
                                <Input
                                    type="number"
                                    min={0}
                                    value={showLvl}
                                    onChange={e =>
                                        updatePos(posKey, {
                                            showLvl: Number.parseInt(e.target.value, 10) || 0,
                                        })
                                    }
                                    className="h-8 text-xs"
                                />
                            </div>
                            <div className="space-y-1">
                                <Label className="text-[11px]">Số lần / điểm (n)</Label>
                                <Input
                                    type="number"
                                    min={0}
                                    value={n}
                                    onChange={e =>
                                        updatePos(posKey, {
                                            n: Number.parseInt(e.target.value, 10) || 0,
                                        })
                                    }
                                    className="h-8 text-xs"
                                />
                            </div>
                        </div>
                    </div>
                )
            })}
        </div>
    )
}

export function ExplorerMedalEditor({
    state,
    onChange,
}: {
    state: Record<string, unknown>
    onChange: (nextState: Record<string, unknown>) => void
}) {
    const infoStr = typeof state.info === "string" ? state.info : "0|0|0"
    const parts = infoStr.split("|")
    const level = Number.parseInt(parts[0] || "0", 10) || 0
    const score = Number.parseInt(parts[1] || "0", 10) || 0
    const charge = Number.parseInt(parts[2] || "0", 10) || 0

    const updateInfo = (nextLevel: number, nextScore: number, nextCharge: number) => {
        onChange({
            ...state,
            info: `${Math.max(0, Math.min(100, Math.trunc(nextLevel)))}|${Math.max(0, Math.trunc(nextScore))}|${Math.max(0, Math.trunc(nextCharge))}`,
        })
    }

    return (
        <div className="grid gap-3 md:grid-cols-3">
            <NumberCounterRow
                label="Cấp Huy Chương (level)"
                value={level}
                min={0}
                max={100}
                onChange={v => updateInfo(v, score, charge)}
            />
            <NumberCounterRow
                label="Điểm thám hiểm (score)"
                value={score}
                min={0}
                onChange={v => updateInfo(level, v, charge)}
            />
            <NumberCounterRow
                label="Năng lượng nạp (charge)"
                value={charge}
                min={0}
                onChange={v => updateInfo(level, score, v)}
            />
        </div>
    )
}

export function PetPVEEditor({
    state,
    onChange,
}: {
    state: Record<string, unknown>
    onChange: (nextState: Record<string, unknown>) => void
}) {
    return (
        <div className="space-y-3">
            <div className="grid gap-3 md:grid-cols-3">
                <NumberCounterRow
                    label="Tầng cao nhất (ppvefloor)"
                    value={Number(state.ppvefloor ?? 0)}
                    min={0}
                    max={150}
                    onChange={v => onChange({ ...state, ppvefloor: v })}
                />
                <NumberCounterRow
                    label="Tầng hôm nay (todayFloor)"
                    value={Number(state.todayFloor ?? -1)}
                    min={-1}
                    max={150}
                    onChange={v => onChange({ ...state, todayFloor: v })}
                />
                <NumberCounterRow
                    label="Điểm PVE Pet (kp)"
                    value={Number(state.kp ?? 0)}
                    min={0}
                    onChange={v => onChange({ ...state, kp: v })}
                />
                <NumberCounterRow
                    label="Lượt miễn phí còn lại (freeTime)"
                    value={Number(state.freeTime ?? 0)}
                    min={0}
                    max={10}
                    onChange={v => onChange({ ...state, freeTime: v })}
                />
                <NumberCounterRow
                    label="Lượt thưởng còn lại (awardTime)"
                    value={Number(state.awardTime ?? 0)}
                    min={0}
                    max={10}
                    onChange={v => onChange({ ...state, awardTime: v })}
                />
                <NumberCounterRow
                    label="Cấp huy hiệu / Mlv (mlv)"
                    value={Number(state.mlv ?? 0)}
                    min={0}
                    onChange={v => onChange({ ...state, mlv: v })}
                />
            </div>

            <div className="grid gap-3 md:grid-cols-2">
                <div className="space-y-1">
                    <Label className="text-xs">Ngày reset (lastResetDay)</Label>
                    <Input
                        value={String(state.lastResetDay ?? "")}
                        onChange={e =>
                            onChange({ ...state, lastResetDay: e.target.value })
                        }
                        placeholder="YYYY-MM-DD"
                        className="h-8 text-xs"
                    />
                </div>
                <div className="space-y-1">
                    <Label className="text-xs">Ngày điểm danh (lastDailyDay)</Label>
                    <Input
                        value={String(state.lastDailyDay ?? "")}
                        onChange={e =>
                            onChange({ ...state, lastDailyDay: e.target.value })
                        }
                        placeholder="YYYY-MM-DD"
                        className="h-8 text-xs"
                    />
                </div>
            </div>
        </div>
    )
}
