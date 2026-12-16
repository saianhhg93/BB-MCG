"use client"

import { useCallback, useEffect, useState } from "react"
import { Plus, Save, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import type { ConfigKVRow } from "../_lib/types"

type ConfigTabProps = {
    onOverrideUpdated: () => void
}

type GroupName = "tuning" | "server" | "gm"

function parseConfigValueInput(raw: string): unknown {
    const trimmed = raw.trim()
    if (trimmed === "true") return true
    if (trimmed === "false") return false
    if (trimmed !== "" && !Number.isNaN(Number(trimmed))) {
        return Number(trimmed)
    }
    if (
        (trimmed.startsWith("{") && trimmed.endsWith("}")) ||
        (trimmed.startsWith("[") && trimmed.endsWith("]")) ||
        (trimmed.startsWith('"') && trimmed.endsWith('"'))
    ) {
        try {
            return JSON.parse(trimmed)
        } catch {
            return raw
        }
    }
    return raw
}

function formatConfigValue(val: unknown): string {
    if (val === null || val === undefined) return ""
    if (typeof val === "object") return JSON.stringify(val)
    return String(val)
}

export function ConfigTab({ onOverrideUpdated }: ConfigTabProps) {
    const [loading, setLoading] = useState(false)
    const [tuning, setTuning] = useState<ConfigKVRow[]>([])
    const [server, setServer] = useState<ConfigKVRow[]>([])
    const [gm, setGm] = useState<ConfigKVRow[]>([])
    const [drafts, setDrafts] = useState<Record<string, string>>({})
    const [savingKey, setSavingKey] = useState<string | null>(null)

    const [newGroup, setNewGroup] = useState<GroupName>("tuning")
    const [newCategory, setNewCategory] = useState<"rates" | "events" | "features">("rates")
    const [newKey, setNewKey] = useState("")
    const [newValue, setNewValue] = useState("")
    const [newDesc, setNewDesc] = useState("")
    const [creating, setCreating] = useState(false)

    const loadConfig = useCallback(async () => {
        setLoading(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorConfig),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải cấu hình server")
            }
            const nextTuning = (data.tuning || []) as ConfigKVRow[]
            const nextServer = (data.server || []) as ConfigKVRow[]
            const nextGm = (data.gm || []) as ConfigKVRow[]
            setTuning(nextTuning)
            setServer(nextServer)
            setGm(nextGm)

            const nextDrafts: Record<string, string> = {}
            for (const row of nextTuning) {
                nextDrafts[`tuning:${row.key}`] = formatConfigValue(row.value)
            }
            for (const row of nextServer) {
                nextDrafts[`server:${row.key}`] = formatConfigValue(row.value)
            }
            for (const row of nextGm) {
                nextDrafts[`gm:${row.key}`] = formatConfigValue(row.value)
            }
            setDrafts(nextDrafts)
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi tải cấu hình")
        } finally {
            setLoading(false)
        }
    }, [])

    useEffect(() => {
        void loadConfig()
    }, [loadConfig])

    const saveRow = async (
        group: GroupName,
        row: ConfigKVRow,
        overrideValue?: unknown
    ) => {
        const draftKey = `${group}:${row.key}`
        setSavingKey(draftKey)
        try {
            const val =
                overrideValue !== undefined
                    ? overrideValue
                    : parseConfigValueInput(drafts[draftKey] ?? "")

            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorConfig),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        group,
                        key: row.key,
                        value: val,
                        description: row.description || "",
                        category: row.category || "rates",
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu cấu hình")
            }
            toast.success(data.message || `Đã lưu ${row.key}`)
            onOverrideUpdated()
            void loadConfig()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu cấu hình")
        } finally {
            setSavingKey(null)
        }
    }

    const deleteRow = async (group: GroupName, key: string) => {
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorConfig),
                {
                    method: "DELETE",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ group, key }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể xóa khóa cấu hình")
            }
            toast.success(data.message || `Đã xóa ${key}`)
            onOverrideUpdated()
            void loadConfig()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi xóa cấu hình")
        }
    }

    const handleCreate = async () => {
        if (!newKey.trim()) {
            toast.error("Vui lòng nhập tên khóa (key)")
            return
        }
        setCreating(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorConfig),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        group: newGroup,
                        key: newKey.trim(),
                        value: parseConfigValueInput(newValue),
                        description: newDesc.trim() || null,
                        category: newGroup === "tuning" ? newCategory : undefined,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể thêm tham số")
            }
            toast.success(data.message || "Đã thêm tham số mới")
            setNewKey("")
            setNewValue("")
            setNewDesc("")
            onOverrideUpdated()
            void loadConfig()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi thêm tham số")
        } finally {
            setCreating(false)
        }
    }

    const renderGroup = (
        title: string,
        subtitle: string,
        group: GroupName,
        rows: ConfigKVRow[]
    ) => (
        <Card>
            <CardHeader className="pb-3">
                <CardTitle className="text-base">{title}</CardTitle>
                <p className="text-xs text-muted-foreground">{subtitle}</p>
            </CardHeader>
            <CardContent className="space-y-3">
                {loading ? (
                    <div className="py-4 text-center text-sm text-muted-foreground">
                        Đang tải...
                    </div>
                ) : rows.length === 0 ? (
                    <div className="py-4 text-center text-sm text-muted-foreground">
                        Chưa có tham số nào
                    </div>
                ) : (
                    rows.map(row => {
                        const draftKey = `${group}:${row.key}`
                        const isBool = typeof row.value === "boolean"
                        return (
                            <div
                                key={row.key}
                                className="flex flex-col gap-2 rounded-md border p-3 sm:flex-row sm:items-center sm:justify-between"
                            >
                                <div className="min-w-0 flex-1">
                                    <div className="flex items-center gap-2">
                                        <span className="font-mono text-sm font-medium">
                                            {row.key}
                                        </span>
                                        {row.category ? (
                                            <Badge variant="secondary">
                                                {row.category}
                                            </Badge>
                                        ) : null}
                                    </div>
                                    <div className="text-xs text-muted-foreground">
                                        {row.description || "Không có mô tả"}
                                    </div>
                                </div>

                                <div className="flex items-center gap-2">
                                    {isBool ? (
                                        <Switch
                                            checked={Boolean(row.value)}
                                            disabled={savingKey === draftKey}
                                            onCheckedChange={checked =>
                                                void saveRow(group, row, checked)
                                            }
                                        />
                                    ) : (
                                        <>
                                            <Input
                                                className="w-44 font-mono text-sm"
                                                value={drafts[draftKey] ?? ""}
                                                onChange={e =>
                                                    setDrafts(prev => ({
                                                        ...prev,
                                                        [draftKey]:
                                                            e.target.value,
                                                    }))
                                                }
                                            />
                                            <Button
                                                type="button"
                                                size="sm"
                                                disabled={savingKey === draftKey}
                                                onClick={() =>
                                                    void saveRow(group, row)
                                                }
                                            >
                                                <Save className="h-3.5 w-3.5" />
                                                Lưu
                                            </Button>
                                        </>
                                    )}
                                    <Button
                                        type="button"
                                        size="sm"
                                        variant="ghost"
                                        onClick={() =>
                                            void deleteRow(group, row.key)
                                        }
                                    >
                                        <Trash2 className="h-3.5 w-3.5 text-destructive" />
                                    </Button>
                                </div>
                            </div>
                        )
                    })
                )}
            </CardContent>
        </Card>
    )

    return (
        <div className="space-y-4">
            <Card>
                <CardHeader className="pb-3">
                    <CardTitle className="text-base">
                        Thêm tham số cấu hình mới
                    </CardTitle>
                </CardHeader>
                <CardContent className="grid grid-cols-1 gap-3 sm:grid-cols-6">
                    <div className="space-y-1">
                        <Label className="text-xs">Bảng</Label>
                        <Select
                            value={newGroup}
                            onValueChange={v => setNewGroup(v as GroupName)}
                        >
                            <SelectTrigger>
                                <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                                <SelectItem value="tuning">
                                    game_tuning
                                </SelectItem>
                                <SelectItem value="server">
                                    server_settings
                                </SelectItem>
                                <SelectItem value="gm">gm_settings</SelectItem>
                            </SelectContent>
                        </Select>
                    </div>
                    {newGroup === "tuning" ? (
                        <div className="space-y-1">
                            <Label className="text-xs">Nhóm (category)</Label>
                            <Select
                                value={newCategory}
                                onValueChange={v =>
                                    setNewCategory(
                                        v as "rates" | "events" | "features"
                                    )
                                }
                            >
                                <SelectTrigger>
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectItem value="rates">rates</SelectItem>
                                    <SelectItem value="events">events</SelectItem>
                                    <SelectItem value="features">
                                        features
                                    </SelectItem>
                                </SelectContent>
                            </Select>
                        </div>
                    ) : null}
                    <div className="space-y-1">
                        <Label className="text-xs">Khóa (key)</Label>
                        <Input
                            value={newKey}
                            onChange={e => setNewKey(e.target.value)}
                            placeholder="vd: starter_gold"
                        />
                    </div>
                    <div className="space-y-1">
                        <Label className="text-xs">Giá trị</Label>
                        <Input
                            value={newValue}
                            onChange={e => setNewValue(e.target.value)}
                            placeholder="1000 / true / text"
                        />
                    </div>
                    <div className="space-y-1 sm:col-span-1">
                        <Label className="text-xs">Mô tả</Label>
                        <Input
                            value={newDesc}
                            onChange={e => setNewDesc(e.target.value)}
                            placeholder="Mô tả ngắn"
                        />
                    </div>
                    <div className="flex items-end">
                        <Button
                            type="button"
                            className="w-full"
                            disabled={creating}
                            onClick={() => void handleCreate()}
                        >
                            <Plus className="h-4 w-4" />
                            {creating ? "Đang thêm..." : "Thêm mới"}
                        </Button>
                    </div>
                </CardContent>
            </Card>

            {renderGroup(
                "Cân bằng & Công thức (public.game_tuning)",
                "Tỷ lệ EXP, tỷ lệ rơi đồ, vàng, sự kiện và tính năng gameplay",
                "tuning",
                tuning
            )}
            {renderGroup(
                "Cấu hình Server (public.server_settings)",
                "Chế độ bảo trì, cổng đăng nhập, thông báo và giới hạn người chơi",
                "server",
                server
            )}
            {renderGroup(
                "Bảo mật & GM (public.gm_settings)",
                "Khóa đăng nhập sai, thời gian lưu audit log GM",
                "gm",
                gm
            )}
        </div>
    )
}
