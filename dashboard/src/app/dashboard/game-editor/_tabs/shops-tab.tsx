"use client"

import { useCallback, useEffect, useState } from "react"
import {
    Edit3,
    Plus,
    RefreshCw,
    Search,
    Store,
    Tag,
    Trash2,
} from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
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
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import type { ShopCategory, ShopSlotRecord, ShopSummary } from "../_lib/types"
import { ItemIconThumb } from "../_components/asset-media-picker"
import { ShopNpcs } from "../_components/shop-npcs"
import { ShopSlotDialog } from "../_components/shop-slot-dialog"

type ShopsTabProps = {
    onOverrideUpdated: () => void
    onTriggerReload: () => Promise<void>
}

const CATEGORY_TABS: Array<{ key: "all" | ShopCategory; label: string }> = [
    { key: "all", label: "Tất cả" },
    { key: "NPC", label: "Shop NPC" },
    { key: "Vàng", label: "Shop Vàng" },
    { key: "VIP", label: "Shop VIP" },
    { key: "Điểm", label: "Shop Điểm" },
    { key: "Khác", label: "Khác" },
]

function formatShortTime(iso: string | null): string {
    if (!iso) return "Vô thời hạn"
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return iso
    return d.toLocaleString("vi-VN", {
        day: "2-digit",
        month: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
    })
}

