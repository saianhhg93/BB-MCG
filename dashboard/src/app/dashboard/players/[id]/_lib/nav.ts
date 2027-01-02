import {
    Award,
    Backpack,
    Boxes,
    Coins,
    Leaf,
    PawPrint,
    Package,
    Shield,
    Sparkles,
    Swords,
    Target,
    User,
    UsersRound,
    type LucideIcon,
} from "lucide-react"

type PlayerNavCategory =
    | "CỐT LÕI"
    | "CHIẾN ĐẤU"
    | "KINH TẾ"
    | "TÚI ĐỒ"
    | "TÙY BIẾN"
    | "HỆ THỐNG"
    | "XÃ HỘI"

export type PlayerNavItem = {
    value: string
    label: string
    icon: LucideIcon
    category: PlayerNavCategory
}

export const PLAYER_NAV_ITEMS: PlayerNavItem[] = [
    { value: "overview", label: "Tổng quan", icon: User, category: "CỐT LÕI" },
    {
        value: "progression",
        label: "Tiến trình",
        icon: Sparkles,
        category: "CỐT LÕI",
    },
    {
        value: "attributes",
        label: "Thuộc tính",
        icon: Target,
        category: "CỐT LÕI",
    },
    {
        value: "combat",
        label: "Chỉ số chiến đấu",
        icon: Swords,
        category: "CHIẾN ĐẤU",
    },
    { value: "wallet", label: "Ví tiền", icon: Coins, category: "KINH TẾ" },
    {
        value: "resources",
        label: "Tài nguyên",
        icon: Backpack,
        category: "KINH TẾ",
    },
    {
        value: "items",
        label: "Vật phẩm",
        icon: Package,
        category: "TÚI ĐỒ",
    },
    {
        value: "pets",
        label: "Thú cưng",
        icon: PawPrint,
        category: "TÚI ĐỒ",
    },
    {
        value: "medals",
        label: "Ấn Chương",
        icon: Award,
        category: "TÚI ĐỒ",
    },
    {
        value: "dress-panel",
        label: "Thời trang",
        icon: Sparkles,
        category: "TÙY BIẾN",
    },
    {
        value: "life-skills",
        label: "Kỹ năng sống",
        icon: Leaf,
        category: "TÙY BIẾN",
    },
    { value: "gm", label: "Quản trị (GM)", icon: Shield, category: "HỆ THỐNG" },
    {
        value: "feature-state",
        label: "Hệ thống game",
        icon: Boxes,
        category: "HỆ THỐNG",
    },
    {
        value: "relationships",
        label: "Quan hệ",
        icon: UsersRound,
        category: "XÃ HỘI",
    },
]

export const PLAYER_NAV_CATEGORIES: PlayerNavCategory[] = [
    ...new Set(PLAYER_NAV_ITEMS.map(item => item.category)),
]
