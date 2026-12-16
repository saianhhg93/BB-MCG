"use client"

import { useCallback, useEffect, useState } from "react"
import { ArrowRightLeft, PackageOpen, Pencil, Plus, Search, Trash2 } from "lucide-react"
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
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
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

import {
    AssetMediaPicker,
    ItemIconThumb,
} from "../_components/asset-media-picker"
import { BoxAwardsPanel } from "../_components/box-awards-panel"
import { ClassPicker } from "../_components/class-picker"
import { EffectSelector } from "../_components/effect-selector"
import { PaginationBar } from "../_components/pagination-bar"
import {
    COLOR_BADGE_CLASSES,
    COLOR_QUALITY_LABELS,
    ITEM_GROUP_OPTIONS,
    ITEM_TRANSFER_TARGETS,
    formatColorLabel,
    formatReqClassNames,
} from "../_lib/constants"
import type { GameItemRecord, ItemSourceType } from "../_lib/types"

type ItemsTabProps = {
    onOverrideUpdated: () => void
}

export function ItemsTab({ onOverrideUpdated }: ItemsTabProps) {
    const [q, setQ] = useState("")
    const [searchInput, setSearchInput] = useState("")
    const [group, setGroup] = useState("all")
    const [page, setPage] = useState(1)
    const [pageSize] = useState(20)
    const [loading, setLoading] = useState(false)
    const [items, setItems] = useState<GameItemRecord[]>([])
    const [total, setTotal] = useState(0)
    const [source, setSource] = useState<ItemSourceType>("item")

    const [dialogOpen, setDialogOpen] = useState(false)
    const [editing, setEditing] = useState<GameItemRecord | null>(null)
    const [editSource, setEditSource] = useState<ItemSourceType>("item")
    const [form, setForm] = useState<Record<string, string>>({})
    const [saving, setSaving] = useState(false)
    const [showBoxAwards, setShowBoxAwards] = useState(false)

    const [deleteTarget, setDeleteTarget] = useState<GameItemRecord | null>(null)
    const [deleting, setDeleting] = useState(false)

    const loadItems = useCallback(async () => {
        setLoading(true)
        try {
            const params = new URLSearchParams({
                page: String(page),
                pageSize: String(pageSize),
                group,
            })
            if (q) params.set("q", q)
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorItems}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải danh sách vật phẩm")
            }
            setItems(data.items || [])
            setTotal(data.total || 0)
            setSource(data.source === "equipment" ? "equipment" : "item")
        } catch (err) {
            toast.error(
                err instanceof Error ? err.message : "Lỗi tải danh sách vật phẩm"
            )
        } finally {
            setLoading(false)
        }
    }, [page, pageSize, group, q])

    useEffect(() => {
        void loadItems()
    }, [loadItems])

    const openCreate = () => {
        setEditing(null)
        setEditSource(group === "equipment" ? "equipment" : "item")
        setShowBoxAwards(false)
        setForm({
            id: "",
            name: "",
            description: "",
            color: "0",
            req_level: "1",
            req_class: "",
            price: "100",
            gold: "0",
            bind_type: "0",
            t: "-1",
            type: group === "equipment" ? "100" : "500",
            kind: group === "equipment" ? "1" : "5",
            use_type: "0",
            prop_type: "0",
            propl_num: "0",
            i1: "0",
            i2: "0",
            i3: "0",
            n1: "0",
            n2: "0",
            n3: "0",
            stack_max: "99",
            tradable: "1",
            icon_code: "0",
            res_code: "0",
            bright_code: "0",
            endure_max: "100",
            hole_num: "0",
            main_prop1: "0",
            main_prop_num1: "0",
            main_prop2: "0",
            main_prop_num2: "0",
            prop1: "0",
            prop_num1: "0",
            prop2: "0",
            prop_num2: "0",
        })
        setDialogOpen(true)
    }

    const openEdit = (row: GameItemRecord) => {
        setEditing(row)
        setEditSource(source)
        const isBoxItem =
            source === "item" &&
            (group === "box" ||
                Number(row.use_type) === 1 ||
                [508, 550, 551, 552].includes(Number(row.type)))
        setShowBoxAwards(isBoxItem)
        const nextForm: Record<string, string> = {}
        for (const [k, v] of Object.entries(row)) {
            nextForm[k] = v === null || v === undefined ? "" : String(v)
        }
        setForm(nextForm)
        setDialogOpen(true)
    }

    const handleSave = async () => {
        setSaving(true)
        try {
            const payload: Record<string, unknown> = {
                source: editSource,
                name: form.name ?? "",
                description: form.description ?? "",
                color: Number(form.color || 0),
                req_level: Number(form.req_level || 0),
                req_class: form.req_class ?? "",
                price: Number(form.price || 0),
                gold: Number(form.gold || 0),
                bind_type: Number(form.bind_type || 0),
                icon_code: Number(form.icon_code || 0),
                res_code: Number(form.res_code || 0),
            }

            if (editing) {
                payload.id = editing.id
            } else if (form.id && Number(form.id) > 0) {
                payload.id = Number(form.id)
            }

            if (editSource === "item") {
                Object.assign(payload, {
                    t: Number(form.t ?? -1),
                    type: Number(form.type || 500),
                    kind: Number(form.kind || 5),
                    use_type: Number(form.use_type || 0),
                    prop_type: Number(form.prop_type || 0),
                    propl_num: Number(form.propl_num || 0),
                    i1: Number(form.i1 || 0),
                    i2: Number(form.i2 || 0),
                    i3: Number(form.i3 || 0),
                    n1: Number(form.n1 || 0),
                    n2: Number(form.n2 || 0),
                    n3: Number(form.n3 || 0),
                    stack_max: Number(form.stack_max || 1),
                    tradable: Number(form.tradable || 0),
                })
            } else {
                Object.assign(payload, {
                    bright_code: Number(form.bright_code || 0),
                    endure_max: Number(form.endure_max || 0),
                    hole_num: Number(form.hole_num || 0),
                    main_prop1: Number(form.main_prop1 || 0),
                    main_prop_num1: Number(form.main_prop_num1 || 0),
                    main_prop2: Number(form.main_prop2 || 0),
                    main_prop_num2: Number(form.main_prop_num2 || 0),
                    prop1: Number(form.prop1 || 0),
                    prop_num1: Number(form.prop_num1 || 0),
                    prop2: Number(form.prop2 || 0),
                    prop_num2: Number(form.prop_num2 || 0),
                })
            }

            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorItems),
                {
                    method: editing ? "PATCH" : "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify(payload),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu vật phẩm")
            }

            toast.success(data.message || "Đã lưu vật phẩm")
            setDialogOpen(false)
            setEditing(null)
            onOverrideUpdated()
            void loadItems()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu vật phẩm")
        } finally {
            setSaving(false)
        }
    }

    const handleDelete = async () => {
        if (!deleteTarget) return
        setDeleting(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorItems),
                {
                    method: "DELETE",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ id: deleteTarget.id, source }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể xóa vật phẩm")
            }
            toast.success(data.message || "Đã xóa và lưu vào Backup")
            setDeleteTarget(null)
            onOverrideUpdated()
            void loadItems()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi xóa vật phẩm")
        } finally {
            setDeleting(false)
        }
    }

    const handleTransferGroup = async (
        row: GameItemRecord,
        target: (typeof ITEM_TRANSFER_TARGETS)[number]
    ) => {
        try {
            const payload: Record<string, unknown> = {
                id: row.id,
                source: "item",
                kind: target.kind,
                type: target.type,
            }
            if ("use_type" in target && target.use_type !== undefined) {
                payload.use_type = target.use_type
            }
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorItems),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify(payload),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể chuyển nhóm")
            }
            toast.success(
                `Đã chuyển #${row.id} (${row.name}) sang nhóm "${target.label}"`
            )
            onOverrideUpdated()
            void loadItems()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi chuyển nhóm")
        }
    }

    const setField = (key: string, val: string) =>
        setForm(prev => ({ ...prev, [key]: val }))

    return (
        <div className="space-y-4">
            <div className="flex flex-col gap-3 rounded-lg border bg-card p-4">
                <div className="flex flex-wrap items-center gap-2">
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
                            placeholder="Tìm theo ID, Tên vật phẩm hoặc Loại (type)..."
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
                    {q ? (
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => {
                                setSearchInput("")
                                setQ("")
                                setPage(1)
                            }}
                        >
                            Xóa lọc
                        </Button>
                    ) : null}
                    <Button type="button" variant="secondary" onClick={openCreate}>
                        <Plus className="h-4 w-4" />
                        Thêm mới {group === "equipment" ? "Trang bị" : "Vật phẩm"}
                    </Button>
                </div>

                <div className="flex flex-wrap gap-1.5">
                    {ITEM_GROUP_OPTIONS.map(opt => (
                        <Button
                            key={opt.value}
                            type="button"
                            size="sm"
                            variant={group === opt.value ? "default" : "outline"}
                            onClick={() => {
                                setGroup(opt.value)
                                setPage(1)
                            }}
                        >
                            {opt.label}
                        </Button>
                    ))}
                </div>
            </div>

            <div className="rounded-lg border bg-card">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-14">Ảnh</TableHead>
                            <TableHead className="w-20">ID</TableHead>
                            <TableHead>Tên vật phẩm</TableHead>
                            <TableHead className="w-28">Phẩm chất</TableHead>
                            <TableHead className="w-28">Loại / Kind</TableHead>
                            <TableHead className="w-20">Cấp YC</TableHead>
                            <TableHead className="w-28">Giá Bạc / Vàng</TableHead>
                            <TableHead className="w-36 text-right">Thao tác</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell
                                    colSpan={8}
                                    className="py-8 text-center text-muted-foreground"
                                >
                                    Đang tải dữ liệu vật phẩm...
                                </TableCell>
                            </TableRow>
                        ) : items.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={8}
                                    className="py-8 text-center text-muted-foreground"
                                >
                                    Không tìm thấy vật phẩm phù hợp
                                </TableCell>
                            </TableRow>
                        ) : (
                            items.map(row => (
                                <TableRow key={row.id}>
                                    <TableCell>
                                        <ItemIconThumb
                                            iconCode={row.icon_code}
                                            alt={row.name || String(row.id)}
                                            size={36}
                                        />
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        #{row.id}
                                    </TableCell>
                                    <TableCell>
                                        <div className="font-medium">
                                            {row.name || "(Chưa đặt tên)"}
                                        </div>
                                        <div className="line-clamp-1 text-xs text-muted-foreground">
                                            {row.description || "—"}
                                        </div>
                                        {row.req_class ? (
                                            <div className="mt-0.5 text-[11px] text-sky-600 dark:text-sky-400">
                                                Nghề: {formatReqClassNames(row.req_class)}
                                            </div>
                                        ) : null}
                                    </TableCell>
                                    <TableCell>
                                        <Badge
                                            variant="outline"
                                            className={
                                                COLOR_BADGE_CLASSES[
                                                    Number(row.color ?? 0)
                                                ] || ""
                                            }
                                        >
                                            {formatColorLabel(row.color)}
                                        </Badge>
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        {source === "equipment"
                                            ? `Pos ${row.position ?? 0} / K${row.kind}`
                                            : `T${row.type ?? 0} / K${row.kind}`}
                                    </TableCell>
                                    <TableCell>{row.req_level ?? 0}</TableCell>
                                    <TableCell className="text-xs">
                                        {Number(row.price ?? 0).toLocaleString(
                                            "vi-VN"
                                        )}{" "}
                                        /{" "}
                                        {Number(row.gold ?? 0).toLocaleString(
                                            "vi-VN"
                                        )}
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-1">
                                            {source === "item" ? (
                                                <DropdownMenu>
                                                    <DropdownMenuTrigger asChild>
                                                        <Button
                                                            type="button"
                                                            size="sm"
                                                            variant="ghost"
                                                            title="Chuyển sang nhóm / tab khác"
                                                        >
                                                            <ArrowRightLeft className="h-3.5 w-3.5" />
                                                        </Button>
                                                    </DropdownMenuTrigger>
                                                    <DropdownMenuContent align="end">
                                                        <DropdownMenuLabel>
                                                            Chuyển sang nhóm
                                                        </DropdownMenuLabel>
                                                        <DropdownMenuSeparator />
                                                        {ITEM_TRANSFER_TARGETS.map(
                                                            target => (
                                                                <DropdownMenuItem
                                                                    key={
                                                                        target.group
                                                                    }
                                                                    onClick={() =>
                                                                        void handleTransferGroup(
                                                                            row,
                                                                            target
                                                                        )
                                                                    }
                                                                >
                                                                    {
                                                                        target.label
                                                                    }
                                                                </DropdownMenuItem>
                                                            )
                                                        )}
                                                    </DropdownMenuContent>
                                                </DropdownMenu>
                                            ) : null}
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="outline"
                                                onClick={() => openEdit(row)}
                                            >
                                                <Pencil className="h-3.5 w-3.5" />
                                                Sửa
                                            </Button>
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="destructive"
                                                onClick={() =>
                                                    setDeleteTarget(row)
                                                }
                                            >
                                                <Trash2 className="h-3.5 w-3.5" />
                                            </Button>
                                        </div>
                                    </TableCell>
                                </TableRow>
                            ))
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
                <DialogContent className="max-h-[90vh] max-w-4xl overflow-y-auto">
                    <DialogHeader>
                        <DialogTitle>
                            {editing
                                ? `Chỉnh sửa ${editSource === "equipment" ? "Trang bị" : "Vật phẩm"} #${editing.id}`
                                : `Thêm mới ${editSource === "equipment" ? "Trang bị" : "Vật phẩm"}`}
                        </DialogTitle>
                    </DialogHeader>

                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                        {!editing ? (
                            <>
                                <div className="space-y-1">
                                    <Label>Bảng lưu</Label>
                                    <Select
                                        value={editSource}
                                        onValueChange={v =>
                                            setEditSource(v as ItemSourceType)
                                        }
                                    >
                                        <SelectTrigger>
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectItem value="item">
                                                Vật phẩm (data_tbl_item_template)
                                            </SelectItem>
                                            <SelectItem value="equipment">
                                                Trang bị (data_tbl_equipt_template)
                                            </SelectItem>
                                        </SelectContent>
                                    </Select>
                                </div>
                                <div className="space-y-1">
                                    <Label>ID (để trống = tự tăng)</Label>
                                    <Input
                                        type="number"
                                        value={form.id ?? ""}
                                        onChange={e =>
                                            setField("id", e.target.value)
                                        }
                                        placeholder="Tự động cấp max(id)+1"
                                    />
                                </div>
                            </>
                        ) : null}

                        <div className="sm:col-span-2">
                            <AssetMediaPicker
                                category={
                                    editSource === "equipment"
                                        ? "equipment"
                                        : "item"
                                }
                                value={form.icon_code ?? "0"}
                                onChange={val => setField("icon_code", val)}
                            />
                        </div>

                        <div className="space-y-1 sm:col-span-2">
                            <Label>Tên tiếng Việt</Label>
                            <Input
                                value={form.name ?? ""}
                                onChange={e => setField("name", e.target.value)}
                            />
                        </div>
                        <div className="space-y-1 sm:col-span-2">
                            <Label>Mô tả</Label>
                            <Textarea
                                rows={3}
                                value={form.description ?? ""}
                                onChange={e =>
                                    setField("description", e.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Phẩm chất / Màu (color)</Label>
                            <Select
                                value={form.color ?? "0"}
                                onValueChange={v => setField("color", v)}
                            >
                                <SelectTrigger>
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    {Object.entries(COLOR_QUALITY_LABELS).map(
                                        ([val, label]) => (
                                            <SelectItem key={val} value={val}>
                                                {label}
                                            </SelectItem>
                                        )
                                    )}
                                </SelectContent>
                            </Select>
                        </div>
                        <div className="space-y-1">
                            <Label>Cấp độ yêu cầu (req_level)</Label>
                            <Input
                                type="number"
                                value={form.req_level ?? "0"}
                                onChange={e =>
                                    setField("req_level", e.target.value)
                                }
                            />
                        </div>
                        <div className="sm:col-span-2">
                            <ClassPicker
                                value={form.req_class ?? ""}
                                onChange={val => setField("req_class", val)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Khóa (bind_type)</Label>
                            <Input
                                type="number"
                                value={form.bind_type ?? "0"}
                                onChange={e =>
                                    setField("bind_type", e.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Giá bán Bạc (price)</Label>
                            <Input
                                type="number"
                                value={form.price ?? "0"}
                                onChange={e => setField("price", e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Giá Vàng (gold)</Label>
                            <Input
                                type="number"
                                value={form.gold ?? "0"}
                                onChange={e => setField("gold", e.target.value)}
                            />
                        </div>

                        {editSource === "item" ? (
                            <>
                                <div className="space-y-1">
                                    <Label>Thời hạn (t, -1 = vĩnh viễn)</Label>
                                    <Input
                                        type="number"
                                        value={form.t ?? "-1"}
                                        onChange={e => setField("t", e.target.value)}
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Kiểu sử dụng (use_type)</Label>
                                    <Input
                                        type="number"
                                        value={form.use_type ?? "0"}
                                        onChange={e =>
                                            setField("use_type", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Loại (type)</Label>
                                    <Input
                                        type="number"
                                        value={form.type ?? "500"}
                                        onChange={e =>
                                            setField("type", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Nhóm (kind)</Label>
                                    <Input
                                        type="number"
                                        value={form.kind ?? "5"}
                                        onChange={e =>
                                            setField("kind", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Loại thuộc tính (prop_type)</Label>
                                    <Input
                                        type="number"
                                        value={form.prop_type ?? "0"}
                                        onChange={e =>
                                            setField("prop_type", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Giá trị thuộc tính (propl_num)</Label>
                                    <Input
                                        type="number"
                                        value={form.propl_num ?? "0"}
                                        onChange={e =>
                                            setField("propl_num", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="grid grid-cols-3 gap-2 sm:col-span-2">
                                    {["i1", "i2", "i3", "n1", "n2", "n3"].map(
                                        f => (
                                            <div key={f} className="space-y-1">
                                                <Label>{f}</Label>
                                                <Input
                                                    type="number"
                                                    value={form[f] ?? "0"}
                                                    onChange={e =>
                                                        setField(
                                                            f,
                                                            e.target.value
                                                        )
                                                    }
                                                />
                                            </div>
                                        )
                                    )}
                                </div>
                                {editing ? (
                                    showBoxAwards ? (
                                        <BoxAwardsPanel
                                            boxId={editing.id}
                                            onOverrideUpdated={
                                                onOverrideUpdated
                                            }
                                        />
                                    ) : (
                                        <div className="sm:col-span-2">
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="outline"
                                                onClick={() =>
                                                    setShowBoxAwards(true)
                                                }
                                            >
                                                <PackageOpen className="h-3.5 w-3.5" />
                                                Cấu hình vật phẩm rơi ra (nếu là
                                                túi quà)
                                            </Button>
                                        </div>
                                    )
                                ) : null}
                            </>
                        ) : (
                            <>
                                <EffectSelector
                                    label="Mã hình ngoài / Model (res_code)"
                                    mode="equipment_model"
                                    previewIconCode={Number(
                                        form.icon_code || 0
                                    )}
                                    value={form.res_code ?? "0"}
                                    onChange={v => setField("res_code", v)}
                                />
                                <EffectSelector
                                    label="Hiệu ứng phát sáng (bright_code)"
                                    mode="bright"
                                    previewIconCode={Number(
                                        form.icon_code || 0
                                    )}
                                    value={form.bright_code ?? "0"}
                                    onChange={v => setField("bright_code", v)}
                                />
                                <div className="space-y-1">
                                    <Label>Độ bền tối đa (endure_max)</Label>
                                    <Input
                                        type="number"
                                        value={form.endure_max ?? "100"}
                                        onChange={e =>
                                            setField("endure_max", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Số lỗ khảm (hole_num)</Label>
                                    <Input
                                        type="number"
                                        value={form.hole_num ?? "0"}
                                        onChange={e =>
                                            setField("hole_num", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Dòng chính 1 (main_prop1 / num1)</Label>
                                    <div className="grid grid-cols-2 gap-2">
                                        <Input
                                            type="number"
                                            value={form.main_prop1 ?? "0"}
                                            onChange={e =>
                                                setField("main_prop1", e.target.value)
                                            }
                                        />
                                        <Input
                                            type="number"
                                            value={form.main_prop_num1 ?? "0"}
                                            onChange={e =>
                                                setField(
                                                    "main_prop_num1",
                                                    e.target.value
                                                )
                                            }
                                        />
                                    </div>
                                </div>
                                <div className="space-y-1">
                                    <Label>Dòng chính 2 (main_prop2 / num2)</Label>
                                    <div className="grid grid-cols-2 gap-2">
                                        <Input
                                            type="number"
                                            value={form.main_prop2 ?? "0"}
                                            onChange={e =>
                                                setField("main_prop2", e.target.value)
                                            }
                                        />
                                        <Input
                                            type="number"
                                            value={form.main_prop_num2 ?? "0"}
                                            onChange={e =>
                                                setField(
                                                    "main_prop_num2",
                                                    e.target.value
                                                )
                                            }
                                        />
                                    </div>
                                </div>
                            </>
                        )}
                    </div>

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
                                  ? "Lưu thay đổi"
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
                            Vật phẩm #{deleteTarget?.id} —{" "}
                            <strong>{deleteTarget?.name}</strong> sẽ bị xóa khỏi
                            bảng dữ liệu và được sao lưu tự động vào{" "}
                            <code>supabase/seeds/backups/</code> để bạn có thể
                            khôi phục bất cứ lúc nào.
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
