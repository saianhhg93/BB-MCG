"use client"

import { useCallback, useEffect, useState } from "react"
import { Pencil, Search } from "lucide-react"
import { toast } from "sonner"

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

import { PaginationBar } from "../_components/pagination-bar"
import {
    COLOR_BADGE_CLASSES,
    COLOR_QUALITY_LABELS,
    ITEM_GROUP_OPTIONS,
    formatColorLabel,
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

    const [editing, setEditing] = useState<GameItemRecord | null>(null)
    const [editSource, setEditSource] = useState<ItemSourceType>("item")
    const [form, setForm] = useState<Record<string, string>>({})
    const [saving, setSaving] = useState(false)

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

    const openEdit = (row: GameItemRecord) => {
        setEditing(row)
        setEditSource(source)
        const nextForm: Record<string, string> = {}
        for (const [k, v] of Object.entries(row)) {
            nextForm[k] = v === null || v === undefined ? "" : String(v)
        }
        setForm(nextForm)
    }

    const handleSave = async () => {
        if (!editing) return
        setSaving(true)
        try {
            const payload: Record<string, unknown> = {
                id: editing.id,
                source: editSource,
                name: form.name ?? "",
                description: form.description ?? "",
                color: Number(form.color || 0),
                req_level: Number(form.req_level || 0),
                req_class: form.req_class ?? "",
                price: Number(form.price || 0),
                gold: Number(form.gold || 0),
                bind_type: Number(form.bind_type || 0),
            }

            if (editSource === "item") {
                Object.assign(payload, {
                    t: Number(form.t ?? -1),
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
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify(payload),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu vật phẩm")
            }

            toast.success(data.message || "Đã cập nhật vật phẩm")
            setEditing(null)
            onOverrideUpdated()
            void loadItems()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu vật phẩm")
        } finally {
            setSaving(false)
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
                            <TableHead className="w-20">ID</TableHead>
                            <TableHead>Tên vật phẩm</TableHead>
                            <TableHead className="w-28">Phẩm chất</TableHead>
                            <TableHead className="w-28">Loại / Kind</TableHead>
                            <TableHead className="w-20">Cấp YC</TableHead>
                            <TableHead className="w-28">Giá Bạc / Vàng</TableHead>
                            <TableHead className="w-24">Thời hạn</TableHead>
                            <TableHead className="w-20 text-right">Thao tác</TableHead>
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
                                    <TableCell className="font-mono text-xs">
                                        {source === "equipment"
                                            ? `Độ bền ${row.endure_max ?? 0}`
                                            : row.t === -1
                                              ? "Vĩnh viễn"
                                              : `${row.t ?? 0}`}
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <Button
                                            type="button"
                                            size="sm"
                                            variant="outline"
                                            onClick={() => openEdit(row)}
                                        >
                                            <Pencil className="h-3.5 w-3.5" />
                                            Sửa
                                        </Button>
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
                open={Boolean(editing)}
                onOpenChange={open => {
                    if (!open) setEditing(null)
                }}
            >
                <DialogContent className="max-h-[90vh] max-w-3xl overflow-y-auto">
                    <DialogHeader>
                        <DialogTitle>
                            Chỉnh sửa {editSource === "equipment" ? "Trang bị" : "Vật phẩm"} #
                            {editing?.id}
                        </DialogTitle>
                    </DialogHeader>

                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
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
                        <div className="space-y-1">
                            <Label>Nghề nghiệp yêu cầu (req_class)</Label>
                            <Input
                                value={form.req_class ?? ""}
                                onChange={e =>
                                    setField("req_class", e.target.value)
                                }
                                placeholder="VD: 1,2,3 hoặc để trống"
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
                                <div className="space-y-1">
                                    <Label>Xếp chồng tối đa (stack_max)</Label>
                                    <Input
                                        type="number"
                                        value={form.stack_max ?? "1"}
                                        onChange={e =>
                                            setField("stack_max", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Giao dịch (tradable: 0/1)</Label>
                                    <Input
                                        type="number"
                                        value={form.tradable ?? "0"}
                                        onChange={e =>
                                            setField("tradable", e.target.value)
                                        }
                                    />
                                </div>
                                <div className="grid grid-cols-3 gap-2 sm:col-span-2">
                                    <div className="space-y-1">
                                        <Label>i1</Label>
                                        <Input
                                            type="number"
                                            value={form.i1 ?? "0"}
                                            onChange={e =>
                                                setField("i1", e.target.value)
                                            }
                                        />
                                    </div>
                                    <div className="space-y-1">
                                        <Label>i2</Label>
                                        <Input
                                            type="number"
                                            value={form.i2 ?? "0"}
                                            onChange={e =>
                                                setField("i2", e.target.value)
                                            }
                                        />
                                    </div>
                                    <div className="space-y-1">
                                        <Label>i3</Label>
                                        <Input
                                            type="number"
                                            value={form.i3 ?? "0"}
                                            onChange={e =>
                                                setField("i3", e.target.value)
                                            }
                                        />
                                    </div>
                                    <div className="space-y-1">
                                        <Label>n1</Label>
                                        <Input
                                            type="number"
                                            value={form.n1 ?? "0"}
                                            onChange={e =>
                                                setField("n1", e.target.value)
                                            }
                                        />
                                    </div>
                                    <div className="space-y-1">
                                        <Label>n2</Label>
                                        <Input
                                            type="number"
                                            value={form.n2 ?? "0"}
                                            onChange={e =>
                                                setField("n2", e.target.value)
                                            }
                                        />
                                    </div>
                                    <div className="space-y-1">
                                        <Label>n3</Label>
                                        <Input
                                            type="number"
                                            value={form.n3 ?? "0"}
                                            onChange={e =>
                                                setField("n3", e.target.value)
                                            }
                                        />
                                    </div>
                                </div>
                            </>
                        ) : (
                            <>
                                <div className="space-y-1">
                                    <Label>Độ bền tối đa (endure_max)</Label>
                                    <Input
                                        type="number"
                                        value={form.endure_max ?? "0"}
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
                                <div className="space-y-1">
                                    <Label>Dòng phụ 1 (prop1 / prop_num1)</Label>
                                    <div className="grid grid-cols-2 gap-2">
                                        <Input
                                            type="number"
                                            value={form.prop1 ?? "0"}
                                            onChange={e =>
                                                setField("prop1", e.target.value)
                                            }
                                        />
                                        <Input
                                            type="number"
                                            value={form.prop_num1 ?? "0"}
                                            onChange={e =>
                                                setField("prop_num1", e.target.value)
                                            }
                                        />
                                    </div>
                                </div>
                                <div className="space-y-1">
                                    <Label>Dòng phụ 2 (prop2 / prop_num2)</Label>
                                    <div className="grid grid-cols-2 gap-2">
                                        <Input
                                            type="number"
                                            value={form.prop2 ?? "0"}
                                            onChange={e =>
                                                setField("prop2", e.target.value)
                                            }
                                        />
                                        <Input
                                            type="number"
                                            value={form.prop_num2 ?? "0"}
                                            onChange={e =>
                                                setField("prop_num2", e.target.value)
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
                            onClick={() => setEditing(null)}
                        >
                            Hủy
                        </Button>
                        <Button
                            type="button"
                            disabled={saving}
                            onClick={() => void handleSave()}
                        >
                            {saving ? "Đang lưu..." : "Lưu thay đổi"}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    )
}
