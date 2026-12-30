"use client"

import { useState } from "react"
import Link from "next/link"
import { usePathname, useSearchParams } from "next/navigation"
import {
    ArrowLeftRight,
    Award,
    CalendarClock,
    CalendarDays,
    ChevronLeft,
    ChevronRight,
    Gift,
    type LucideIcon,
    MapPin,
    Megaphone,
    Network,
    Package,
    PackageOpen,
    Shield,
    SlidersHorizontal,
    Sparkles,
    Store,
    Swords,
    UserCog,
    Users,
} from "lucide-react"

import { Button } from "@/components/ui/button"
import { NAV_GROUPS, activeNavItem } from "@/lib/navigation"
import { cn } from "@/lib/utils"

const ICONS: Record<string, LucideIcon> = {
    network: Network,
    balance: SlidersHorizontal,
    clock: CalendarClock,
    megaphone: Megaphone,
    users: Users,
    account: UserCog,
    send: ArrowLeftRight,
    gift: Gift,
    package: Package,
    store: Store,
    award: Award,
    sparkles: Sparkles,
    swords: Swords,
    box: PackageOpen,
    calendar: CalendarDays,
    map: MapPin,
}

type SidebarProps = {
    adminUser: string
}

export function Sidebar({ adminUser }: SidebarProps) {
    const pathname = usePathname()
    const active = activeNavItem(pathname, useSearchParams().get("tab"))
    const [collapsed, setCollapsed] = useState(false)

    return (
        <div
            className={cn(
                "flex flex-col border-r bg-card transition-all duration-300",
                collapsed ? "w-16" : "w-64"
            )}
        >
            <div className="flex h-16 items-center justify-between border-b px-4">
                {!collapsed ? (
                    <div className="flex items-center gap-2">
                        <Shield className="h-6 w-6 text-primary" />
                        <span className="text-lg font-bold">BB MCG Admin</span>
                    </div>
                ) : null}
                <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => setCollapsed(current => !current)}
                    className="h-8 w-8"
                >
                    {collapsed ? (
                        <ChevronRight className="h-4 w-4" />
                    ) : (
                        <ChevronLeft className="h-4 w-4" />
                    )}
                </Button>
            </div>

            <nav className="flex-1 space-y-4 overflow-y-auto p-2">
                {NAV_GROUPS.map(group => (
                    <div key={group.title} className="space-y-0.5">
                        {!collapsed ? (
                            <p className="px-3 pb-1 text-xs font-medium text-muted-foreground">
                                {group.title}
                            </p>
                        ) : null}
                        {group.items.map(item => {
                            const Icon = ICONS[item.icon] ?? Package
                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    title={item.description}
                                    aria-label={item.title}
                                    aria-current={item === active ? "page" : undefined}
                                    className={cn(
                                        "flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                                        item === active
                                            ? "bg-primary text-primary-foreground"
                                            : "text-muted-foreground hover:bg-accent hover:text-accent-foreground",
                                        collapsed && "justify-center"
                                    )}
                                >
                                    <Icon className="h-5 w-5 shrink-0" />
                                    {!collapsed ? <span>{item.title}</span> : null}
                                </Link>
                            )
                        })}
                    </div>
                ))}
            </nav>

            <div className="border-t p-4">
                {!collapsed ? (
                    <div className="text-xs text-muted-foreground">
                        <p>Đăng nhập với:</p>
                        <p className="font-medium text-foreground">
                            {adminUser}
                        </p>
                    </div>
                ) : null}
            </div>
        </div>
    )
}
