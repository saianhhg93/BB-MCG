"use client"

import { startTransition, useState } from "react"
import { Bell, Search, User } from "lucide-react"
import { usePathname, useRouter } from "next/navigation"

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { ThemeToggle } from "@/components/theme-toggle"
import { createClient } from "@/lib/supabase/client"
import { APP_ROUTES } from "@/lib/routes"

const PAGE_HEADER_META: Record<string, { title: string; description: string }> =
    {
        "/dashboard": {
            title: "Tổng quan Kênh / Line",
            description: "Quản lý kênh kết nối và chế độ bảo trì máy chủ",
        },
        "/dashboard/accounts": {
            title: "Quản lý tài khoản",
            description: "Tạo tài khoản, đặt lại mật khẩu và khóa/mở khóa người chơi",
        },
        "/dashboard/game-config": {
            title: "Cấu hình trò chơi",
            description: "Điều chỉnh tỷ lệ EXP, rơi đồ, vàng và tính năng máy chủ",
        },
        "/dashboard/players": {
            title: "Quản lý người chơi",
            description: "Tìm kiếm và xem thông tin chi tiết nhân vật",
        },
        "/dashboard/items": {
            title: "Quản lý vật phẩm",
            description: "Tra cứu và gửi vật phẩm trong game",
        },
        "/dashboard/box-items": {
            title: "Vật phẩm rương",
            description: "Cấu hình danh sách phần thưởng khi mở rương / túi quà",
        },
        "/dashboard/loot": {
            title: "Tỷ lệ rơi đồ",
            description: "Quản lý bảng rơi vật phẩm theo quái vật",
        },
        "/dashboard/activities": {
            title: "Hoạt động",
            description: "Quản lý lịch và trạng thái hoạt động trong game",
        },
        "/dashboard/daily-signin-rewards": {
            title: "Điểm danh hàng ngày",
            description: "Cấu hình phần thưởng điểm danh hàng tháng",
        },
        "/dashboard/scene-items": {
            title: "Vật phẩm bản đồ",
            description: "Quản lý tọa độ vật phẩm xuất hiện trên bản đồ",
        },
        "/dashboard/economy": {
            title: "Quản lý kinh tế",
            description: "Theo dõi giao dịch, cửa hàng và cảnh báo kinh tế",
        },
        "/dashboard/events": {
            title: "Quản lý sự kiện",
            description: "Cấu hình và vận hành các sự kiện trong game",
        },
        "/dashboard/gift-codes": {
            title: "Quản lý Mã quà tặng",
            description: "Tạo và quản lý Gift Code",
        },
        "/dashboard/server": {
            title: "Quản lý máy chủ",
            description: "Giám sát và điều khiển trạng thái máy chủ game",
        },
        "/dashboard/actions": {
            title: "Thao tác GM",
            description: "Thực hiện các lệnh quản trị người chơi",
        },
        "/dashboard/map-viewer": {
            title: "Xem bản đồ",
            description: "Kiểm tra ô bản đồ và thông tin tọa độ",
        },
    }

function resolvePageMeta(pathname: string) {
    if (pathname.startsWith("/dashboard/players/")) {
        return {
            title: "Chi tiết người chơi",
            description: "Quản lý chỉ số, túi đồ, thú cưng và các hệ thống game của nhân vật",
        }
    }
    if (pathname.startsWith("/dashboard/box-items/")) {
        return {
            title: "Phần thưởng Rương vật phẩm",
            description: "Chỉnh sửa danh sách phần thưởng cho vật phẩm đã chọn",
        }
    }
    if (pathname === "/dashboard/boss-loot") {
        return {
            title: "Quà rơi Boss",
            description: "Cấu hình phần thưởng Boss định kỳ và Boss hàng ngày",
        }
    }
    if (pathname.startsWith("/dashboard/boss-loot/")) {
        return {
            title: "Chỉnh sửa Quà rơi Boss",
            description: "Điều chỉnh tỷ lệ rơi, số lượng và loại phần thưởng Boss",
        }
    }

    return (
        PAGE_HEADER_META[pathname] ?? {
            title: "Bảng điều khiển GM",
            description: "Hệ thống quản trị và vận hành máy chủ game",
        }
    )
}

