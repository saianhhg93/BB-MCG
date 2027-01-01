"use client"

import { useCallback, useEffect, useState } from "react"
import { ChevronLeft, ChevronRight, Edit, Plus, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { ActivityScheduleCard } from "@/components/events/activity-schedule"
import { EventDialog } from "@/components/events/event-dialog"
import { GoldDiggingCard } from "@/components/events/gold-digging"
import { SkyParkCard } from "@/components/events/sky-park"
import { WeekCalendar } from "@/components/events/week-calendar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { Switch } from "@/components/ui/switch"
import {
    DAY_MS,
    GAME_TIME_ZONE,
    type EventStatus,
    type GMEvent,
    type GMEventInput,
    describeEffects,
    eventStatus,
    startOfGameWeek,
} from "@/lib/gm-events"
import { getErrorMessage } from "@/services/api"
import { eventService } from "@/services/event.service"

const STATUS: Record<
    EventStatus,
    { label: string; variant: "default" | "secondary" | "outline" }
> = {
    running: { label: "Đang chạy", variant: "default" },
    scheduled: { label: "Sắp tới", variant: "secondary" },
    ended: { label: "Đã kết thúc", variant: "outline" },
    disabled: { label: "Đang tắt", variant: "outline" },
}

const REPEAT_LABEL = { 0: "Một lần", 1: "Lặp hàng ngày", 7: "Lặp hàng tuần" }

const dateTime = new Intl.DateTimeFormat("vi-VN", {
    timeZone: GAME_TIME_ZONE,
    dateStyle: "short",
    timeStyle: "short",
})

export default function EventsPage() {
    const [events, setEvents] = useState<GMEvent[]>([])
    const [loading, setLoading] = useState(true)
    const [busy, setBusy] = useState(false)
    const [now, setNow] = useState(() => Date.now())
    const [week, setWeek] = useState(0)
    const [editing, setEditing] = useState<GMEvent | null>(null)
    const [dialogOpen, setDialogOpen] = useState(false)

    const load = useCallback(async () => {
        try {
            setEvents(await eventService.list())
        } catch (error) {
            toast.error(getErrorMessage(error))
        } finally {
            setLoading(false)
        }
    }, [])

    useEffect(() => {
        void load()
        const timer = setInterval(() => setNow(Date.now()), 15_000)
        return () => clearInterval(timer)
    }, [load])

    const run = async (work: () => Promise<unknown>, done: string) => {
        setBusy(true)
        try {
            await work()
            toast.success(done)
            await load()
            return true
        } catch (error) {
            toast.error(getErrorMessage(error))
            return false
        } finally {
            setBusy(false)
        }
    }

    const openDialog = (event: GMEvent | null) => {
        setEditing(event)
        setDialogOpen(true)
    }

    const save = async (input: GMEventInput) => {
        const saved = await run(
            () => eventService.save(editing?.id ?? null, input),
            "Đã lưu sự kiện"
        )
        if (saved) setDialogOpen(false)
    }

    const toggle = ({ id, ...input }: GMEvent) =>
        run(
            () => eventService.save(id, { ...input, enabled: !input.enabled }),
            input.enabled ? "Đã tắt sự kiện" : "Đã bật sự kiện"
        )

    const remove = (event: GMEvent) => {
        if (!window.confirm(`Xoá sự kiện "${event.name}"?`)) return
        void run(() => eventService.remove(event.id), "Đã xoá sự kiện")
    }

    const weekStart = startOfGameWeek(now) + week * 7 * DAY_MS

    return (
        <div className="space-y-6">
            <Card>
                <CardHeader className="flex flex-row items-center justify-between space-y-0">
                    <div>
                        <CardTitle>Lịch tuần</CardTitle>
                        <CardDescription>
                            Giờ Việt Nam. Hết giờ, mọi hệ số và giá tự trở về
                            như cũ.
                        </CardDescription>
                    </div>
                    <div className="flex gap-2">
                        <Button
                            variant="outline"
                            size="icon"
                            aria-label="Tuần trước"
                            onClick={() => setWeek(week - 1)}
                        >
                            <ChevronLeft className="h-4 w-4" />
                        </Button>
                        <Button variant="outline" onClick={() => setWeek(0)}>
                            Tuần này
                        </Button>
                        <Button
                            variant="outline"
                            size="icon"
                            aria-label="Tuần sau"
                            onClick={() => setWeek(week + 1)}
                        >
                            <ChevronRight className="h-4 w-4" />
                        </Button>
                    </div>
                </CardHeader>
                <CardContent>
                    <WeekCalendar
                        events={events}
                        weekStart={weekStart}
                        now={now}
                        onSelect={openDialog}
                    />
                </CardContent>
            </Card>

            <Card>
                <CardHeader className="flex flex-row items-center justify-between space-y-0">
                    <div>
                        <CardTitle>Danh sách sự kiện</CardTitle>
                        <CardDescription>
                            Khi nhiều sự kiện trùng giờ, mỗi hiệu ứng lấy mức
                            cao nhất, không cộng dồn.
                        </CardDescription>
                    </div>
                    <Button onClick={() => openDialog(null)}>
                        <Plus className="mr-2 h-4 w-4" />
                        Tạo sự kiện
                    </Button>
                </CardHeader>
                <CardContent className="divide-y">
                    {events.length === 0 ? (
                        <p className="py-6 text-center text-sm text-muted-foreground">
                            {loading ? "Đang tải…" : "Chưa có sự kiện nào."}
                        </p>
                    ) : null}
                    {events.map(event => {
                        const status = STATUS[eventStatus(event, now)]
                        return (
                            <div
                                key={event.id}
                                className="flex flex-wrap items-center gap-4 py-3"
                            >
                                <Switch
                                    checked={event.enabled}
                                    disabled={busy}
                                    aria-label={`Bật ${event.name}`}
                                    onCheckedChange={() => void toggle(event)}
                                />
                                <div className="min-w-0 flex-1">
                                    <div className="flex flex-wrap items-center gap-2">
                                        <span className="font-medium">
                                            {event.name}
                                        </span>
                                        <Badge variant={status.variant}>
                                            {status.label}
                                        </Badge>
                                    </div>
                                    <p className="text-sm text-muted-foreground">
                                        {dateTime.format(
                                            new Date(event.starts_at)
                                        )}
                                        {" → "}
                                        {dateTime.format(
                                            new Date(event.ends_at)
                                        )}
                                        {" · "}
                                        {REPEAT_LABEL[event.repeat_days]}
                                        {event.repeat_until
                                            ? ` đến ${dateTime.format(new Date(event.repeat_until))}`
                                            : ""}
                                    </p>
                                    <p className="text-sm">
                                        {describeEffects(event).join(" · ") ||
                                            "Chỉ thông báo"}
                                    </p>
                                </div>
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    aria-label={`Sửa ${event.name}`}
                                    onClick={() => openDialog(event)}
                                >
                                    <Edit className="h-4 w-4" />
                                </Button>
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    disabled={busy}
                                    aria-label={`Xoá ${event.name}`}
                                    onClick={() => remove(event)}
                                >
                                    <Trash2 className="h-4 w-4" />
                                </Button>
                            </div>
                        )
                    })}
                </CardContent>
            </Card>

            <ActivityScheduleCard />
            <GoldDiggingCard />
            <SkyParkCard />

            <EventDialog
                key={`${editing?.id ?? "new"}-${dialogOpen}`}
                open={dialogOpen}
                event={editing}
                busy={busy}
                onOpenChange={setDialogOpen}
                onSave={save}
            />
        </div>
    )
}
