"use client"

import { useCallback, useEffect, useState } from "react"
import { Gift, Pencil, Search } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    Dialog,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@/components/ui/dialog"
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
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import { EntityCombobox, type ComboboxOption } from "../_components/entity-combobox"
import { PaginationBar } from "../_components/pagination-bar"
import { CLASS_LABELS, COLOR_QUALITY_LABELS } from "../_lib/constants"
import type { CharacterRow } from "../_lib/types"

export function CharactersTab() {
    const [q, setQ] = useState("")
    const [searchInput, setSearchInput] = useState("")
    const [page, setPage] = useState(1)
    const [pageSize] = useState(15)
    const [loading, setLoading] = useState(false)
    const [characters, setCharacters] = useState<CharacterRow[]>([])
    const [total, setTotal] = useState(0)

    const [editing, setEditing] = useState<CharacterRow | null>(null)
    const [form, setForm] = useState<Record<string, string>>({})
    const [saving, setSaving] = useState(false)

    const [grantChar, setGrantChar] = useState<CharacterRow | null>(null)
    const [grantType, setGrantType] = useState<"item" | "pet" | "title">("item")
    const [grantItemTable, setGrantItemTable] = useState<"29" | "19">("29")
    const [grantTargetId, setGrantTargetId] = useState("")
    const [grantTargetName, setGrantTargetName] = useState("")
    const [grantCount, setGrantCount] = useState("1")
    const [grantColor, setGrantColor] = useState("0")
    const [grantBinded, setGrantBinded] = useState(false)
    const [grantQuality, setGrantQuality] = useState("0")
    const [granting, setGranting] = useState(false)

    const loadCharacters = useCallback(async () => {
        setLoading(true)
        try {
            const params = new URLSearchParams({
                page: String(page),
                pageSize: String(pageSize),
            })
            if (q) params.set("q", q)
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorCharacters}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải danh sách nhân vật")
            }
            setCharacters((data.items || []) as CharacterRow[])
            setTotal(data.total || 0)
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi tải nhân vật")
        } finally {
            setLoading(false)
        }
    }, [page, pageSize, q])

    useEffect(() => {
        void loadCharacters()
    }, [loadCharacters])

    const openEdit = (row: CharacterRow) => {
        setEditing(row)
        setForm({
            gm_level: String(row.gm_level ?? 0),
            level: String(row.progression?.level ?? 1),
            experience: String(row.progression?.experience ?? 0),
            class_rank: String(row.progression?.class_rank ?? 0),
            rebirth_level: String(row.progression?.rebirth_level ?? 0),
            soul_level: String(row.progression?.soul_level ?? 0),
            gold: String(row.wallet?.gold ?? 0),
            gold_bind: String(row.wallet?.gold_bind ?? 0),
            money: String(row.wallet?.money ?? 0),
            money_bind: String(row.wallet?.money_bind ?? 0),
            honor: String(row.wallet?.honor ?? 0),
            attr_points: String(row.attributes?.attr_points ?? 0),
            current_hp: String(row.attributes?.current_hp ?? 0),
            current_mp: String(row.attributes?.current_mp ?? 0),
            current_sp: String(row.attributes?.current_sp ?? 0),
            move_points: String(row.resources?.move_points ?? 100),
            max_move_points: String(row.resources?.max_move_points ?? 100),
            activity_points: String(row.resources?.activity_points ?? 100),
            max_activity_points: String(
                row.resources?.max_activity_points ?? 100
            ),
            vigor: String(row.resources?.vigor ?? 100),
            max_vigor: String(row.resources?.max_vigor ?? 100),
        })
    }

    const handleSaveCharacter = async () => {
        if (!editing) return
        setSaving(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorCharacters),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        characterId: editing.id,
                        gmLevel: Number(form.gm_level || 0),
                        progression: {
                            level: Number(form.level || 1),
                            experience: Number(form.experience || 0),
                            class_rank: Number(form.class_rank || 0),
                            rebirth_level: Number(form.rebirth_level || 0),
                            soul_level: Number(form.soul_level || 0),
                        },
                        wallet: {
                            gold: Number(form.gold || 0),
                            gold_bind: Number(form.gold_bind || 0),
                            money: Number(form.money || 0),
                            money_bind: Number(form.money_bind || 0),
                            honor: Number(form.honor || 0),
                        },
                        attributes: {
                            attr_points: Number(form.attr_points || 0),
                            current_hp: Number(form.current_hp || 0),
                            current_mp: Number(form.current_mp || 0),
                            current_sp: Number(form.current_sp || 0),
                        },
                        resources: {
                            move_points: Number(form.move_points || 0),
                            max_move_points: Number(form.max_move_points || 0),
                            activity_points: Number(form.activity_points || 0),
                            max_activity_points: Number(
                                form.max_activity_points || 0
                            ),
                            vigor: Number(form.vigor || 0),
                            max_vigor: Number(form.max_vigor || 0),
                        },
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu chỉ số nhân vật")
            }
            toast.success(data.message || "Đã cập nhật nhân vật")
            setEditing(null)
            void loadCharacters()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu nhân vật")
        } finally {
            setSaving(false)
        }
    }

    const searchGrantItems = useCallback(
        async (query: string): Promise<ComboboxOption[]> => {
            const group = grantItemTable === "19" ? "equipment" : "all"
            const params = new URLSearchParams({ page: "1", pageSize: "20", group })
            if (query) params.set("q", query)
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorItems}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) return []
            return ((data.items || []) as Array<{
                id: number
                name: string | null
            }>).map(i => ({
                id: i.id,
                label: i.name || `Item #${i.id}`,
            }))
        },
        [grantItemTable]
    )

    const searchGrantPets = useCallback(
        async (query: string): Promise<ComboboxOption[]> => {
            const params = new URLSearchParams({
                page: "1",
                pageSize: "20",
                element: "-1",
            })
            if (query) params.set("q", query)
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorCreatures}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) return []
            return ((data.items || []) as Array<{
                id: number
                name: string | null
            }>).map(c => ({
                id: c.id,
                label: c.name || `Pet #${c.id}`,
            }))
        },
        []
    )

    const searchGrantTitles = useCallback(
        async (query: string): Promise<ComboboxOption[]> => {
            const params = new URLSearchParams({ page: "1", pageSize: "20" })
            if (query) params.set("q", query)
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorTitles}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) return []
            return ((data.items || []) as Array<{
                id: number
                n: string | null
            }>).map(t => ({
                id: t.id,
                label: t.n || `Title #${t.id}`,
            }))
        },
        []
    )

    const handleQuickGrant = async () => {
        if (!grantChar) return
        const targetId = Number(grantTargetId || 0)
        if (targetId <= 0) {
            toast.error("Vui lòng chọn hoặc nhập ID hợp lệ")
            return
        }
        setGranting(true)
        try {
            const body: Record<string, unknown> = {
                characterId: grantChar.id,
                grantType,
            }
            if (grantType === "item") {
                body.itemId = targetId
                body.templateTableId = Number(grantItemTable)
                body.count = Number(grantCount || 1)
                body.color = Number(grantColor || 0)
                body.binded = grantBinded
            } else if (grantType === "pet") {
                body.creatureId = targetId
                body.count = Number(grantCount || 1)
                body.quality = Number(grantQuality || 0)
            } else {
                body.titleId = targetId
            }

            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorCharacters),
                {
                    method: "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify(body),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể gửi quà")
            }
            toast.success(
                data.statusMessage ||
                    `Đã gửi ${grantType} #${targetId} cho ${grantChar.name}`
            )
            setGrantChar(null)
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi gửi quà")
        } finally {
            setGranting(false)
        }
    }

    const setField = (k: string, v: string) =>
        setForm(prev => ({ ...prev, [k]: v }))

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center gap-2 rounded-lg border bg-card p-4">
                <div className="relative min-w-[260px] flex-1">
                    <Search className="pointer-events-none absolute top-2.5 left-2.5 h-4 w-4 text-muted-foreground" />
                    <Input
                        value={searchInput}
                        onChange={e => setSearchInput(e.target.value)}
                        onKeyDown={e => {
                            if (e.key === "Enter") {
                                setPage(1)
                                setQ(searchInput.trim())
                            }
                        }}
                        placeholder="Tìm theo Tên nhân vật, ID nhân vật hoặc Tên tài khoản..."
                        className="pl-8"
                    />
                </div>
                <Button
                    type="button"
                    onClick={() => {
                        setPage(1)
                        setQ(searchInput.trim())
                    }}
                >
                    Tìm kiếm
                </Button>
            </div>

            <div className="rounded-lg border bg-card">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-20">ID</TableHead>
                            <TableHead>Nhân vật / Tài khoản</TableHead>
                            <TableHead className="w-28">Trạng thái</TableHead>
                            <TableHead className="w-32">Cấp / Bậc nghề</TableHead>
                            <TableHead className="w-48">Vàng / Bạc</TableHead>
                            <TableHead className="w-20">GM</TableHead>
                            <TableHead className="w-44 text-right">Thao tác</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell
                                    colSpan={7}
                                    className="py-8 text-center text-muted-foreground"
                                >
                                    Đang tải danh sách nhân vật...
                                </TableCell>
                            </TableRow>
                        ) : characters.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={7}
                                    className="py-8 text-center text-muted-foreground"
                                >
                                    Không tìm thấy nhân vật nào
                                </TableCell>
                            </TableRow>
                        ) : (
                            characters.map(c => (
                                <TableRow key={c.id}>
                                    <TableCell className="font-mono text-xs">
                                        #{c.id}
                                    </TableCell>
                                    <TableCell>
                                        <div className="font-medium">{c.name}</div>
                                        <div className="text-xs text-muted-foreground">
                                            TK: {c.username || "—"} ·{" "}
                                            {CLASS_LABELS[c.class_id] ||
                                                `Phái ${c.class_id}`}
                                        </div>
                                    </TableCell>
                                    <TableCell>
                                        {c.online ? (
                                            <Badge className="bg-emerald-600">
                                                Online (K{c.channelId ?? 1})
                                            </Badge>
                                        ) : (
                                            <Badge variant="secondary">
                                                Offline
                                            </Badge>
                                        )}
                                    </TableCell>
                                    <TableCell className="text-xs">
                                        Lv.{c.progression?.level ?? 1} · Bậc{" "}
                                        {c.progression?.class_rank ?? 0}
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        {Number(
                                            c.wallet?.gold ?? 0
                                        ).toLocaleString("vi-VN")}{" "}
                                        Vàng /{" "}
                                        {Number(
                                            c.wallet?.money ?? 0
                                        ).toLocaleString("vi-VN")}{" "}
                                        Bạc
                                    </TableCell>
                                    <TableCell>
                                        <Badge variant="outline">
                                            GM {c.gm_level}
                                        </Badge>
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-1.5">
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="outline"
                                                onClick={() => openEdit(c)}
                                            >
                                                <Pencil className="h-3.5 w-3.5" />
                                                Sửa
                                            </Button>
                                            <Button
                                                type="button"
                                                size="sm"
                                                onClick={() => {
                                                    setGrantChar(c)
                                                    setGrantTargetId("")
                                                    setGrantTargetName("")
                                                }}
                                            >
                                                <Gift className="h-3.5 w-3.5" />
                                                Gửi nhanh
                                            </Button>
                                        </div>
                                    </TableCell>
                                </TableRow>
                            ))
                        )}
                    </TableBody>
                </Table>
                <div className="border-t px-4 pb-3">
                    <PaginationBar
                        page={page}
                        pageSize={pageSize}
                        total={total}
                        onPageChange={setPage}
                    />
                </div>
            </div>

            <Dialog
                open={Boolean(editing)}
                onOpenChange={open => {
                    if (!open) setEditing(null)
                }}
            >
                <DialogContent className="max-h-[90vh] max-w-3xl overflow-y-auto">
                    <DialogHeader>
                        <DialogTitle>
                            Chỉnh sửa Nhân vật #{editing?.id} — {editing?.name}
                        </DialogTitle>
                    </DialogHeader>

                    <div className="space-y-4">
                        <div className="grid grid-cols-2 gap-3 rounded-md border p-3 sm:grid-cols-3">
                            <div className="col-span-full text-xs font-semibold uppercase text-muted-foreground">
                                Tiến độ & Chức vụ GM
                            </div>
                            {[
                                ["level", "Cấp độ (level)"],
                                ["experience", "Kinh nghiệm (exp)"],
                                ["class_rank", "Bậc nghề (cl / class_rank)"],
                                ["rebirth_level", "Chuyển sinh (rebirth)"],
                                ["soul_level", "Cấp linh hồn (soul)"],
                                ["gm_level", "Chức vụ GM (gm_level)"],
                            ].map(([field, label]) => (
                                <div key={field} className="space-y-1">
                                    <Label className="text-xs">{label}</Label>
                                    <Input
                                        type="number"
                                        value={form[field] ?? "0"}
                                        onChange={e =>
                                            setField(field, e.target.value)
                                        }
                                    />
                                </div>
                            ))}
                        </div>

                        <div className="grid grid-cols-2 gap-3 rounded-md border p-3 sm:grid-cols-3">
                            <div className="col-span-full text-xs font-semibold uppercase text-muted-foreground">
                                Ví tiền (character_wallet)
                            </div>
                            {[
                                ["gold", "Vàng (gold)"],
                                ["gold_bind", "Vàng khóa (gold_bind)"],
                                ["money", "Bạc (money)"],
                                ["money_bind", "Bạc khóa (money_bind)"],
                                ["honor", "Danh vọng (honor)"],
                            ].map(([field, label]) => (
                                <div key={field} className="space-y-1">
                                    <Label className="text-xs">{label}</Label>
                                    <Input
                                        type="number"
                                        value={form[field] ?? "0"}
                                        onChange={e =>
                                            setField(field, e.target.value)
                                        }
                                    />
                                </div>
                            ))}
                        </div>

                        <div className="grid grid-cols-2 gap-3 rounded-md border p-3 sm:grid-cols-4">
                            <div className="col-span-full text-xs font-semibold uppercase text-muted-foreground">
                                Tiềm năng & Sinh lực (character_attributes)
                            </div>
                            {[
                                ["attr_points", "Điểm tiềm năng"],
                                ["current_hp", "HP hiện tại"],
                                ["current_mp", "MP hiện tại"],
                                ["current_sp", "SP hiện tại"],
                            ].map(([field, label]) => (
                                <div key={field} className="space-y-1">
                                    <Label className="text-xs">{label}</Label>
                                    <Input
                                        type="number"
                                        value={form[field] ?? "0"}
                                        onChange={e =>
                                            setField(field, e.target.value)
                                        }
                                    />
                                </div>
                            ))}
                        </div>

                        <div className="grid grid-cols-2 gap-3 rounded-md border p-3 sm:grid-cols-3">
                            <div className="col-span-full text-xs font-semibold uppercase text-muted-foreground">
                                Thể lực / Hoạt lực (character_resources)
                            </div>
                            {[
                                ["move_points", "Thể lực (move_points)"],
                                ["max_move_points", "Thể lực tối đa"],
                                ["activity_points", "Hoạt lực (activity_points)"],
                                ["max_activity_points", "Hoạt lực tối đa"],
                                ["vigor", "Tinh lực (vigor)"],
                                ["max_vigor", "Tinh lực tối đa"],
                            ].map(([field, label]) => (
                                <div key={field} className="space-y-1">
                                    <Label className="text-xs">{label}</Label>
                                    <Input
                                        type="number"
                                        value={form[field] ?? "0"}
                                        onChange={e =>
                                            setField(field, e.target.value)
                                        }
                                    />
                                </div>
                            ))}
                        </div>
                    </div>

                    <DialogFooter>
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => setEditing(null)}
                        >
                            Hủy
                        </Button>
                        <Button
                            type="button"
                            disabled={saving}
                            onClick={() => void handleSaveCharacter()}
                        >
                            {saving ? "Đang lưu..." : "Lưu chỉ số nhân vật"}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <Dialog
                open={Boolean(grantChar)}
                onOpenChange={open => {
                    if (!open) setGrantChar(null)
                }}
            >
                <DialogContent className="max-w-lg">
                    <DialogHeader>
                        <DialogTitle>
                            Gửi nhanh Vật phẩm / Pet / Danh hiệu cho{" "}
                            {grantChar?.name}
                        </DialogTitle>
                    </DialogHeader>

                    <Tabs
                        value={grantType}
                        onValueChange={v => {
                            setGrantType(v as "item" | "pet" | "title")
                            setGrantTargetId("")
                            setGrantTargetName("")
                        }}
                    >
                        <TabsList className="grid w-full grid-cols-3">
                            <TabsTrigger value="item">Vật phẩm</TabsTrigger>
                            <TabsTrigger value="pet">Pet</TabsTrigger>
                            <TabsTrigger value="title">Danh hiệu</TabsTrigger>
                        </TabsList>

                        <TabsContent value="item" className="space-y-3 pt-2">
                            <div className="space-y-1">
                                <Label>Bảng nguồn</Label>
                                <Select
                                    value={grantItemTable}
                                    onValueChange={v =>
                                        setGrantItemTable(v as "29" | "19")
                                    }
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        <SelectItem value="29">
                                            Vật phẩm thường (29)
                                        </SelectItem>
                                        <SelectItem value="19">
                                            Trang bị (19)
                                        </SelectItem>
                                    </SelectContent>
                                </Select>
                            </div>
                            <div className="space-y-1">
                                <Label>Tìm vật phẩm / trang bị</Label>
                                <EntityCombobox
                                    selectedLabel={
                                        grantTargetId
                                            ? `#${grantTargetId} — ${grantTargetName}`
                                            : undefined
                                    }
                                    onSearch={searchGrantItems}
                                    onSelect={opt => {
                                        setGrantTargetId(String(opt.id))
                                        setGrantTargetName(opt.label)
                                    }}
                                />
                            </div>
                            <div className="grid grid-cols-2 gap-3">
                                <div className="space-y-1">
                                    <Label>Số lượng</Label>
                                    <Input
                                        type="number"
                                        value={grantCount}
                                        onChange={e =>
                                            setGrantCount(e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Phẩm chất / Màu</Label>
                                    <Select
                                        value={grantColor}
                                        onValueChange={setGrantColor}
                                    >
                                        <SelectTrigger>
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            {Object.entries(
                                                COLOR_QUALITY_LABELS
                                            ).map(([k, label]) => (
                                                <SelectItem key={k} value={k}>
                                                    {label}
                                                </SelectItem>
                                            ))}
                                        </SelectContent>
                                    </Select>
                                </div>
                            </div>
                            <div className="flex items-center justify-between rounded-md border p-2.5">
                                <Label>Khóa (Binded)</Label>
                                <Switch
                                    checked={grantBinded}
                                    onCheckedChange={setGrantBinded}
                                />
                            </div>
                        </TabsContent>

                        <TabsContent value="pet" className="space-y-3 pt-2">
                            <div className="space-y-1">
                                <Label>Tìm Pet (Creature)</Label>
                                <EntityCombobox
                                    selectedLabel={
                                        grantTargetId
                                            ? `#${grantTargetId} — ${grantTargetName}`
                                            : undefined
                                    }
                                    onSearch={searchGrantPets}
                                    onSelect={opt => {
                                        setGrantTargetId(String(opt.id))
                                        setGrantTargetName(opt.label)
                                    }}
                                />
                            </div>
                            <div className="grid grid-cols-2 gap-3">
                                <div className="space-y-1">
                                    <Label>Số lượng (1–10)</Label>
                                    <Input
                                        type="number"
                                        value={grantCount}
                                        onChange={e =>
                                            setGrantCount(e.target.value)
                                        }
                                    />
                                </div>
                                <div className="space-y-1">
                                    <Label>Tăng trưởng (0 = mặc định)</Label>
                                    <Input
                                        type="number"
                                        step="0.1"
                                        value={grantQuality}
                                        onChange={e =>
                                            setGrantQuality(e.target.value)
                                        }
                                    />
                                </div>
                            </div>
                        </TabsContent>

                        <TabsContent value="title" className="space-y-3 pt-2">
                            <div className="space-y-1">
                                <Label>Tìm Danh hiệu</Label>
                                <EntityCombobox
                                    selectedLabel={
                                        grantTargetId
                                            ? `#${grantTargetId} — ${grantTargetName}`
                                            : undefined
                                    }
                                    onSearch={searchGrantTitles}
                                    onSelect={opt => {
                                        setGrantTargetId(String(opt.id))
                                        setGrantTargetName(opt.label)
                                    }}
                                />
                            </div>
                        </TabsContent>
                    </Tabs>

                    <DialogFooter>
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => setGrantChar(null)}
                        >
                            Hủy
                        </Button>
                        <Button
                            type="button"
                            disabled={granting}
                            onClick={() => void handleQuickGrant()}
                        >
                            {granting ? "Đang gửi..." : "Gửi ngay"}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    )
}
