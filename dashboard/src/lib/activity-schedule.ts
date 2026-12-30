/**
 * Opening times of the activities. The list must match internal/domain/activitytime/table.go; a Go test compares them.
 * Days count from 1 (Monday) to 7 (Sunday), 0 means every day.
 */

export type ActivityTime = { start: string; day: number; enabled: boolean }
export type ActivitySchedule = Record<string, Partial<ActivityTime>>

export type ActivityDef = {
    key: string
    name: string
    start: string
    minutes: number
    day: number
    canMoveDay: boolean
    note: string
}

export const ACTIVITY_SCHEDULE_KEY = "activity_schedule"

export const ACTIVITIES: ActivityDef[] = [
    { key: "double_exp", name: "Giờ vàng ×2 kinh nghiệm", start: "18:00", minutes: 240, day: 0, canMoveDay: false, note: "Kéo dài 4 giờ." },
    { key: "world_boss", name: "Boss Thế Giới", start: "20:00", minutes: 30, day: 0, canMoveDay: false, note: "Kéo dài 30 phút." },
    { key: "bloody_battle", name: "Huyết Chiến", start: "19:30", minutes: 30, day: 0, canMoveDay: false, note: "Nhận người trước 10 phút, đánh 30 phút." },
    { key: "dxd", name: "Võ Đài Đông Huyền", start: "19:30", minutes: 60, day: 0, canMoveDay: false, note: "Đăng ký 30 phút, thi đấu 30 phút." },
    { key: "mat_dao", name: "Mật Đạo", start: "21:00", minutes: 60, day: 0, canMoveDay: false, note: "Cho vào trong 1 giờ." },
    { key: "demon_hall", name: "Chu Ma Điện", start: "13:00", minutes: 60, day: 0, canMoveDay: false, note: "Đăng ký 5 phút đầu." },
    { key: "guild_war", name: "Bang Hội Chiến", start: "19:45", minutes: 75, day: 5, canMoveDay: false, note: "Tập trung 15 phút rồi giao chiến. Báo danh thứ tư, thứ năm." },
    { key: "achilles", name: "Trận Chiến Achilles", start: "19:00", minutes: 180, day: 6, canMoveDay: true, note: "Kéo dài 3 giờ." },
    { key: "asura", name: "Chiến Trường Tula", start: "15:30", minutes: 150, day: 6, canMoveDay: true, note: "Tập trung 30 phút, đánh tối đa 2 giờ." },
    { key: "treasure_hunt", name: "Đoạt Bảo Kỳ Binh", start: "19:00", minutes: 70, day: 6, canMoveDay: true, note: "Cho vào 15 phút đầu." },
    { key: "fishing", name: "Thi Câu Cá", start: "14:00", minutes: 60, day: 7, canMoveDay: false, note: "Kéo dài 1 giờ." },
    { key: "mirage", name: "Ảo Cảnh Tầm Bảo", start: "15:00", minutes: 120, day: 7, canMoveDay: false, note: "Hai tuần một lần. Phòng chờ 30 phút." },
]

export const DAY_NAMES = [
    "Hàng ngày",
    "Thứ hai",
    "Thứ ba",
    "Thứ tư",
    "Thứ năm",
    "Thứ sáu",
    "Thứ bảy",
    "Chủ nhật",
]

export function toMinutes(time: string): number | null {
    const match = /^([01]\d|2[0-3]):([0-5]\d)$/.exec(time)
    return match ? Number(match[1]) * 60 + Number(match[2]) : null
}

export function toTime(minutes: number): string {
    const pad = (value: number) => String(value).padStart(2, "0")
    return `${pad(Math.floor(minutes / 60))}:${pad(minutes % 60)}`
}

export function currentTime(
    def: ActivityDef,
    schedule: ActivitySchedule
): ActivityTime {
    const saved = schedule[def.key] ?? {}
    return {
        start: saved.start ?? def.start,
        day: def.canMoveDay ? (saved.day ?? def.day) : def.day,
        enabled: saved.enabled ?? true,
    }
}

export function checkTime(def: ActivityDef, time: ActivityTime): string | null {
    const start = toMinutes(time.start)
    if (start === null) return "Hãy nhập giờ bắt đầu"
    if (start < 10) return "Hãy bắt đầu từ 00:10 trở đi"
    if (start + def.minutes >= 24 * 60) {
        return `Phải kết thúc trước nửa đêm: muộn nhất là ${toTime(24 * 60 - 1 - def.minutes)}`
    }
    return null
}

export function withTime(
    schedule: ActivitySchedule,
    def: ActivityDef,
    time: ActivityTime
): ActivitySchedule {
    const next = { ...schedule }
    const changed: Partial<ActivityTime> = {}
    if (time.start !== def.start) changed.start = time.start
    if (def.canMoveDay && time.day !== def.day) changed.day = time.day
    if (!time.enabled) changed.enabled = false
    if (Object.keys(changed).length > 0) next[def.key] = changed
    else delete next[def.key]
    return next
}
