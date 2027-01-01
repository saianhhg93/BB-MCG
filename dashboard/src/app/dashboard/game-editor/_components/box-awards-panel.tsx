"use client"

import { useCallback, useEffect, useState } from "react"
import { PackageOpen, Pencil, Plus, Trash2, X } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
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
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"
import {
    BOX_ITEM_AWARD_TYPE_OPTIONS,
    BOX_ITEM_CURRENCY_OPTIONS,
    BOX_ITEM_GAME_CURRENCY_OPTIONS,
    boxItemAwardSupportsQuality,
    boxItemAwardUsesFixedCount,
} from "@/lib/box-item-awards"

import { COLOR_QUALITY_LABELS, formatColorLabel } from "../_lib/constants"
import type { BoxAwardRecord } from "../_lib/types"
import { ItemPicker } from "@/components/items/item-picker"
import { ItemIconThumb } from "./asset-media-picker"
import { EntityCombobox, type ComboboxOption } from "./entity-combobox"

const AWARD_TABLE_19: ReadonlyArray<19 | 29> = [19]
const AWARD_TABLE_29: ReadonlyArray<19 | 29> = [29]

interface BoxAwardsPanelProps {
    boxId: number
    onOverrideUpdated: () => void
}

interface AwardFormState {
    id: number
    type: string
    awardId: string
    awardName: string
    count: string
    rate: string
    quality: string
    preNameType: string
    durationDays: string
    guaranteed: boolean
}

const EMPTY_AWARD_FORM: AwardFormState = {
    id: 0,
    type: "29",
    awardId: "",
    awardName: "",
    count: "1",
    rate: "100",
    quality: "0",
    preNameType: "0",
    durationDays: "0",
    guaranteed: false,
}