export function ShopsTab({
    onOverrideUpdated,
    onTriggerReload,
}: ShopsTabProps) {
    const [shops, setShops] = useState<ShopSummary[]>([])
    const [countsByCategory, setCountsByCategory] = useState<
        Record<string, number>
    >({})
    const [category, setCategory] = useState<"all" | ShopCategory>("all")
    const [statusFilter, setStatusFilter] = useState<"all" | "open" | "closed">("all")
    const [currencyFilter, setCurrencyFilter] = useState("all")
    const [searchInput, setSearchInput] = useState("")
    const [appliedSearch, setAppliedSearch] = useState("")
    const [loadingShops, setLoadingShops] = useState(false)
    const [syncingAll, setSyncingAll] = useState(false)

    const [selectedShop, setSelectedShop] = useState<ShopSummary | null>(null)
    const [slots, setSlots] = useState<ShopSlotRecord[]>([])
    const [slotSearch, setSlotSearch] = useState("")
    const [loadingSlots, setLoadingSlots] = useState(false)

    const [slotDialogOpen, setSlotDialogOpen] = useState(false)
    const [editingSlot, setEditingSlot] = useState<ShopSlotRecord | null>(null)

    const [shopDialogOpen, setShopDialogOpen] = useState(false)
    const [editingShop, setEditingShop] = useState<ShopSummary | null>(null)
    const [shopFormId, setShopFormId] = useState("")
    const [shopFormName, setShopFormName] = useState("")
    const [shopFormType, setShopFormType] = useState("0")
    const [shopFormEnabled, setShopFormEnabled] = useState(true)
    const [savingShop, setSavingShop] = useState(false)

    const loadShops = useCallback(async () => {
        setLoadingShops(true)
        try {
            const params = new URLSearchParams({
                category,
                status: statusFilter,
            })
            if (currencyFilter !== "all") params.set("currency", currencyFilter)
            if (appliedSearch.trim()) params.set("q", appliedSearch.trim())

            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorShops}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải danh sách shop")
            }
            const list = (data.items || []) as ShopSummary[]
            setShops(list)
            setCountsByCategory((data.countsByCategory || {}) as Record<string, number>)

            setSelectedShop(prev => {
                if (!prev) return list[0] ?? null
                return (
                    list.find(
                        s =>
                            s.shop_id === prev.shop_id &&
                            s.source_table === prev.source_table
                    ) ||
                    list[0] ||
                    null
                )
            })
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi tải danh sách shop")
        } finally {
            setLoadingShops(false)
        }
    }, [category, statusFilter, currencyFilter, appliedSearch])

    useEffect(() => {
        void loadShops()
    }, [loadShops])

    const loadSlots = useCallback(async () => {
        if (!selectedShop) {
            setSlots([])
            return
        }
        setLoadingSlots(true)
        try {
            const slotTable =
                selectedShop.source_table === "data_tbl_credit"
                    ? "data_tbl_credit"
                    : "data_tbl_shop_slot"
            const params = new URLSearchParams({
                shopId: String(selectedShop.shop_id),
                sourceTable: slotTable,
            })
            if (slotSearch.trim()) params.set("q", slotSearch.trim())

            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorShopSlots}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải vật phẩm trong shop")
            }
            setSlots((data.items || []) as ShopSlotRecord[])
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi tải slot shop")
        } finally {
            setLoadingSlots(false)
        }
    }, [selectedShop, slotSearch])

    useEffect(() => {
        void loadSlots()
    }, [loadSlots])

    const handleScanAndSync = async () => {
        setSyncingAll(true)
        try {
            await loadShops()
            await loadSlots()
            await onTriggerReload()
            onOverrideUpdated()
        } finally {
            setSyncingAll(false)
        }
    }

    const handleToggleShopEnabled = async (shop: ShopSummary, nextEnabled: boolean) => {
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorShops),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        shop_id: shop.shop_id,
                        source_table: shop.source_table,
                        name: shop.name,
                        shop_type: shop.shop_type,
                        is_enabled: nextEnabled,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể đổi trạng thái shop")
            }
            toast.success(data.message)
            onOverrideUpdated()
            await loadShops()
            if (selectedShop?.shop_id === shop.shop_id) {
                await loadSlots()
            }
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi cập nhật shop")
        }
    }

    const handleDeleteShop = async (shop: ShopSummary) => {
        if (shop.source_table !== "data_tbl_shop") {
            toast.error("Shop Điểm tổng hợp từ nhiều slot, hãy xóa từng món thay vì xóa shop")
            return
        }
        if (
            !window.confirm(
                `Xóa cửa hàng #${shop.shop_id} (${shop.name}) cùng ${shop.slot_count} vật phẩm? (Sẽ lưu vào kho backup để khôi phục khi cần)`
            )
        ) {
            return
        }
        try {
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorShops}?shopId=${shop.shop_id}`
                ),
                { method: "DELETE" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể xóa shop")
            }
            toast.success(data.message)
            onOverrideUpdated()
            await loadShops()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi xóa shop")
        }
    }

    const handleToggleSlotEnabled = async (slot: ShopSlotRecord, nextEnabled: boolean) => {
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorShopSlots),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        id: slot.id,
                        source_table: slot.source_table,
                        shop_id: slot.shop_id,
                        item_id: slot.item_id,
                        type: slot.type,
                        currency_kind: slot.currency_kind,
                        currency_type: slot.currency_type,
                        price: slot.price,
                        position: slot.position,
                        tab: slot.tab === 5 && nextEnabled ? 0 : slot.tab,
                        amount: slot.amount,
                        limit_num: slot.limit_num,
                        quality: slot.quality,
                        is_enabled: nextEnabled,
                        sale_price: slot.sale_price,
                        sale_start_at: slot.sale_start_at,
                        sale_end_at: slot.sale_end_at,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể cập nhật trạng thái món")
            }
            toast.success(nextEnabled ? `Đã mở bán món #${slot.id}` : `Đã tạm ẩn món #${slot.id}`)
            onOverrideUpdated()
            await loadSlots()
            await loadShops()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi cập nhật món")
        }
    }

    const handleDeleteSlot = async (slot: ShopSlotRecord) => {
        if (
            !window.confirm(
                `Xóa món #${slot.id} (${slot.item_name || slot.item_id}) khỏi shop?`
            )
        ) {
            return
        }
        try {
            const params = new URLSearchParams({
                id: String(slot.id),
                sourceTable: slot.source_table,
            })
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorShopSlots}?${params.toString()}`
                ),
                { method: "DELETE" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể xóa vật phẩm khỏi shop")
            }
            toast.success(data.message)
            onOverrideUpdated()
            await loadSlots()
            await loadShops()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi xóa vật phẩm")
        }
    }

    const openCreateShopDialog = () => {
        setEditingShop(null)
        setShopFormId("")
        setShopFormName("")
        setShopFormType("0")
        setShopFormEnabled(true)
        setShopDialogOpen(true)
    }

    const openEditShopDialog = (shop: ShopSummary) => {
        setEditingShop(shop)
        setShopFormId(String(shop.shop_id))
        setShopFormName(shop.name)
        setShopFormType(String(shop.shop_type))
        setShopFormEnabled(shop.is_enabled)
        setShopDialogOpen(true)
    }

    const handleSaveShop = async () => {
        if (!shopFormName.trim()) {
            toast.error("Tên shop không được để trống")
            return
        }
        setSavingShop(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorShops),
                {
                    method: editingShop ? "PATCH" : "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        shop_id: editingShop
                            ? editingShop.shop_id
                            : Number.parseInt(shopFormId, 10) || 0,
                        source_table: editingShop?.source_table || "data_tbl_shop",
                        name: shopFormName.trim(),
                        shop_type: Number.parseInt(shopFormType, 10) || 0,
                        is_enabled: shopFormEnabled,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu thông tin shop")
            }
            toast.success(data.message)
            onOverrideUpdated()
            setShopDialogOpen(false)
            await loadShops()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu shop")
        } finally {
            setSavingShop(false)
        }
    }

    return (
        <div className="space-y-4">
            <Card>
                <CardHeader className="pb-3">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <CardTitle className="flex items-center gap-2 text-lg">
                                <Store className="h-5 w-5" />
                                Quản lý toàn bộ Shop &amp; Vật phẩm bày bán
                            </CardTitle>
                            <CardDescription>
                                Tự động quét tất cả Shop NPC, Shop Vàng, Shop VIP và Shop Điểm từ DB; bật/tắt shop, chỉnh giá và cấu hình khuyến mãi theo khung giờ. Giá Test Sandbox được giữ nguyên.
                            </CardDescription>
                        </div>
                        <div className="flex flex-wrap items-center gap-2">
                            <Button
                                type="button"
                                variant="outline"
                                onClick={openCreateShopDialog}
                                className="gap-1.5"
                            >
                                <Plus className="h-4 w-4" />
                                Tạo Shop mới
                            </Button>
                            <Button
                                type="button"
                                onClick={() => void handleScanAndSync()}
                                disabled={syncingAll}
                                className="gap-1.5"
                            >
                                <RefreshCw
                                    className={`h-4 w-4 ${syncingAll ? "animate-spin" : ""}`}
                                />
                                {syncingAll
                                    ? "Đang quét & đồng bộ..."
                                    : "Quét & Đồng bộ Shop"}
                            </Button>
                        </div>
                    </div>
                </CardHeader>
                <CardContent className="space-y-3">
                    <div className="flex flex-wrap gap-1.5">
                        {CATEGORY_TABS.map(item => (
                            <Button
                                key={item.key}
                                type="button"
                                size="sm"
                                variant={category === item.key ? "default" : "outline"}
                                onClick={() => setCategory(item.key)}
                                className="gap-1.5"
                            >
                                <span>{item.label}</span>
                                <Badge
                                    variant={category === item.key ? "secondary" : "outline"}
                                    className="px-1.5 py-0 text-[11px]"
                                >
                                    {countsByCategory[item.key] ?? 0}
                                </Badge>
                            </Button>
                        ))}
                    </div>

                    <div className="flex flex-wrap items-center gap-2">
                        <div className="relative min-w-[240px] flex-1">
                            <Search className="pointer-events-none absolute top-2.5 left-2.5 h-4 w-4 text-muted-foreground" />
                            <Input
                                value={searchInput}
                                onChange={e => setSearchInput(e.target.value)}
                                onKeyDown={e => {
                                    if (e.key === "Enter") {
                                        setAppliedSearch(searchInput)
                                    }
                                }}
                                placeholder="Tìm theo ID shop, tên shop, tên NPC..."
                                className="pl-8"
                            />
                        </div>
                        <Button
                            type="button"
                            variant="secondary"
                            onClick={() => setAppliedSearch(searchInput)}
                        >
                            Tìm kiếm
                        </Button>
                        <Select
                            value={statusFilter}
                            onValueChange={v =>
                                setStatusFilter(v as "all" | "open" | "closed")
                            }
                        >
                            <SelectTrigger className="w-40">
                                <SelectValue placeholder="Trạng thái" />
                            </SelectTrigger>
                            <SelectContent>
                                <SelectItem value="all">Tất cả trạng thái</SelectItem>
                                <SelectItem value="open">Đang mở</SelectItem>
                                <SelectItem value="closed">Đang đóng</SelectItem>
                            </SelectContent>
                        </Select>
                        <Select
                            value={currencyFilter}
                            onValueChange={setCurrencyFilter}
                        >
                            <SelectTrigger className="w-44">
                                <SelectValue placeholder="Tiền tệ" />
                            </SelectTrigger>
                            <SelectContent>
                                <SelectItem value="all">Tất cả tiền tệ</SelectItem>
                                <SelectItem value="vàng">Có dùng Vàng</SelectItem>
                                <SelectItem value="bạc">Có dùng Bạc</SelectItem>
                                <SelectItem value="điểm">Có dùng Điểm</SelectItem>
                            </SelectContent>
                        </Select>
                    </div>
                </CardContent>
            </Card>

            <div className="grid gap-4 lg:grid-cols-12">
                <Card className="lg:col-span-5">
                    <CardHeader className="pb-2">
                        <CardTitle className="text-base">
                            Danh sách Shop ({shops.length})
                        </CardTitle>
                    </CardHeader>
                    <CardContent className="max-h-[640px] overflow-y-auto p-0">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead className="w-16">ID</TableHead>
                                    <TableHead>Tên / Nhóm</TableHead>
                                    <TableHead className="w-20 text-center">Mở</TableHead>
                                    <TableHead className="w-20 text-right">Thao tác</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {loadingShops ? (
                                    <TableRow>
                                        <TableCell
                                            colSpan={4}
                                            className="py-8 text-center text-muted-foreground"
                                        >
                                            Đang quét danh sách shop...
                                        </TableCell>
                                    </TableRow>
                                ) : shops.length === 0 ? (
                                    <TableRow>
                                        <TableCell
                                            colSpan={4}
                                            className="py-8 text-center text-muted-foreground"
                                        >
                                            Không tìm thấy shop phù hợp.
                                        </TableCell>
                                    </TableRow>
                                ) : (
                                    shops.map(shop => {
                                        const isSelected =
                                            selectedShop?.shop_id === shop.shop_id &&
                                            selectedShop?.source_table === shop.source_table
                                        return (
                                            <TableRow
                                                key={`${shop.source_table}:${shop.shop_id}`}
                                                className={`cursor-pointer ${
                                                    isSelected ? "bg-muted/70" : ""
                                                }`}
                                                onClick={() => setSelectedShop(shop)}
                                            >
                                                <TableCell className="font-mono text-xs">
                                                    #{shop.shop_id}
                                                </TableCell>
                                                <TableCell>
                                                    <div className="space-y-0.5">
                                                        <div className="flex flex-wrap items-center gap-1.5 font-medium">
                                                            <span>{shop.name}</span>
                                                            <Badge variant="outline" className="text-[10px]">
                                                                {shop.category}
                                                            </Badge>
                                                            {shop.sale_slot_count > 0 ? (
                                                                <Badge className="bg-amber-500/15 text-amber-700 text-[10px]">
                                                                    {shop.sale_slot_count} Sale
                                                                </Badge>
                                                            ) : null}
                                                        </div>
                                                        <div className="text-[11px] text-muted-foreground">
                                                            {shop.active_slot_count}/{shop.slot_count} món ·{" "}
                                                            {shop.currency_summary || "Chưa có tiền tệ"}
                                                        </div>
                                                        {shop.npc_names ? (
                                                            <div className="text-[11px] text-sky-700">
                                                                NPC: {shop.npc_names}
                                                            </div>
                                                        ) : null}
                                                    </div>
                                                </TableCell>
                                                <TableCell
                                                    className="text-center"
                                                    onClick={e => e.stopPropagation()}
                                                >
                                                    <Switch
                                                        checked={shop.is_enabled}
                                                        onCheckedChange={checked =>
                                                            void handleToggleShopEnabled(
                                                                shop,
                                                                checked
                                                            )
                                                        }
                                                    />
                                                </TableCell>
                                                <TableCell
                                                    className="text-right"
                                                    onClick={e => e.stopPropagation()}
                                                >
                                                    <div className="flex justify-end gap-1">
                                                        {shop.source_table === "data_tbl_shop" ? (
                                                            <>
                                                                <Button
                                                                    type="button"
                                                                    size="icon"
                                                                    variant="ghost"
                                                                    className="h-7 w-7"
                                                                    onClick={() =>
                                                                        openEditShopDialog(shop)
                                                                    }
                                                                >
                                                                    <Edit3 className="h-3.5 w-3.5" />
                                                                </Button>
                                                                <Button
                                                                    type="button"
                                                                    size="icon"
                                                                    variant="ghost"
                                                                    className="h-7 w-7 text-destructive"
                                                                    onClick={() =>
                                                                        void handleDeleteShop(shop)
                                                                    }
                                                                >
                                                                    <Trash2 className="h-3.5 w-3.5" />
                                                                </Button>
                                                            </>
                                                        ) : null}
                                                    </div>
                                                </TableCell>
                                            </TableRow>
                                        )
                                    })
                                )}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>

                <Card className="lg:col-span-7">
                    <CardHeader className="pb-3">
                        {selectedShop ? (
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <div>
                                    <CardTitle className="flex items-center gap-2 text-base">
                                        <span>
                                            #{selectedShop.shop_id} — {selectedShop.name}
                                        </span>
                                        <Badge
                                            variant={
                                                selectedShop.is_enabled
                                                    ? "default"
                                                    : "destructive"
                                            }
                                        >
                                            {selectedShop.is_enabled
                                                ? "Đang mở"
                                                : "Đang đóng"}
                                        </Badge>
                                    </CardTitle>
                                    <CardDescription>
                                        {selectedShop.category} · {slots.length} món
                                    </CardDescription>
                                </div>
                                <div className="flex items-center gap-2">
                                    <Input
                                        value={slotSearch}
                                        onChange={e => setSlotSearch(e.target.value)}
                                        placeholder="Lọc món trong shop..."
                                        className="h-8 w-44"
                                    />
                                    <Button
                                        type="button"
                                        size="sm"
                                        onClick={() => {
                                            setEditingSlot(null)
                                            setSlotDialogOpen(true)
                                        }}
                                        className="gap-1"
                                    >
                                        <Plus className="h-4 w-4" />
                                        Thêm món
                                    </Button>
                                </div>
                            </div>
                        ) : (
                            <CardTitle className="text-base">
                                Chọn một Shop ở bên trái để xem chi tiết
                            </CardTitle>
                        )}
                        {selectedShop?.source_table === "data_tbl_shop" ? (
                            <ShopNpcs
                                shopId={selectedShop.shop_id}
                                onChanged={() => {
                                    onOverrideUpdated()
                                    void loadShops()
                                }}
                            />
                        ) : null}
                    </CardHeader>
                    <CardContent className="max-h-[640px] overflow-y-auto p-0">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Vật phẩm</TableHead>
                                    <TableHead className="w-20">Tab/Vị trí</TableHead>
                                    <TableHead>Tiền tệ &amp; Giá</TableHead>
                                    <TableHead>Sale / Khung giờ</TableHead>
                                    <TableHead className="w-16 text-center">Bán</TableHead>
                                    <TableHead className="w-20 text-right">Thao tác</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {!selectedShop ? (
                                    <TableRow>
                                        <TableCell
                                            colSpan={6}
                                            className="py-10 text-center text-muted-foreground"
                                        >
                                            Chưa chọn shop.
                                        </TableCell>
                                    </TableRow>
                                ) : loadingSlots ? (
                                    <TableRow>
                                        <TableCell
                                            colSpan={6}
                                            className="py-10 text-center text-muted-foreground"
                                        >
                                            Đang tải vật phẩm...
                                        </TableCell>
                                    </TableRow>
                                ) : slots.length === 0 ? (
                                    <TableRow>
                                        <TableCell
                                            colSpan={6}
                                            className="py-10 text-center text-muted-foreground"
                                        >
                                            Shop này chưa có vật phẩm nào.
                                        </TableCell>
                                    </TableRow>
                                ) : (
                                    slots.map(slot => (
                                        <TableRow key={`${slot.source_table}:${slot.id}`}>
                                            <TableCell>
                                                <div className="flex items-center gap-2">
                                                    <ItemIconThumb
                                                        iconCode={slot.icon_code}
                                                        alt={slot.item_name || String(slot.item_id)}
                                                        size={32}
                                                    />
                                                    <div>
                                                        <div className="text-sm font-medium">
                                                            {slot.item_name || `Vật phẩm #${slot.item_id}`}
                                                        </div>
                                                        <div className="font-mono text-[11px] text-muted-foreground">
                                                            slot #{slot.id} · item #{slot.item_id}
                                                            {slot.limit_num > 0
                                                                ? ` · Giới hạn ${slot.limit_num}`
                                                                : ""}
                                                        </div>
                                                        {slot.item_description ? (
                                                            <div
                                                                className="line-clamp-2 max-w-md text-xs text-muted-foreground"
                                                                title={slot.item_description}
                                                            >
                                                                {slot.item_description}
                                                            </div>
                                                        ) : null}
                                                    </div>
                                                </div>
                                            </TableCell>
                                            <TableCell className="font-mono text-xs">
                                                t{slot.tab} / p{slot.position}
                                            </TableCell>
                                            <TableCell>
                                                <div className="text-xs font-medium">
                                                    {slot.price.toLocaleString("vi-VN")}
                                                </div>
                                                <div className="text-[11px] text-muted-foreground">
                                                    {slot.currency_label}
                                                </div>
                                            </TableCell>
                                            <TableCell>
                                                {slot.sale_price !== null ? (
                                                    <div className="space-y-0.5">
                                                        <Badge
                                                            variant={
                                                                slot.sale_active_now
                                                                    ? "default"
                                                                    : "outline"
                                                            }
                                                            className="gap-1 text-[11px]"
                                                        >
                                                            <Tag className="h-3 w-3" />
                                                            {slot.sale_price.toLocaleString("vi-VN")}
                                                            {slot.sale_active_now
                                                                ? " (Đang Sale)"
                                                                : " (Ngoài giờ)"}
                                                        </Badge>
                                                        <div className="text-[10px] text-muted-foreground">
                                                            {slot.sale_start_at || slot.sale_end_at
                                                                ? `${formatShortTime(slot.sale_start_at)} -> ${formatShortTime(slot.sale_end_at)}`
                                                                : "Vô thời hạn"}
                                                        </div>
                                                    </div>
                                                ) : (
                                                    <span className="text-xs text-muted-foreground">
                                                        —
                                                    </span>
                                                )}
                                            </TableCell>
                                            <TableCell className="text-center">
                                                <Switch
                                                    checked={slot.is_enabled}
                                                    onCheckedChange={checked =>
                                                        void handleToggleSlotEnabled(
                                                            slot,
                                                            checked
                                                        )
                                                    }
                                                />
                                            </TableCell>
                                            <TableCell className="text-right">
                                                <div className="flex justify-end gap-1">
                                                    <Button
                                                        type="button"
                                                        size="icon"
                                                        variant="ghost"
                                                        className="h-7 w-7"
                                                        onClick={() => {
                                                            setEditingSlot(slot)
                                                            setSlotDialogOpen(true)
                                                        }}
                                                    >
                                                        <Edit3 className="h-3.5 w-3.5" />
                                                    </Button>
                                                    <Button
                                                        type="button"
                                                        size="icon"
                                                        variant="ghost"
                                                        className="h-7 w-7 text-destructive"
                                                        onClick={() =>
                                                            void handleDeleteSlot(slot)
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
                    </CardContent>
                </Card>
            </div>

            <ShopSlotDialog
                open={slotDialogOpen}
                onOpenChange={setSlotDialogOpen}
                shop={selectedShop}
                editingSlot={editingSlot}
                onSaved={() => {
                    void loadSlots()
                    void loadShops()
                }}
                onOverrideUpdated={onOverrideUpdated}
            />

            <Dialog open={shopDialogOpen} onOpenChange={setShopDialogOpen}>
                <DialogContent className="max-w-md">
                    <DialogHeader>
                        <DialogTitle>
                            {editingShop
                                ? `Chỉnh sửa Shop #${editingShop.shop_id}`
                                : "Tạo Cửa hàng (Shop) mới"}
                        </DialogTitle>
                    </DialogHeader>
                    <div className="space-y-3">
                        {!editingShop ? (
                            <div className="space-y-1.5">
                                <Label>ID Shop (để trống = tự sinh)</Label>
                                <Input
                                    type="number"
                                    min={1}
                                    value={shopFormId}
                                    onChange={e => setShopFormId(e.target.value)}
                                />
                            </div>
                        ) : null}
                        <div className="space-y-1.5">
                            <Label>Tên cửa hàng</Label>
                            <Input
                                value={shopFormName}
                                onChange={e => setShopFormName(e.target.value)}
                                placeholder="Ví dụ: Shop Sự Kiện Đặc Biệt"
                            />
                        </div>
                        <div className="space-y-1.5">
                            <Label>Loại (type)</Label>
                            <Input
                                type="number"
                                min={0}
                                value={shopFormType}
                                onChange={e => setShopFormType(e.target.value)}
                            />
                        </div>
                        <label className="flex items-center gap-2 text-sm font-medium">
                            <Switch
                                checked={shopFormEnabled}
                                onCheckedChange={setShopFormEnabled}
                            />
                            {shopFormEnabled ? "Đang mở" : "Tạm đóng"}
                        </label>
                    </div>
                    <DialogFooter>
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => setShopDialogOpen(false)}
                        >
                            Hủy
                        </Button>
                        <Button
                            type="button"
                            onClick={() => void handleSaveShop()}
                            disabled={savingShop}
                        >
                            {savingShop ? "Đang lưu..." : "Lưu cửa hàng"}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    )
}
