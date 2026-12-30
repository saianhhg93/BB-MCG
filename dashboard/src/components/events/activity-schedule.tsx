"use client"

import { useEffect, useState } from "react"
import { RotateCcw } from "lucide-react"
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
import { Input } from "@/components/ui/input"
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import {
    ACTIVITIES,
    ACTIVITY_SCHEDULE_KEY,
    DAY_NAMES,
    type ActivityDef,
    type ActivitySchedule,
    type ActivityTime,
    checkTime,
    currentTime,
    toMinutes,
    toTime,
    withTime,
} from "@/lib/activity-schedule"
import { getErrorMessage } from "@/services/api"
import { gameConfigService } from "@/services/game-config.service"

export function ActivityScheduleCard() {
    const [schedule, setSchedule] = useState<ActivitySchedule | null>(null)
    const [busy, setBusy] = useState(false)

    const readSaved = async () => {
        const entries = await gameConfigService.list("tuning")
        const entry = entries.find(item => item.key === ACTIVITY_SCHEDULE_KEY)
        return (entry?.value ?? {}) as ActivitySchedule
    }

    useEffect(() => {
        readSaved()
            .then(setSchedule)
            .catch(error => toast.error(getErrorMessage(error)))
    }, [])

    const save = async (def: ActivityDef, time: ActivityTime) => {
        setBusy(true)
        try {
            const next = withTime(await readSaved(), def, time)
            await gameConfigService.upsert("tuning", {
                key: ACTIVITY_SCHEDULE_KEY,
                value: next,
                description: "Giờ mở các hoạt động, sửa ở mục Sự kiện & hệ số",
                category: "events",
            })
            setSchedule(next)
            toast.success(`Đã lưu giờ của ${def.name}`)
        } catch (error) {
            toast.error(getErrorMessage(error))
        } finally {
            setBusy(false)
        }
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle>Giờ mở hoạt động</CardTitle>
                <CardDescription>
                    Giờ Việt Nam, có hiệu lực ngay. Các bước bên trong tự dời
                    theo giờ bắt đầu. Đừng đổi khi hoạt động đang diễn ra. Đổi
                    ngày trong tuần sẽ bỏ phần thưởng chưa nhận của lần trước.
                    Giờ ghi sẵn trong bảng Hoạt Động của game không đổi theo.
                </CardDescription>
            </CardHeader>
            <CardContent className="divide-y">
                {schedule === null ? (
                    <p className="text-sm text-muted-foreground">Đang tải…</p>
                ) : (
                    ACTIVITIES.map(def => (
                        <ActivityRow
                            key={`${def.key}-${JSON.stringify(schedule[def.key] ?? {})}`}
                            def={def}
                            saved={currentTime(def, schedule)}
                            busy={busy}
                            onSave={time => save(def, time)}
                        />
                    ))
                )}
            </CardContent>
        </Card>
    )
}

type ActivityRowProps = {
    def: ActivityDef
    saved: ActivityTime
    busy: boolean
    onSave: (time: ActivityTime) => Promise<void>
}

function ActivityRow({ def, saved, busy, onSave }: ActivityRowProps) {
    const [draft, setDraft] = useState(saved)
    const original = { start: def.start, day: def.day, enabled: true }
    const changed = draft.start !== saved.start || draft.day !== saved.day
    const custom = saved.start !== def.start || saved.day !== def.day
    const problem = checkTime(def, draft)
    const start = toMinutes(draft.start)

    return (
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3">
            <Switch
                checked={saved.enabled}
                disabled={busy}
                aria-label={`Mở ${def.name}`}
                onCheckedChange={enabled => void onSave({ ...saved, enabled })}
            />
            <div className="min-w-48 flex-1">
                <div className="flex items-center gap-2">
                    <span className="font-medium">{def.name}</span>
                    {custom ? <Badge variant="secondary">Đã đổi</Badge> : null}
                </div>
                <p className="text-sm text-muted-foreground">
                    {def.note} Gốc: {DAY_NAMES[def.day].toLowerCase()} {def.start}.
                </p>
            </div>
            {def.canMoveDay ? (
                <Select
                    value={String(draft.day)}
                    onValueChange={day => setDraft({ ...draft, day: Number(day) })}
                >
                    <SelectTrigger
                        className="w-32"
                        aria-label={`Ngày của ${def.name}`}
                    >
                        <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                        {DAY_NAMES.slice(1).map((name, index) => (
                            <SelectItem key={name} value={String(index + 1)}>
                                {name}
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>
            ) : (
                <span className="w-32 text-sm">{DAY_NAMES[def.day]}</span>
            )}
            <Input
                type="time"
                className="w-32"
                aria-label={`Giờ bắt đầu ${def.name}`}
                value={draft.start}
                onChange={event =>
                    setDraft({ ...draft, start: event.target.value })
                }
            />
            <span className="w-20 text-sm text-muted-foreground">
                {start === null ? "" : `đến ${toTime((start + def.minutes) % 1440)}`}
            </span>
            <div className="flex w-32 gap-1">
                {changed ? (
                    <Button
                        size="sm"
                        disabled={busy || problem !== null}
                        onClick={() => void onSave(draft)}
                    >
                        Lưu
                    </Button>
                ) : null}
                {custom || changed ? (
                    <Button
                        size="icon"
                        variant="ghost"
                        disabled={busy}
                        title="Trả về giờ gốc"
                        aria-label={`Trả ${def.name} về giờ gốc`}
                        onClick={() =>
                            custom
                                ? void onSave({
                                      ...original,
                                      enabled: saved.enabled,
                                  })
                                : setDraft(saved)
                        }
                    >
                        <RotateCcw className="h-4 w-4" />
                    </Button>
                ) : null}
            </div>
            {changed && problem ? (
                <p className="w-full text-sm text-destructive">{problem}</p>
            ) : null}
        </div>
    )
}
