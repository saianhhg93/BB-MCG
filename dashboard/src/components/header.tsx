"use client"

import { startTransition, useState } from "react"
import { User } from "lucide-react"
import { usePathname, useRouter, useSearchParams } from "next/navigation"

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { ThemeToggle } from "@/components/theme-toggle"
import { activeNavItem } from "@/lib/navigation"
import { APP_ROUTES } from "@/lib/routes"

function resolvePageMeta(pathname: string, tab: string | null) {
    if (pathname.startsWith("/dashboard/players/")) {
        return {
            title: "Chi tiết người chơi",
            description: "Chỉ số, túi đồ, thú cưng và các hệ thống của nhân vật",
        }
    }
    if (pathname === "/dashboard/map-viewer") {
        return { title: "Xem bản đồ", description: "Kiểm tra ô bản đồ và toạ độ" }
    }
    return (
        activeNavItem(pathname, tab) ?? {
            title: "Bảng điều khiển",
            description: "Quản trị và vận hành máy chủ",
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
    const pageMeta = resolvePageMeta(pathname, useSearchParams().get("tab"))

    async function handleLogout() {
        setIsLoggingOut(true)

        try {
            await fetch("/api/admin/session", { method: "DELETE" })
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
                </div>

                <div className="flex shrink-0 items-center gap-4">
                    <ThemeToggle />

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
