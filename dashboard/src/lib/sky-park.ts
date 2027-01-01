/** Công Viên Trên Không: the opening setting. The rules match internal/domain/skypark. */

export type SkyParkSetting = {
    enabled: boolean
    start: string
    end: string
    tickets: number[]
    power: number
    drop: number
}

export const SKY_PARK_KEY = "sky_park"

export const STAGES = [
    "Thách Đấu Tốc Độ",
    "Trả Lời Ăn Ý",
    "Huấn Luyện Cân Bằng",
    "Hộp Quà Bí Ẩn",
    "Bắn Tỉa Chuẩn Xác",
    "Kiểm Tra Chiến Lực",
]

export const DEFAULTS: SkyParkSetting = {
    enabled: false,
    start: "",
    end: "",
    tickets: [200, 250, 300, 350, 400, 500],
    power: 100,
    drop: 20,
}

const TIME = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/

const between = (value: number, low: number, high: number) =>
    Number.isInteger(value) && value >= low && value <= high

export function checkSkyPark(setting: SkyParkSetting): string | null {
    if (
        setting.tickets.length !== STAGES.length ||
        !setting.tickets.every(count => between(count, 0, 100_000))
    ) {
        return "Số vé mỗi màn phải là số nguyên từ 0 đến 100.000"
    }
    if (!between(setting.power, 1, 1000)) {
        return "Sức mạnh quái phải từ 1 đến 1000%"
    }
    if (!between(setting.drop, 0, 100)) return "Tỉ lệ rơi phải từ 0 đến 100%"
    if (!setting.enabled) return null
    if (!TIME.test(setting.start) || !TIME.test(setting.end)) {
        return "Hãy nhập giờ mở và giờ đóng"
    }
    if (setting.end <= setting.start) return "Giờ đóng phải sau giờ mở"
    return null
}
