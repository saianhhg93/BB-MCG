"use client"

import { useState } from "react"
import { Award, Sparkles, Trash2 } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
    formatMedalProp,
    medalSlotName,
    type PlayerMedalEngrave,
    type PlayerMedalEntry,
} from "@/lib/medal-helpers"

function MedalIcon({ iconCode, name }: { iconCode: number; name: string }) {
    const [failed, setFailed] = useState(false)
    if (iconCode > 0 && !failed) {
        return (
            <img
                src={`/api/icons/${iconCode}`}
                alt={name}
                width={32}
                height={32}
                className="h-8 w-8 shrink-0 rounded border bg-muted/40 object-contain"
                onError={() => setFailed(true)}
            />
        )
    }
    return (
        <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded border bg-muted/40 text-muted-foreground">
            <Award className="h-4 w-4" />
        </div>
    )
}

function EquipSideCard({
    title,
    slots,
    equipped,
    engrave,
    onRequestRemove,
}: {
    title: string
    slots: number[]
    equipped: PlayerMedalEntry[]
    engrave: PlayerMedalEngrave | null
    onRequestRemove: (entry: PlayerMedalEntry, isEquipped: boolean) => void
}) {
    const bySlot = new Map<number, PlayerMedalEntry>()
    for (const item of equipped) {
        bySlot.set(item.slot, item)
    }

    return (
        <Card>
            <CardHeader className="pb-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <CardTitle className="text-base">{title}</CardTitle>
                    {engrave ? (
                        <Badge
                            variant="secondary"
                            className="gap-1.5 border border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-300"
                        >
                            <Sparkles className="h-3.5 w-3.5" />
                            Khắc Ấn: {engrave.name} (Cấp {engrave.level}) —{" "}
                            {formatMedalProp(
                                engrave.propType,
                                engrave.propVal,
                                engrave.preflag
                            )}
                        </Badge>
                    ) : (
                        <Badge variant="outline" className="text-muted-foreground">
                            Khắc Ấn: Chưa kích hoạt
                        </Badge>
                    )}
                </div>
            </CardHeader>
            <CardContent className="space-y-2">
                {slots.map(slot => {
                    const entry = bySlot.get(slot)
                    return (
                        <div
                            key={slot}
                            className="flex items-center justify-between gap-3 rounded-lg border px-3 py-2"
                        >
                            <div className="flex min-w-0 items-center gap-3">
                                <MedalIcon
                                    iconCode={entry?.iconCode ?? 0}
                                    name={entry?.name ?? medalSlotName(slot)}
                                />
                                <div className="min-w-0">
                                    <div className="flex flex-wrap items-center gap-1.5">
                                        <span className="text-xs font-medium text-muted-foreground">
                                            [{slot}] {medalSlotName(slot)}
                                        </span>
                                        {entry ? (
                                            <>
                                                <span className="truncate text-sm font-medium">
                                                    {entry.name}
                                                </span>
                                                <Badge variant="outline" className="text-[11px]">
                                                    Cấp {entry.level}
                                                </Badge>
                                                <span className="font-mono text-[11px] text-muted-foreground">
                                                    #{entry.medalId}
                                                </span>
                                            </>
                                        ) : (
                                            <span className="text-xs italic text-muted-foreground">
                                                Trống
                                            </span>
                                        )}
                                    </div>
                                    {entry ? (
                                        <p className="text-xs text-emerald-700 dark:text-emerald-400">
                                            {formatMedalProp(
                                                entry.propType,
                                                entry.propVal,
                                                entry.preflag
                                            )}
                                        </p>
                                    ) : null}
                                </div>
                            </div>
                            {entry ? (
                                <Button
                                    type="button"
                                    size="sm"
                                    variant="ghost"
                                    className="h-8 shrink-0 text-destructive hover:bg-destructive/10 hover:text-destructive"
                                    onClick={() => onRequestRemove(entry, true)}
                                >
                                    <Trash2 className="mr-1 h-3.5 w-3.5" />
                                    Xóa
                                </Button>
                            ) : null}
                        </div>
                    )
                })}
            </CardContent>
        </Card>
    )
}

export function MedalEquippedSection({
    petEquipped,
    charEquipped,
    petEngrave,
    charEngrave,
    onRequestRemove,
}: {
    petEquipped: PlayerMedalEntry[]
    charEquipped: PlayerMedalEntry[]
    petEngrave: PlayerMedalEngrave | null
    charEngrave: PlayerMedalEngrave | null
    onRequestRemove: (entry: PlayerMedalEntry, isEquipped: boolean) => void
}) {
    return (
        <div className="grid grid-cols-1 gap-4 xl:grid-cols-2">
            <EquipSideCard
                title="Đang đeo — Pet (1001–1005)"
                slots={[1001, 1002, 1003, 1004, 1005]}
                equipped={petEquipped}
                engrave={petEngrave}
                onRequestRemove={onRequestRemove}
            />
            <EquipSideCard
                title="Đang đeo — Nhân vật (2001–2005)"
                slots={[2001, 2002, 2003, 2004, 2005]}
                equipped={charEquipped}
                engrave={charEngrave}
                onRequestRemove={onRequestRemove}
            />
        </div>
    )
}
