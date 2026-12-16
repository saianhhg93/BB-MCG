"use client"

import { useCallback, useEffect, useState } from "react"
import { Pencil, Plus, Search, Trash2 } from "lucide-react"
import { toast } from "sonner"

import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from "@/components/ui/alert-dialog"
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
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import { Textarea } from "@/components/ui/textarea"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import {
    AssetMediaPicker,
    ItemIconThumb,
} from "../_components/asset-media-picker"
import { ClassPicker } from "../_components/class-picker"
import { EffectSelector } from "../_components/effect-selector"
import { EntityCombobox, type ComboboxOption } from "../_components/entity-combobox"
import { PaginationBar } from "../_components/pagination-bar"
import type { SkillRecord } from "../_lib/types"

type SkillsTabProps = {
    onOverrideUpdated: () => void
}

export function SkillsTab({ onOverrideUpdated }: SkillsTabProps) {
    const [q, setQ] = useState("")
    const [searchInput, setSearchInput] = useState("")
    const [scope, setScope] = useState<"all" | "player" | "pet">("all")
    const [page, setPage] = useState(1)
    const [pageSize] = useState(20)
    const [loading, setLoading] = useState(false)
    const [skills, setSkills] = useState<SkillRecord[]>([])
    const [total, setTotal] = useState(0)

    const [dialogOpen, setDialogOpen] = useState(false)
    const [editing, setEditing] = useState<SkillRecord | null>(null)
    const [form, setForm] = useState<Record<string, string>>({})
    const [selectedBuffName, setSelectedBuffName] = useState("")
    const [selectedBuffIcon, setSelectedBuffIcon] = useState(0)
    const [saving, setSaving] = useState(false)

    const [deleteTarget, setDeleteTarget] = useState<SkillRecord | null>(null)
    const [deleting, setDeleting] = useState(false)

    const loadSkills = useCallback(async () => {
        setLoading(true)
        try {
            const params = new URLSearchParams({
                page: String(page),
                pageSize: String(pageSize),
                scope,
            })
            if (q) params.set("q", q)
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorSkills}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải danh sách kỹ năng")
            }
            setSkills((data.items || []) as SkillRecord[])
            setTotal(data.total || 0)
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi tải kỹ năng")
        } finally {
            setLoading(false)
        }
    }, [page, pageSize, scope, q])

    useEffect(() => {
        void loadSkills()
    }, [loadSkills])

    const searchBuffs = useCallback(
        async (query: string): Promise<ComboboxOption[]> => {
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorSkills}?buffSearch=${encodeURIComponent(query)}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) return []
            return ((data.buffs || []) as Array<{
                id: number
                name: string | null
                description: string | null
            }>).map(b => ({
                id: b.id,
                label: b.name || `Buff #${b.id}`,
                sublabel: b.description ? b.description.slice(0, 32) : undefined,
            }))
        },
        []
    )

    const openCreate = () => {
        setEditing(null)
        setSelectedBuffName("")
        setSelectedBuffIcon(0)
        setForm({
            id: "",
            name: "",
            description: "",
            info: "",
            type: "1",
            kind: "1",
            level: "1",
            use_mp: "20",
            use_sp: "0",
            use_hp: "0",
            exp_skill: "50",
            dex_skill: "1.2",
            attack_num: "1",
            multi_attack: "0",
            area_attack: "-1",
            target_type: "4",
            target_num: "1",
            buff_id: "0",
            buff_rate: "0",
            buff_round: "0",
            req_level: "1",
            req_class: "",
            icon_code: "0",
            front_eff_id: "0",
            attack_eff_id: "0",
            skill_eff_id: "0",
            bullet_id: "0",
        })
        setDialogOpen(true)
    }

    const openEdit = (row: SkillRecord) => {
        setEditing(row)
        setSelectedBuffName(row.buff_name || "")
        setSelectedBuffIcon(row.buff_icon_code || 0)
        setForm({
            name: row.name || "",
            description: row.description || "",
            info: row.info || "",
            type: String(row.type ?? 1),
            kind: String(row.kind ?? 1),
            level: String(row.level ?? 1),
            use_mp: String(row.use_mp ?? 0),
            use_sp: String(row.use_sp ?? 0),
            use_hp: String(row.use_hp ?? 0),
            exp_skill: String(row.exp_skill ?? 0),
            dex_skill: String(row.dex_skill ?? 0),
            attack_num: String(row.attack_num ?? 1),
            multi_attack: String(row.multi_attack ?? 0),
            area_attack: String(row.area_attack ?? -1),
            target_type: String(row.target_type ?? 0),
            target_num: String(row.target_num ?? 1),
            buff_id: String(row.buff_id ?? 0),
            buff_rate: String(row.buff_rate ?? 0),
            buff_round: String(row.buff_round ?? 0),
            req_level: String(row.req_level ?? 0),
            req_class: row.req_class || "",
            icon_code: String(row.icon_code ?? 0),
            front_eff_id: String(row.front_eff_id ?? 0),
            attack_eff_id: String(row.attack_eff_id ?? 0),
            skill_eff_id: String(row.skill_eff_id ?? 0),
            bullet_id: String(row.bullet_id ?? 0),
        })
        setDialogOpen(true)
    }

    const handleSave = async () => {
        setSaving(true)
        try {
            const payload: Record<string, unknown> = {
                name: form.name,
                description: form.description,
                info: form.info,
                req_class: form.req_class,
                type: Number(form.type || 1),
                kind: Number(form.kind || 1),
                level: Number(form.level || 1),
                use_mp: Number(form.use_mp || 0),
                use_sp: Number(form.use_sp || 0),
                use_hp: Number(form.use_hp || 0),
                exp_skill: Number(form.exp_skill || 0),
                dex_skill: Number(form.dex_skill || 0),
                attack_num: Number(form.attack_num || 1),
                multi_attack: Number(form.multi_attack || 0),
                area_attack: Number(form.area_attack ?? -1),
                target_type: Number(form.target_type || 0),
                target_num: Number(form.target_num || 1),
                buff_id: Number(form.buff_id || 0),
                buff_rate: Number(form.buff_rate || 0),
                buff_round: Number(form.buff_round || 0),
                req_level: Number(form.req_level || 0),
                icon_code: Number(form.icon_code || 0),
                front_eff_id: Number(form.front_eff_id || 0),
                attack_eff_id: Number(form.attack_eff_id || 0),
                skill_eff_id: Number(form.skill_eff_id || 0),
                bullet_id: Number(form.bullet_id || 0),
            }

            if (editing) {
                payload.id = editing.id
            } else if (form.id && Number(form.id) > 0) {
                payload.id = Number(form.id)
            }

            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorSkills),
                {
                    method: editing ? "PATCH" : "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify(payload),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu kỹ năng")
            }
            toast.success(data.message || "Đã lưu kỹ năng")
            setDialogOpen(false)
            setEditing(null)
            onOverrideUpdated()
            void loadSkills()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu kỹ năng")
        } finally {
            setSaving(false)
        }
    }

    const handleDelete = async () => {
        if (!deleteTarget) return
        setDeleting(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorSkills),
                {
                    method: "DELETE",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ id: deleteTarget.id }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể xóa kỹ năng")
            }
            toast.success(data.message || "Đã xóa và lưu vào Backup")
            setDeleteTarget(null)
            onOverrideUpdated()
            void loadSkills()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi xóa kỹ năng")
        } finally {
            setDeleting(false)
        }
    }

    const setField = (k: string, v: string) =>
        setForm(prev => ({ ...prev, [k]: v }))

    return (
        <div className="space-y-4">
            <div className="flex flex-col gap-3 rounded-lg border bg-card p-4">
                <div className="flex flex-wrap items-center gap-2">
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
                            placeholder="Tìm theo ID hoặc Tên kỹ năng..."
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
                    <Button type="button" variant="secondary" onClick={openCreate}>
                        <Plus className="h-4 w-4" />
                        Thêm kỹ năng mới
                    </Button>
                </div>

                <div className="flex flex-wrap gap-1.5">
                    {[
                        { value: "all", label: "Tất cả kỹ năng" },
                        { value: "player", label: "Kỹ năng Nhân vật (< 2000)" },
                        { value: "pet", label: "Kỹ năng Pet (>= 2000)" },
                    ].map(opt => (
                        <Button
                            key={opt.value}
                            type="button"
                            size="sm"
                            variant={scope === opt.value ? "default" : "outline"}
                            onClick={() => {
                                setScope(opt.value as "all" | "player" | "pet")
                                setPage(1)
                            }}
                        >
                            {opt.label}
                        </Button>
                    ))}
                </div>
            </div>

            <div className="rounded-lg border bg-card">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="w-14">Icon</TableHead>
                            <TableHead className="w-20">ID</TableHead>
                            <TableHead>Tên & Mô tả</TableHead>
                            <TableHead className="w-28">MP / SP</TableHead>
                            <TableHead className="w-36">ST cơ bản / Hệ số</TableHead>
                            <TableHead className="w-40">Hiệu ứng (Buff)</TableHead>
                            <TableHead className="w-36 text-right">Thao tác</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell
                                    colSpan={7}
                                    className="py-8 text-center text-muted-foreground"
                                >
                                    Đang tải dữ liệu kỹ năng...
                                </TableCell>
                            </TableRow>
                        ) : skills.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={7}
                                    className="py-8 text-center text-muted-foreground"
                                >
                                    Không tìm thấy kỹ năng nào
                                </TableCell>
                            </TableRow>
                        ) : (
                            skills.map(s => (
                                <TableRow key={s.id}>
                                    <TableCell>
                                        <ItemIconThumb
                                            iconCode={s.icon_code}
                                            alt={s.name || String(s.id)}
                                            size={36}
                                        />
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        #{s.id}
                                    </TableCell>
                                    <TableCell>
                                        <div className="font-medium">
                                            {s.name || "(Chưa đặt tên)"}{" "}
                                            <span className="text-xs text-muted-foreground">
                                                Lv.{s.level}
                                            </span>
                                        </div>
                                        <div className="line-clamp-1 text-xs text-muted-foreground">
                                            {s.description || "—"}
                                        </div>
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        {s.use_mp} MP / {s.use_sp} SP
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        {s.exp_skill} / x{s.dex_skill}
                                    </TableCell>
                                    <TableCell className="text-xs">
                                        {s.buff_id > 0 ? (
                                            <Badge variant="outline">
                                                #{s.buff_id}{" "}
                                                {s.buff_name
                                                    ? `(${s.buff_name})`
                                                    : ""}{" "}
                                                · {s.buff_rate}%
                                            </Badge>
                                        ) : (
                                            "—"
                                        )}
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-1">
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="outline"
                                                onClick={() => openEdit(s)}
                                            >
                                                <Pencil className="h-3.5 w-3.5" />
                                                Sửa
                                            </Button>
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="destructive"
                                                onClick={() =>
                                                    setDeleteTarget(s)
                                                }
                                            >
                                                <Trash2 className="h-3.5 w-3.5" />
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
                open={dialogOpen}
                onOpenChange={open => {
                    setDialogOpen(open)
                    if (!open) setEditing(null)
                }}
            >
                <DialogContent className="max-h-[90vh] max-w-3xl overflow-y-auto">
                    <DialogHeader>
                        <DialogTitle>
                            {editing
                                ? `Chỉnh sửa Kỹ năng #${editing.id}`
                                : "Thêm mới Kỹ năng"}
                        </DialogTitle>
                    </DialogHeader>

                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                        {!editing ? (
                            <div className="space-y-1 sm:col-span-2">
                                <Label>ID kỹ năng (để trống = tự tăng)</Label>
                                <Input
                                    type="number"
                                    value={form.id ?? ""}
                                    onChange={e => setField("id", e.target.value)}
                                    placeholder="Tự động cấp max(id)+1"
                                />
                            </div>
                        ) : null}

                        <div className="sm:col-span-2">
                            <AssetMediaPicker
                                category="skill"
                                label="Icon kỹ năng (icon_code)"
                                value={form.icon_code ?? "0"}
                                onChange={val => setField("icon_code", val)}
                            />
                        </div>

                        <div className="space-y-1 sm:col-span-2">
                            <Label>Tên kỹ năng</Label>
                            <Input
                                value={form.name ?? ""}
                                onChange={e => setField("name", e.target.value)}
                            />
                        </div>
                        <div className="space-y-1 sm:col-span-2">
                            <Label>Mô tả</Label>
                            <Textarea
                                rows={3}
                                value={form.description ?? ""}
                                onChange={e =>
                                    setField("description", e.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Tiêu hao MP (use_mp)</Label>
                            <Input
                                type="number"
                                value={form.use_mp ?? "0"}
                                onChange={e => setField("use_mp", e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Tiêu hao SP (use_sp)</Label>
                            <Input
                                type="number"
                                value={form.use_sp ?? "0"}
                                onChange={e => setField("use_sp", e.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Sát thương cơ bản (exp_skill)</Label>
                            <Input
                                type="number"
                                value={form.exp_skill ?? "0"}
                                onChange={e =>
                                    setField("exp_skill", e.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Hệ số sát thương (dex_skill)</Label>
                            <Input
                                type="number"
                                step="0.01"
                                value={form.dex_skill ?? "0"}
                                onChange={e =>
                                    setField("dex_skill", e.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Số đòn đánh (attack_num)</Label>
                            <Input
                                type="number"
                                value={form.attack_num ?? "1"}
                                onChange={e =>
                                    setField("attack_num", e.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Số mục tiêu (target_num)</Label>
                            <Input
                                type="number"
                                value={form.target_num ?? "1"}
                                onChange={e =>
                                    setField("target_num", e.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Kiểu mục tiêu (target_type)</Label>
                            <Input
                                type="number"
                                value={form.target_type ?? "4"}
                                onChange={e =>
                                    setField("target_type", e.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Phạm vi vùng (area_attack)</Label>
                            <Input
                                type="number"
                                value={form.area_attack ?? "-1"}
                                onChange={e =>
                                    setField("area_attack", e.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1 sm:col-span-2">
                            <Label>Hiệu ứng trạng thái (buff_id)</Label>
                            <div className="flex items-center gap-2">
                                <ItemIconThumb
                                    iconCode={selectedBuffIcon}
                                    size={34}
                                />
                                <div className="flex-1">
                                    <EntityCombobox
                                        placeholder="Tìm Buff theo ID hoặc Tên..."
                                        selectedLabel={
                                            Number(form.buff_id || 0) > 0
                                                ? `#${form.buff_id} — ${selectedBuffName}`
                                                : "Không gắn Buff (0)"
                                        }
                                        onSearch={searchBuffs}
                                        onSelect={opt => {
                                            setField("buff_id", String(opt.id))
                                            setSelectedBuffName(opt.label)
                                        }}
                                    />
                                </div>
                            </div>
                            <Input
                                type="number"
                                value={form.buff_id ?? "0"}
                                onChange={e => setField("buff_id", e.target.value)}
                                className="mt-1"
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Tỷ lệ kích hoạt Buff % (buff_rate)</Label>
                            <Input
                                type="number"
                                value={form.buff_rate ?? "0"}
                                onChange={e =>
                                    setField("buff_rate", e.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label>Số lượt duy trì (buff_round)</Label>
                            <Input
                                type="number"
                                value={form.buff_round ?? "0"}
                                onChange={e =>
                                    setField("buff_round", e.target.value)
                                }
                            />
                        </div>

                        <div className="sm:col-span-2">
                            <ClassPicker
                                value={form.req_class ?? ""}
                                onChange={val => setField("req_class", val)}
                            />
                        </div>

                        <div className="grid grid-cols-1 gap-3 rounded-md border bg-muted/20 p-3 sm:col-span-2 sm:grid-cols-2">
                            <div className="col-span-full text-xs font-semibold uppercase text-muted-foreground">
                                Hiệu ứng chiến đấu (Visual Effects SWF)
                            </div>
                            <EffectSelector
                                label="Hiệu ứng xuất chiêu (front_eff_id)"
                                previewIconCode={Number(form.icon_code || 0)}
                                value={form.front_eff_id ?? "0"}
                                onChange={v => setField("front_eff_id", v)}
                            />
                            <EffectSelector
                                label="Hiệu ứng đánh trúng (attack_eff_id)"
                                previewIconCode={Number(form.icon_code || 0)}
                                value={form.attack_eff_id ?? "0"}
                                onChange={v => setField("attack_eff_id", v)}
                            />
                            <EffectSelector
                                label="Hiệu ứng toàn cảnh (skill_eff_id)"
                                previewIconCode={Number(form.icon_code || 0)}
                                value={form.skill_eff_id ?? "0"}
                                onChange={v => setField("skill_eff_id", v)}
                            />
                            <EffectSelector
                                label="Đạn bay (bullet_id)"
                                previewIconCode={Number(form.icon_code || 0)}
                                value={form.bullet_id ?? "0"}
                                onChange={v => setField("bullet_id", v)}
                            />
                        </div>
                    </div>

                    <DialogFooter>
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => setDialogOpen(false)}
                        >
                            Hủy
                        </Button>
                        <Button
                            type="button"
                            disabled={saving}
                            onClick={() => void handleSave()}
                        >
                            {saving
                                ? "Đang lưu..."
                                : editing
                                  ? "Lưu kỹ năng"
                                  : "Tạo mới"}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            <AlertDialog
                open={Boolean(deleteTarget)}
                onOpenChange={open => {
                    if (!open) setDeleteTarget(null)
                }}
            >
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>
                            Xác nhận xóa & đưa vào Backup?
                        </AlertDialogTitle>
                        <AlertDialogDescription>
                            Kỹ năng #{deleteTarget?.id} —{" "}
                            <strong>{deleteTarget?.name}</strong> sẽ bị xóa khỏi
                            bảng dữ liệu và được sao lưu tự động vào{" "}
                            <code>supabase/seeds/backups/</code>.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Hủy</AlertDialogCancel>
                        <AlertDialogAction
                            disabled={deleting}
                            onClick={e => {
                                e.preventDefault()
                                void handleDelete()
                            }}
                        >
                            {deleting ? "Đang xóa..." : "Xóa & Sao lưu"}
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </div>
    )
}
