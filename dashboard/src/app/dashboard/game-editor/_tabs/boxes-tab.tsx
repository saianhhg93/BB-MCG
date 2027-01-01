"use client"

import { useCallback, useEffect, useMemo, useState } from "react"
import { PackageOpen, Plus, Save, Search, Trash2 } from "lucide-react"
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
import { Switch } from "@/components/ui/switch"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import { Textarea } from "@/components/ui/textarea"
import {
    BOX_ITEM_AWARD_TYPE_OPTIONS,
    BOX_ITEM_CURRENCY_OPTIONS,
    BOX_ITEM_GAME_CURRENCY_OPTIONS,
    boxItemAwardSupportsQuality,
    boxItemAwardUsesFixedCount,
} from "@/lib/box-item-awards"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import { ItemPicker } from "@/components/items/item-picker"
import {
    AssetMediaPicker,
    ItemIconThumb,
} from "../_components/asset-media-picker"
import { EntityCombobox, type ComboboxOption } from "../_components/entity-combobox"

const ITEM_TABLE_29: ReadonlyArray<19 | 29> = [29]
const ITEM_TABLE_19: ReadonlyArray<19 | 29> = [19]
import { PaginationBar } from "../_components/pagination-bar"
import { COLOR_QUALITY_LABELS, formatColorLabel } from "../_lib/constants"
import type { BoxAwardRecord, BoxSummary } from "../_lib/types"

type BoxesTabProps = {
    onOverrideUpdated: () => void
}

