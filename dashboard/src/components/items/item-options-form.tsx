"use client"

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
    EQUIP_ELEMENT_OPTIONS,
    type ItemOptionSubject,
    type ItemOptionsFormState,
    PREFIX_OPTIONS,
    getColorOptionsForScale,
    getItemOptionProfile,
    getSoulOptionsForItem,
} from "@/lib/item-options"

import {
    ExpirySection,
    SoulSection,
    WingHolesSection,
} from "./item-options-sections"

type ItemOptionsFormProps = {
    item: ItemOptionSubject
    state: ItemOptionsFormState
    recipientName?: string
    onChange: (next: ItemOptionsFormState) => void
}

const TEMPLATE_VALUE = "__template__"

export function ItemOptionsForm({
    item,
    state,
    recipientName,
    onChange,
}: ItemOptionsFormProps) {
    const profile = getItemOptionProfile(item)
    const colorOptions = getColorOptionsForScale(profile.colorScale)
    const tplSoul = item.meta?.stats?.[4]
    const soulOptions = profile.showSoul
        ? getSoulOptionsForItem(
              item.meta?.equipPosition ?? 0,
              tplSoul?.type ?? 0,
              tplSoul?.value ?? 0
          )
        : []

    const effectiveWingColor =
        state.color !== ""
            ? Number.parseInt(state.color, 10)
            : Math.min(Math.max(item.meta?.color ?? 0, 0), 4)

    const patch = (partial: Partial<ItemOptionsFormState>) => {
        onChange({ ...state, ...partial })
    }

    return (
        <div className="space-y-3 rounded-md border border-border/60 bg-muted/10 p-3">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                {profile.colorScale !== "none" ? (
                    <div className="space-y-1">
                        <Label className="text-xs">
                            {profile.colorScale === "material"
                                ? "Cấp nguyên liệu"
                                : profile.colorScale === "wing"
                                  ? "Màu cánh"
                                  : "Màu phẩm chất"}
                        </Label>
                        <Select
                            value={state.color || TEMPLATE_VALUE}
                            onValueChange={v =>
                                patch({ color: v === TEMPLATE_VALUE ? "" : v })
                            }
                        >
                            <SelectTrigger className="h-9 text-xs">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                                {colorOptions.map(opt => (
                                    <SelectItem
                                        key={opt.value || TEMPLATE_VALUE}
                                        value={opt.value || TEMPLATE_VALUE}
                                    >
                                        {opt.label}
                                    </SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                    </div>
                ) : null}

                {profile.showPrefix ? (
                    <div className="space-y-1">
                        <Label className="text-xs">Tiền tố</Label>
                        <Select
                            value={state.preNameType || TEMPLATE_VALUE}
                            onValueChange={v =>
                                patch({
                                    preNameType: v === TEMPLATE_VALUE ? "" : v,
                                })
                            }
                        >
                            <SelectTrigger className="h-9 text-xs">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                                {PREFIX_OPTIONS.map(opt => (
                                    <SelectItem
                                        key={opt.value || TEMPLATE_VALUE}
                                        value={opt.value || TEMPLATE_VALUE}
                                    >
                                        {opt.label}
                                    </SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                    </div>
                ) : null}

                {profile.maxStar > 0 ? (
                    <div className="space-y-1">
                        <Label className="text-xs">{profile.starLabel}</Label>
                        <Select
                            value={state.strengthenLevel || "0"}
                            onValueChange={v => patch({ strengthenLevel: v })}
                        >
                            <SelectTrigger className="h-9 text-xs">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                                {Array.from(
                                    { length: profile.maxStar + 1 },
                                    (_, i) => (
                                        <SelectItem key={i} value={String(i)}>
                                            {i === 0 ? "0 (Mặc định)" : `${i}`}
                                        </SelectItem>
                                    )
                                )}
                            </SelectContent>
                        </Select>
                    </div>
                ) : null}

                {profile.holeMode === "equipment" ? (
                    <div className="space-y-1">
                        <Label className="text-xs">
                            Số lỗ (0–{profile.maxEquipHoles})
                        </Label>
                        <Select
                            value={state.holeNum || TEMPLATE_VALUE}
                            onValueChange={v =>
                                patch({
                                    holeNum: v === TEMPLATE_VALUE ? "" : v,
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
                                {Array.from(
                                    { length: profile.maxEquipHoles + 1 },
                                    (_, i) => (
                                        <SelectItem key={i} value={String(i)}>
                                            {i} lỗ
                                        </SelectItem>
                                    )
                                )}
                            </SelectContent>
                        </Select>
                    </div>
                ) : null}

                {profile.showElement ? (
                    <div className="space-y-1">
                        <Label className="text-xs">Nguyên tố</Label>
                        <Select
                            value={state.element || "0"}
                            onValueChange={v => patch({ element: v })}
                        >
                            <SelectTrigger className="h-9 text-xs">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                                {EQUIP_ELEMENT_OPTIONS.map(opt => (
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
                ) : null}

                {profile.showWingLevel ? (
                    <div className="space-y-1">
                        <Label className="text-xs">Cấp cánh (0–10)</Label>
                        <Select
                            value={state.wingLevel || "0"}
                            onValueChange={v => patch({ wingLevel: v })}
                        >
                            <SelectTrigger className="h-9 text-xs">
                                <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                                {Array.from({ length: 11 }, (_, i) => (
                                    <SelectItem key={i} value={String(i)}>
                                        Cấp {i}
                                    </SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                        {effectiveWingColor < 3 ? (
                            <p className="text-[11px] text-amber-600">
                                Cấp cánh lớn hơn 0 cần màu Tím trở lên.
                            </p>
                        ) : null}
                    </div>
                ) : null}

                {profile.showBinded ? (
                    <div className="flex items-end justify-between rounded-md border border-border/40 px-3 py-2">
                        <Label className="text-xs">Khóa</Label>
                        <Switch
                            checked={Boolean(state.binded)}
                            onCheckedChange={checked =>
                                patch({ binded: checked })
                            }
                        />
                    </div>
                ) : null}
            </div>

            {profile.holeMode === "wing" ? (
                <WingHolesSection
                    effectiveWingColor={effectiveWingColor}
                    state={state}
                    onPatch={patch}
                />
            ) : null}

            {profile.showMaker ? (
                <div className="space-y-1">
                    <div className="flex items-center justify-between gap-2">
                        <Label className="text-xs">
                            Chữ ký (tối đa 20 ký tự)
                        </Label>
                        {recipientName ? (
                            <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                className="h-6 px-2 text-[11px]"
                                onClick={() => patch({ maker: recipientName })}
                            >
                                Lấy tên nhân vật nhận
                            </Button>
                        ) : null}
                    </div>
                    <Input
                        className="h-9 text-xs"
                        placeholder="Để trống nếu không ký tên"
                        value={state.maker}
                        onChange={e => patch({ maker: e.target.value })}
                    />
                </div>
            ) : null}

            {profile.showSoul ? (
                <SoulSection
                    profile={profile}
                    soulOptions={soulOptions}
                    state={state}
                    onPatch={patch}
                />
            ) : null}

            {profile.showExpiry ? (
                <ExpirySection
                    profile={profile}
                    state={state}
                    onPatch={patch}
                />
            ) : null}
        </div>
    )
}
