"use client"

import { Suspense, useCallback, useEffect, useState } from "react"
import { useRouter, useSearchParams } from "next/navigation"
import {
    ArchiveRestore,
    Award,
    Database,
    Gift,
    Package,
    Percent,
    RefreshCw,
    Sparkles,
    Store,
    Swords,
} from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import { BackupDrawerDialog } from "./_components/backup-drawer-dialog"
import { BoxesTab } from "./_tabs/boxes-tab"
import { CreaturesTab } from "./_tabs/creatures-tab"
import { ItemsTab } from "./_tabs/items-tab"
import { RatesTab } from "./_tabs/rates-tab"
import { ShopsTab } from "./_tabs/shops-tab"
import { SkillsTab } from "./_tabs/skills-tab"
import { TitlesTab } from "./_tabs/titles-tab"
import type { OverrideSummary } from "./_lib/types"

const VALID_TABS = [
    "items",
    "boxes",
    "skills",
    "creatures",
    "titles",
    "rates",
    "shops",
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
    const [backupCount, setBackupCount] = useState(0)
    const [backupOpen, setBackupOpen] = useState(false)
    const [refreshKey, setRefreshKey] = useState(0)
    const [reloading, setReloading] = useState(false)
    const [lastReloadInfo, setLastReloadInfo] = useState<string | null>(null)

    const fetchSummary = useCallback(async () => {
        try {
            const [reloadRes, backupRes] = await Promise.all([
                fetch(
                    buildDashboardAPIPath(
                        DASHBOARD_API_ENDPOINTS.gameEditorReload
                    ),
                    { cache: "no-store" }
                ),
                fetch(
                    buildDashboardAPIPath(
                        DASHBOARD_API_ENDPOINTS.gameEditorBackups
                    ),
                    { cache: "no-store" }
                ),
            ])
            const reloadData = await reloadRes.json()
            if (reloadRes.ok && reloadData.ok && reloadData.summary) {
                setSummary(reloadData.summary as OverrideSummary)
            }
            const backupData = await backupRes.json()
            if (backupRes.ok && backupData.ok) {
                setBackupCount(Number(backupData.total ?? 0))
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
                        Thêm mới, chỉnh sửa, xem/tải lên hình minh họa & hiệu ứng, hoặc xóa (có sao lưu khôi phục) cho vật phẩm, túi quà, kỹ năng, pet và danh hiệu.
                    </p>
                    {lastReloadInfo ? (
                        <p className="text-xs font-medium text-emerald-600">
                            Trạng thái cache server: {lastReloadInfo}
                        </p>
                    ) : null}
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <Button
                        type="button"
                        variant="outline"
                        onClick={() => setBackupOpen(true)}
                    >
                        <ArchiveRestore className="h-4 w-4" />
                        Kho Backup ({backupCount})
                    </Button>
                    <Button
                        type="button"
                        disabled={reloading}
                        onClick={() => void handleReloadCache()}
                    >
                        <RefreshCw
                            className={`h-4 w-4 ${reloading ? "animate-spin" : ""}`}
                        />
                        {reloading
                            ? "Đang nạp lại Cache..."
                            : "Áp dụng / Reload Cache Server"}
                    </Button>
                </div>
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
                    <TabsTrigger value="rates" className="gap-1.5">
                        <Percent className="h-4 w-4" />
                        6. Tỉ lệ &amp; Xác suất
                    </TabsTrigger>
                    <TabsTrigger value="shops" className="gap-1.5">
                        <Store className="h-4 w-4" />
                        7. Quản lý Shop
                    </TabsTrigger>
                </TabsList>

                <TabsContent value="items">
                    <ItemsTab
                        key={`items-${refreshKey}`}
                        onOverrideUpdated={fetchSummary}
                    />
                </TabsContent>
                <TabsContent value="boxes">
                    <BoxesTab
                        key={`boxes-${refreshKey}`}
                        onOverrideUpdated={fetchSummary}
                    />
                </TabsContent>
                <TabsContent value="skills">
                    <SkillsTab
                        key={`skills-${refreshKey}`}
                        onOverrideUpdated={fetchSummary}
                    />
                </TabsContent>
                <TabsContent value="creatures">
                    <CreaturesTab
                        key={`creatures-${refreshKey}`}
                        onOverrideUpdated={fetchSummary}
                    />
                </TabsContent>
                <TabsContent value="titles">
                    <TitlesTab
                        key={`titles-${refreshKey}`}
                        onOverrideUpdated={fetchSummary}
                    />
                </TabsContent>
                <TabsContent value="rates">
                    <RatesTab
                        key={`rates-${refreshKey}`}
                        onOverrideUpdated={fetchSummary}
                        onTriggerReload={handleReloadCache}
                    />
                </TabsContent>
                <TabsContent value="shops">
                    <ShopsTab
                        key={`shops-${refreshKey}`}
                        onOverrideUpdated={fetchSummary}
                        onTriggerReload={handleReloadCache}
                    />
                </TabsContent>
            </Tabs>

            <BackupDrawerDialog
                open={backupOpen}
                onOpenChange={setBackupOpen}
                onRestored={() => {
                    void fetchSummary()
                    setRefreshKey(k => k + 1)
                }}
            />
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
