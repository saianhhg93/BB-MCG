"use client"

import { Suspense, useCallback, useEffect, useState } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import {
    Award,
    Database,
    Gift,
    Package,
    RefreshCw,
    Settings,
    Sparkles,
    Swords,
    UserCog,
} from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import { BoxesTab } from "./_tabs/boxes-tab"
import { CharactersTab } from "./_tabs/characters-tab"
import { ConfigTab } from "./_tabs/config-tab"
import { CreaturesTab } from "./_tabs/creatures-tab"
import { ItemsTab } from "./_tabs/items-tab"
import { SkillsTab } from "./_tabs/skills-tab"
import { TitlesTab } from "./_tabs/titles-tab"
import type { OverrideSummary } from "./_lib/types"

const VALID_TABS = [
    "items",
    "boxes",
    "skills",
    "creatures",
    "titles",
    "characters",
    "config",
] as const

type EditorTab = (typeof VALID_TABS)[number]

function normalizeTab(raw: string | null): EditorTab {
    if (raw && (VALID_TABS as readonly string[]).includes(raw)) {
        return raw as EditorTab
    }
    return "items"
}

function GameEditorWorkspace() {
    const router = useRouter()
    const searchParams = useSearchParams()
    const activeTab = normalizeTab(searchParams.get("tab"))

    const [summary, setSummary] = useState<OverrideSummary | null>(null)
    const [reloading, setReloading] = useState(false)
    const [lastReloadInfo, setLastReloadInfo] = useState<string | null>(null)

    const fetchSummary = useCallback(async () => {
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorReload),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (res.ok && data.ok && data.summary) {
                setSummary(data.summary as OverrideSummary)
            }
        } catch {
            // ignore non-critical summary fetch errors
        }
    }, [])

    useEffect(() => {
        void fetchSummary()
    }, [fetchSummary])

    const handleTabChange = (nextTab: string) => {
        const params = new URLSearchParams(searchParams.toString())
        params.set("tab", nextTab)
        router.replace(`/dashboard/game-editor?${params.toString()}`, {
            scroll: false,
        })
    }

    const handleReloadCache = async () => {
        setReloading(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorReload),
                { method: "POST" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(
                    data.message || "Không thể nạp lại cache server"
                )
            }
            const msg = `Đã nạp lại ${data.tablesLoaded ?? 0} bảng (${Number(data.totalRecords ?? 0).toLocaleString("vi-VN")} bản ghi)`
            setLastReloadInfo(msg)
            toast.success(data.message || msg)
        } catch (err) {
            toast.error(
                err instanceof Error
                    ? err.message
                    : "Lỗi khi gửi lệnh Reload Cache Server"
            )
        } finally {
            setReloading(false)
        }
    }

    return (
        <div className="space-y-6">
            <div className="flex flex-col gap-3 rounded-lg border bg-card p-5 lg:flex-row lg:items-center lg:justify-between">
                <div className="space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                        <h1 className="text-2xl font-bold tracking-tight">
                            Quản lý & Chỉnh sửa Dữ liệu Game
                        </h1>
                        <Badge variant="secondary" className="gap-1">
                            <Database className="h-3.5 w-3.5" />
                            {summary
                                ? `${summary.overrideCount} bản ghi bảo lưu (zz_admin_panel_overrides.sql)`
                                : "Đang kiểm tra file bảo lưu..."}
                        </Badge>
                    </div>
                    <p className="text-sm text-muted-foreground">
                        Tra cứu, cân bằng thông số vật phẩm, túi quà, kỹ năng, pet, danh hiệu, nhân vật và cấu hình server trực tiếp. Mọi thay đổi được tự động lưu vào seed bảo lưu để chống mất dữ liệu khi rebuild.
                    </p>
                    {lastReloadInfo ? (
                        <p className="text-xs font-medium text-emerald-600">
                            Trạng thái cache server: {lastReloadInfo}
                        </p>
                    ) : null}
                </div>

                <Button
                    type="button"
                    size="lg"
                    disabled={reloading}
                    onClick={() => void handleReloadCache()}
                    className="shrink-0"
                >
                    <RefreshCw
                        className={`h-4 w-4 ${reloading ? "animate-spin" : ""}`}
                    />
                    {reloading
                        ? "Đang nạp lại Cache..."
                        : "Áp dụng / Reload Cache Server"}
                </Button>
            </div>

            <Tabs
                value={activeTab}
                onValueChange={handleTabChange}
                className="space-y-4"
            >
                <TabsList className="flex h-auto flex-wrap justify-start gap-1 bg-muted/60 p-1.5">
                    <TabsTrigger value="items" className="gap-1.5">
                        <Package className="h-4 w-4" />
                        1. Vật phẩm
                    </TabsTrigger>
                    <TabsTrigger value="boxes" className="gap-1.5">
                        <Gift className="h-4 w-4" />
                        2. Túi quà & Phần thưởng
                    </TabsTrigger>
                    <TabsTrigger value="skills" className="gap-1.5">
                        <Swords className="h-4 w-4" />
                        3. Kỹ năng
                    </TabsTrigger>
                    <TabsTrigger value="creatures" className="gap-1.5">
                        <Sparkles className="h-4 w-4" />
                        4. Pet & Sinh vật
                    </TabsTrigger>
                    <TabsTrigger value="titles" className="gap-1.5">
                        <Award className="h-4 w-4" />
                        5. Danh hiệu
                    </TabsTrigger>
                    <TabsTrigger value="characters" className="gap-1.5">
                        <UserCog className="h-4 w-4" />
                        6. Nhân vật & Ví tiền
                    </TabsTrigger>
                    <TabsTrigger value="config" className="gap-1.5">
                        <Settings className="h-4 w-4" />
                        7. Cấu hình Server
                    </TabsTrigger>
                </TabsList>

                <TabsContent value="items">
                    <ItemsTab onOverrideUpdated={fetchSummary} />
                </TabsContent>
                <TabsContent value="boxes">
                    <BoxesTab onOverrideUpdated={fetchSummary} />
                </TabsContent>
                <TabsContent value="skills">
                    <SkillsTab onOverrideUpdated={fetchSummary} />
                </TabsContent>
                <TabsContent value="creatures">
                    <CreaturesTab onOverrideUpdated={fetchSummary} />
                </TabsContent>
                <TabsContent value="titles">
                    <TitlesTab onOverrideUpdated={fetchSummary} />
                </TabsContent>
                <TabsContent value="characters">
                    <CharactersTab />
                </TabsContent>
                <TabsContent value="config">
                    <ConfigTab onOverrideUpdated={fetchSummary} />
                </TabsContent>
            </Tabs>
        </div>
    )
}

export default function GameEditorPage() {
    return (
        <Suspense
            fallback={
                <div className="p-6 text-sm text-muted-foreground">
                    Đang khởi tạo trình quản lý dữ liệu game...
                </div>
            }
        >
            <GameEditorWorkspace />
        </Suspense>
    )
}
