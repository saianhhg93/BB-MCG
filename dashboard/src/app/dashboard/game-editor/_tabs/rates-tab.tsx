"use client"

import { useCallback, useEffect, useState } from "react"
import {
    Database,
    Info,
    Percent,
    RefreshCw,
    RotateCcw,
    Save,
    Search,
    Sliders,
    TableProperties,
} from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import { RateDbTablePanel } from "../_components/rate-db-table-panel"
import type {
    RateCategoryId,
    RateCategoryMeta,
    RateDbTableSummary,
    RateTuningItem,
} from "../_lib/types"

type RatesTabProps = {
    onOverrideUpdated: () => void
    onTriggerReload: () => Promise<void>
}

export function RatesTab({
    onOverrideUpdated,
    onTriggerReload,
}: RatesTabProps) {
    const [category, setCategory] = useState<"all" | RateCategoryId>("all")
    const [q, setQ] = useState("")
    const [searchInput, setSearchInput] = useState("")
    const [loading, setLoading] = useState(false)

    const [categories, setCategories] = useState<RateCategoryMeta[]>([])
    const [tuningItems, setTuningItems] = useState<RateTuningItem[]>([])
    const [dbTables, setDbTables] = useState<RateDbTableSummary[]>([])
    const [countsByCategory, setCountsByCategory] = useState<
        Record<string, number>
    >({})
    const [selectedDbTable, setSelectedDbTable] =
        useState<RateDbTableSummary | null>(null)

    const [scalarDrafts, setScalarDrafts] = useState<Record<string, string>>({})
    const [arrayDrafts, setArrayDrafts] = useState<Record<string, string[]>>({})
    const [savingKey, setSavingKey] = useState<string | null>(null)
    const [resettingGroup, setResettingGroup] = useState(false)
    const [reloadingHot, setReloadingHot] = useState(false)

    const loadRates = useCallback(async () => {
        setLoading(true)
        try {
            const params = new URLSearchParams({ category })
            if (q.trim()) {
                params.set("q", q.trim())
            }
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorRates}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(
                    data.message || "Không thể quét cấu hình tỉ lệ game"
                )
            }

            const tItems = (data.tuningItems || []) as RateTuningItem[]
            setCategories((data.categories || []) as RateCategoryMeta[])
            setTuningItems(tItems)
            setDbTables((data.dbTables || []) as RateDbTableSummary[])
            setCountsByCategory(
                (data.countsByCategory || {}) as Record<string, number>
            )

            const nextScalars: Record<string, string> = {}
            const nextArrays: Record<string, string[]> = {}
            for (const item of tItems) {
                if (item.valueType === "array" && Array.isArray(item.currentValue)) {
                    nextArrays[item.key] = item.currentValue.map(v => String(v))
                } else {
                    nextScalars[item.key] = String(item.currentValue)
                }
            }
            setScalarDrafts(nextScalars)
            setArrayDrafts(nextArrays)
        } catch (err) {
            toast.error(
                err instanceof Error ? err.message : "Lỗi tải cấu hình tỉ lệ"
            )
        } finally {
            setLoading(false)
        }
    }, [category, q])

    useEffect(() => {
        void loadRates()
    }, [loadRates])

    const handleSaveTuning = async (item: RateTuningItem) => {
        let payloadValue: number | number[]
        if (item.valueType === "array") {
            const rawArr = arrayDrafts[item.key] || []
            const parsed = rawArr.map(s => Number(s))
            if (parsed.some(n => !Number.isFinite(n))) {
                toast.error(`Giá trị mảng cho "${item.label}" không hợp lệ`)
                return
            }
            payloadValue = parsed
        } else {
            const parsed = Number(scalarDrafts[item.key])
            if (!Number.isFinite(parsed)) {
                toast.error(`Giá trị cho "${item.label}" không hợp lệ`)
                return
            }
            payloadValue = parsed
        }

        setSavingKey(item.key)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorRates),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        action: "update_tuning",
                        key: item.key,
                        value: payloadValue,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu cấu hình tỉ lệ")
            }
            toast.success(data.message || `Đã lưu ${item.label}`)
            onOverrideUpdated()
            await loadRates()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu cấu hình")
        } finally {
            setSavingKey(null)
        }
    }

    const handleResetSingle = async (item: RateTuningItem) => {
        setSavingKey(item.key)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorRates),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        action: "reset_tuning",
                        key: item.key,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể khôi phục mặc định")
            }
            toast.success(`Đã đặt lại mặc định "${item.label}"`)
            onOverrideUpdated()
            await loadRates()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi khôi phục")
        } finally {
            setSavingKey(null)
        }
    }

    const handleResetCategory = async () => {
        setResettingGroup(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorRates),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        action: "reset_tuning",
                        category,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể khôi phục nhóm")
            }
            toast.success(data.message || "Đã khôi phục mặc định nhóm hiện tại")
            onOverrideUpdated()
            await loadRates()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi khôi phục nhóm")
        } finally {
            setResettingGroup(false)
        }
    }

    const handleHotReloadClick = async () => {
        setReloadingHot(true)
        try {
            await onTriggerReload()
        } finally {
            setReloadingHot(false)
        }
    }

    if (selectedDbTable) {
        return (
            <RateDbTablePanel
                tableMeta={selectedDbTable}
                onBack={() => {
                    setSelectedDbTable(null)
                    void loadRates()
                }}
                onOverrideUpdated={onOverrideUpdated}
            />
        )
    }

    const totalAll = Object.values(countsByCategory).reduce(
        (acc, n) => acc + n,
        0
    )

    return (
        <div className="space-y-5">
            <div className="rounded-lg border bg-card p-4 space-y-4">
                <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
                    <div className="space-y-1">
                        <h2 className="flex items-center gap-2 text-lg font-semibold">
                            <Percent className="h-5 w-5 text-primary" />
                            Quản lý Tập trung Tỉ lệ &amp; Xác suất
                        </h2>
                        <p className="text-xs text-muted-foreground">
                            Tự động tổng hợp đồng bộ cả tham số Go động (
                            <code className="text-foreground">public.game_tuning</code>
                            ) và các bảng dữ liệu tỉ lệ (
                            <code className="text-foreground">data.data_tbl_*</code>
                            ). Mọi thay đổi được ghi bảo lưu vào{" "}
                            <code className="text-foreground">
                                zz_admin_panel_overrides.sql
                            </code>
                            .
                        </p>
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={loading}
                            onClick={() => void loadRates()}
                        >
                            <RefreshCw
                                className={`h-4 w-4 ${loading ? "animate-spin" : ""}`}
                            />
                            Quét lại cấu hình
                        </Button>
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={resettingGroup}
                            onClick={() => void handleResetCategory()}
                        >
                            <RotateCcw className="h-4 w-4" />
                            Đặt lại mặc định nhóm
                        </Button>
                        <Button
                            type="button"
                            size="sm"
                            disabled={reloadingHot}
                            onClick={() => void handleHotReloadClick()}
                        >
                            <Sliders className="h-4 w-4" />
                            {reloadingHot
                                ? "Đang áp dụng..."
                                : "Áp dụng ngay (Hot-Reload)"}
                        </Button>
                    </div>
                </div>

                <div className="flex items-start gap-2 rounded-md border border-blue-500/30 bg-blue-500/10 px-3 py-2 text-xs text-blue-200">
                    <Info className="mt-0.5 h-4 w-4 shrink-0 text-blue-400" />
                    <span>
                        Lưu ý: Tỉ lệ mở đồ từ các túi quà (
                        <code>data_tbl_box_items</code> /{" "}
                        <code>data_tbl_item_award</code>) đã được quản lý riêng tại{" "}
                        <strong>Tab 2. Túi quà &amp; Phần thưởng</strong> và không
                        trộn vào Tab 6 để tránh trùng lặp.
                    </span>
                </div>

                <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
                    <div className="flex flex-wrap items-center gap-1.5">
                        <Button
                            type="button"
                            size="sm"
                            variant={category === "all" ? "default" : "outline"}
                            onClick={() => setCategory("all")}
                        >
                            Tất cả ({totalAll})
                        </Button>
                        {categories.map(cat => (
                            <Button
                                key={cat.id}
                                type="button"
                                size="sm"
                                variant={
                                    category === cat.id ? "default" : "outline"
                                }
                                onClick={() => setCategory(cat.id)}
                            >
                                {cat.label} ({countsByCategory[cat.id] ?? 0})
                            </Button>
                        ))}
                    </div>

                    <form
                        className="flex items-center gap-2"
                        onSubmit={e => {
                            e.preventDefault()
                            setQ(searchInput)
                        }}
                    >
                        <div className="relative w-64">
                            <Search className="pointer-events-none absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
                            <Input
                                value={searchInput}
                                onChange={e => {
                                    setSearchInput(e.target.value)
                                    setQ(e.target.value)
                                }}
                                placeholder="Lọc theo tên, key hoặc bảng DB..."
                                className="pl-8"
                            />
                        </div>
                    </form>
                </div>
            </div>

            <div className="space-y-3">
                <div className="flex items-center justify-between">
                    <h3 className="flex items-center gap-2 text-sm font-semibold uppercase tracking-wide text-muted-foreground">
                        <Sliders className="h-4 w-4" />
                        Tham số Game Tuning động ({tuningItems.length})
                    </h3>
                </div>

                {tuningItems.length === 0 ? (
                    <div className="rounded-lg border bg-card p-6 text-center text-sm text-muted-foreground">
                        Không có tham số Game Tuning nào khớp bộ lọc.
                    </div>
                ) : (
                    <div className="grid gap-3">
                        {tuningItems.map(item => (
                            <div
                                key={item.key}
                                className="flex flex-col gap-3 rounded-lg border bg-card p-4 lg:flex-row lg:items-center lg:justify-between"
                            >
                                <div className="space-y-1 lg:max-w-[52%]">
                                    <div className="flex flex-wrap items-center gap-2">
                                        <span className="font-medium text-foreground">
                                            {item.label}
                                        </span>
                                        <Badge
                                            variant="secondary"
                                            className="text-[11px]"
                                        >
                                            Game Tuning
                                        </Badge>
                                        <Badge
                                            variant="outline"
                                            className="font-mono text-[11px]"
                                        >
                                            {item.key}
                                        </Badge>
                                        {item.isModified ? (
                                            <Badge className="bg-amber-500/20 text-amber-300 hover:bg-amber-500/20 text-[11px]">
                                                Đã tùy chỉnh
                                            </Badge>
                                        ) : null}
                                    </div>
                                    <p className="text-xs text-muted-foreground">
                                        {item.description}
                                    </p>
                                    <p className="text-[11px] text-muted-foreground">
                                        Mặc định:{" "}
                                        <span className="font-mono text-foreground">
                                            {Array.isArray(item.defaultValue)
                                                ? `[${item.defaultValue.join(", ")}]`
                                                : item.defaultValue}{" "}
                                            {item.unit}
                                        </span>{" "}
                                        | Giới hạn: {item.min}–{item.max}{" "}
                                        {item.unit}
                                    </p>
                                </div>

                                <div className="flex flex-col gap-2 sm:flex-row sm:items-center lg:justify-end">
                                    {item.valueType === "array" ? (
                                        <div className="flex flex-wrap gap-1.5">
                                            {(arrayDrafts[item.key] || []).map(
                                                (val, idx) => (
                                                    <div
                                                        key={`${item.key}-${idx}`}
                                                        className="flex flex-col items-center gap-0.5 rounded border bg-muted/40 px-1.5 py-1"
                                                    >
                                                        <span className="text-[10px] text-muted-foreground">
                                                            {item.arrayLabels?.[
                                                                idx
                                                            ] || `#${idx}`}
                                                        </span>
                                                        <Input
                                                            type="number"
                                                            min={item.min}
                                                            max={item.max}
                                                            step={item.step}
                                                            value={val}
                                                            onChange={e =>
                                                                setArrayDrafts(
                                                                    prev => {
                                                                        const cur =
                                                                            [
                                                                                ...(prev[
                                                                                    item
                                                                                        .key
                                                                                ] ||
                                                                                    []),
                                                                            ]
                                                                        cur[
                                                                            idx
                                                                        ] =
                                                                            e.target.value
                                                                        return {
                                                                            ...prev,
                                                                            [item.key]:
                                                                                cur,
                                                                        }
                                                                    }
                                                                )
                                                            }
                                                            className="h-7 w-14 px-1.5 text-center font-mono text-xs"
                                                        />
                                                    </div>
                                                )
                                            )}
                                        </div>
                                    ) : (
                                        <div className="flex items-center gap-1.5">
                                            <Input
                                                type="number"
                                                min={item.min}
                                                max={item.max}
                                                step={item.step}
                                                value={
                                                    scalarDrafts[item.key] ?? ""
                                                }
                                                onChange={e =>
                                                    setScalarDrafts(prev => ({
                                                        ...prev,
                                                        [item.key]:
                                                            e.target.value,
                                                    }))
                                                }
                                                className="h-8 w-28 font-mono text-sm"
                                            />
                                            <span className="text-xs font-medium text-muted-foreground">
                                                {item.unit}
                                            </span>
                                        </div>
                                    )}

                                    <div className="flex items-center gap-1.5">
                                        <Button
                                            type="button"
                                            size="sm"
                                            disabled={savingKey === item.key}
                                            onClick={() =>
                                                void handleSaveTuning(item)
                                            }
                                        >
                                            <Save className="h-3.5 w-3.5" />
                                            Lưu
                                        </Button>
                                        <Button
                                            type="button"
                                            size="sm"
                                            variant="outline"
                                            disabled={
                                                savingKey === item.key ||
                                                !item.isModified
                                            }
                                            onClick={() =>
                                                void handleResetSingle(item)
                                            }
                                        >
                                            <RotateCcw className="h-3.5 w-3.5" />
                                            Mặc định
                                        </Button>
                                    </div>
                                </div>
                            </div>
                        ))}
                    </div>
                )}
            </div>

            <div className="space-y-3">
                <div className="flex items-center justify-between">
                    <h3 className="flex items-center gap-2 text-sm font-semibold uppercase tracking-wide text-muted-foreground">
                        <Database className="h-4 w-4" />
                        Bảng Dữ liệu Tỉ lệ PostgreSQL ({dbTables.length} bảng)
                    </h3>
                </div>

                {dbTables.length === 0 ? (
                    <div className="rounded-lg border bg-card p-6 text-center text-sm text-muted-foreground">
                        Không có bảng DB nào khớp bộ lọc.
                    </div>
                ) : (
                    <div className="grid gap-3 md:grid-cols-2">
                        {dbTables.map(tbl => (
                            <div
                                key={tbl.table}
                                className="flex flex-col justify-between gap-3 rounded-lg border bg-card p-4"
                            >
                                <div className="space-y-1.5">
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <span className="font-medium text-foreground">
                                            {tbl.label}
                                        </span>
                                        <Badge
                                            variant="outline"
                                            className="gap-1 text-[11px]"
                                        >
                                            Bảng DB
                                        </Badge>
                                    </div>
                                    <div className="flex flex-wrap items-center gap-1.5 text-[11px]">
                                        <Badge
                                            variant="secondary"
                                            className="font-mono"
                                        >
                                            {tbl.sourceName}
                                        </Badge>
                                        <Badge variant="outline">
                                            Cột: {tbl.rateColumn} ({tbl.unit})
                                        </Badge>
                                        <Badge variant="outline">
                                            {tbl.rowCount.toLocaleString(
                                                "vi-VN"
                                            )}{" "}
                                            dòng
                                        </Badge>
                                    </div>
                                    <p className="text-xs text-muted-foreground">
                                        {tbl.description}
                                    </p>
                                </div>

                                <div className="flex justify-end">
                                    <Button
                                        type="button"
                                        size="sm"
                                        variant="secondary"
                                        onClick={() => setSelectedDbTable(tbl)}
                                    >
                                        <TableProperties className="h-4 w-4" />
                                        Mở bảng chi tiết
                                    </Button>
                                </div>
                            </div>
                        ))}
                    </div>
                )}
            </div>
        </div>
    )
}
