"use client"

import { useCallback, useEffect, useState } from "react"
import { Pencil, Plus, Search, Trash2 } from "lucide-react"
import { toast } from "sonner"

import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    Dialog,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@/components/ui/dialog"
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
import { Textarea } from "@/components/ui/textarea"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import { ItemIconThumb } from "../_components/asset-media-picker"
import { EntityCombobox, type ComboboxOption } from "../_components/entity-combobox"
import { PaginationBar } from "../_components/pagination-bar"
import { BUFF_PROP_LABELS } from "../_lib/constants"
import type { TitleRecord } from "../_lib/types"

type TitlesTabProps = {
    onOverrideUpdated: () => void
}

function parseTitleBanner(a: string | null | undefined, name: string | null | undefined) {
    const parts = String(a || "0xff3737|◆|◆").split("|")
    const rawColor = (parts[0] || "0xff3737").trim()
    const hexColor = /^0x[0-9a-f]{6}$/i.test(rawColor)
        ? `#${rawColor.slice(2)}`
        : /^#[0-9a-f]{6}$/i.test(rawColor)
          ? rawColor
          : "#ff3737"
    const left = parts[1] ?? ""
    const right = parts[2] ?? ""
    return {
        hexColor,
        left,
        right,
        displayText: `${left}${name || "Tên Danh Hiệu"}${right}`,
    }
}

function summarizeTitleBuff(row: TitleRecord): string {
    const b = row.buff
    if (!b) return "—"
    const parts: string[] = []
    for (const [p, v] of [
        [b.prop1, b.prop_num1],
        [b.prop2, b.prop_num2],
        [b.prop3, b.prop_num3],
        [b.prop4, b.prop_num4],
    ]) {
        if (Number(p) > 0 && Number(v) !== 0) {
            parts.push(`P${p}:+${v}`)
        }
    }
    return parts.length > 0 ? parts.join(", ") : `Buff #${b.id}`
}

const FRAME_PRESETS = [
    { label: "◆ ◆", left: "◆", right: "◆" },
    { label: "★ ★", left: "★", right: "★" },
    { label: "【 】", left: "【", right: "】" },
    { label: "〖 〗", left: "〖", right: "〗" },
    { label: "≮ ≯", left: "≮", right: "≯" },
    { label: "Không khung", left: "", right: "" },
]

