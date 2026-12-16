"use client"

import { useCallback, useEffect, useState } from "react"
import { Pencil, Plus, Search, Trash2 } from "lucide-react"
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

import { EntityCombobox, type ComboboxOption } from "../_components/entity-combobox"
import { PaginationBar } from "../_components/pagination-bar"
import { ELEMENT_LABELS } from "../_lib/constants"
import type { CreatureRecord, CreatureSkillRecord } from "../_lib/types"

type CreaturesTabProps = {
    onOverrideUpdated: () => void
}

export function CreaturesTab({ onOverrideUpdated }: CreaturesTabProps) {
    const [q, setQ] = useState("")
    const [searchInput, setSearchInput] = useState("")
    const [element, setElement] = useState("-1")
    const [page, setPage] = useState(1)
    const [pageSize] = useState(20)
    const [loading, setLoading] = useState(false)
    const [creatures, setCreatures] = useState<CreatureRecord[]>([])
    const [total, setTotal] = useState(0)

    const [editing, setEditing] = useState<CreatureRecord | null>(null)
    const [form, setForm] = useState<Record<string, string>>({})
    const [creatureSkills, setCreatureSkills] = useState<CreatureSkillRecord[]>([])
    const [newSkillId, setNewSkillId] = useState("")
    const [newSkillName, setNewSkillName] = useState("")
    const [newSkillPos, setNewSkillPos] = useState("")
    const [saving, setSaving] = useState(false)

    const loadCreatures = useCallback(async () => {
        setLoading(true)
        try {
            const params = new URLSearchParams({
                page: String(page),
                pageSize: String(pageSize),
                element,
            })
            if (q) params.set("q", q)
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorCreatures}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải danh sách Pet")
            }
            setCreatures((data.items || []) as CreatureRecord[])
            setTotal(data.total || 0)
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi tải Pet")
        } finally {
            setLoading(false)
        }
    }, [page, pageSize, element, q])

    useEffect(() => {
        void loadCreatures()
    }, [loadCreatures])

    const loadCreatureSkills = useCallback(async (cid: number) => {
        const res = await fetch(
            buildDashboardAPIPath(
                `${DASHBOARD_API_ENDPOINTS.gameEditorCreatures}?creatureId=${cid}`
            ),
            { cache: "no-store" }
        )
        const data = await res.json()
        if (res.ok && data.ok) {
            setCreatureSkills((data.skills || []) as CreatureSkillRecord[])
        }
    }, [])

    const openEdit = (row: CreatureRecord) => {
        setEditing(row)
        setNewSkillId("")
        setNewSkillName("")
        setNewSkillPos("")
        const next: Record<string, string> = {}
        for (const [k, v] of Object.entries(row)) {
            next[k] = v === null || v === undefined ? "" : String(v)
        }
        setForm(next)
        void loadCreatureSkills(row.id)
    }

    const searchSkills = useCallback(
        async (query: string): Promise<ComboboxOption[]> => {
            const params = new URLSearchParams({
                page: "1",
                pageSize: "20",
                scope: "all",
            })
            if (query) params.set("q", query)
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorSkills}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) return []
            return ((data.items || []) as Array<{
                id: number
                name: string | null
                level: number
            }>).map(s => ({
                id: s.id,
                label: s.name || `Skill #${s.id}`,
                sublabel: `Lv.${s.level}`,
            }))
        },
        []
    )

    const handleSaveCreature = async () => {
        if (!editing) return
        setSaving(true)
        try {
            const numericFields = [
                "element",
                "color_code",
                "q_level",
                "grow_base",
                "use_lv",
                "life",
                "catchable",
                "is_bind",
                "att_stamina",
                "att_strength",
                "att_agility",
                "att_intelligence",
                "att_energy",
                "att_luck",
                "apt_stamina",
                "apt_strength",
                "apt_agility",
                "apt_intelligence",
                "apt_energy",
                "prop_hit",
                "prop_dodge",
                "prop_critical",
                "prop_speed",
            ]
            const payload: Record<string, unknown> = {
                id: editing.id,
                name: form.name ?? "",
                msg: form.msg ?? "",
                skill: form.skill ?? "",
            }
            for (const f of numericFields) {
                payload[f] = Number(form[f] || 0)
            }

            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorCreatures),
                {
                    method: "PATCH",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify(payload),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể lưu thông số Pet")
            }
            toast.success(data.message || "Đã cập nhật Pet")
            onOverrideUpdated()
            void loadCreatures()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi lưu Pet")
        } finally {
            setSaving(false)
        }
    }

    const handleAddCreatureSkill = async () => {
        if (!editing) return
        const sid = Number(newSkillId || 0)
        if (sid <= 0) {
            toast.error("Vui lòng chọn hoặc nhập ID kỹ năng hợp lệ")
            return
        }
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorCreatures),
                {
                    method: "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                        cid: editing.id,
                        sid,
                        position: newSkillPos ? Number(newSkillPos) : null,
                    }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể gắn kỹ năng")
            }
            toast.success(data.message || "Đã gắn kỹ năng cho Pet")
            setNewSkillId("")
            setNewSkillName("")
            setNewSkillPos("")
            onOverrideUpdated()
            void loadCreatureSkills(editing.id)
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi gắn kỹ năng")
        }
    }

    const handleDeleteCreatureSkill = async (id: number) => {
        if (!editing) return
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorCreatures),
                {
                    method: "DELETE",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ id }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể xóa kỹ năng")
            }
            toast.success(data.message || "Đã xóa kỹ năng Pet")
            onOverrideUpdated()
            void loadCreatureSkills(editing.id)
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi xóa kỹ năng")
        }
    }

    const setField = (k: string, v: string) =>
        setForm(prev => ({ ...prev, [k]: v }))

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center gap-2 rounded-lg border bg-card p-4">
                <div className="relative min-w-[240px] flex-1">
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
                        placeholder="Tìm theo ID hoặc Tên Pet / Sinh vật..."
                        className="pl-8"
                    />
                </div>
                <Select
                    value={element}
                    onValueChange={v => {
                        setElement(v)
                        setPage(1)
                    }}
                >
                    <SelectTrigger className="w-40">
                        <SelectValue placeholder="Hệ nguyên tố" />
                    </SelectTrigger>
                    <SelectContent>
                        <SelectItem value="-1">Tất cả hệ</SelectItem>
                        {Object.entries(ELEMENT_LABELS).map(([k, label]) => (
                            <SelectItem key={k} value={k}>
                                {label}
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>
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
                            <TableHead>Tên Pet / Sinh vật</TableHead>
                            <TableHead className="w-28">Hệ</TableHead>
                            <TableHead className="w-28">Tăng trưởng</TableHead>
                            <TableHead className="w-64">
                                Chỉ số gốc (Thể / Lực / Mẫn / Trí / Tinh)
                            </TableHead>
                            <TableHead className="w-20 text-right">Thao tác</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell
                                    colSpan={6}
                                    className="py-8 text-center text-muted-foreground"
                                >
                                    Đang tải dữ liệu Pet...
                                </TableCell>
                            </TableRow>
                        ) : creatures.length === 0 ? (
                            <TableRow>
                                <TableCell
                                    colSpan={6}
                                    className="py-8 text-center text-muted-foreground"
                                >
                                    Không tìm thấy Pet / Sinh vật nào
                                </TableCell>
                            </TableRow>
                        ) : (
                            creatures.map(c => (
                                <TableRow key={c.id}>
                                    <TableCell className="font-mono text-xs">
                                        #{c.id}
                                    </TableCell>
                                    <TableCell>
                                        <div className="font-medium">
                                            {c.name || "(Chưa đặt tên)"}
                                        </div>
                                        <div className="text-xs text-muted-foreground">
                                            Cấp YC: {c.use_lv} · Phẩm chất:{" "}
                                            {c.q_level}
                                        </div>
                                    </TableCell>
                                    <TableCell>
                                        <Badge variant="outline">
                                            {ELEMENT_LABELS[c.element] ||
                                                `Hệ ${c.element}`}
                                        </Badge>
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        {c.grow_base}
                                    </TableCell>
                                    <TableCell className="font-mono text-xs">
                                        {c.att_stamina} / {c.att_strength} /{" "}
                                        {c.att_agility} / {c.att_intelligence} /{" "}
                                        {c.att_energy}
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <Button
                                            type="button"
                                            size="sm"
                                            variant="outline"
                                            onClick={() => openEdit(c)}
                                        >
                                            <Pencil className="h-3.5 w-3.5" />
                                            Sửa
                                        </Button>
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
                <DialogContent className="max-h-[90vh] max-w-4xl overflow-y-auto">
                    <DialogHeader>
                        <DialogTitle>
                            Chỉnh sửa Pet & Kỹ năng #{editing?.id} —{" "}
                            {editing?.name}
                        </DialogTitle>
                    </DialogHeader>

                    <div className="space-y-5">
                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-4">
                            <div className="space-y-1 sm:col-span-2">
                                <Label>Tên Pet</Label>
                                <Input
                                    value={form.name ?? ""}
                                    onChange={e =>
                                        setField("name", e.target.value)
                                    }
                                />
                            </div>
                            <div className="space-y-1">
                                <Label>Hệ nguyên tố</Label>
                                <Select
                                    value={form.element ?? "0"}
                                    onValueChange={v => setField("element", v)}
                                >
                                    <SelectTrigger>
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {Object.entries(ELEMENT_LABELS).map(
                                            ([k, label]) => (
                                                <SelectItem key={k} value={k}>
                                                    {label}
                                                </SelectItem>
                                            )
                                        )}
                                    </SelectContent>
                                </Select>
                            </div>
                            <div className="space-y-1">
                                <Label>Tăng trưởng gốc (grow_base)</Label>
                                <Input
                                    type="number"
                                    step="0.01"
                                    value={form.grow_base ?? "1"}
                                    onChange={e =>
                                        setField("grow_base", e.target.value)
                                    }
                                />
                            </div>
                            <div className="space-y-1">
                                <Label>Phẩm chất (q_level)</Label>
                                <Input
                                    type="number"
                                    value={form.q_level ?? "0"}
                                    onChange={e =>
                                        setField("q_level", e.target.value)
                                    }
                                />
                            </div>
                            <div className="space-y-1">
                                <Label>Mã màu (color_code)</Label>
                                <Input
                                    type="number"
                                    value={form.color_code ?? "0"}
                                    onChange={e =>
                                        setField("color_code", e.target.value)
                                    }
                                />
                            </div>
                            <div className="space-y-1">
                                <Label>Cấp sử dụng (use_lv)</Label>
                                <Input
                                    type="number"
                                    value={form.use_lv ?? "1"}
                                    onChange={e =>
                                        setField("use_lv", e.target.value)
                                    }
                                />
                            </div>
                            <div className="space-y-1">
                                <Label>Thọ mệnh (life)</Label>
                                <Input
                                    type="number"
                                    value={form.life ?? "1000"}
                                    onChange={e =>
                                        setField("life", e.target.value)
                                    }
                                />
                            </div>
                            <div className="space-y-1 sm:col-span-4">
                                <Label>Mô tả (msg)</Label>
                                <Textarea
                                    rows={2}
                                    value={form.msg ?? ""}
                                    onChange={e =>
                                        setField("msg", e.target.value)
                                    }
                                />
                            </div>
                        </div>

                        <div className="grid grid-cols-2 gap-3 rounded-md border p-3 sm:grid-cols-6">
                            <div className="col-span-full text-xs font-semibold uppercase text-muted-foreground">
                                Chỉ số gốc (Base Attributes)
                            </div>
                            {[
                                ["att_stamina", "Thể lực (sta)"],
                                ["att_strength", "Sức mạnh (ste)"],
                                ["att_agility", "Nhanh nhẹn (agi)"],
                                ["att_intelligence", "Trí lực (inte)"],
                                ["att_energy", "Tinh thần (ener)"],
                                ["att_luck", "May mắn (luck)"],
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

                        <div className="grid grid-cols-2 gap-3 rounded-md border p-3 sm:grid-cols-5">
                            <div className="col-span-full text-xs font-semibold uppercase text-muted-foreground">
                                Tư chất gốc (Aptitudes)
                            </div>
                            {[
                                ["apt_stamina", "TC Thể lực"],
                                ["apt_strength", "TC Sức mạnh"],
                                ["apt_agility", "TC Nhanh nhẹn"],
                                ["apt_intelligence", "TC Trí lực"],
                                ["apt_energy", "TC Tinh thần"],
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

                        <div className="flex justify-end">
                            <Button
                                type="button"
                                disabled={saving}
                                onClick={() => void handleSaveCreature()}
                            >
                                {saving ? "Đang lưu..." : "Lưu chỉ số Pet"}
                            </Button>
                        </div>

                        <div className="space-y-3 rounded-md border p-3">
                            <div className="text-sm font-semibold">
                                Danh sách kỹ năng gắn liền (data_tbl_creature_skill)
                            </div>

                            <div className="flex flex-wrap items-end gap-2">
                                <div className="min-w-[240px] flex-1 space-y-1">
                                    <Label className="text-xs">
                                        Tìm kỹ năng để gắn
                                    </Label>
                                    <EntityCombobox
                                        placeholder="Gõ ID hoặc Tên kỹ năng..."
                                        selectedLabel={
                                            newSkillId
                                                ? `#${newSkillId} — ${newSkillName}`
                                                : undefined
                                        }
                                        onSearch={searchSkills}
                                        onSelect={opt => {
                                            setNewSkillId(String(opt.id))
                                            setNewSkillName(opt.label)
                                        }}
                                    />
                                </div>
                                <div className="w-24 space-y-1">
                                    <Label className="text-xs">Vị trí (pos)</Label>
                                    <Input
                                        type="number"
                                        value={newSkillPos}
                                        onChange={e =>
                                            setNewSkillPos(e.target.value)
                                        }
                                        placeholder="Tùy chọn"
                                    />
                                </div>
                                <Button
                                    type="button"
                                    size="sm"
                                    onClick={() => void handleAddCreatureSkill()}
                                >
                                    <Plus className="h-4 w-4" />
                                    Gắn kỹ năng
                                </Button>
                            </div>

                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead className="w-20">Row ID</TableHead>
                                        <TableHead className="w-20">Skill ID</TableHead>
                                        <TableHead>Tên kỹ năng</TableHead>
                                        <TableHead className="w-20">Vị trí</TableHead>
                                        <TableHead className="w-20 text-right">
                                            Xóa
                                        </TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {creatureSkills.length === 0 ? (
                                        <TableRow>
                                            <TableCell
                                                colSpan={5}
                                                className="py-4 text-center text-xs text-muted-foreground"
                                            >
                                                Pet này chưa có dòng nào trong data_tbl_creature_skill
                                            </TableCell>
                                        </TableRow>
                                    ) : (
                                        creatureSkills.map(cs => (
                                            <TableRow key={cs.id}>
                                                <TableCell className="font-mono text-xs">
                                                    #{cs.id}
                                                </TableCell>
                                                <TableCell className="font-mono text-xs">
                                                    {cs.sid}
                                                </TableCell>
                                                <TableCell>
                                                    <div className="text-sm font-medium">
                                                        {cs.skillName}
                                                    </div>
                                                    <div className="line-clamp-1 text-xs text-muted-foreground">
                                                        {cs.skillDescription}
                                                    </div>
                                                </TableCell>
                                                <TableCell className="font-mono text-xs">
                                                    {cs.position ?? "—"}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    <Button
                                                        type="button"
                                                        size="sm"
                                                        variant="destructive"
                                                        onClick={() =>
                                                            void handleDeleteCreatureSkill(
                                                                cs.id
                                                            )
                                                        }
                                                    >
                                                        <Trash2 className="h-3.5 w-3.5" />
                                                    </Button>
                                                </TableCell>
                                            </TableRow>
                                        ))
                                    )}
                                </TableBody>
                            </Table>
                        </div>
                    </div>

                    <DialogFooter>
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => setEditing(null)}
                        >
                            Đóng
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    )
}
