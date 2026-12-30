"use client"

import { useCallback, useEffect, useState } from "react"
import { ArrowRightLeft, Copy, PackageOpen, Pencil, Plus, Search, Trash2 } from "lucide-react"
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
import { toFacts, type ItemFactRow } from "@/lib/item-facts"
import { EQUIPMENT_STAT_NAMES } from "@/lib/stat-names"

import {
    AssetMediaPicker,
    ItemIconThumb,
} from "../_components/asset-media-picker"
import { BoxAwardsPanel } from "../_components/box-awards-panel"
import { ClassPicker } from "../_components/class-picker"
import { StatSelect } from "../_components/stat-select"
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

function itemTypeLabel(source: ItemSourceType, row: GameItemRecord): string {
    if (source === "equipment") return "Trang bị"
    const target = ITEM_TRANSFER_TARGETS.find(
        t => t.type === Number(row.type) && t.kind === Number(row.kind)
    )
    return target?.label ?? `Loại ${row.type ?? 0}`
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
    const [copyOf, setCopyOf] = useState<GameItemRecord | null>(null)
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
        setCopyOf(null)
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
        setCopyOf(null)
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

    const openCopy = (row: GameItemRecord) => {
        openEdit(row)
        setEditing(null)
        setCopyOf(row)
        setShowBoxAwards(false)
        setForm(prev => ({ ...prev, id: "", name: `${row.name || ""} (bản sao)` }))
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

            if (copyOf) payload.copyFrom = copyOf.id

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
                            placeholder="Tìm theo ID, Tên vật phẩm hoặc loại..."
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
                            <TableHead className="w-32">Loại</TableHead>
                            <TableHead className="w-20">Cấp YC</TableHead>
                            <TableHead className="w-28">Giá Bạc / Vàng</TableHead>
                            <TableHead className="w-64 text-right">Thao tác</TableHead>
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
                                        {source === "equipment" ? (
                                            <div className="mt-0.5 text-xs text-emerald-700 dark:text-emerald-400">
                                                {toFacts(
                                                    19,
                                                    row as unknown as ItemFactRow
                                                ).stats.join(" · ")}
                                            </div>
                                        ) : null}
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
                                    <TableCell className="text-xs">
                                        {itemTypeLabel(source, row)}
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
                                                variant="outline"
                                                title="Tạo vật phẩm mới giống vật phẩm này"
                                                onClick={() => openCopy(row)}
                                            >
                                                <Copy className="h-3.5 w-3.5" />
                                                Nhân bản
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
                                : copyOf
                                  ? `Tạo mới từ "${copyOf.name}"`
                                  : `Thêm mới ${editSource === "equipment" ? "Trang bị" : "Vật phẩm"}`}
                        </DialogTitle>
                    </DialogHeader>

                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                        {!editing ? (
                            <>
                                <div className="space-y-1">
                                    <Label>Loại dữ liệu</Label>
                                    <Select
                                        value={editSource}
                                        disabled={copyOf !== null}
                                        onValueChange={v =>
                                            setEditSource(v as ItemSourceType)
                                        }
                                    >
                                        <SelectTrigger>
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectItem value="item">
                                                Vật phẩm
                                            </SelectItem>
                                            <SelectItem value="equipment">
                                                Trang bị
                                            </SelectItem>
                                        </SelectContent>
                                    </Select>
                                </div>
                                <div className="space-y-1">
                                    <Label>Mã số (để trống thì tự chọn)</Label>
                                    <Input
                                        type="number"
                                        value={form.id ?? ""}
                                        onChange={e =>
                                            setField("id", e.target.value)
                                        }
                                        placeholder="Tự chọn"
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
                            <Label>Phẩm chất</Label>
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
                            <Label>Cấp độ yêu cầu</Label>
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
                            <Label>Giao dịch</Label>
                            <Select
                                value={form.bind_type || "0"}
                                onValueChange={v => setField("bind_type", v)}
                            >
                                <SelectTrigger>
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectItem value="0">
                                        Không khóa
                                    </SelectItem>
                                    <SelectItem value="1">
                                        Khóa vào nhân vật
                                    </SelectItem>
                                </SelectContent>
                            </Select>
                        </div>
                        <div className="space-y-1">
                            <Label>Giá Bạc</Label>
                            <Input
                                type="number"
                                value={form.price ?? "0"}
                                onChange={e => setField("price", e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Giá Vàng</Label>
                            <Input
                                type="number"
                                value={form.gold ?? "0"}
                                onChange={e => setField("gold", e.target.value)}
                            />
                        </div>

                        {editSource === "item" ? (
                            <>
                                <div className="space-y-1">
                                    <Label>Loại vật phẩm</Label>
                                    <Select
                                        value={
                                            ITEM_TRANSFER_TARGETS.find(
                                                t =>
                                                    String(t.type) === form.type &&
                                                    String(t.kind) === form.kind
                                            )?.group ?? "keep"
                                        }
                                        onValueChange={value => {
                                            const target =
                                                ITEM_TRANSFER_TARGETS.find(
                                                    t => t.group === value
                                                )
                                            if (!target) return
                                            setField("type", String(target.type))
                                            setField("kind", String(target.kind))
                                            if ("use_type" in target) {
                                                setField(
                                                    "use_type",
                                                    String(target.use_type)
                                                )
                                            }
                                        }}
                                    >
                                        <SelectTrigger>
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectItem value="keep" disabled>
                                                Loại riêng (giữ nguyên)
                                            </SelectItem>
                                            {ITEM_TRANSFER_TARGETS.map(t => (
                                                <SelectItem
                                                    key={t.group}
                                                    value={t.group}
                                                >
                                                    {t.label}
                                                </SelectItem>
                                            ))}
                                        </SelectContent>
                                    </Select>
                                </div>
                                <div className="space-y-1">
                                    <Label>Số lượng tối đa mỗi ô</Label>
                                    <Input
                                        type="number"
                                        min={1}
                                        value={form.stack_max ?? "1"}
                                        onChange={e =>
                                            setField("stack_max", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Thời hạn (-1 là vĩnh viễn)</Label>
                                    <Input
                                        type="number"
                                        value={form.t ?? "-1"}
                                        onChange={e => setField("t", e.target.value)}
                                    />
                                </div>
                                <details className="rounded-md border p-3 sm:col-span-2">
                                    <summary className="cursor-pointer text-sm font-medium">
                                        Nâng cao: tác dụng khi dùng
                                    </summary>
                                    <p className="my-2 text-xs text-muted-foreground">
                                        Các số này quyết định vật phẩm làm gì khi
                                        dùng. Cách dễ nhất là nhân bản một vật
                                        phẩm có tác dụng giống vậy và giữ nguyên
                                        phần này.
                                    </p>
                                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="space-y-1">
                                    <Label>Kiểu sử dụng</Label>
                                    <Input
                                        type="number"
                                        value={form.use_type ?? "0"}
                                        onChange={e =>
                                            setField("use_type", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Loại chi tiết</Label>
                                    <Input
                                        type="number"
                                        value={form.type ?? "500"}
                                        onChange={e =>
                                            setField("type", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Nhóm</Label>
                                    <Input
                                        type="number"
                                        value={form.kind ?? "5"}
                                        onChange={e =>
                                            setField("kind", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Mã tác dụng</Label>
                                    <Input
                                        type="number"
                                        value={form.prop_type ?? "0"}
                                        onChange={e =>
                                            setField("prop_type", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Giá trị tác dụng</Label>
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
                                    </div>
                                </details>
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
                                    label="Hình dáng khi mặc"
                                    mode="equipment_model"
                                    previewIconCode={Number(
                                        form.icon_code || 0
                                    )}
                                    value={form.res_code ?? "0"}
                                    onChange={v => setField("res_code", v)}
                                />
                                <EffectSelector
                                    label="Hiệu ứng phát sáng"
                                    mode="bright"
                                    previewIconCode={Number(
                                        form.icon_code || 0
                                    )}
                                    value={form.bright_code ?? "0"}
                                    onChange={v => setField("bright_code", v)}
                                />
                                <div className="space-y-1">
                                    <Label>Độ bền tối đa</Label>
                                    <Input
                                        type="number"
                                        value={form.endure_max ?? "100"}
                                        onChange={e =>
                                            setField("endure_max", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Số lỗ khảm</Label>
                                    <Input
                                        type="number"
                                        value={form.hole_num ?? "0"}
                                        onChange={e =>
                                            setField("hole_num", e.target.value)
                                        }
                                    />
                                </div>
                                <StatSelect
                                    label="Chỉ số chính 1"
                                    names={EQUIPMENT_STAT_NAMES}
                                    stat={form.main_prop1 ?? "0"}
                                    amount={form.main_prop_num1 ?? "0"}
                                    onStatChange={v => setField("main_prop1", v)}
                                    onAmountChange={v => setField("main_prop_num1", v)}
                                />
                                <StatSelect
                                    label="Chỉ số chính 2"
                                    names={EQUIPMENT_STAT_NAMES}
                                    stat={form.main_prop2 ?? "0"}
                                    amount={form.main_prop_num2 ?? "0"}
                                    onStatChange={v => setField("main_prop2", v)}
                                    onAmountChange={v => setField("main_prop_num2", v)}
                                />
                                <StatSelect
                                    label="Chỉ số phụ 1"
                                    names={EQUIPMENT_STAT_NAMES}
                                    stat={form.prop1 ?? "0"}
                                    amount={form.prop_num1 ?? "0"}
                                    onStatChange={v => setField("prop1", v)}
                                    onAmountChange={v => setField("prop_num1", v)}
                                />
                                <StatSelect
                                    label="Chỉ số phụ 2"
                                    names={EQUIPMENT_STAT_NAMES}
                                    stat={form.prop2 ?? "0"}
                                    amount={form.prop_num2 ?? "0"}
                                    onStatChange={v => setField("prop2", v)}
                                    onAmountChange={v => setField("prop_num2", v)}
                                />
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
                            Xóa vật phẩm này?
                        </AlertDialogTitle>
                        <AlertDialogDescription>
                            Vật phẩm #{deleteTarget?.id} —{" "}
                            <strong>{deleteTarget?.name}</strong> sẽ bị xóa khỏi
                            game. Bản sao lưu được giữ lại để bạn khôi phục khi cần.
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