export function BoxesTab({ onOverrideUpdated }: BoxesTabProps) {
    const [q, setQ] = useState("")
    const [searchInput, setSearchInput] = useState("")
    const [page, setPage] = useState(1)
    const [pageSize] = useState(15)
    const [loadingList, setLoadingList] = useState(false)
    const [boxes, setBoxes] = useState<BoxSummary[]>([])
    const [total, setTotal] = useState(0)

    const [selectedBoxId, setSelectedBoxId] = useState<number | null>(null)
    const [boxDetail, setBoxDetail] = useState<BoxSummary | null>(null)
    const [awards, setAwards] = useState<BoxAwardRecord[]>([])
    const [loadingDetail, setLoadingDetail] = useState(false)

    const [boxMetaForm, setBoxMetaForm] = useState({
        name: "",
        description: "",
        use_type: "1",
        i1: "0",
        i2: "1",
        i3: "0",
        t: "-1",
        icon_code: "0",
    })
    const [simpleRewardName, setSimpleRewardName] = useState("")
    const [simpleRewardIcon, setSimpleRewardIcon] = useState(0)
    const [savingBoxMeta, setSavingBoxMeta] = useState(false)

    const [createBoxOpen, setCreateBoxOpen] = useState(false)
    const [newBoxForm, setNewBoxForm] = useState({
        id: "",
        name: "",
        description: "",
        type: "550",
        use_type: "1",
        color: "2",
        icon_code: "0",
        i1: "0",
        i1Name: "",
        i2: "1",
    })
    const [creatingBox, setCreatingBox] = useState(false)

    const [deleteBoxOpen, setDeleteBoxOpen] = useState(false)
    const [deletingBox, setDeletingBox] = useState(false)

    const [awardDialogOpen, setAwardDialogOpen] = useState(false)
    const [editingAwardId, setEditingAwardId] = useState<number | null>(null)
    const [awardForm, setAwardForm] = useState({
        type: "29",
        awardId: "",
        awardName: "",
        count: "1",
        rate: "100",
        quality: "0",
        preNameType: "0",
        durationDays: "0",
        guaranteed: false,
    })
    const [savingAward, setSavingAward] = useState(false)

    const loadBoxes = useCallback(async () => {
        setLoadingList(true)
        try {
            const params = new URLSearchParams({
                page: String(page),
                pageSize: String(pageSize),
            })
            if (q) params.set("q", q)
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorBoxes}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải danh sách túi quà")
            }
            const rows = (data.items || []) as BoxSummary[]
            setBoxes(rows)
            setTotal(data.total || 0)
            if (rows.length > 0 && selectedBoxId === null) {
                setSelectedBoxId(rows[0].id)
            }
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi tải túi quà")
        } finally {
            setLoadingList(false)
        }
    }, [page, pageSize, q, selectedBoxId])

    const loadBoxDetail = useCallback(async (boxId: number) => {
        setLoadingDetail(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorBoxes}?boxId=${boxId}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải phần thưởng túi quà")
            }
            const b = data.box as BoxSummary | null
            setBoxDetail(b)
            const sr = data.simpleRewardItem as {
                id: number
                name: string
                icon_code: number
            } | null
            setSimpleRewardName(sr?.name || "")
            setSimpleRewardIcon(sr?.icon_code || 0)
            if (b) {
                setBoxMetaForm({
                    name: b.name || "",
                    description: b.description || "",
                    use_type: String(b.use_type ?? 1),
                    i1: String(b.i1 ?? 0),
                    i2: String(b.i2 ?? 1),
                    i3: String(b.i3 ?? 0),
                    t: String(b.t ?? -1),
                    icon_code: String(b.icon_code ?? 0),
                })
            }
            setAwards((data.awards || []) as BoxAwardRecord[])
        } catch (err) {
            toast.error(
                err instanceof Error ? err.message : "Lỗi tải chi tiết túi quà"
            )
        } finally {
            setLoadingDetail(false)
        }
    }, [])

    useEffect(() => {
        void loadBoxes()
    }, [loadBoxes])

    useEffect(() => {
        if (selectedBoxId && selectedBoxId > 0) {
            void loadBoxDetail(selectedBoxId)
        }
    }, [selectedBoxId, loadBoxDetail])

    const poolWeightSum = useMemo(
        () =>
            awards
                .filter(a => !a.guaranteed && a.rate > 0)
                .reduce((acc, a) => acc + a.rate, 0),
        [awards]
    )

    const searchAwardOptions = useCallback(
        async (query: string): Promise<ComboboxOption[]> => {
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.boxItemAwardOptions}?type=${awardForm.type}&search=${encodeURIComponent(query)}&limit=20`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) return []
            return ((data.items || []) as Array<{
                id: number
                name: string
                iconId?: number
                subtitle?: string
            }>).map(opt => ({
                id: opt.id,
                label: opt.name,
                sublabel: opt.subtitle,
                iconCode: opt.iconId,
            }))
        },
        [awardForm.type]
    )

    const searchRewardItems = useCallback(
        async (query: string): Promise<ComboboxOption[]> => {
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.boxItemAwardOptions}?type=29&search=${encodeURIComponent(query)}&limit=20`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) return []
            return ((data.items || []) as Array<{
                id: number
                name: string
                iconId?: number
                subtitle?: string
            }>).map(opt => ({
                id: opt.id,
                label: opt.name,
                sublabel: opt.subtitle,
                iconCode: opt.iconId,
            }))
        },
        []
    )

    const handleCreateBox = async () => {
        setCreatingBox(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorBoxes),
                {
                    method: "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        mode: "create_box",
                        id: newBoxForm.id ? Number(newBoxForm.id) : 0,
                        name: newBoxForm.name,
                        description: newBoxForm.description,
                        type: Number(newBoxForm.type || 550),
                        use_type: Number(newBoxForm.use_type || 1),
                        color: Number(newBoxForm.color || 2),
                        icon_code: Number(newBoxForm.icon_code || 0),
                        i1: Number(newBoxForm.i1 || 0),
                        i2: Number(newBoxForm.i2 || 1),
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tạo túi quà")
            }
            toast.success(data.message || "Đã tạo túi quà mới")
            setCreateBoxOpen(false)
            setNewBoxForm({
                id: "",
                name: "",
                description: "",
                type: "550",
                use_type: "1",
                color: "2",
                icon_code: "0",
                i1: "0",
                i1Name: "",
                i2: "1",
            })
            onOverrideUpdated()
            if (data.box?.id) {
                setSelectedBoxId(Number(data.box.id))
            }
            void loadBoxes()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi tạo túi quà")
        } finally {
            setCreatingBox(false)
        }
    }

    const handleDeleteBox = async () => {
        if (!selectedBoxId) return
        setDeletingBox(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorBoxes),
                {
                    method: "DELETE",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        mode: "delete_box",
                        boxId: selectedBoxId,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể xóa túi quà")
            }
            toast.success(data.message || "Đã xóa túi quà và đưa vào Backup")
            setDeleteBoxOpen(false)
            setSelectedBoxId(null)
            setBoxDetail(null)
            onOverrideUpdated()
            void loadBoxes()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi xóa túi quà")
        } finally {
            setDeletingBox(false)
        }
    }

    const openAddAward = () => {
        setEditingAwardId(null)
        setAwardForm({
            type: "29",
            awardId: "",
            awardName: "",
            count: "1",
            rate: "100",
            quality: "0",
            preNameType: "0",
            durationDays: "0",
            guaranteed: false,
        })
        setAwardDialogOpen(true)
    }

    const openEditAward = (row: BoxAwardRecord) => {
        setEditingAwardId(row.id)
        setAwardForm({
            type: String(row.type),
            awardId: String(row.awardId),
            awardName: row.awardName,
            count: String(row.count),
            rate: String(row.rate),
            quality: String(row.quality),
            preNameType: String(row.preNameType),
            durationDays: String(row.durationDays || 0),
            guaranteed: row.guaranteed,
        })
        setAwardDialogOpen(true)
    }

    const handleSaveBoxMeta = async () => {
        if (!selectedBoxId) return
        setSavingBoxMeta(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorBoxes),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        id: selectedBoxId,
                        name: boxMetaForm.name,
                        description: boxMetaForm.description,
                        use_type: Number(boxMetaForm.use_type || 0),
                        i1: Number(boxMetaForm.i1 || 0),
                        i2: Number(boxMetaForm.i2 || 0),
                        i3: Number(boxMetaForm.i3 || 0),
                        t: Number(boxMetaForm.t ?? -1),
                        icon_code: Number(boxMetaForm.icon_code || 0),
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu thông tin túi quà")
            }
            toast.success(data.message || "Đã cập nhật túi quà")
            onOverrideUpdated()
            void loadBoxes()
            void loadBoxDetail(selectedBoxId)
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu túi quà")
        } finally {
            setSavingBoxMeta(false)
        }
    }

    const handleSaveAward = async () => {
        if (!selectedBoxId) return
        setSavingAward(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorBoxes),
                {
                    method: "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        id: editingAwardId ?? 0,
                        itemId: selectedBoxId,
                        type: Number(awardForm.type),
                        awardId: Number(awardForm.awardId || 0),
                        count: Number(awardForm.count || 1),
                        rate: Number(awardForm.rate || 0),
                        quality: Number(awardForm.quality || 0),
                        preNameType: Number(awardForm.preNameType || 0),
                        durationDays: Number(awardForm.durationDays || 0),
                        guaranteed: awardForm.guaranteed,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu phần thưởng")
            }
            toast.success(data.message || "Đã lưu phần thưởng")
            setAwardDialogOpen(false)
            onOverrideUpdated()
            void loadBoxDetail(selectedBoxId)
            void loadBoxes()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu phần thưởng")
        } finally {
            setSavingAward(false)
        }
    }

    const handleDeleteAward = async (id: number) => {
        if (!selectedBoxId) return
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorBoxes),
                {
                    method: "DELETE",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ id }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể xóa phần thưởng")
            }
            toast.success(data.message || "Đã xóa phần thưởng")
            onOverrideUpdated()
            void loadBoxDetail(selectedBoxId)
            void loadBoxes()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi xóa phần thưởng")
        }
    }

    const numericType = Number(awardForm.type)

    return (
        <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
            <div className="space-y-3 rounded-lg border bg-card p-4 lg:col-span-5">
                <div className="flex flex-wrap gap-2">
                    <div className="relative min-w-[180px] flex-1">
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
                            placeholder="Tìm ID hoặc tên túi quà..."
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
                        Tìm
                    </Button>
                    <Button
                        type="button"
                        variant="secondary"
                        onClick={() => setCreateBoxOpen(true)}
                    >
                        <Plus className="h-4 w-4" />
                        Tạo túi quà
                    </Button>
                </div>

                <div className="divide-y rounded-md border">
                    {loadingList ? (
                        <div className="p-6 text-center text-sm text-muted-foreground">
                            Đang tải túi quà...
                        </div>
                    ) : boxes.length === 0 ? (
                        <div className="p-6 text-center text-sm text-muted-foreground">
                            Không tìm thấy túi quà nào
                        </div>
                    ) : (
                        boxes.map(b => (
                            <button
                                key={b.id}
                                type="button"
                                onClick={() => setSelectedBoxId(b.id)}
                                className={`flex w-full items-center justify-between gap-2 p-2.5 text-left transition-colors hover:bg-accent/50 ${
                                    selectedBoxId === b.id ? "bg-accent" : ""
                                }`}
                            >
                                <div className="flex min-w-0 items-center gap-2.5">
                                    <ItemIconThumb
                                        iconCode={b.icon_code}
                                        alt={b.name || String(b.id)}
                                        size={34}
                                    />
                                    <div className="min-w-0">
                                        <div className="truncate text-sm font-medium">
                                            #{b.id} — {b.name || "(Chưa đặt tên)"}
                                        </div>
                                        <div className="truncate text-xs text-muted-foreground">
                                            Type {b.type} · use_type {b.use_type}
                                        </div>
                                    </div>
                                </div>
                                <Badge variant="secondary" className="shrink-0">
                                    {b.awardCount > 0
                                        ? `${b.awardCount} quà`
                                        : b.i1ItemName
                                          ? `1 món`
                                          : "0 quà"}
                                </Badge>
                            </button>
                        ))
                    )}
                </div>

                <PaginationBar
                    page={page}
                    pageSize={pageSize}
                    total={total}
                    onPageChange={setPage}
                />
            </div>

            <div className="space-y-4 rounded-lg border bg-card p-4 lg:col-span-7">
                {!selectedBoxId || !boxDetail ? (
                    <div className="flex h-64 flex-col items-center justify-center text-muted-foreground">
                        <PackageOpen className="mb-2 h-8 w-8 opacity-50" />
                        <p className="text-sm">
                            Chọn một túi quà ở danh sách bên trái để chỉnh sửa phần thưởng
                        </p>
                    </div>
                ) : (
                    <>
                        <div className="flex flex-wrap items-center justify-between gap-2 border-b pb-3">
                            <div className="flex items-center gap-3">
                                <ItemIconThumb
                                    iconCode={boxDetail.icon_code}
                                    alt={boxDetail.name || String(boxDetail.id)}
                                    size={44}
                                />
                                <div>
                                    <h3 className="text-base font-semibold">
                                        #{boxDetail.id} — {boxDetail.name}
                                    </h3>
                                    <p className="text-xs text-muted-foreground">
                                        Quản lý cấu hình túi quà và danh sách phần thưởng rơi ra
                                    </p>
                                </div>
                            </div>
                            <div className="flex gap-2">
                                <Button
                                    type="button"
                                    size="sm"
                                    variant="destructive"
                                    onClick={() => setDeleteBoxOpen(true)}
                                >
                                    <Trash2 className="h-4 w-4" />
                                    Xóa túi quà
                                </Button>
                                <Button
                                    type="button"
                                    size="sm"
                                    onClick={openAddAward}
                                >
                                    <Plus className="h-4 w-4" />
                                    Thêm phần thưởng
                                </Button>
                            </div>
                        </div>

                        <div className="space-y-3 rounded-md border bg-muted/30 p-3">
                            <AssetMediaPicker
                                category="item"
                                label="Hình minh họa túi quà (icon_code)"
                                value={boxMetaForm.icon_code}
                                onChange={val =>
                                    setBoxMetaForm(prev => ({
                                        ...prev,
                                        icon_code: val,
                                    }))
                                }
                            />

                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-4">
                                <div className="space-y-1 sm:col-span-2">
                                    <Label className="text-xs">Tên túi quà</Label>
                                    <Input
                                        value={boxMetaForm.name}
                                        onChange={e =>
                                            setBoxMetaForm(prev => ({
                                                ...prev,
                                                name: e.target.value,
                                            }))
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label className="text-xs">use_type</Label>
                                    <Input
                                        type="number"
                                        value={boxMetaForm.use_type}
                                        onChange={e =>
                                            setBoxMetaForm(prev => ({
                                                ...prev,
                                                use_type: e.target.value,
                                            }))
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label className="text-xs">Thời hạn (t)</Label>
                                    <Input
                                        type="number"
                                        value={boxMetaForm.t}
                                        onChange={e =>
                                            setBoxMetaForm(prev => ({
                                                ...prev,
                                                t: e.target.value,
                                            }))
                                        }
                                    />
                                </div>
                                <div className="space-y-1 sm:col-span-4">
                                    <Label className="text-xs">
                                        Mô tả túi quà
                                    </Label>
                                    <Textarea
                                        rows={2}
                                        value={boxMetaForm.description}
                                        onChange={e =>
                                            setBoxMetaForm(prev => ({
                                                ...prev,
                                                description: e.target.value,
                                            }))
                                        }
                                    />
                                </div>
                                <div className="space-y-2 rounded-md border bg-background p-2.5 sm:col-span-4">
                                    <div className="flex items-center justify-between">
                                        <Label className="text-xs font-semibold">
                                            Vật phẩm nhận trực tiếp khi mở (Simple Box i1 / i2)
                                        </Label>
                                        {Number(boxMetaForm.i1 || 0) > 0 ? (
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="ghost"
                                                className="h-6 px-2 text-[11px]"
                                                onClick={() => {
                                                    setBoxMetaForm(prev => ({
                                                        ...prev,
                                                        i1: "0",
                                                        i2: "0",
                                                    }))
                                                    setSimpleRewardName("")
                                                    setSimpleRewardIcon(0)
                                                }}
                                            >
                                                Xóa quà trực tiếp
                                            </Button>
                                        ) : null}
                                    </div>
                                    <div className="grid grid-cols-1 gap-2 sm:grid-cols-4">
                                        <div className="flex items-center gap-2 sm:col-span-3">
                                            <ItemIconThumb
                                                iconCode={simpleRewardIcon}
                                                size={34}
                                            />
                                            <div className="flex-1">
                                                <ItemPicker
                                                    tables={ITEM_TABLE_29}
                                                    layout="popover"
                                                    placeholder="Chọn vật phẩm nhận được khi mở..."
                                                    selectedLabel={
                                                        Number(
                                                            boxMetaForm.i1 || 0
                                                        ) > 0
                                                            ? `#${boxMetaForm.i1} — ${simpleRewardName || "Vật phẩm"}`
                                                            : "Chưa gắn (dùng bảng phần thưởng bên dưới)"
                                                    }
                                                    onSelect={row => {
                                                        setBoxMetaForm(prev => ({
                                                            ...prev,
                                                            i1: String(row.itemId),
                                                            i2:
                                                                Number(
                                                                    prev.i2 || 0
                                                                ) > 0
                                                                    ? prev.i2
                                                                    : "1",
                                                        }))
                                                        setSimpleRewardName(
                                                            row.name
                                                        )
                                                        setSimpleRewardIcon(
                                                            row.iconId
                                                        )
                                                    }}
                                                />
                                            </div>
                                        </div>
                                        <div className="space-y-1">
                                            <Input
                                                type="number"
                                                value={boxMetaForm.i2}
                                                onChange={e =>
                                                    setBoxMetaForm(prev => ({
                                                        ...prev,
                                                        i2: e.target.value,
                                                    }))
                                                }
                                                placeholder="Số lượng (i2)"
                                            />
                                        </div>
                                    </div>
                                </div>
                                <div className="flex items-end justify-end">
                                    <Button
                                        type="button"
                                        size="sm"
                                        variant="secondary"
                                        disabled={savingBoxMeta}
                                        onClick={() => void handleSaveBoxMeta()}
                                    >
                                        <Save className="h-3.5 w-3.5" />
                                        {savingBoxMeta
                                            ? "Đang lưu..."
                                            : "Lưu túi quà"}
                                    </Button>
                                </div>
                            </div>
                        </div>

                        <div className="rounded-md border">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Loại</TableHead>
                                        <TableHead>Phần thưởng</TableHead>
                                        <TableHead className="w-16">SL</TableHead>
                                        <TableHead className="w-24">Phẩm chất</TableHead>
                                        <TableHead className="w-20">Hạn (ngày)</TableHead>
                                        <TableHead className="w-28">
                                            Trọng số / Tỷ lệ
                                        </TableHead>
                                        <TableHead className="w-28 text-right">
                                            Thao tác
                                        </TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {loadingDetail ? (
                                        <TableRow>
                                            <TableCell
                                                colSpan={7}
                                                className="py-6 text-center text-muted-foreground"
                                            >
                                                Đang tải danh sách phần thưởng...
                                            </TableCell>
                                        </TableRow>
                                    ) : awards.length === 0 ? (
                                        <TableRow>
                                            <TableCell
                                                colSpan={7}
                                                className="py-6 text-center text-muted-foreground"
                                            >
                                                Túi quà này chưa có dòng phần thưởng nào trong data_tbl_item_award
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        awards.map(a => {
                                            const pct =
                                                !a.guaranteed &&
                                                poolWeightSum > 0 &&
                                                a.rate > 0
                                                    ? (
                                                          (a.rate / poolWeightSum) *
                                                          100
                                                      ).toFixed(1)
                                                    : null
                                            return (
                                                <TableRow key={a.id}>
                                                    <TableCell className="text-xs">
                                                        {a.typeName}
                                                    </TableCell>
                                                    <TableCell>
                                                        <div className="flex items-center gap-2">
                                                            <ItemIconThumb
                                                                iconCode={
                                                                    a.awardIconCode
                                                                }
                                                                alt={a.awardName}
                                                                size={32}
                                                            />
                                                            <div>
                                                                <div className="text-sm font-medium">
                                                                    {a.awardName}
                                                                </div>
                                                                <div className="font-mono text-[11px] text-muted-foreground">
                                                                    award_id: {a.awardId} · row #{a.id}
                                                                </div>
                                                            </div>
                                                        </div>
                                                    </TableCell>
                                                    <TableCell>{a.count}</TableCell>
                                                    <TableCell className="text-xs">
                                                        {boxItemAwardSupportsQuality(
                                                            a.type as 12 | 19 | 29
                                                        )
                                                            ? formatColorLabel(a.quality)
                                                            : "—"}
                                                    </TableCell>
                                                    <TableCell className="text-xs">
                                                        {a.durationDays > 0
                                                            ? `${a.durationDays} ngày`
                                                            : "Vĩnh viễn"}
                                                    </TableCell>
                                                    <TableCell className="text-xs">
                                                        {a.guaranteed ? (
                                                            <Badge>Cố định 100%</Badge>
                                                        ) : (
                                                            <span>
                                                                {a.rate}
                                                                {pct ? ` (~${pct}%)` : ""}
                                                            </span>
                                                        )}
                                                    </TableCell>
                                                    <TableCell className="text-right">
                                                        <div className="flex justify-end gap-1">
                                                            <Button
                                                                type="button"
                                                                size="sm"
                                                                variant="outline"
                                                                onClick={() =>
                                                                    openEditAward(a)
                                                                }
                                                            >
                                                                Sửa
                                                            </Button>
                                                            <Button
                                                                type="button"
                                                                size="sm"
                                                                variant="destructive"
                                                                onClick={() =>
                                                                    void handleDeleteAward(
                                                                        a.id
                                                                    )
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
                        </div>
                    </>
                )}
            </div>

            <Dialog open={createBoxOpen} onOpenChange={setCreateBoxOpen}>
                <DialogContent className="max-w-xl">
                    <DialogHeader>
                        <DialogTitle>Tạo mới Túi quà / Rương báu</DialogTitle>
                    </DialogHeader>
                    <div className="space-y-3">
                        <AssetMediaPicker
                            category="item"
                            label="Hình minh họa túi quà (icon_code)"
                            value={newBoxForm.icon_code}
                            onChange={val =>
                                setNewBoxForm(prev => ({
                                    ...prev,
                                    icon_code: val,
                                }))
                            }
                        />
                        <div className="grid grid-cols-2 gap-3">
                            <div className="space-y-1">
                                <Label>ID (để trống = tự tăng)</Label>
                                <Input
                                    type="number"
                                    value={newBoxForm.id}
                                    onChange={e =>
                                        setNewBoxForm(prev => ({
                                            ...prev,
                                            id: e.target.value,
                                        }))
                                    }
                                />
                            </div>
                            <div className="space-y-1">
                                <Label>Loại (type)</Label>
                                <Input
                                    type="number"
                                    value={newBoxForm.type}
                                    onChange={e =>
                                        setNewBoxForm(prev => ({
                                            ...prev,
                                            type: e.target.value,
                                        }))
                                    }
                                />
                            </div>
                        </div>
                        <div className="space-y-1">
                            <Label>Tên túi quà</Label>
                            <Input
                                value={newBoxForm.name}
                                onChange={e =>
                                    setNewBoxForm(prev => ({
                                        ...prev,
                                        name: e.target.value,
                                    }))
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Mô tả</Label>
                            <Textarea
                                rows={2}
                                value={newBoxForm.description}
                                onChange={e =>
                                    setNewBoxForm(prev => ({
                                        ...prev,
                                        description: e.target.value,
                                    }))
                                }
                            />
                        </div>
                        <div className="grid grid-cols-1 gap-2 rounded-md border bg-muted/20 p-2.5 sm:grid-cols-4">
                            <div className="space-y-1 sm:col-span-3">
                                <Label className="text-xs">
                                    Vật phẩm nhận được khi mở (tùy chọn)
                                </Label>
                                <ItemPicker
                                    tables={ITEM_TABLE_29}
                                    layout="popover"
                                    placeholder="Tìm vật phẩm sẽ nhận..."
                                    selectedLabel={
                                        Number(newBoxForm.i1 || 0) > 0
                                            ? `#${newBoxForm.i1} — ${newBoxForm.i1Name}`
                                            : undefined
                                    }
                                    onSelect={row =>
                                        setNewBoxForm(prev => ({
                                            ...prev,
                                            i1: String(row.itemId),
                                            i1Name: row.name,
                                        }))
                                    }
                                />
                            </div>
                            <div className="space-y-1">
                                <Label className="text-xs">Số lượng</Label>
                                <Input
                                    type="number"
                                    value={newBoxForm.i2}
                                    onChange={e =>
                                        setNewBoxForm(prev => ({
                                            ...prev,
                                            i2: e.target.value,
                                        }))
                                    }
                                />
                            </div>
                        </div>
                    </div>
                    <DialogFooter>
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => setCreateBoxOpen(false)}
                        >
                            Hủy
                        </Button>
                        <Button
                            type="button"
                            disabled={creatingBox}
                            onClick={() => void handleCreateBox()}
                        >
                            {creatingBox ? "Đang tạo..." : "Tạo túi quà"}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <AlertDialog open={deleteBoxOpen} onOpenChange={setDeleteBoxOpen}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>
                            Xóa túi quà #{boxDetail?.id} & đưa vào Backup?
                        </AlertDialogTitle>
                        <AlertDialogDescription>
                            Túi quà <strong>{boxDetail?.name}</strong> cùng toàn
                            bộ <strong>{awards.length}</strong> dòng phần thưởng
                            con sẽ bị xóa và được sao lưu tự động vào{" "}
                            <code>supabase/seeds/backups/</code>.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Hủy</AlertDialogCancel>
                        <AlertDialogAction
                            disabled={deletingBox}
                            onClick={e => {
                                e.preventDefault()
                                void handleDeleteBox()
                            }}
                        >
                            {deletingBox ? "Đang xóa..." : "Xóa & Sao lưu"}
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>

            <Dialog open={awardDialogOpen} onOpenChange={setAwardDialogOpen}>
                <DialogContent className="max-w-lg">
                    <DialogHeader>
                        <DialogTitle>
                            {editingAwardId
                                ? `Sửa phần thưởng #${editingAwardId}`
                                : "Thêm phần thưởng vào túi quà"}
                        </DialogTitle>
                    </DialogHeader>

                    <div className="space-y-3">
                        <div className="space-y-1">
                            <Label>Loại phần thưởng</Label>
                            <Select
                                value={awardForm.type}
                                onValueChange={v =>
                                    setAwardForm(prev => ({
                                        ...prev,
                                        type: v,
                                        awardId: v === "31" ? "0" : "",
                                        awardName: "",
                                    }))
                                }
                            >
                                <SelectTrigger>
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    {BOX_ITEM_AWARD_TYPE_OPTIONS.map(opt => (
                                        <SelectItem key={opt.value} value={opt.value}>
                                            {opt.label}
                                        </SelectItem>
                                    ))}
                                </SelectContent>
                            </Select>
                        </div>

                        {numericType === 30 ? (
                            <div className="space-y-1">
                                <Label>Loại tiền cơ bản</Label>
                                <Select
                                    value={awardForm.awardId || "0"}
                                    onValueChange={v =>
                                        setAwardForm(prev => ({
                                            ...prev,
                                            awardId: v,
                                        }))
                                    }
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {BOX_ITEM_CURRENCY_OPTIONS.map(opt => (
                                            <SelectItem
                                                key={opt.value}
                                                value={opt.value}
                                            >
                                                {opt.label}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>
                        ) : numericType === 35 ? (
                            <div className="space-y-1">
                                <Label>Loại điểm / tiền tệ game</Label>
                                <Select
                                    value={awardForm.awardId || "1"}
                                    onValueChange={v =>
                                        setAwardForm(prev => ({
                                            ...prev,
                                            awardId: v,
                                        }))
                                    }
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {BOX_ITEM_GAME_CURRENCY_OPTIONS.map(opt => (
                                            <SelectItem
                                                key={opt.value}
                                                value={opt.value}
                                            >
                                                {opt.label}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>
                        ) : numericType === 31 ? (
                            <div className="rounded-md border bg-muted/40 p-2 text-xs text-muted-foreground">
                                Phần thưởng Kinh nghiệm sử dụng award_id = 0, hãy nhập số EXP vào ô Số lượng bên dưới.
                            </div>
                        ) : numericType === 19 || numericType === 29 ? (
                            <div className="space-y-1">
                                <Label>Tìm & Chọn {numericType === 19 ? "Trang bị" : "Vật phẩm"}</Label>
                                <ItemPicker
                                    tables={numericType === 19 ? ITEM_TABLE_19 : ITEM_TABLE_29}
                                    layout="popover"
                                    placeholder="Gõ tên hoặc ID để tìm..."
                                    selectedLabel={
                                        awardForm.awardId
                                            ? `#${awardForm.awardId} — ${awardForm.awardName}`
                                            : undefined
                                    }
                                    onSelect={row =>
                                        setAwardForm(prev => ({
                                            ...prev,
                                            awardId: String(row.itemId),
                                            awardName: row.name,
                                        }))
                                    }
                                />
                                <Input
                                    type="number"
                                    value={awardForm.awardId}
                                    onChange={e =>
                                        setAwardForm(prev => ({
                                            ...prev,
                                            awardId: e.target.value,
                                        }))
                                    }
                                    placeholder="Hoặc nhập ID trực tiếp"
                                    className="mt-1"
                                />
                            </div>
                        ) : (
                            <div className="space-y-1">
                                <Label>Tìm & Chọn Pet / Danh hiệu / Buff / Kỹ năng</Label>
                                <EntityCombobox
                                    placeholder="Gõ tên hoặc ID để gợi ý..."
                                    selectedLabel={
                                        awardForm.awardId
                                            ? `#${awardForm.awardId} — ${awardForm.awardName}`
                                            : undefined
                                    }
                                    onSearch={searchAwardOptions}
                                    onSelect={opt =>
                                        setAwardForm(prev => ({
                                            ...prev,
                                            awardId: String(opt.id),
                                            awardName: opt.label,
                                        }))
                                    }
                                />
                                <Input
                                    type="number"
                                    value={awardForm.awardId}
                                    onChange={e =>
                                        setAwardForm(prev => ({
                                            ...prev,
                                            awardId: e.target.value,
                                        }))
                                    }
                                    placeholder="Hoặc nhập ID trực tiếp"
                                    className="mt-1"
                                />
                            </div>
                        )}

                        <div className="grid grid-cols-2 gap-3">
                            <div className="space-y-1">
                                <Label>Số lượng</Label>
                                <Input
                                    type="number"
                                    disabled={boxItemAwardUsesFixedCount(
                                        numericType as 12
                                    )}
                                    value={awardForm.count}
                                    onChange={e =>
                                        setAwardForm(prev => ({
                                            ...prev,
                                            count: e.target.value,
                                        }))
                                    }
                                />
                            </div>
                            <div className="space-y-1">
                                <Label>Trọng số (rate)</Label>
                                <Input
                                    type="number"
                                    value={awardForm.rate}
                                    onChange={e =>
                                        setAwardForm(prev => ({
                                            ...prev,
                                            rate: e.target.value,
                                        }))
                                    }
                                />
                            </div>
                            <div className="space-y-1">
                                <Label>Phẩm chất / Màu</Label>
                                <Select
                                    value={awardForm.quality}
                                    onValueChange={v =>
                                        setAwardForm(prev => ({
                                            ...prev,
                                            quality: v,
                                        }))
                                    }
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
                                <Label>Thời hạn (ngày, 0 = vĩnh viễn)</Label>
                                <Input
                                    type="number"
                                    value={awardForm.durationDays}
                                    onChange={e =>
                                        setAwardForm(prev => ({
                                            ...prev,
                                            durationDays: e.target.value,
                                        }))
                                    }
                                />
                            </div>
                        </div>

                        <div className="flex items-center justify-between rounded-md border p-3">
                            <div>
                                <div className="text-sm font-medium">
                                    Phần thưởng cố định (Guaranteed)
                                </div>
                                <div className="text-xs text-muted-foreground">
                                    Luôn nhận được khi mở túi, không chia tỷ lệ quay ngẫu nhiên
                                </div>
                            </div>
                            <Switch
                                checked={awardForm.guaranteed}
                                onCheckedChange={checked =>
                                    setAwardForm(prev => ({
                                        ...prev,
                                        guaranteed: checked,
                                    }))
                                }
                            />
                        </div>
                    </div>

                    <DialogFooter>
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => setAwardDialogOpen(false)}
                        >
                            Hủy
                        </Button>
                        <Button
                            type="button"
                            disabled={savingAward}
                            onClick={() => void handleSaveAward()}
                        >
                            {savingAward ? "Đang lưu..." : "Lưu phần thưởng"}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    )
}
