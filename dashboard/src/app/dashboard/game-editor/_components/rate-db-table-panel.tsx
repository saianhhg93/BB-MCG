"use client"

import { useCallback, useEffect, useState } from "react"
import { ArrowLeft, Check, Database, Save, Search, Wand2 } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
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
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import { PaginationBar } from "./pagination-bar"
import type { RateDbRowRecord, RateDbTableSummary } from "../_lib/types"

type RateDbTablePanelProps = {
    tableMeta: RateDbTableSummary
    onBack: () => void
    onOverrideUpdated: () => void
}

function formatPercentPreview(value: number, divisor?: number): string | null {
    if (!divisor || divisor <= 0 || !Number.isFinite(value)) return null
    const pct = value / divisor
    return `${pct.toLocaleString("vi-VN", { maximumFractionDigits: 2 })}%`
}

export function RateDbTablePanel({
    tableMeta,
    onBack,
    onOverrideUpdated,
}: RateDbTablePanelProps) {
    const [q, setQ] = useState("")
    const [searchInput, setSearchInput] = useState("")
    const [page, setPage] = useState(1)
    const [pageSize] = useState(20)
    const [loading, setLoading] = useState(false)
    const [rows, setRows] = useState<RateDbRowRecord[]>([])
    const [total, setTotal] = useState(0)

    const [draftValues, setDraftValues] = useState<Record<string, string>>({})
    const [savingId, setSavingId] = useState<number | null>(null)
    const [selectedIds, setSelectedIds] = useState<number[]>([])

    const [batchMode, setBatchMode] = useState<"multiply" | "add" | "set">(
        "multiply"
    )
    const [batchAmount, setBatchAmount] = useState("1.5")
    const [batchSaving, setBatchSaving] = useState(false)

    const loadRows = useCallback(async () => {
        setLoading(true)
        try {
            const params = new URLSearchParams({
                table: tableMeta.table,
                page: String(page),
                pageSize: String(pageSize),
            })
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
                throw new Error(data.message || "Không thể tải bảng tỉ lệ")
            }
            const loadedRows = (data.rows || []) as RateDbRowRecord[]
            setRows(loadedRows)
            setTotal(Number(data.total ?? 0))
            setSelectedIds([])
            const nextDrafts: Record<string, string> = {}
            for (const row of loadedRows) {
                const pk = String(row[tableMeta.pkColumn] ?? "")
                nextDrafts[pk] = String(row[tableMeta.rateColumn] ?? 0)
            }
            setDraftValues(nextDrafts)
        } catch (err) {
            toast.error(
                err instanceof Error ? err.message : "Lỗi khi tải dữ liệu bảng"
            )
        } finally {
            setLoading(false)
        }
    }, [page, pageSize, q, tableMeta.pkColumn, tableMeta.rateColumn, tableMeta.table])

    useEffect(() => {
        void loadRows()
    }, [loadRows])

    const handleSaveRow = async (row: RateDbRowRecord) => {
        const pkVal = Number(row[tableMeta.pkColumn])
        const raw = draftValues[String(pkVal)]
        const parsed = Number(raw)
        if (!Number.isFinite(parsed)) {
            toast.error("Giá trị tỉ lệ không hợp lệ")
            return
        }
        setSavingId(pkVal)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorRates),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        action: "update_db_row",
                        table: tableMeta.table,
                        id: pkVal,
                        value: parsed,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu dòng dữ liệu")
            }
            toast.success(data.message || "Đã lưu tỉ lệ")
            onOverrideUpdated()
            await loadRows()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi khi lưu")
        } finally {
            setSavingId(null)
        }
    }

    const handleBatchApply = async () => {
        const targetIds =
            selectedIds.length > 0
                ? selectedIds
                : rows
                      .map(r => Number(r[tableMeta.pkColumn]))
                      .filter(id => Number.isFinite(id) && id > 0)
        if (targetIds.length === 0) {
            toast.error("Không có dòng nào để áp dụng")
            return
        }
        const amount = Number(batchAmount)
        if (!Number.isFinite(amount)) {
            toast.error("Giá trị áp dụng hàng loạt không hợp lệ")
            return
        }
        setBatchSaving(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorRates),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        action: "batch_scale_db_table",
                        table: tableMeta.table,
                        rowIds: targetIds,
                        mode: batchMode,
                        amount,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(
                    data.message || "Không thể cập nhật hàng loạt"
                )
            }
            toast.success(
                data.message || `Đã cập nhật ${data.updatedCount ?? 0} dòng`
            )
            onOverrideUpdated()
            await loadRows()
        } catch (err) {
            toast.error(
                err instanceof Error ? err.message : "Lỗi cập nhật hàng loạt"
            )
        } finally {
            setBatchSaving(false)
        }
    }

    const extraCols = tableMeta.displayColumns.filter(
        c => c !== tableMeta.pkColumn && c !== tableMeta.rateColumn
    )
    const allRowIds = rows
        .map(r => Number(r[tableMeta.pkColumn]))
        .filter(id => Number.isFinite(id) && id > 0)
    const allSelected =
        allRowIds.length > 0 && allRowIds.every(id => selectedIds.includes(id))

    return (
        <div className="space-y-4 rounded-lg border bg-card p-4">
            <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
                <div className="space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            onClick={onBack}
                        >
                            <ArrowLeft className="h-4 w-4" />
                            Quay lại danh sách
                        </Button>
                        <h3 className="text-lg font-semibold">
                            {tableMeta.label}
                        </h3>
                        <Badge variant="secondary" className="gap-1 font-mono text-xs">
                            <Database className="h-3 w-3" />
                            {tableMeta.sourceName}
                        </Badge>
                        <Badge variant="outline" className="text-xs">
                            Cột: {tableMeta.rateColumn} ({tableMeta.unit})
                        </Badge>
                    </div>
                    <p className="text-xs text-muted-foreground">
                        {tableMeta.description} Phạm vi hợp lệ: {tableMeta.min} –{" "}
                        {tableMeta.max.toLocaleString("vi-VN")} {tableMeta.unit}.
                    </p>
                </div>

                <form
                    className="flex items-center gap-2"
                    onSubmit={e => {
                        e.preventDefault()
                        setPage(1)
                        setQ(searchInput)
                    }}
                >
                    <div className="relative w-64">
                        <Search className="pointer-events-none absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
                        <Input
                            value={searchInput}
                            onChange={e => setSearchInput(e.target.value)}
                            placeholder="Tìm theo ID, tên vật phẩm, quái..."
                            className="pl-8"
                        />
                    </div>
                    <Button type="submit" variant="secondary" size="sm">
                        Tìm
                    </Button>
                </form>
            </div>

            <div className="flex flex-wrap items-center gap-2 rounded-md border bg-muted/30 p-3 text-xs">
                <span className="flex items-center gap-1 font-medium">
                    <Wand2 className="h-3.5 w-3.5 text-amber-500" />
                    Chỉnh nhanh hàng loạt (
                    {selectedIds.length > 0
                        ? `${selectedIds.length} dòng đã chọn`
                        : `cả ${rows.length} dòng trang này`}
                    ):
                </span>
                <Select
                    value={batchMode}
                    onValueChange={v =>
                        setBatchMode(v as "multiply" | "add" | "set")
                    }
                >
                    <SelectTrigger className="h-8 w-40">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                        <SelectItem value="multiply">Nhân hệ số (x)</SelectItem>
                        <SelectItem value="add">Cộng thêm (+)</SelectItem>
                        <SelectItem value="set">Đặt cố định (=)</SelectItem>
                    </SelectContent>
                </Select>
                <Input
                    type="number"
                    step="any"
                    value={batchAmount}
                    onChange={e => setBatchAmount(e.target.value)}
                    className="h-8 w-28"
                />
                <Button
                    type="button"
                    size="sm"
                    variant="secondary"
                    disabled={batchSaving || rows.length === 0}
                    onClick={() => void handleBatchApply()}
                >
                    <Check className="h-3.5 w-3.5" />
                    {batchSaving ? "Đang áp dụng..." : "Áp dụng hàng loạt"}
                </Button>
            </div>

            <div className="overflow-x-auto rounded-md border">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-10">
                                <input
                                    type="checkbox"
                                    className="h-4 w-4 cursor-pointer rounded border-border accent-primary"
                                    checked={allSelected}
                                    onChange={e =>
                                        setSelectedIds(
                                            e.target.checked ? allRowIds : []
                                        )
                                    }
                                    aria-label="Chọn tất cả"
                                />
                            </TableHead>
                            <TableHead className="w-20">
                                {tableMeta.pkColumn.toUpperCase()}
                            </TableHead>
                            {rows.some(r => r._creatureName || r._itemName) ? (
                                <TableHead>Đối tượng liên kết</TableHead>
                            ) : null}
                            {extraCols.map(col => (
                                <TableHead key={col}>{col}</TableHead>
                            ))}
                            <TableHead className="w-56">
                                Giá trị ({tableMeta.rateColumn})
                            </TableHead>
                            <TableHead className="w-28 text-right">
                                Thao tác
                            </TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell
                                    colSpan={extraCols.length + 5}
                                    className="py-8 text-center text-sm text-muted-foreground"
                                >
                                    Đang tải dữ liệu bảng {tableMeta.table}...
                                </TableCell>
                            </TableRow>
                        ) : rows.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={extraCols.length + 5}
                                    className="py-8 text-center text-sm text-muted-foreground"
                                >
                                    Không tìm thấy bản ghi phù hợp.
                                </TableCell>
                            </TableRow>
                        ) : (
                            rows.map(row => {
                                const pkVal = Number(row[tableMeta.pkColumn])
                                const pkKey = String(pkVal)
                                const draftVal = draftValues[pkKey] ?? ""
                                const pctText = formatPercentPreview(
                                    Number(draftVal),
                                    tableMeta.percentDivisor
                                )
                                const isChecked = selectedIds.includes(pkVal)
                                const hasLinked = rows.some(
                                    r => r._creatureName || r._itemName
                                )

                                return (
                                    <TableRow key={pkKey}>
                                        <TableCell>
                                            <input
                                                type="checkbox"
                                                className="h-4 w-4 cursor-pointer rounded border-border accent-primary"
                                                checked={isChecked}
                                                onChange={e =>
                                                    setSelectedIds(prev =>
                                                        e.target.checked
                                                            ? [...prev, pkVal]
                                                            : prev.filter(
                                                                  id =>
                                                                      id !==
                                                                      pkVal
                                                              )
                                                    )
                                                }
                                                aria-label={`Chọn dòng ${pkKey}`}
                                            />
                                        </TableCell>
                                        <TableCell className="font-mono text-xs">
                                            #{pkVal}
                                        </TableCell>
                                        {hasLinked ? (
                                            <TableCell className="text-xs">
                                                <div className="space-y-0.5">
                                                    {row._itemName ? (
                                                        <div className="font-medium text-foreground">
                                                            VP: {row._itemName}
                                                        </div>
                                                    ) : null}
                                                    {row._creatureName ? (
                                                        <div className="text-muted-foreground">
                                                            Quái/Boss:{" "}
                                                            {row._creatureName}
                                                        </div>
                                                    ) : null}
                                                </div>
                                            </TableCell>
                                        ) : null}
                                        {extraCols.map(col => (
                                            <TableCell
                                                key={col}
                                                className="max-w-[180px] truncate text-xs text-muted-foreground"
                                                title={String(row[col] ?? "")}
                                            >
                                                {String(row[col] ?? "—")}
                                            </TableCell>
                                        ))}
                                        <TableCell>
                                            <div className="flex items-center gap-2">
                                                <Input
                                                    type="number"
                                                    min={tableMeta.min}
                                                    max={tableMeta.max}
                                                    step={tableMeta.step}
                                                    value={draftVal}
                                                    onChange={e =>
                                                        setDraftValues(prev => ({
                                                            ...prev,
                                                            [pkKey]:
                                                                e.target.value,
                                                        }))
                                                    }
                                                    className="h-8 w-28 font-mono text-xs"
                                                />
                                                <span className="text-xs text-muted-foreground">
                                                    {pctText || tableMeta.unit}
                                                </span>
                                            </div>
                                        </TableCell>
                                        <TableCell className="text-right">
                                            <Button
                                                type="button"
                                                size="sm"
                                                disabled={savingId === pkVal}
                                                onClick={() =>
                                                    void handleSaveRow(row)
                                                }
                                            >
                                                <Save className="h-3.5 w-3.5" />
                                                Lưu
                                            </Button>
                                        </TableCell>
                                    </TableRow>
                                )
                            })
                        )}
                    </TableBody>
                </Table>
            </div>

            <PaginationBar
                page={page}
                pageSize={pageSize}
                total={total}
                onPageChange={setPage}
            />
        </div>
    )
}
