"use client"

import { useEffect, useState } from "react"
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
import { Switch } from "@/components/ui/switch"
import {
    DEFAULTS,
    SKY_PARK_KEY,
    STAGES,
    type SkyParkSetting,
    checkSkyPark,
} from "@/lib/sky-park"
import { getErrorMessage } from "@/services/api"
import { gameConfigService } from "@/services/game-config.service"

const toNumber = (text: string) => (text.trim() === "" ? Number.NaN : Number(text))
const toText = (value: number) => (Number.isNaN(value) ? "" : String(value))

type NumberFieldProps = {
    label: string
    value: number
    onChange: (value: number) => void
}

function NumberField({ label, value, onChange }: NumberFieldProps) {
    return (
        <label className="space-y-1 text-sm">
            <span>{label}</span>
            <Input
                inputMode="numeric"
                value={toText(value)}
                onChange={event => onChange(toNumber(event.target.value))}
            />
        </label>
    )
}

export function SkyParkCard() {
    const [setting, setSetting] = useState(DEFAULTS)
    const [loaded, setLoaded] = useState(false)
    const [busy, setBusy] = useState(false)

    useEffect(() => {
        const load = async () => {
            const entries = await gameConfigService.list("tuning")
            const entry = entries.find(item => item.key === SKY_PARK_KEY)
            setSetting({
                ...DEFAULTS,
                ...((entry?.value ?? {}) as Partial<SkyParkSetting>),
            })
            setLoaded(true)
        }
        load().catch(error => toast.error(getErrorMessage(error)))
    }, [])

    const save = async (next: SkyParkSetting) => {
        setBusy(true)
        try {
            await gameConfigService.upsert("tuning", {
                key: SKY_PARK_KEY,
                value: next,
                description: "Công Viên Trên Không, sửa ở mục Sự kiện & hệ số",
                category: "events",
            })
            setSetting(next)
            toast.success(
                next.enabled ? "Đã lưu Công Viên Trên Không" : "Đã lưu, sự kiện đang tắt"
            )
        } catch (error) {
            toast.error(getErrorMessage(error))
        } finally {
            setBusy(false)
        }
    }

    const problem = checkSkyPark({ ...setting, enabled: true })

    return (
        <Card>
            <CardHeader>
                <CardTitle>Công Viên Trên Không</CardTitle>
                <CardDescription>
                    Sáu màn mỗi tuần, vào ở Đại Sứ Quảng Bá Hội Vui Chơi tại Tinh
                    Linh Thành. Giờ Việt Nam, có hiệu lực ngay. Qua giờ đóng thì
                    vé còn lại của người chơi bị thu hồi. Tắt tạm bằng công tắc
                    thì vé vẫn giữ nguyên.
                </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
                <div className="flex flex-wrap items-center gap-3">
                    <Switch
                        checked={setting.enabled}
                        disabled={
                            busy || !loaded || (!setting.enabled && problem !== null)
                        }
                        aria-label="Mở Công Viên Trên Không"
                        onCheckedChange={enabled =>
                            void save({ ...setting, enabled })
                        }
                    />
                    <Input
                        type="datetime-local"
                        className="w-56"
                        aria-label="Giờ mở công viên"
                        value={setting.start}
                        onChange={event =>
                            setSetting({ ...setting, start: event.target.value })
                        }
                    />
                    <span className="text-sm">đến</span>
                    <Input
                        type="datetime-local"
                        className="w-56"
                        aria-label="Giờ đóng công viên"
                        value={setting.end}
                        onChange={event =>
                            setSetting({ ...setting, end: event.target.value })
                        }
                    />
                </div>
                <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                    {STAGES.map((name, index) => (
                        <NumberField
                            key={name}
                            label={`Vé màn ${index + 1}, ${name}`}
                            value={setting.tickets[index] ?? Number.NaN}
                            onChange={count =>
                                setSetting({
                                    ...setting,
                                    tickets: STAGES.map((_, i) =>
                                        i === index
                                            ? count
                                            : (setting.tickets[i] ?? Number.NaN)
                                    ),
                                })
                            }
                        />
                    ))}
                    <NumberField
                        label="Sức mạnh quái (%)"
                        value={setting.power}
                        onChange={power => setSetting({ ...setting, power })}
                    />
                    <NumberField
                        label="Tỉ lệ rơi Ghi Chép Vượt Ải (%)"
                        value={setting.drop}
                        onChange={drop => setSetting({ ...setting, drop })}
                    />
                </div>
                <div className="flex items-center gap-3">
                    <Button
                        size="sm"
                        disabled={busy || !loaded || checkSkyPark(setting) !== null}
                        onClick={() => void save(setting)}
                    >
                        Lưu
                    </Button>
                    {problem ? (
                        <p className="text-sm text-destructive">{problem}</p>
                    ) : null}
                </div>
            </CardContent>
        </Card>
    )
}