type HeaderProps = {
    adminUser: string
}

export function Header({ adminUser }: HeaderProps) {
    const pathname = usePathname()
    const router = useRouter()
    const [isLoggingOut, setIsLoggingOut] = useState(false)
    const pageMeta = resolvePageMeta(pathname)

    async function handleLogout() {
        setIsLoggingOut(true)

        try {
            const supabase = createClient()
            await supabase.auth.signOut()
        } finally {
            startTransition(() => {
                router.replace(APP_ROUTES.login)
                router.refresh()
            })
            setIsLoggingOut(false)
        }
    }

    return (
        <header className="sticky top-0 z-10 border-b bg-background px-6 py-3">
            <div className="flex items-center gap-4">
                <div className="flex min-w-0 flex-1 items-center gap-4">
                    <div className="min-w-0 flex-1">
                        <h1 className="truncate text-lg font-semibold leading-6">
                            {pageMeta.title}
                        </h1>
                        <p className="truncate text-sm text-muted-foreground">
                            {pageMeta.description}
                        </p>
                    </div>

                    <div className="relative hidden w-full max-w-md lg:block">
                        <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                        <Input
                            type="search"
                            placeholder="Tìm kiếm người chơi, vật phẩm, giao dịch..."
                            className="pl-10"
                        />
                    </div>
                </div>

                <div className="flex shrink-0 items-center gap-4">
                    <ThemeToggle />

                    <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                            <Button
                                variant="ghost"
                                size="icon"
                                className="relative"
                            >
                                <Bell className="h-5 w-5" />
                                <Badge className="absolute -right-1 -top-1 flex h-5 w-5 items-center justify-center rounded-full p-0 text-xs">
                                    3
                                </Badge>
                            </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end" className="w-80">
                            <DropdownMenuLabel>Thông báo</DropdownMenuLabel>
                            <DropdownMenuSeparator />
                            <div className="max-h-96 overflow-y-auto">
                                <DropdownMenuItem className="flex flex-col items-start gap-1">
                                    <div className="flex items-center gap-2">
                                        <Badge variant="outline">Hệ thống</Badge>
                                        <span className="text-xs text-muted-foreground">
                                            Sẵn sàng
                                        </span>
                                    </div>
                                    <p className="text-sm">
                                        Bảng quản trị GM Tiếng Việt đã sẵn sàng hoạt động.
                                    </p>
                                </DropdownMenuItem>
                            </div>
                        </DropdownMenuContent>
                    </DropdownMenu>

                    <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                            <Button
                                variant="ghost"
                                className="relative h-9 w-9 rounded-full"
                            >
                                <Avatar className="h-9 w-9">
                                    <AvatarImage
                                        src="/avatar.png"
                                        alt={adminUser}
                                    />
                                    <AvatarFallback>
                                        <User className="h-5 w-5" />
                                    </AvatarFallback>
                                </Avatar>
                            </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end" className="w-56">
                            <DropdownMenuLabel>Tài khoản của tôi</DropdownMenuLabel>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem disabled>
                                <User className="mr-2 h-4 w-4" />
                                <span>{adminUser}</span>
                            </DropdownMenuItem>
                            <DropdownMenuItem disabled>
                                <Bell className="mr-2 h-4 w-4" />
                                <span>Phiên quản trị đang hoạt động</span>
                            </DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem
                                disabled={isLoggingOut}
                                onClick={() => void handleLogout()}
                            >
                                <span>
                                    {isLoggingOut
                                        ? "Đang đăng xuất..."
                                        : "Đăng xuất"}
                                </span>
                            </DropdownMenuItem>
                        </DropdownMenuContent>
                    </DropdownMenu>
                </div>
            </div>
        </header>
    )
}
