import type { GameConfigGroup } from "@/services/game-config.service"

export type SettingValue = boolean | number | string | RepeatNotice[]

export type RepeatNotice = {
    info: string
    msg: string
    t: number
    interval: number
    end: number
}

type SettingBase = {
    group: GameConfigGroup
    category?: string
    key: string
    label: string
    help: string
    restart?: boolean
}

export type SettingDef = SettingBase &
    (
        | { kind: "switch"; fallback: boolean }
        | { kind: "number"; fallback: number; min: number; max: number; unit: string }
        | { kind: "text"; fallback: string; maxLength: number }
        | { kind: "date"; fallback: string }
        | { kind: "notices"; fallback: RepeatNotice[] }
    )

export type SettingSection = { title: string; settings: SettingDef[] }

export const OPERATION_SECTIONS: SettingSection[] = [
    {
        title: "Người chơi vào game",
        settings: [
            {
                group: "server",
                key: "login_enabled",
                kind: "switch",
                fallback: true,
                label: "Cho phép đăng nhập",
                help: "Tắt thì không ai đăng nhập mới được. Người đang chơi không bị đá ra.",
            },
            {
                group: "server",
                key: "global_max_players",
                kind: "number",
                fallback: 0,
                min: 0,
                max: 100000,
                unit: "tài khoản",
                label: "Số tài khoản chơi cùng lúc tối đa",
                help: "0 là không giới hạn.",
            },
            {
                group: "server",
                key: "server_open_date",
                kind: "date",
                fallback: "",
                label: "Ngày mở máy chủ",
                help: "Dùng để tính 7 ngày của Hoạt Động Server Mới.",
            },
        ],
    },
    {
        title: "Lời chào và thông báo",
        settings: [
            {
                group: "gm",
                key: "headline",
                kind: "text",
                fallback: "",
                maxLength: 200,
                label: "Dòng tiêu đề",
                help: "Để trống thì dùng thông báo mặc định bên dưới.",
            },
            {
                group: "server",
                key: "announcement_banner",
                kind: "text",
                fallback: "",
                maxLength: 200,
                label: "Thông báo mặc định",
                help: "Lặp 5 phút một lần khi danh sách thông báo lặp lại để trống.",
            },
            {
                group: "gm",
                key: "repeat_sys_msgs",
                kind: "notices",
                fallback: [],
                label: "Thông báo lặp lại",
                help: "Người chơi nhận danh sách này khi đăng nhập. Muốn hẹn ngày giờ, dùng mục Sự kiện & hệ số.",
            },
        ],
    },
]

export const FEATURE_SECTIONS: SettingSection[] = [
    {
        title: "Tắt mở tính năng",
        settings: [
            {
                group: "tuning",
                category: "features",
                key: "feature_pk_enabled",
                kind: "switch",
                fallback: true,
                label: "PK tự do",
                help: "Đánh người chơi khác ngoài bản đồ và lời mời PK. Không ảnh hưởng đấu trường, bang chiến.",
            },
            {
                group: "tuning",
                category: "features",
                key: "feature_marriage_enabled",
                kind: "switch",
                fallback: true,
                label: "Kết hôn",
                help: "Tắt thì không cầu hôn, đăng ký hay đặt lễ cưới được. Cặp đã cưới giữ nguyên.",
            },
            {
                group: "tuning",
                category: "events",
                key: "worldboss_strict_window",
                kind: "switch",
                fallback: false,
                label: "Boss Thế Giới và Huyết Chiến chỉ vào đúng giờ",
                help: "Tắt thì người chơi vào bản đồ lúc nào cũng được.",
            },
            {
                group: "tuning",
                category: "events",
                key: "schedule_boss_enabled",
                kind: "switch",
                fallback: true,
                restart: true,
                label: "Boss xuất hiện theo lịch",
                help: "Boss dã ngoại tự hồi sinh trên bản đồ.",
            },
            {
                group: "tuning",
                category: "events",
                key: "schedule_boss_tick_seconds",
                kind: "number",
                fallback: 30,
                min: 5,
                max: 600,
                unit: "giây",
                restart: true,
                label: "Chu kỳ kiểm tra Boss theo lịch",
                help: "Bao lâu máy chủ xét một lần xem Boss nào đến giờ hồi sinh.",
            },
        ],
    },
    {
        title: "Bảo mật",
        settings: [
            {
                group: "gm",
                key: "login_lockout_attempts",
                kind: "number",
                fallback: 5,
                min: 0,
                max: 100,
                unit: "lần",
                label: "Nhập sai mật khẩu bao nhiêu lần thì khoá",
                help: "Tính theo tài khoản. 0 là không khoá.",
            },
            {
                group: "gm",
                key: "login_lockout_minutes",
                kind: "number",
                fallback: 15,
                min: 1,
                max: 1440,
                unit: "phút",
                label: "Khoá đăng nhập trong bao lâu",
                help: "Tính từ lần nhập sai cuối cùng.",
            },
            {
                group: "gm",
                key: "audit_retention_days",
                kind: "number",
                fallback: 90,
                min: 1,
                max: 3650,
                unit: "ngày",
                label: "Giữ nhật ký thao tác GM",
                help: "Nhật ký cũ hơn sẽ tự xoá.",
            },
        ],
    },
]

export function checkSetting(def: SettingDef, value: SettingValue): string | null {
    if (def.kind === "number") {
        if (typeof value !== "number" || !Number.isInteger(value)) {
            return "Hãy nhập một số nguyên"
        }
        if (value < def.min || value > def.max) {
            return `Phải từ ${def.min} đến ${def.max}`
        }
    }
    if (def.kind === "date" && !/^\d{4}-\d{2}-\d{2}$/.test(String(value))) {
        return "Hãy chọn một ngày"
    }
    if (def.kind === "notices") {
        for (const notice of value as RepeatNotice[]) {
            if (!notice.info.trim()) return "Có thông báo đang để trống"
            if (!Number.isInteger(notice.t) || notice.t < 10) {
                return "Thông báo phải cách nhau ít nhất 10 giây"
            }
        }
    }
    return null
}

export function newNotice(info: string, seconds: number, end = 0): RepeatNotice {
    return { info, msg: info, t: seconds, interval: seconds, end }
}
