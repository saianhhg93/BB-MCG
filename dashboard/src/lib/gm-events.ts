/**
 * GM events: input checks and calendar math shared by the API route, the page and the tests.
 * The window rules mirror internal/domain/gmevent/event.go of the game server.
 */

export type GMEvent = {
    id: number
    name: string
    message: string
    starts_at: string
    ends_at: string
    repeat_days: 0 | 1 | 7
    repeat_until: string | null
    exp_multiplier: number
    silver_multiplier: number
    drop_multiplier: number
    upgrade_multiplier: number
    shop_discount: number
    enabled: boolean
}

export type GMEventInput = Omit<GMEvent, "id">

export type Occurrence = { event: GMEvent; start: number; end: number }

export const DAY_MS = 86_400_000
export const GAME_TIME_ZONE = "Asia/Ho_Chi_Minh"
const GAME_OFFSET_MS = 7 * 3_600_000

function readTime(value: unknown, label: string): string {
    const time = typeof value === "string" ? Date.parse(value) : Number.NaN
    if (!Number.isFinite(time)) throw new Error(`${label} không hợp lệ`)
    return new Date(time).toISOString()
}

function readNumber(
    value: unknown,
    label: string,
    min: number,
    max: number,
    decimals: number
): number {
    const parsed = typeof value === "number" ? value : Number.NaN
    if (!Number.isFinite(parsed) || parsed < min || parsed > max) {
        throw new Error(`${label} phải từ ${min} đến ${max}`)
    }
    return Number(parsed.toFixed(decimals))
}

export function parseGMEvent(raw: unknown): GMEventInput {
    if (!raw || typeof raw !== "object") throw new Error("Thiếu dữ liệu sự kiện")
    const body = raw as Record<string, unknown>
    const name = String(body.name ?? "").trim()
    const message = String(body.message ?? "").trim()
    if (!name || name.length > 80) {
        throw new Error("Tên sự kiện phải có từ 1 đến 80 ký tự")
    }
    if (message.length > 200) throw new Error("Thông báo dài quá 200 ký tự")

    const repeat = body.repeat_days ?? 0
    if (repeat !== 0 && repeat !== 1 && repeat !== 7) {
        throw new Error("Kiểu lặp lại không hợp lệ")
    }
    const starts_at = readTime(body.starts_at, "Giờ bắt đầu")
    const ends_at = readTime(body.ends_at, "Giờ kết thúc")
    const length = Date.parse(ends_at) - Date.parse(starts_at)
    if (length <= 0) throw new Error("Giờ kết thúc phải sau giờ bắt đầu")
    if (repeat > 0 && length > repeat * DAY_MS) {
        throw new Error("Sự kiện dài hơn chu kỳ lặp lại")
    }
    const repeat_until =
        repeat > 0 && body.repeat_until
            ? readTime(body.repeat_until, "Ngày ngừng lặp")
            : null
    if (repeat_until && Date.parse(repeat_until) <= Date.parse(starts_at)) {
        throw new Error("Ngày ngừng lặp phải sau giờ bắt đầu")
    }

    const input: GMEventInput = {
        name,
        message,
        starts_at,
        ends_at,
        repeat_days: repeat,
        repeat_until,
        exp_multiplier: readNumber(body.exp_multiplier ?? 1, "Hệ số kinh nghiệm", 1, 10, 2),
        silver_multiplier: readNumber(body.silver_multiplier ?? 1, "Hệ số bạc", 1, 10, 2),
        drop_multiplier: readNumber(body.drop_multiplier ?? 1, "Hệ số rơi đồ", 1, 10, 2),
        upgrade_multiplier: readNumber(body.upgrade_multiplier ?? 1, "Hệ số cường hoá", 1, 3, 2),
        shop_discount: readNumber(body.shop_discount ?? 0, "Giảm giá shop", 0, 90, 0),
        enabled: body.enabled !== false,
    }
    if (!message && describeEffects(input).length === 0) {
        throw new Error("Hãy chọn ít nhất một hiệu ứng hoặc nhập thông báo")
    }
    return input
}

export function describeEffects(event: GMEventInput): string[] {
    const out: string[] = []
    if (event.exp_multiplier > 1) out.push(`Kinh nghiệm ×${event.exp_multiplier}`)
    if (event.silver_multiplier > 1) out.push(`Bạc ×${event.silver_multiplier}`)
    if (event.drop_multiplier > 1) out.push(`Rơi đồ ×${event.drop_multiplier}`)
    if (event.upgrade_multiplier > 1) out.push(`Cường hoá ×${event.upgrade_multiplier}`)
    if (event.shop_discount > 0) out.push(`Shop vàng −${event.shop_discount}%`)
    return out
}

export function occurrences(
    events: GMEvent[],
    from: number,
    to: number
): Occurrence[] {
    const out: Occurrence[] = []
    for (const event of events) {
        const first = Date.parse(event.starts_at)
        const length = Date.parse(event.ends_at) - first
        const period = event.repeat_days * DAY_MS
        const limit =
            period > 0 && event.repeat_until
                ? Date.parse(event.repeat_until)
                : Number.POSITIVE_INFINITY
        let start =
            period > 0
                ? first + Math.max(0, Math.floor((from - first) / period) - 1) * period
                : first
        while (start < to && start < limit) {
            const end = Math.min(start + length, limit)
            if (end > from) out.push({ event, start, end })
            if (period === 0) break
            start += period
        }
    }
    return out.sort((a, b) => a.start - b.start)
}

export type EventStatus = "running" | "scheduled" | "ended" | "disabled"

export function eventStatus(event: GMEvent, now: number): EventStatus {
    if (!event.enabled) return "disabled"
    const next = occurrences([event], now, now + 1)[0]
    if (next) return "running"
    const horizon = Math.max(now, Date.parse(event.starts_at)) + 8 * DAY_MS
    return occurrences([event], now, horizon).length > 0 ? "scheduled" : "ended"
}

export function startOfGameWeek(time: number): number {
    const local = Math.floor((time + GAME_OFFSET_MS) / DAY_MS)
    const mondayBased = (local + 3) % 7
    return (local - mondayBased) * DAY_MS - GAME_OFFSET_MS
}

export function toGameInput(iso: string | null): string {
    if (!iso) return ""
    return new Date(Date.parse(iso) + GAME_OFFSET_MS).toISOString().slice(0, 16)
}

export function fromGameInput(value: string): string {
    return value ? `${value}:00+07:00` : ""
}