export function TitlesTab({ onOverrideUpdated }: TitlesTabProps) {
    const [q, setQ] = useState("")
    const [searchInput, setSearchInput] = useState("")
    const [page, setPage] = useState(1)
    const [pageSize] = useState(20)
    const [loading, setLoading] = useState(false)
    const [titles, setTitles] = useState<TitleRecord[]>([])
    const [total, setTotal] = useState(0)

    const [dialogOpen, setDialogOpen] = useState(false)
    const [editing, setEditing] = useState<TitleRecord | null>(null)
    const [form, setForm] = useState<Record<string, string>>({})
    const [buffForm, setBuffForm] = useState<Record<string, string>>({})
    const [saving, setSaving] = useState(false)

    const [deleteTarget, setDeleteTarget] = useState<TitleRecord | null>(null)
    const [deleting, setDeleting] = useState(false)

    const loadTitles = useCallback(async () => {
        setLoading(true)
        try {
            const params = new URLSearchParams({
                page: String(page),
                pageSize: String(pageSize),
            })
            if (q) params.set("q", q)
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorTitles}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải danh sách danh hiệu")
            }
            setTitles((data.items || []) as TitleRecord[])
            setTotal(data.total || 0)
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi tải danh hiệu")
        } finally {
            setLoading(false)
        }
    }, [page, pageSize, q])

    useEffect(() => {
        void loadTitles()
    }, [loadTitles])

    const searchBuffs = useCallback(
        async (query: string): Promise<ComboboxOption[]> => {
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorSkills}?buffSearch=${encodeURIComponent(query)}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) return []
            return ((data.buffs || []) as Array<{
                id: number
                name: string | null
            }>).map(b => ({
                id: b.id,
                label: b.name || `Buff #${b.id}`,
            }))
        },
        []
    )

    const openCreate = () => {
        setEditing(null)
        setForm({
            id: "",
            n: "",
            i: "",
            a: "0xff3737|◆|◆",
            b: "0",
            buff_id: "",
            k: "1",
            l: "1",
            s: "-1",
            t: "0",
        })
        setBuffForm({
            prop1: "0",
            prop_num1: "0",
            prop2: "0",
            prop_num2: "0",
            prop3: "0",
            prop_num3: "0",
            prop4: "0",
            prop_num4: "0",
            effect_time: "0",
            percent_flag: "0",
        })
        setDialogOpen(true)
    }

    const openEdit = (row: TitleRecord) => {
        setEditing(row)
        setForm({
            n: row.n || "",
            i: row.i || "",
            a: row.a || "0xff3737|◆|◆",
            b: String(row.b ?? 0),
            buff_id:
                row.buff_id === null || row.buff_id === undefined
                    ? ""
                    : String(row.buff_id),
            k: String(row.k ?? 1),
            l: String(row.l ?? 1),
            s: String(row.s ?? -1),
            t: String(row.t ?? 0),
        })
        const b = row.buff
        setBuffForm({
            prop1: String(b?.prop1 ?? 0),
            prop_num1: String(b?.prop_num1 ?? 0),
            prop2: String(b?.prop2 ?? 0),
            prop_num2: String(b?.prop_num2 ?? 0),
            prop3: String(b?.prop3 ?? 0),
            prop_num3: String(b?.prop_num3 ?? 0),
            prop4: String(b?.prop4 ?? 0),
            prop_num4: String(b?.prop_num4 ?? 0),
            effect_time: String(b?.effect_time ?? 0),
            percent_flag: String(b?.percent_flag ?? 0),
        })
        setDialogOpen(true)
    }

    const handleSave = async () => {
        setSaving(true)
        try {
            const effectiveBuffId = Number(form.buff_id || form.b || 0)
            const payload: Record<string, unknown> = {
                n: form.n,
                i: form.i,
                a: form.a,
                b: Number(form.b || 0),
                buff_id: form.buff_id ? Number(form.buff_id) : null,
                k: Number(form.k || 1),
                l: Number(form.l || 1),
                s: Number(form.s ?? -1),
                t: Number(form.t || 0),
            }

            if (editing) {
                payload.id = editing.id
                if (effectiveBuffId > 0) {
                    payload.buffProps = {
                        prop1: Number(buffForm.prop1 || 0),
                        prop_num1: Number(buffForm.prop_num1 || 0),
                        prop2: Number(buffForm.prop2 || 0),
                        prop_num2: Number(buffForm.prop_num2 || 0),
                        prop3: Number(buffForm.prop3 || 0),
                        prop_num3: Number(buffForm.prop_num3 || 0),
                        prop4: Number(buffForm.prop4 || 0),
                        prop_num4: Number(buffForm.prop_num4 || 0),
                        effect_time: Number(buffForm.effect_time || 0),
                        percent_flag: Number(buffForm.percent_flag || 0),
                    }
                }
            } else if (form.id && Number(form.id) > 0) {
                payload.id = Number(form.id)
            }

            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorTitles),
                {
                    method: editing ? "PATCH" : "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify(payload),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu danh hiệu")
            }
            toast.success(data.message || "Đã lưu danh hiệu")
            setDialogOpen(false)
            setEditing(null)
            onOverrideUpdated()
            void loadTitles()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu danh hiệu")
        } finally {
            setSaving(false)
        }
    }

    const handleDelete = async () => {
        if (!deleteTarget) return
        setDeleting(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorTitles),
                {
                    method: "DELETE",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ id: deleteTarget.id }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể xóa danh hiệu")
            }
            toast.success(data.message || "Đã xóa và lưu vào Backup")
            setDeleteTarget(null)
            onOverrideUpdated()
            void loadTitles()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi xóa danh hiệu")
        } finally {
            setDeleting(false)
        }
    }

    const preview = parseTitleBanner(form.a, form.n)

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center gap-2 rounded-lg border bg-card p-4">
                <div className="relative min-w-[260px] flex-1">
                    <Search className="pointer-events-none absolute top-2.5 left-2.5 h-4 w-4 text-muted-foreground" />
                    <Input
                        value={searchInput}
                        onChange={e => setSearchInput(e.target.value)}
                        onKeyDown={e => {
                            if (e.key === "Enter") {
                                setPage(1)
                                setQ(searchInput.trim())
                            }
                        }}
                        placeholder="Tìm theo ID, Tên danh hiệu hoặc Mô tả điều kiện..."
                        className="pl-8"
                    />
                </div>
                <Button
                    type="button"
                    onClick={() => {
                        setPage(1)
                        setQ(searchInput.trim())
                    }}
                >
                    Tìm kiếm
                </Button>
                <Button type="button" variant="secondary" onClick={openCreate}>
                    <Plus className="h-4 w-4" />
                    Thêm danh hiệu mới
                </Button>
            </div>

            <div className="rounded-lg border bg-card">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-20">ID</TableHead>
                            <TableHead>Xem trước Danh hiệu</TableHead>
                            <TableHead>Điều kiện / Mô tả (i)</TableHead>
                            <TableHead className="w-48">Chỉ số Buff</TableHead>
                            <TableHead className="w-36 text-right">Thao tác</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell
                                    colSpan={5}
                                    className="py-8 text-center text-muted-foreground"
                                >
                                    Đang tải danh sách danh hiệu...
                                </TableCell>
                            </TableRow>
                        ) : titles.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={5}
                                    className="py-8 text-center text-muted-foreground"
                                >
                                    Không tìm thấy danh hiệu nào
                                </TableCell>
                            </TableRow>
                        ) : (
                            titles.map(t => {
                                const banner = parseTitleBanner(t.a, t.n)
                                return (
                                    <TableRow key={t.id}>
                                        <TableCell className="font-mono text-xs">
                                            #{t.id}
                                        </TableCell>
                                        <TableCell>
                                            <div className="flex items-center gap-2">
                                                {t.buff?.icon_code ? (
                                                    <ItemIconThumb
                                                        iconCode={
                                                            t.buff.icon_code
                                                        }
                                                        size={28}
                                                    />
                                                ) : null}
                                                <span
                                                    style={{
                                                        color: banner.hexColor,
                                                        textShadow:
                                                            "0 1px 2px rgba(0,0,0,0.65)",
                                                    }}
                                                    className="rounded bg-slate-900/90 px-2.5 py-0.5 text-sm font-semibold"
                                                >
                                                    {banner.displayText}
                                                </span>
                                            </div>
                                        </TableCell>
                                        <TableCell className="max-w-md text-xs text-muted-foreground">
                                            {t.i || "—"}
                                        </TableCell>
                                        <TableCell className="text-xs">
                                            <Badge variant="outline">
                                                {summarizeTitleBuff(t)}
                                            </Badge>
                                        </TableCell>
                                        <TableCell className="text-right">
                                            <div className="flex justify-end gap-1">
                                                <Button
                                                    type="button"
                                                    size="sm"
                                                    variant="outline"
                                                    onClick={() => openEdit(t)}
                                                >
                                                    <Pencil className="h-3.5 w-3.5" />
                                                    Sửa
                                                </Button>
                                                <Button
                                                    type="button"
                                                    size="sm"
                                                    variant="destructive"
                                                    onClick={() =>
                                                        setDeleteTarget(t)
                                                    }
                                                >
                                                    <Trash2 className="h-3.5 w-3.5" />
                                                </Button>
                                            </div>
                                        </TableCell>
                                    </TableRow>
                                )
                            })
                        )}
                    </TableBody>
                </Table>
                <div className="border-t px-4 pb-3">
                    <PaginationBar
                        page={page}
                        pageSize={pageSize}
                        total={total}
                        onPageChange={setPage}
                    />
                </div>
            </div>

            <Dialog
                open={dialogOpen}
                onOpenChange={open => {
                    setDialogOpen(open)
                    if (!open) setEditing(null)
                }}
            >
                <DialogContent className="max-h-[90vh] max-w-3xl overflow-y-auto">
                    <DialogHeader>
                        <DialogTitle>
                            {editing
                                ? `Chỉnh sửa Danh hiệu #${editing.id}`
                                : "Thêm mới Danh hiệu"}
                        </DialogTitle>
                    </DialogHeader>

                    <div className="flex items-center justify-center rounded-lg border bg-slate-950 p-4">
                        <span
                            style={{
                                color: preview.hexColor,
                                textShadow: `0 0 10px ${preview.hexColor}66`,
                            }}
                            className="text-lg font-bold tracking-wide"
                        >
                            {preview.displayText}
                        </span>
                    </div>

                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                        {!editing ? (
                            <div className="space-y-1 sm:col-span-2">
                                <Label>ID Danh hiệu (để trống = tự tăng)</Label>
                                <Input
                                    type="number"
                                    value={form.id ?? ""}
                                    onChange={e =>
                                        setForm(p => ({
                                            ...p,
                                            id: e.target.value,
                                        }))
                                    }
                                    placeholder="Tự động cấp max(id)+1"
                                />
                            </div>
                        ) : null}

                        <div className="space-y-1 sm:col-span-2">
                            <Label>Tên danh hiệu (n)</Label>
                            <Input
                                value={form.n ?? ""}
                                onChange={e =>
                                    setForm(p => ({ ...p, n: e.target.value }))
                                }
                            />
                        </div>
                        <div className="space-y-1 sm:col-span-2">
                            <Label>Mô tả điều kiện (i)</Label>
                            <Textarea
                                rows={2}
                                value={form.i ?? ""}
                                onChange={e =>
                                    setForm(p => ({ ...p, i: e.target.value }))
                                }
                            />
                        </div>
                        <div className="space-y-1 sm:col-span-2">
                            <Label>Màu sắc & Khung ký hiệu (a)</Label>
                            <div className="flex flex-wrap items-center gap-2">
                                <input
                                    type="color"
                                    value={preview.hexColor}
                                    onChange={e => {
                                        const hex = `0x${e.target.value.slice(1)}`
                                        setForm(p => ({
                                            ...p,
                                            a: `${hex}|${preview.left}|${preview.right}`,
                                        }))
                                    }}
                                    className="h-9 w-12 cursor-pointer rounded border bg-background p-0.5"
                                />
                                <Input
                                    value={form.a ?? ""}
                                    onChange={e =>
                                        setForm(p => ({
                                            ...p,
                                            a: e.target.value,
                                        }))
                                    }
                                    className="flex-1 font-mono text-xs"
                                />
                                {FRAME_PRESETS.map(preset => (
                                    <Button
                                        key={preset.label}
                                        type="button"
                                        size="sm"
                                        variant="outline"
                                        onClick={() =>
                                            setForm(p => ({
                                                ...p,
                                                a: `0x${preview.hexColor.slice(1)}|${preset.left}|${preset.right}`,
                                            }))
                                        }
                                    >
                                        {preset.label}
                                    </Button>
                                ))}
                            </div>
                        </div>
                        <div className="space-y-1">
                            <Label>Thời hạn / Nhóm (t)</Label>
                            <Input
                                type="number"
                                value={form.t ?? "0"}
                                onChange={e =>
                                    setForm(p => ({ ...p, t: e.target.value }))
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Trạng thái đặc biệt (s: -1 thường, 1 đặc biệt)</Label>
                            <Input
                                type="number"
                                value={form.s ?? "-1"}
                                onChange={e =>
                                    setForm(p => ({ ...p, s: e.target.value }))
                                }
                            />
                        </div>
                        <div className="space-y-1 sm:col-span-2">
                            <Label>ID Buff (b / buff_id)</Label>
                            <EntityCombobox
                                placeholder="Tìm Buff chỉ số..."
                                selectedLabel={
                                    Number(form.buff_id || form.b || 0) > 0
                                        ? `Buff #${form.buff_id || form.b}`
                                        : "Không gắn Buff"
                                }
                                onSearch={searchBuffs}
                                onSelect={opt =>
                                    setForm(p => ({
                                        ...p,
                                        b: String(opt.id),
                                        buff_id: String(opt.id),
                                    }))
                                }
                            />
                            <div className="mt-1 grid grid-cols-2 gap-2">
                                <Input
                                    type="number"
                                    value={form.b ?? "0"}
                                    onChange={e =>
                                        setForm(p => ({ ...p, b: e.target.value }))
                                    }
                                    placeholder="b"
                                />
                                <Input
                                    type="number"
                                    value={form.buff_id ?? ""}
                                    onChange={e =>
                                        setForm(p => ({
                                            ...p,
                                            buff_id: e.target.value,
                                        }))
                                    }
                                    placeholder="buff_id (tùy chọn)"
                                />
                            </div>
                        </div>
                    </div>

                    {editing && Number(form.buff_id || form.b || 0) > 0 ? (
                        <div className="space-y-3 rounded-md border bg-muted/20 p-3">
                            <div className="text-xs font-semibold uppercase text-muted-foreground">
                                Chỉ số cộng thêm của Buff #{form.buff_id || form.b} (prop1..prop4)
                            </div>
                            {[1, 2, 3, 4].map(idx => {
                                const pKey = `prop${idx}`
                                const nKey = `prop_num${idx}`
                                return (
                                    <div
                                        key={idx}
                                        className="grid grid-cols-1 gap-2 sm:grid-cols-3"
                                    >
                                        <div className="sm:col-span-2">
                                            <Select
                                                value={buffForm[pKey] ?? "0"}
                                                onValueChange={v =>
                                                    setBuffForm(prev => ({
                                                        ...prev,
                                                        [pKey]: v,
                                                    }))
                                                }
                                            >
                                                <SelectTrigger>
                                                    <SelectValue />
                                                </SelectTrigger>
                                                <SelectContent>
                                                    {Object.entries(
                                                        BUFF_PROP_LABELS
                                                    ).map(([k, label]) => (
                                                        <SelectItem
                                                            key={k}
                                                            value={k}
                                                        >
                                                            {label}
                                                        </SelectItem>
                                                    ))}
                                                </SelectContent>
                                            </Select>
                                        </div>
                                        <Input
                                            type="number"
                                            value={buffForm[nKey] ?? "0"}
                                            onChange={e =>
                                                setBuffForm(prev => ({
                                                    ...prev,
                                                    [nKey]: e.target.value,
                                                }))
                                            }
                                            placeholder={`Giá trị #${idx}`}
                                        />
                                    </div>
                                )
                            })}
                        </div>
                    ) : null}

                    <DialogFooter>
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => setDialogOpen(false)}
                        >
                            Hủy
                        </Button>
                        <Button
                            type="button"
                            disabled={saving}
                            onClick={() => void handleSave()}
                        >
                            {saving
                                ? "Đang lưu..."
                                : editing
                                  ? "Lưu danh hiệu"
                                  : "Tạo mới"}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <AlertDialog
                open={Boolean(deleteTarget)}
                onOpenChange={open => {
                    if (!open) setDeleteTarget(null)
                }}
            >
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>
                            Xác nhận xóa & đưa vào Backup?
                        </AlertDialogTitle>
                        <AlertDialogDescription>
                            Danh hiệu #{deleteTarget?.id} —{" "}
                            <strong>{deleteTarget?.n}</strong> sẽ bị xóa khỏi
                            bảng dữ liệu và được sao lưu tự động vào{" "}
                            <code>supabase/seeds/backups/</code>.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Hủy</AlertDialogCancel>
                        <AlertDialogAction
                            disabled={deleting}
                            onClick={e => {
                                e.preventDefault()
                                void handleDelete()
                            }}
                        >
                            {deleting ? "Đang xóa..." : "Xóa & Sao lưu"}
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </div>
    )
}
