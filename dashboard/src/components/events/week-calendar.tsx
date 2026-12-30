"use client"

import {
    DAY_MS,
    GAME_TIME_ZONE,
    type GMEvent,
    describeEffects,
    occurrences,
} from "@/lib/gm-events"
import { cn } from "@/lib/utils"

const dayLabel = new Intl.DateTimeFormat("vi-VN", {
    timeZone: GAME_TIME_ZONE,
    weekday: "short",
    day: "2-digit",
    month: "2-digit",
})
const hour = new Intl.DateTimeFormat("vi-VN", {
    timeZone: GAME_TIME_ZONE,
    hour: "2-digit",
    minute: "2-digit",
})

type WeekCalendarProps = {
    events: GMEvent[]
    weekStart: number
    now: number
    onSelect: (event: GMEvent) => void
}

export function WeekCalendar({
    events,
    weekStart,
    now,
    onSelect,
}: WeekCalendarProps) {
    return (
        <div className="grid gap-2 md:grid-cols-7">
            {Array.from({ length: 7 }, (_, index) => {
                const from = weekStart + index * DAY_MS
                const to = from + DAY_MS
                const today = now >= from && now < to
                return (
                    <div
                        key={from}
                        className={cn(
                            "min-h-32 rounded-md border p-2",
                            today && "border-primary"
                        )}
                    >
                        <p
                            className={cn(
                                "mb-2 text-xs font-medium text-muted-foreground",
                                today && "text-primary"
                            )}
                        >
                            {dayLabel.format(from)}
                        </p>
                        <div className="space-y-1">
                            {occurrences(events, from, to).map(
                                ({ event, start, end }) => (
                                    <button
                                        key={`${event.id}-${start}`}
                                        type="button"
                                        onClick={() => onSelect(event)}
                                        className={cn(
                                            "w-full rounded bg-primary/10 p-1.5 text-left text-xs hover:bg-primary/20",
                                            !event.enabled &&
                                                "bg-muted line-through opacity-60"
                                        )}
                                    >
                                        <span className="block font-medium">
                                            {event.name}
                                        </span>
                                        <span className="block text-muted-foreground">
                                            {start <= from
                                                ? "00:00"
                                                : hour.format(start)}
                                            {" – "}
                                            {end >= to
                                                ? "24:00"
                                                : hour.format(end)}
                                        </span>
                                        <span className="block">
                                            {describeEffects(event).join(", ")}
                                        </span>
                                    </button>
                                )
                            )}
                        </div>
                    </div>
                )
            })}
        </div>
    )
}
