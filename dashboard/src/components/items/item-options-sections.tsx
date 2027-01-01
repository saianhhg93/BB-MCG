"use client"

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
    EXPIRY_MODE_OPTIONS,
    type ExpiryMode,
    type ItemOptionProfile,
    type ItemOptionsFormState,
    encodeWingHoles,
    maxWingHolePerSide,
} from "@/lib/item-options"

const TEMPLATE_VALUE = "__template__"

export type SoulOptionView = {
    type: number
    label: string
    group: "attack" | "defense"
    min: number
    max: number
}

export function WingHolesSection({
    effectiveWingColor,
    state,
    onPatch,
}: {
    effectiveWingColor: number
    state: ItemOptionsFormState
    onPatch: (partial: Partial<ItemOptionsFormState>) => void
}) {
    const maxWingSide = maxWingHolePerSide(effectiveWingColor)
    const wingHoleResult = encodeWingHoles(
        Number.parseInt(state.wingCharHoles || "0", 10),
        Number.parseInt(state.wingPetHoles || "0", 10),
        effectiveWingColor
    )

    return (
        <div className="space-y-2 rounded-md border border-border/40 p-2.5">
            <div className="grid grid-cols-2 gap-3">
                <div className="space-y-1">
                    <Label className="text-xs">
                        Lỗ nhân vật (0–{maxWingSide})
                    </Label>
                    <Select
                        value={state.wingCharHoles}
                        onValueChange={v => onPatch({ wingCharHoles: v })}
                    >
                        <SelectTrigger className="h-9 text-xs">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            {Array.from(
                                { length: maxWingSide + 1 },
                                (_, i) => (
                                    <SelectItem key={i} value={String(i)}>
                                        {i}
                                    </SelectItem>
                                )
                            )}
                        </SelectContent>
                    </Select>
                </div>
                <div className="space-y-1">
                    <Label className="text-xs">
                        Lỗ pet (0–{maxWingSide})
                    </Label>
                    <Select
                        value={state.wingPetHoles}
                        onValueChange={v => onPatch({ wingPetHoles: v })}
                    >
                        <SelectTrigger className="h-9 text-xs">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            {Array.from(
                                { length: maxWingSide + 1 },
                                (_, i) => (
                                    <SelectItem key={i} value={String(i)}>
                                        {i}
                                    </SelectItem>
                                )
                            )}
                        </SelectContent>
                    </Select>
                </div>
            </div>
            {!wingHoleResult.ok ? (
                <p className="text-[11px] text-destructive">
                    {wingHoleResult.error}
                </p>
            ) : wingHoleResult.value > 0 ? (
                <p className="text-[11px] text-muted-foreground">
                    Giá trị gửi đi: holeNum = {wingHoleResult.value}
                </p>
            ) : null}
            <p className="text-[11px] text-muted-foreground">
                Chỉ số được bốc cố định trong khoảng của màu và cấp cánh.
            </p>
        </div>
    )
}

export function SoulSection({
    profile,
    soulOptions,
    state,
    onPatch,
}: {
    profile: ItemOptionProfile
    soulOptions: ReadonlyArray<SoulOptionView>
    state: ItemOptionsFormState
    onPatch: (partial: Partial<ItemOptionsFormState>) => void
}) {
    const selectedSoul = soulOptions.find(
        opt => String(opt.type) === state.soulType
    )

    return (
        <div className="space-y-2 rounded-md border border-border/40 p-2.5">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div className="space-y-1">
                    <Label className="text-xs">Linh hồn</Label>
                    <Select
                        value={state.soulType || TEMPLATE_VALUE}
                        onValueChange={v =>
                            onPatch({
                                soulType: v === TEMPLATE_VALUE ? "" : v,
                                soulValue:
                                    v === TEMPLATE_VALUE
                                        ? ""
                                        : state.soulValue || "1",
                            })
                        }
                    >
                        <SelectTrigger className="h-9 text-xs">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectItem value={TEMPLATE_VALUE}>
                                Theo mẫu
                            </SelectItem>
                            {soulOptions.map(opt => (
                                <SelectItem
                                    key={opt.type}
                                    value={String(opt.type)}
                                >
                                    {opt.label} ({opt.min}–{opt.max}%)
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                </div>
                {selectedSoul ? (
                    <div className="space-y-1">
                        <Label className="text-xs">
                            Giá trị % ({selectedSoul.min}–{selectedSoul.max})
                        </Label>
                        <Input
                            type="number"
                            className="h-9 text-xs"
                            min={selectedSoul.min}
                            max={selectedSoul.max}
                            value={state.soulValue}
                            onChange={e =>
                                onPatch({ soulValue: e.target.value })
                            }
                        />
                    </div>
                ) : null}
            </div>
            {profile.hasActiveEquipPartner ? (
                <p className="text-[11px] text-muted-foreground">
                    Lưu ý: cần mặc món đi kèm cùng nguyên tố mới kích hoạt linh
                    hồn.
                </p>
            ) : null}
        </div>
    )
}

export function ExpirySection({
    profile,
    state,
    onPatch,
}: {
    profile: ItemOptionProfile
    state: ItemOptionsFormState
    onPatch: (partial: Partial<ItemOptionsFormState>) => void
}) {
    return (
        <div className="space-y-2 rounded-md border border-border/40 p-2.5">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div className="space-y-1">
                    <Label className="text-xs">Thời hạn</Label>
                    <Select
                        value={state.expiryMode}
                        onValueChange={v =>
                            onPatch({
                                expiryMode: v as ExpiryMode,
                                expiryAmount:
                                    v === "hours" || v === "days"
                                        ? state.expiryAmount || "1"
                                        : "",
                            })
                        }
                    >
                        <SelectTrigger className="h-9 text-xs">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            {EXPIRY_MODE_OPTIONS.map(opt => (
                                <SelectItem key={opt.value} value={opt.value}>
                                    {opt.label}
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                </div>
                {state.expiryMode === "hours" || state.expiryMode === "days" ? (
                    <div className="space-y-1">
                        <Label className="text-xs">
                            {state.expiryMode === "hours"
                                ? "Số giờ"
                                : "Số ngày"}
                        </Label>
                        <Input
                            type="number"
                            className="h-9 text-xs"
                            min={1}
                            value={state.expiryAmount}
                            onChange={e =>
                                onPatch({ expiryAmount: e.target.value })
                            }
                        />
                    </div>
                ) : null}
            </div>
            {profile.isEquipment ? (
                <p className="text-[11px] text-muted-foreground">
                    Lưu ý: trang bị đang mặc (nhân vật và pet) sẽ bị xóa khi hết
                    hạn; món hết hạn trong túi/kho không bị xóa và không mặc lại
                    được.
                </p>
            ) : null}
        </div>
    )
}
