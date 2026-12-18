"use client"

import { useState } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { usePlayerAction } from "@/hooks/use-player-detail"

function FieldGroup({
    label,
    value,
}: {
    label: string
    value: string | number | null | undefined
}) {
    const display =
        value === null || value === undefined || value === ""
            ? "-"
            : String(value)
    return (
        <div className="space-y-1 rounded-lg border border-border/60 bg-muted/20 p-3">
            <p className="text-xs uppercase tracking-wide text-muted-foreground">
                {label}
            </p>
            <p className="font-medium">{display}</p>
        </div>
    )
}

function addPositiveInt(
    payload: Record<string, number>,
    key: string,
    raw: string
) {
    if (raw.trim() === "") return
    const parsed = Math.trunc(Number(raw))
    if (Number.isFinite(parsed) && parsed >= 0) {
        payload[key] = parsed
    }
}

export function ProgressionTab({
    char,
    playerId,
}: {
    char: Record<string, unknown>
    playerId: number
}) {
    const action = usePlayerAction(playerId)
    const [levelDelta, setLevelDelta] = useState("")
    const [experienceDelta, setExperienceDelta] = useState("")
    const [soulLevel, setSoulLevel] = useState("")
    const [soulExp, setSoulExp] = useState("")
    const [soulPoints, setSoulPoints] = useState("")

    const handleApply = () => {
        const payload: Record<string, number> = {}
        const parsedLevelDelta = Math.trunc(Number(levelDelta))
        const parsedExperienceDelta = Math.trunc(Number(experienceDelta))

        if (
            levelDelta.trim() !== "" &&
            Number.isFinite(parsedLevelDelta) &&
            parsedLevelDelta > 0
        ) {
            payload.levelDelta = parsedLevelDelta
        }
        if (
            experienceDelta.trim() !== "" &&
            Number.isFinite(parsedExperienceDelta) &&
            parsedExperienceDelta > 0
        ) {
            payload.experienceDelta = parsedExperienceDelta
        }

        if (Object.keys(payload).length === 0) {
            toast.error("Vui lòng nhập số dương cho Tăng cấp hoặc Thêm EXP")
            return
        }

        action.mutate(
            { action: "advance_progression", payload },
            {
                onSuccess: () => {
                    setLevelDelta("")
                    setExperienceDelta("")
                },
            }
        )
    }

    const handleSetProgression = () => {
        const payload: Record<string, number> = {}
        addPositiveInt(payload, "soulLevel", soulLevel)
        addPositiveInt(payload, "soulExp", soulExp)
        addPositiveInt(payload, "soulPoints", soulPoints)

        if (Object.keys(payload).length === 0) {
            toast.error("Vui lòng nhập ít nhất một chỉ số Tinh Hồn")
            return
        }

        action.mutate(
            { action: "set_progression", payload },
            {
                onSuccess: () => {
                    setSoulLevel("")
                    setSoulExp("")
                    setSoulPoints("")
                },
            }
        )
    }

    return (
        <div className="space-y-6">
            <Card>
                <CardHeader className="pb-3">
                    <CardTitle className="text-base">
                        Tiến trình hiện tại
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="grid gap-3 md:grid-cols-2">
                        <FieldGroup
                            label="Cấp độ"
                            value={char.level as number}
                        />
                        <FieldGroup
                            label="Kinh nghiệm (EXP)"
                            value={char.experience as number}
                        />
                        <FieldGroup
                            label="Cấp Tinh Hồn"
                            value={char.soulLevel as number}
                        />
                        <FieldGroup
                            label="EXP Tinh Hồn"
                            value={char.soulExp as number}
                        />
                        <FieldGroup
                            label="Điểm Pha Lê (Soul Points)"
                            value={char.soulPoints as number}
                        />
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardHeader className="pb-3">
                    <CardTitle className="text-base">
                        Thăng cấp &amp; Cộng EXP
                    </CardTitle>
                    <CardDescription>
                        Chỉ nhập số dương. Tăng cấp cộng trực tiếp từ cấp hiện tại. Cộng EXP sẽ cộng dồn vào kinh nghiệm hiện tại.
                    </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div className="grid gap-4 md:grid-cols-2">
                        <div className="space-y-1">
                            <Label className="text-xs">Tăng thêm cấp (Up level)</Label>
                            <Input
                                type="number"
                                min={1}
                                placeholder="Số cấp muốn tăng"
                                value={levelDelta}
                                onChange={e => setLevelDelta(e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">Cộng thêm EXP (Add exp)</Label>
                            <Input
                                type="number"
                                min={1}
                                placeholder="Lượng EXP muốn cộng"
                                value={experienceDelta}
                                onChange={e =>
                                    setExperienceDelta(e.target.value)
                                }
                            />
                        </div>
                    </div>
                    <p className="rounded-lg border border-amber-200/60 bg-amber-50/50 px-3 py-2 text-xs text-amber-900 dark:border-amber-900/40 dark:bg-amber-950/30 dark:text-amber-200">
                        Tăng cấp dùng luồng tiến trình của server và đặt lại EXP dư trước khi cộng thêm. Cộng EXP chạy qua luồng nhận kinh nghiệm chuẩn nên vẫn tuân thủ luật thăng cấp của máy chủ.
                    </p>
                    <Button
                        size="sm"
                        onClick={handleApply}
                        disabled={action.isPending}
                    >
                        Áp dụng tiến trình
                    </Button>
                </CardContent>
            </Card>

            <Card>
                <CardHeader className="pb-3">
                    <CardTitle className="text-base">
                        Đặt trực tiếp Tinh Hồn
                    </CardTitle>
                    <CardDescription>
                        Thiết lập trực tiếp giá trị Luyện Hồn. Để trống nếu muốn giữ nguyên giá trị cũ.
                    </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div className="grid gap-4 md:grid-cols-3">
                        <div className="space-y-1">
                            <Label className="text-xs">Cấp Tinh Hồn</Label>
                            <Input
                                type="number"
                                min={0}
                                placeholder="Cấp Tinh Hồn"
                                value={soulLevel}
                                onChange={e => setSoulLevel(e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">EXP Tinh Hồn</Label>
                            <Input
                                type="number"
                                min={0}
                                placeholder="EXP Tinh Hồn"
                                value={soulExp}
                                onChange={e => setSoulExp(e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">Điểm Pha Lê</Label>
                            <Input
                                type="number"
                                min={0}
                                placeholder="Điểm Pha Lê"
                                value={soulPoints}
                                onChange={e => setSoulPoints(e.target.value)}
                            />
                        </div>
                    </div>
                    <p className="rounded-lg border border-amber-200/60 bg-amber-50/50 px-3 py-2 text-xs text-amber-900 dark:border-amber-900/40 dark:bg-amber-950/30 dark:text-amber-200">
                        Thao tác này ghi trực tiếp giá trị mà không qua luồng thăng cấp. Điểm Pha Lê (soulPnt) đồng bộ với số dư trong tab Ví tiền.
                    </p>
                    <Button
                        size="sm"
                        onClick={handleSetProgression}
                        disabled={action.isPending}
                    >
                        Lưu chỉ số Tinh Hồn
                    </Button>
                </CardContent>
            </Card>
        </div>
    )
}
