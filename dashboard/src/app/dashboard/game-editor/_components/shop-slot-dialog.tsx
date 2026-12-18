"use client"

import { useCallback, useEffect, useState } from "react"
import { toast } from "sonner"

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
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import type { ShopSlotRecord, ShopSummary } from "../_lib/types"
import { EntityCombobox, type ComboboxOption } from "./entity-combobox"

type SaleMode = "none" | "fixed" | "percent"

type ShopSlotDialogProps = {
    open: boolean
    onOpenChange: (open: boolean) => void
    shop: ShopSummary | null
    editingSlot: ShopSlotRecord | null
    onSaved: () => void
    onOverrideUpdated: () => void
}

function toDatetimeLocalValue(iso: string | null | undefined): string {
    if (!iso) return ""
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return ""
    const pad = (n: number) => String(n).padStart(2, "0")
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export function ShopSlotDialog({
    open,
    onOpenChange,
    shop,
    editingSlot,
    onSaved,
    onOverrideUpdated,
}: ShopSlotDialogProps) {
    const isCredit = shop?.source_table === "data_tbl_credit"

    const [itemId, setItemId] = useState("")
    const [selectedItemLabel, setSelectedItemLabel] = useState("")
    const [itemType, setItemType] = useState("29")
    const [currencyKind, setCurrencyKind] = useState("gold")
    const [currencyType, setCurrencyType] = useState("12")
    const [price, setPrice] = useState("0")
    const [position, setPosition] = useState("0")
    const [tab, setTab] = useState("1")
    const [limitNum, setLimitNum] = useState("0")
    const [quality, setQuality] = useState("0")
    const [isEnabled, setIsEnabled] = useState(true)

    const [saleMode, setSaleMode] = useState<SaleMode>("none")
    const [saleValue, setSaleValue] = useState("")
    const [unlimitedSale, setUnlimitedSale] = useState(true)
    const [saleStartAt, setSaleStartAt] = useState("")
    const [saleEndAt, setSaleEndAt] = useState("")
    const [saving, setSaving] = useState(false)

    useEffect(() => {
        if (!open) return
        if (editingSlot) {
            setItemId(String(editingSlot.item_id))
            setSelectedItemLabel(
                editingSlot.item_name
                    ? `#${editingSlot.item_id} - ${editingSlot.item_name}`
                    : `#${editingSlot.item_id}`
            )
            setItemType(String(editingSlot.type || 29))
            setCurrencyKind(editingSlot.currency_kind || (isCredit ? "credit" : "gold"))
            setCurrencyType(String(editingSlot.currency_type || 12))
            setPrice(String(editingSlot.price ?? 0))
            setPosition(String(editingSlot.position ?? 0))
            setTab(String(editingSlot.tab ?? 1))
            setLimitNum(String(isCredit ? editingSlot.limit_num : editingSlot.amount))
            setQuality(String(editingSlot.quality ?? 0))
            setIsEnabled(editingSlot.is_enabled)

            if (editingSlot.sale_price !== null && editingSlot.sale_price >= 0) {
                setSaleMode("fixed")
                setSaleValue(String(editingSlot.sale_price))
                const hasWindow = Boolean(
                    editingSlot.sale_start_at || editingSlot.sale_end_at
                )
                setUnlimitedSale(!hasWindow)
                setSaleStartAt(toDatetimeLocalValue(editingSlot.sale_start_at))
                setSaleEndAt(toDatetimeLocalValue(editingSlot.sale_end_at))
            } else {
                setSaleMode("none")
                setSaleValue("")
                setUnlimitedSale(true)
                setSaleStartAt("")
                setSaleEndAt("")
            }
        } else {
            setItemId("")
            setSelectedItemLabel("")
            setItemType("29")
            setCurrencyKind(isCredit ? "credit" : "gold")
            setCurrencyType("12")
            setPrice("100")
            setPosition("0")
            setTab("1")
            setLimitNum("0")
            setQuality("0")
            setIsEnabled(true)
            setSaleMode("none")
            setSaleValue("")
            setUnlimitedSale(true)
            setSaleStartAt("")
            setSaleEndAt("")
        }
    }, [open, editingSlot, isCredit])

    const handleSearchItem = useCallback(
        async (query: string): Promise<ComboboxOption[]> => {
            const qParam = encodeURIComponent(query)
            const [itemRes, equipRes] = await Promise.all([
                fetch(
                    buildDashboardAPIPath(
                        `${DASHBOARD_API_ENDPOINTS.gameEditorItems}?source=item&pageSize=12&q=${qParam}`
                    ),
                    { cache: "no-store" }
                ),
                fetch(
                    buildDashboardAPIPath(
                        `${DASHBOARD_API_ENDPOINTS.gameEditorItems}?source=equipment&pageSize=8&q=${qParam}`
                    ),
                    { cache: "no-store" }
                ),
            ])
            const options: ComboboxOption[] = []
            if (itemRes.ok) {
                const d = await itemRes.json()
                for (const row of d.items || []) {
                    options.push({
                        id: Number(row.id),
                        label: row.name || `Item #${row.id}`,
                        sublabel: "Vật phẩm",
                        iconCode: Number(row.icon_code ?? 0),
                    })
                }
            }
            if (equipRes.ok) {
                const d = await equipRes.json()
                for (const row of d.items || []) {
                    options.push({
                        id: Number(row.id),
                        label: row.name || `Trang bị #${row.id}`,
                        sublabel: "Trang bị",
                        iconCode: Number(row.icon_code ?? 0),
                    })
                }
            }
            return options.slice(0, 18)
        },
        []
    )

    const computeSalePrice = (): { ok: true; value: number | null } | { ok: false; message: string } => {
        if (saleMode === "none") {
            return { ok: true, value: null }
        }
        const base = Number(price)
        if (!Number.isFinite(base) || base < 0) {
            return { ok: false, message: "Giá gốc phải lớn hơn hoặc bằng 0" }
        }
        const rawVal = Number(saleValue)
        if (!Number.isFinite(rawVal) || rawVal < 0) {
            return { ok: false, message: "Giá trị giảm giá không hợp lệ" }
        }
        if (saleMode === "percent") {
            if (rawVal > 100) {
                return { ok: false, message: "Phần trăm giảm giá phải từ 0% đến 100%" }
            }
            return { ok: true, value: Math.max(0, Math.round((base * (100 - rawVal)) / 100)) }
        }
        return { ok: true, value: Math.round(rawVal) }
    }

    const handleSubmit = async () => {
        if (!shop) return
        const parsedItemId = Number.parseInt(itemId, 10)
        if (!Number.isFinite(parsedItemId) || parsedItemId <= 0) {
            toast.error("Vui lòng chọn hoặc nhập ID vật phẩm hợp lệ")
            return
        }
        const parsedPrice = Number(price)
        if (!Number.isFinite(parsedPrice) || parsedPrice < 0) {
            toast.error("Giá bán không được là số âm")
            return
        }

        const saleComputed = computeSalePrice()
        if (!saleComputed.ok) {
            toast.error(saleComputed.message)
            return
        }

        let startIso: string | null = null
        let endIso: string | null = null
        if (saleComputed.value !== null && !unlimitedSale) {
            if (saleStartAt) {
                const ms = Date.parse(saleStartAt)
                if (!Number.isFinite(ms)) {
                    toast.error("Thời gian bắt đầu sale không hợp lệ")
                    return
                }
                startIso = new Date(ms).toISOString()
            }
            if (saleEndAt) {
                const ms = Date.parse(saleEndAt)
                if (!Number.isFinite(ms)) {
                    toast.error("Thời gian kết thúc sale không hợp lệ")
                    return
                }
                endIso = new Date(ms).toISOString()
            }
            if (startIso && endIso && Date.parse(endIso) < Date.parse(startIso)) {
                toast.error("Thời gian kết thúc sale phải lớn hơn hoặc bằng bắt đầu")
                return
            }
        }

        setSaving(true)
        try {
            const payload = {
                id: editingSlot ? editingSlot.id : undefined,
                source_table: isCredit ? "data_tbl_credit" : "data_tbl_shop_slot",
                shop_id: shop.shop_id,
                item_id: parsedItemId,
                type: Number.parseInt(itemType, 10) || 29,
                currency_kind: currencyKind,
                currency_type: Number.parseInt(currencyType, 10) || 12,
                price: Math.round(parsedPrice),
                position: Math.max(0, Number.parseInt(position, 10) || 0),
                tab: Number.parseInt(tab, 10) || (isCredit ? 1 : 0),
                amount: Math.max(0, Number.parseInt(limitNum, 10) || 0),
                limit_num: Math.max(0, Number.parseInt(limitNum, 10) || 0),
                quality: Math.max(0, Number.parseInt(quality, 10) || 0),
                is_enabled: isEnabled,
                sale_price: saleComputed.value,
                sale_start_at: startIso,
                sale_end_at: endIso,
            }

            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorShopSlots),
                {
                    method: editingSlot ? "PATCH" : "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify(payload),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu vật phẩm shop")
            }
            toast.success(data.message || "Đã lưu vật phẩm shop")
            onOverrideUpdated()
            onSaved()
            onOpenChange(false)
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu vật phẩm shop")
        } finally {
            setSaving(false)
        }
    }

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-h-[90vh] max-w-xl overflow-y-auto">
                <DialogHeader>
                    <DialogTitle>
                        {editingSlot
                            ? `Chỉnh sửa món #${editingSlot.id} — ${shop?.name}`
                            : `Thêm vật phẩm vào ${shop?.name || "Shop"}`}
                    </DialogTitle>
                </DialogHeader>

                <div className="space-y-4">
                    <div className="space-y-1.5">
                        <Label>Tìm vật phẩm / trang bị</Label>
                        <EntityCombobox
                            selectedLabel={selectedItemLabel || undefined}
                            onSearch={handleSearchItem}
                            onSelect={opt => {
                                setItemId(String(opt.id))
                                setSelectedItemLabel(`#${opt.id} - ${opt.label}`)
                                if (opt.sublabel === "Trang bị") {
                                    setItemType("19")
                                } else {
                                    setItemType("29")
                                }
                            }}
                        />
                    </div>

                    <div className="grid grid-cols-3 gap-3">
                        <div className="space-y-1.5">
                            <Label>ID vật phẩm</Label>
                            <Input
                                type="number"
                                min={1}
                                value={itemId}
                                onChange={e => setItemId(e.target.value)}
                            />
                        </div>
                        <div className="space-y-1.5">
                            <Label>Tab / Trạng thái (st)</Label>
                            <Input
                                type="number"
                                value={tab}
                                onChange={e => setTab(e.target.value)}
                            />
                        </div>
                        <div className="space-y-1.5">
                            <Label>Vị trí (Position)</Label>
                            <Input
                                type="number"
                                min={0}
                                value={position}
                                onChange={e => setPosition(e.target.value)}
                            />
                        </div>
                    </div>

                    <div className="grid grid-cols-2 gap-3">
                        <div className="space-y-1.5">
                            <Label>Loại tiền tệ</Label>
                            {isCredit ? (
                                <Select
                                    value={currencyType}
                                    onValueChange={setCurrencyType}
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        <SelectItem value="1">
                                            Điểm Đấu Trường (c_type=1, tách biệt Vàng)
                                        </SelectItem>
                                        <SelectItem value="12">Điểm Thám Hiểm (12)</SelectItem>
                                        <SelectItem value="32">Huy Chương (32)</SelectItem>
                                        <SelectItem value="34">Điểm Tích Lũy (34)</SelectItem>
                                        <SelectItem value="41">Điểm Thủy Cung (41)</SelectItem>
                                        <SelectItem value="49">Điểm Tinh Hồn (49)</SelectItem>
                                        <SelectItem value="66">Điểm Khiêu Chiến (66)</SelectItem>
                                        <SelectItem value="67">Điểm Thần Bí (67)</SelectItem>
                                        <SelectItem value="68">Điểm Ma Vương (68)</SelectItem>
                                        <SelectItem value="70">Điểm Mê Cung (70)</SelectItem>
                                        <SelectItem value="72">Điểm Hoạt Động (72)</SelectItem>
                                    </SelectContent>
                                </Select>
                            ) : (
                                <Select
                                    value={currencyKind}
                                    onValueChange={setCurrencyKind}
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        <SelectItem value="gold">Vàng (Gold)</SelectItem>
                                        <SelectItem value="money">Bạc / Xu (Money)</SelectItem>
                                        <SelectItem value="point">
                                            Điểm Danh Vọng (Point)
                                        </SelectItem>
                                        <SelectItem value="special">
                                            Điểm / Token (p_type1)
                                        </SelectItem>
                                    </SelectContent>
                                </Select>
                            )}
                        </div>

                        <div className="space-y-1.5">
                            <Label>Giá bán gốc</Label>
                            <Input
                                type="number"
                                min={0}
                                value={price}
                                onChange={e => setPrice(e.target.value)}
                            />
                        </div>
                    </div>

                    {!isCredit && currencyKind === "special" ? (
                        <div className="space-y-1.5">
                            <Label>Mã loại điểm p_type1 (cẩn trọng: 1 = Điểm Đấu Trường, không phải Vàng)</Label>
                            <Input
                                type="number"
                                min={1}
                                value={currencyType}
                                onChange={e => setCurrencyType(e.target.value)}
                            />
                        </div>
                    ) : null}

                    <div className="grid grid-cols-3 gap-3">
                        <div className="space-y-1.5">
                            <Label>Giới hạn mua (0 = không giới hạn)</Label>
                            <Input
                                type="number"
                                min={0}
                                value={limitNum}
                                onChange={e => setLimitNum(e.target.value)}
                            />
                        </div>
                        <div className="space-y-1.5">
                            <Label>Phẩm chất (quality)</Label>
                            <Input
                                type="number"
                                min={0}
                                value={quality}
                                onChange={e => setQuality(e.target.value)}
                            />
                        </div>
                        <div className="flex items-end pb-1">
                            <label className="flex items-center gap-2 text-sm font-medium">
                                <Switch
                                    checked={isEnabled}
                                    onCheckedChange={setIsEnabled}
                                />
                                {isEnabled ? "Đang mở bán" : "Tạm ẩn / đóng"}
                            </label>
                        </div>
                    </div>

                    <div className="space-y-3 rounded-lg border bg-muted/30 p-3">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <Label className="text-sm font-semibold">
                                Khuyến mãi / Giảm giá (Sale)
                            </Label>
                            <Select
                                value={saleMode}
                                onValueChange={val => setSaleMode(val as SaleMode)}
                            >
                                <SelectTrigger className="w-48">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectItem value="none">Không giảm giá (Tắt sale)</SelectItem>
                                    <SelectItem value="fixed">Nhập giá Sale cố định</SelectItem>
                                    <SelectItem value="percent">Giảm theo phần trăm (%)</SelectItem>
                                </SelectContent>
                            </Select>
                        </div>

                        {saleMode !== "none" ? (
                            <div className="space-y-3">
                                <div className="grid grid-cols-2 gap-3">
                                    <div className="space-y-1">
                                        <Label>
                                            {saleMode === "percent"
                                                ? "Phần trăm giảm (%)"
                                                : "Giá bán sau giảm"}
                                        </Label>
                                        <Input
                                            type="number"
                                            min={0}
                                            max={saleMode === "percent" ? 100 : undefined}
                                            value={saleValue}
                                            onChange={e => setSaleValue(e.target.value)}
                                        />
                                    </div>
                                    <div className="flex flex-col justify-end pb-1">
                                        <span className="text-xs text-muted-foreground">
                                            Giá áp dụng dự kiến:{" "}
                                            <strong className="text-foreground">
                                                {(() => {
                                                    const r = computeSalePrice()
                                                    return r.ok && r.value !== null
                                                        ? r.value.toLocaleString("vi-VN")
                                                        : "—"
                                                })()}
                                            </strong>
                                        </span>
                                    </div>
                                </div>

                                <label className="flex items-center gap-2 text-sm">
                                    <Switch
                                        checked={unlimitedSale}
                                        onCheckedChange={setUnlimitedSale}
                                    />
                                    Bật Sale vô thời hạn (không giới hạn ngày giờ)
                                </label>

                                {!unlimitedSale ? (
                                    <div className="grid grid-cols-2 gap-3">
                                        <div className="space-y-1">
                                            <Label>Bắt đầu Sale</Label>
                                            <Input
                                                type="datetime-local"
                                                value={saleStartAt}
                                                onChange={e => setSaleStartAt(e.target.value)}
                                            />
                                        </div>
                                        <div className="space-y-1">
                                            <Label>Kết thúc Sale</Label>
                                            <Input
                                                type="datetime-local"
                                                value={saleEndAt}
                                                onChange={e => setSaleEndAt(e.target.value)}
                                            />
                                        </div>
                                    </div>
                                ) : null}
                            </div>
                        ) : null}
                    </div>
                </div>

                <DialogFooter>
                    <Button
                        type="button"
                        variant="outline"
                        onClick={() => onOpenChange(false)}
                    >
                        Hủy
                    </Button>
                    <Button
                        type="button"
                        onClick={() => void handleSubmit()}
                        disabled={saving}
                    >
                        {saving ? "Đang lưu..." : "Lưu vật phẩm"}
                    </Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    )
}
