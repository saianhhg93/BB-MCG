/** The menu of the dashboard, grouped by the job at hand. The page titles come from the same list. */

export type NavItem = { title: string; href: string; icon: string; description: string }
export type NavGroup = { title: string; items: NavItem[] }

export const NAV_GROUPS: NavGroup[] = [
    {
        title: "Vận hành",
        items: [
            { title: "Kênh / Line", href: "/dashboard", icon: "network", description: "Quản lý kênh kết nối và chế độ bảo trì" },
            { title: "Cân bằng máy chủ", href: "/dashboard/game-config", icon: "balance", description: "Vận hành, tắt mở tính năng, tỉ lệ và hệ số" },
            { title: "Sự kiện & giờ hoạt động", href: "/dashboard/events", icon: "clock", description: "Hẹn giờ nhân thưởng, giảm giá và chỉnh giờ mở hoạt động" },
            { title: "Thông báo", href: "/dashboard/server", icon: "megaphone", description: "Gửi tin nhắn ngay cho mọi người đang chơi" },
        ],
    },
    {
        title: "Người chơi",
        items: [
            { title: "Nhân vật", href: "/dashboard/players", icon: "users", description: "Xem và chỉnh chỉ số, túi đồ, thú cưng của nhân vật" },
            { title: "Tài khoản", href: "/dashboard/accounts", icon: "account", description: "Tạo tài khoản, đặt lại mật khẩu, khoá và mở khoá" },
            { title: "Tra cứu & gửi vật phẩm", href: "/dashboard/items", icon: "send", description: "Tìm vật phẩm và gửi cho người chơi" },
            { title: "Mã quà tặng", href: "/dashboard/gift-codes", icon: "gift", description: "Tạo và quản lý mã quà tặng" },
        ],
    },
    {
        title: "Dữ liệu game",
        items: [
            { title: "Vật phẩm & trang bị", href: "/dashboard/game-editor?tab=items", icon: "package", description: "Thêm, sửa, xoá vật phẩm và trang bị" },
            { title: "Shop & NPC bán hàng", href: "/dashboard/game-editor?tab=shops", icon: "store", description: "Shop, món hàng, giá bán và NPC mở shop" },
            { title: "Danh hiệu", href: "/dashboard/game-editor?tab=titles", icon: "award", description: "Thêm, sửa, xoá danh hiệu và chỉ số" },
            { title: "Pet & sinh vật", href: "/dashboard/game-editor?tab=creatures", icon: "sparkles", description: "Pet, quái và kỹ năng của chúng" },
            { title: "Kỹ năng", href: "/dashboard/game-editor?tab=skills", icon: "swords", description: "Kỹ năng và hiệu ứng" },
        ],
    },
    {
        title: "Quà & rơi đồ",
        items: [
            { title: "Túi quà", href: "/dashboard/game-editor?tab=boxes", icon: "box", description: "Túi quà và phần thưởng bên trong" },
            { title: "Phần thưởng rương", href: "/dashboard/box-items", icon: "box", description: "Phần thưởng khi mở rương" },
            { title: "Quái rơi đồ", href: "/dashboard/loot", icon: "swords", description: "Bảng rơi vật phẩm theo quái" },
            { title: "Boss rơi đồ", href: "/dashboard/boss-loot", icon: "swords", description: "Phần thưởng của Boss" },
            { title: "Điểm danh", href: "/dashboard/daily-signin-rewards", icon: "calendar", description: "Phần thưởng điểm danh hàng tháng" },
            { title: "Bảng Hoạt Động", href: "/dashboard/activities", icon: "calendar", description: "Danh sách hoạt động hiện trong game" },
            { title: "Vật phẩm trên bản đồ", href: "/dashboard/scene-items", icon: "map", description: "Vị trí vật phẩm xuất hiện trên bản đồ" },
        ],
    },
]

const ALL_ITEMS = NAV_GROUPS.flatMap(group => group.items)

export function activeNavItem(pathname: string, tab: string | null): NavItem | null {
    let best: NavItem | null = null
    let length = -1
    for (const item of ALL_ITEMS) {
        const [path, query] = item.href.split("?")
        const inside = path === pathname || (path !== "/dashboard" && pathname.startsWith(`${path}/`))
        if (!inside || (query && query !== `tab=${tab ?? "items"}`)) continue
        if (path.length > length) {
            best = item
            length = path.length
        }
    }
    return best
}