export function BoxAwardsPanel({
    boxId,
    onOverrideUpdated,
}: BoxAwardsPanelProps) {
    const [loading, setLoading] = useState(false)
    const [awards, setAwards] = useState<BoxAwardRecord[]>([])
    const [simpleReward, setSimpleReward] = useState<{
        id: number
        name: string
    } | null>(null)

    const [formOpen, setFormOpen] = useState(false)
    const [form, setForm] = useState<AwardFormState>(EMPTY_AWARD_FORM)
    const [saving, setSaving] = useState(false)
    const [deletingId, setDeletingId] = useState<number | null>(null)

    const loadAwards = useCallback(async () => {
        if (!boxId || boxId <= 0) return
        setLoading(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorBoxes}?boxId=${boxId}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(
                    data.message || "Không thể tải danh sách phần thưởng túi quà"
                )
            }
            setAwards(data.awards || [])
            setSimpleReward(data.simpleRewardItem ?? null)
        } catch (err) {
            toast.error(
                err instanceof Error
                    ? err.message
                    : "Lỗi tải phần thưởng túi quà"
            )
        } finally {
            setLoading(false)
        }
    }, [boxId])

    useEffect(() => {
        setFormOpen(false)
        setForm(EMPTY_AWARD_FORM)
        void loadAwards()
    }, [loadAwards])

    const searchAwardOptions = useCallback(
        async (query: string): Promise<ComboboxOption[]> => {
            const params = new URLSearchParams({
                type: form.type,
                limit: "20",
            })
            if (query.trim()) {
                params.set("search", query.trim())
            }
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.boxItemAwardOptions}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) return []
            return (data.items || []).map(
                (opt: {
                    id: number
                    name: string
                    iconId?: number
                    subtitle?: string
                }) => ({
                    id: opt.id,
                    label: opt.name,
                    sublabel: opt.subtitle,
                    iconCode: opt.iconId,
                })
            )
        },
        [form.type]
    )

    const openCreate = () => {
        setForm({ ...EMPTY_AWARD_FORM })
        setFormOpen(true)
    }

    const openEdit = (award: BoxAwardRecord) => {
        setForm({
            id: award.id,
            type: String(award.type),
            awardId: String(award.awardId),
            awardName: award.awardName || "",
            count: String(award.count ?? 1),
            rate: String(award.rate ?? 100),
            quality: String(award.quality ?? 0),
            preNameType: String(award.preNameType ?? 0),
            durationDays: String(award.durationDays ?? 0),
            guaranteed: Boolean(award.guaranteed),
        })
        setFormOpen(true)
    }

    const handleTypeChange = (nextType: string) => {
        const numericType = Number(nextType)
        setForm(prev => ({
            ...prev,
            type: nextType,
            awardId: numericType === 31 ? "0" : "",
            awardName: numericType === 31 ? "Kinh nghiệm" : "",
            count: boxItemAwardUsesFixedCount(numericType) ? "1" : prev.count,
            quality: boxItemAwardSupportsQuality(numericType)
                ? prev.quality
                : "0",
        }))
    }

    const handleSaveAward = async () => {
        const numericType = Number(form.type)
        const numericAwardId =
            numericType === 31 ? 0 : Number(form.awardId || 0)

        if (numericType !== 31 && (!Number.isFinite(numericAwardId) || numericAwardId < 0 || !form.awardId)) {
            toast.error("Vui lòng chọn vật phẩm / phần thưởng sẽ rơi ra")
            return
        }

        setSaving(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorBoxes),
                {
                    method: "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        id: form.id,
                        itemId: boxId,
                        type: numericType,
                        awardId: numericAwardId,
                        count: boxItemAwardUsesFixedCount(numericType)
                            ? 1
                            : Math.max(1, Number(form.count || 1)),
                        rate: Math.max(0, Number(form.rate || 0)),
                        quality: boxItemAwardSupportsQuality(numericType)
                            ? Number(form.quality || 0)
                            : 0,
                        preNameType: Number(form.preNameType || 0),
                        durationDays: Math.max(
                            0,
                            Number(form.durationDays || 0)
                        ),
                        guaranteed: form.guaranteed,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(
                    data.message || "Không thể lưu phần thưởng túi quà"
                )
            }
            toast.success(data.message || "Đã lưu phần thưởng túi quà")
            setFormOpen(false)
            setForm(EMPTY_AWARD_FORM)
            onOverrideUpdated()
            await loadAwards()
        } catch (err) {
            toast.error(
                err instanceof Error
                    ? err.message
                    : "Lỗi lưu phần thưởng túi quà"
            )
        } finally {
            setSaving(false)
        }
    }

    const handleDeleteAward = async (award: BoxAwardRecord) => {
        setDeletingId(award.id)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorBoxes),
                {
                    method: "DELETE",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ id: award.id }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(
                    data.message || "Không thể xóa phần thưởng túi quà"
                )
            }
            toast.success(data.message || "Đã xóa phần thưởng túi quà")
            onOverrideUpdated()
            await loadAwards()
        } catch (err) {
            toast.error(
                err instanceof Error
                    ? err.message
                    : "Lỗi xóa phần thưởng túi quà"
            )
        } finally {
            setDeletingId(null)
        }
    }

    const numericType = Number(form.type)
    const isCurrency = numericType === 30
    const isGameCurrency = numericType === 35
    const isExp = numericType === 31
    const supportsQuality = boxItemAwardSupportsQuality(numericType)
    const fixedCount = boxItemAwardUsesFixedCount(numericType)

    return (
        <div className="space-y-3 rounded-lg border bg-muted/20 p-3 sm:col-span-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                    <PackageOpen className="h-4 w-4 text-primary" />
                    <div>
                        <p className="text-sm font-medium">
                            Vật phẩm rơi ra khi mở túi quà ({awards.length})
                        </p>
                        <p className="text-xs text-muted-foreground">
                            Cấu hình danh sách item/pet/danh hiệu rơi từ{" "}
                            <code>data.data_tbl_box_items</code>.
                        </p>
                    </div>
                </div>
                <Button
                    type="button"
                    size="sm"
                    variant="secondary"
                    onClick={openCreate}
                >
                    <Plus className="h-3.5 w-3.5" />
                    Thêm vật phẩm rơi ra
                </Button>
            </div>

            {simpleReward ? (
                <div className="rounded-md border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-xs text-amber-300">
                    Túi này cũng có phần thưởng đơn tham chiếu:{" "}
                    <strong>
                        #{simpleReward.id} - {simpleReward.name}
                    </strong>
                </div>
            ) : null}

            {formOpen ? (
                <div className="space-y-3 rounded-md border bg-background p-3">
                    <div className="flex items-center justify-between">
                        <span className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                            {form.id > 0
                                ? `Chỉnh sửa dòng phần thưởng #${form.id}`
                                : "Thêm dòng phần thưởng mới"}
                        </span>
                        <Button
                            type="button"
                            size="icon"
                            variant="ghost"
                            className="h-6 w-6"
                            onClick={() => setFormOpen(false)}
                        >
                            <X className="h-3.5 w-3.5" />
                        </Button>
                    </div>

                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                        <div className="space-y-1">
                            <Label>Loại phần thưởng</Label>
                            <Select
                                value={form.type}
                                onValueChange={handleTypeChange}
                            >
                                <SelectTrigger>
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    {BOX_ITEM_AWARD_TYPE_OPTIONS.map(opt => (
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

                        <div className="space-y-1">
                            <Label>Vật phẩm / Đối tượng nhận được</Label>
                            {isCurrency ? (
                                <Select
                                    value={form.awardId || "0"}
                                    onValueChange={val => {
                                        const found =
                                            BOX_ITEM_CURRENCY_OPTIONS.find(
                                                o => o.value === val
                                            )
                                        setForm(prev => ({
                                            ...prev,
                                            awardId: val,
                                            awardName: found?.label || "",
                                        }))
                                    }}
                                >
                                    <SelectTrigger>
                                        <SelectValue placeholder="Chọn loại tiền tệ..." />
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
                            ) : isGameCurrency ? (
                                <Select
                                    value={form.awardId || "1"}
                                    onValueChange={val => {
                                        const found =
                                            BOX_ITEM_GAME_CURRENCY_OPTIONS.find(
                                                o => o.value === val
                                            )
                                        setForm(prev => ({
                                            ...prev,
                                            awardId: val,
                                            awardName: found?.label || "",
                                        }))
                                    }}
                                >
                                    <SelectTrigger>
                                        <SelectValue placeholder="Chọn loại điểm..." />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {BOX_ITEM_GAME_CURRENCY_OPTIONS.map(
                                            opt => (
                                                <SelectItem
                                                    key={opt.value}
                                                    value={opt.value}
                                                >
                                                    {opt.label}
                                                </SelectItem>
                                            )
                                        )}
                                    </SelectContent>
                                </Select>
                            ) : isExp ? (
                                <Input
                                    value="Kinh nghiệm (award_id = 0)"
                                    disabled
                                />
                            ) : numericType === 19 || numericType === 29 ? (
                                <ItemPicker
                                    tables={
                                        numericType === 19
                                            ? AWARD_TABLE_19
                                            : AWARD_TABLE_29
                                    }
                                    layout="popover"
                                    selectedLabel={
                                        form.awardId && form.awardName
                                            ? `#${form.awardId} - ${form.awardName}`
                                            : undefined
                                    }
                                    placeholder="Tìm theo ID hoặc tên..."
                                    onSelect={row =>
                                        setForm(prev => ({
                                            ...prev,
                                            awardId: String(row.itemId),
                                            awardName: row.name || "",
                                        }))
                                    }
                                />
                            ) : (
                                <EntityCombobox
                                    selectedLabel={
                                        form.awardId && form.awardName
                                            ? `#${form.awardId} - ${form.awardName}`
                                            : undefined
                                    }
                                    placeholder="Tìm theo ID hoặc tên..."
                                    onSearch={searchAwardOptions}
                                    onSelect={(option: ComboboxOption) =>
                                        setForm(prev => ({
                                            ...prev,
                                            awardId: String(option.id),
                                            awardName: option.label || "",
                                        }))
                                    }
                                />
                            )}
                        </div>

                        <div className="space-y-1">
                            <Label>Số lượng</Label>
                            <Input
                                type="number"
                                min={1}
                                disabled={fixedCount}
                                value={fixedCount ? "1" : form.count}
                                onChange={e =>
                                    setForm(prev => ({
                                        ...prev,
                                        count: e.target.value,
                                    }))
                                }
                            />
                        </div>

                        <div className="space-y-1">
                            <Label>Tỷ lệ / Trọng số rơi</Label>
                            <Input
                                type="number"
                                min={0}
                                value={form.rate}
                                onChange={e =>
                                    setForm(prev => ({
                                        ...prev,
                                        rate: e.target.value,
                                    }))
                                }
                            />
                        </div>

                        {supportsQuality ? (
                            <div className="space-y-1">
                                <Label>Phẩm chất / Màu</Label>
                                <Select
                                    value={form.quality}
                                    onValueChange={val =>
                                        setForm(prev => ({
                                            ...prev,
                                            quality: val,
                                        }))
                                    }
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {Object.entries(
                                            COLOR_QUALITY_LABELS
                                        ).map(([k, label]) => (
                                            <SelectItem key={k} value={k}>
                                                {label} ({k})
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                            </div>
                        ) : null}

                        <div className="space-y-1">
                            <Label>Thời hạn (ngày, 0 = vĩnh viễn)</Label>
                            <Input
                                type="number"
                                min={0}
                                value={form.durationDays}
                                onChange={e =>
                                    setForm(prev => ({
                                        ...prev,
                                        durationDays: e.target.value,
                                    }))
                                }
                            />
                        </div>

                        <div className="flex items-center justify-between rounded-md border px-3 py-2 sm:col-span-2">
                            <div>
                                <p className="text-xs font-medium">
                                    Chắc chắn rơi (Guaranteed)
                                </p>
                                <p className="text-[11px] text-muted-foreground">
                                    Luôn rơi ra vật phẩm này khi mở túi quà.
                                </p>
                            </div>
                            <Switch
                                checked={form.guaranteed}
                                onCheckedChange={checked =>
                                    setForm(prev => ({
                                        ...prev,
                                        guaranteed: checked,
                                    }))
                                }
                            />
                        </div>
                    </div>

                    <div className="flex justify-end gap-2">
                        <Button
                            type="button"
                            size="sm"
                            variant="outline"
                            onClick={() => setFormOpen(false)}
                        >
                            Đóng
                        </Button>
                        <Button
                            type="button"
                            size="sm"
                            disabled={saving}
                            onClick={() => void handleSaveAward()}
                        >
                            {saving
                                ? "Đang lưu..."
                                : form.id > 0
                                  ? "Cập nhật dòng"
                                  : "Thêm vào túi"}
                        </Button>
                    </div>
                </div>
            ) : null}

            <div className="overflow-hidden rounded-md border bg-background">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-[46px]">Ảnh</TableHead>
                            <TableHead>Phần thưởng</TableHead>
                            <TableHead>Loại</TableHead>
                            <TableHead className="w-[70px]">SL</TableHead>
                            <TableHead className="w-[80px]">Tỷ lệ</TableHead>
                            <TableHead className="w-[100px]">Hạn</TableHead>
                            <TableHead className="w-[96px] text-right">
                                Thao tác
                            </TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell
                                    colSpan={7}
                                    className="py-6 text-center text-xs text-muted-foreground"
                                >
                                    Đang tải danh sách phần thưởng...
                                </TableCell>
                            </TableRow>
                        ) : awards.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={7}
                                    className="py-6 text-center text-xs text-muted-foreground"
                                >
                                    Chưa có vật phẩm rơi ra nào. Nhấn &quot;Thêm
                                    vật phẩm rơi ra&quot; để cấu hình.
                                </TableCell>
                            </TableRow>
                        ) : (
                            awards.map(award => (
                                <TableRow key={award.id}>
                                    <TableCell>
                                        <ItemIconThumb
                                            iconCode={award.awardIconCode}
                                            alt={award.awardName}
                                            size={30}
                                        />
                                    </TableCell>
                                    <TableCell>
                                        <div className="text-xs font-medium">
                                            #{award.awardId} -{" "}
                                            {award.awardName || "Không rõ"}
                                        </div>
                                        <div className="flex flex-wrap gap-1 pt-0.5">
                                            {boxItemAwardSupportsQuality(
                                                award.type
                                            ) ? (
                                                <Badge
                                                    variant="outline"
                                                    className="px-1.5 py-0 text-[10px]"
                                                >
                                                    {formatColorLabel(
                                                        award.quality
                                                    )}
                                                </Badge>
                                            ) : null}
                                            {award.guaranteed ? (
                                                <Badge className="px-1.5 py-0 text-[10px]">
                                                    Chắc chắn rơi
                                                </Badge>
                                            ) : null}
                                        </div>
                                    </TableCell>
                                    <TableCell className="text-xs text-muted-foreground">
                                        {award.typeName}
                                    </TableCell>
                                    <TableCell className="text-xs">
                                        {award.count}
                                    </TableCell>
                                    <TableCell className="text-xs">
                                        {award.rate}
                                    </TableCell>
                                    <TableCell className="text-xs text-muted-foreground">
                                        {award.durationDays > 0
                                            ? `${award.durationDays} ngày`
                                            : "Vĩnh viễn"}
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-1">
                                            <Button
                                                type="button"
                                                size="icon"
                                                variant="ghost"
                                                className="h-7 w-7"
                                                onClick={() => openEdit(award)}
                                            >
                                                <Pencil className="h-3.5 w-3.5" />
                                            </Button>
                                            <Button
                                                type="button"
                                                size="icon"
                                                variant="ghost"
                                                className="h-7 w-7 text-destructive hover:text-destructive"
                                                disabled={
                                                    deletingId === award.id
                                                }
                                                onClick={() =>
                                                    void handleDeleteAward(
                                                        award
                                                    )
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
            </div>
        </div>
    )
}
