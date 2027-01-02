"use client"

import { useMemo, useState } from "react"
import { Award, Plus, Search } from "lucide-react"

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
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import {
    filterMedalCatalog,
    formatMedalProp,
    MEDAL_QUALITY_LABELS,
    MEDAL_SLOT_NAMES,
    medalPropName,
    medalSlotName,
    medalTargetOfSid,
    type MedalCatalogItem,
    type MedalTarget,
} from "@/lib/medal-helpers"

function CatalogIcon({ iconCode, name }: { iconCode: number; name: string }) {
    const [failed, setFailed] = useState(false)
    if (iconCode > 0 && !failed) {
        return (
            <img
                src={`/api/icons/${iconCode}`}
                alt={name}
                width={24}
                height={24}
                className="h-6 w-6 shrink-0 rounded border bg-muted/40 object-contain"
                onError={() => setFailed(true)}
            />
        )
    }
    return (
        <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded border bg-muted/40 text-muted-foreground">
            <Award className="h-3.5 w-3.5" />
        </div>
    )
}

export function MedalAddSection({
    catalog,
    loading,
    submitting,
    onAdd,
}: {
    catalog: MedalCatalogItem[]
    loading: boolean
    submitting: boolean
    onAdd: (medal: MedalCatalogItem, count: number) => void
}) {
    const [query, setQuery] = useState("")
    const [target, setTarget] = useState<"all" | MedalTarget>("all")
    const [position, setPosition] = useState<string>("all")
    const [level, setLevel] = useState<string>("all")
    const [quality, setQuality] = useState<string>("all")
    const [propType, setPropType] = useState<string>("all")
    const [countRaw, setCountRaw] = useState<string>("1")

    const propOptions = useMemo(() => {
        const set = new Set<number>()
        for (const item of catalog) {
            if (item.propType > 0) set.add(item.propType)
        }
        return Array.from(set).sort((a, b) => a - b)
    }, [catalog])

    const filtered = useMemo(
        () =>
            filterMedalCatalog(catalog, {
                query,
                target,
                position: position === "all" ? "all" : Number(position),
                level: level === "all" ? "all" : Number(level),
                quality: quality === "all" ? "all" : Number(quality),
                propType: propType === "all" ? "all" : Number(propType),
            }),
        [catalog, query, target, position, level, quality, propType]
    )

    const parsedCount = Math.max(
        1,
        Math.min(999, Math.floor(Number(countRaw) || 1))
    )

    return (
        <Card>
            <CardHeader className="pb-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <CardTitle className="text-base">
                        Thêm Ấn Chương vào túi ({filtered.length}/{catalog.length})
                    </CardTitle>
                    <div className="flex items-center gap-2">
                        <Label htmlFor="medal-add-count" className="text-xs">
                            Số lượng (1–999)
                        </Label>
                        <Input
                            id="medal-add-count"
                            type="number"
                            min={1}
                            max={999}
                            value={countRaw}
                            onChange={e => setCountRaw(e.target.value)}
                            className="h-8 w-24 text-sm"
                        />
                    </div>
                </div>
            </CardHeader>
            <CardContent className="space-y-3">
                <div className="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-6">
                    <div className="relative sm:col-span-2 lg:col-span-2">
                        <Search className="pointer-events-none absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
                        <Input
                            value={query}
                            onChange={e => setQuery(e.target.value)}
                            placeholder="Tìm theo tên hoặc ID..."
                            className="h-9 pl-8 text-sm"
                        />
                    </div>

                    <Select
                        value={target}
                        onValueChange={v => setTarget(v as "all" | MedalTarget)}
                    >
                        <SelectTrigger className="h-9 text-xs">
                            <SelectValue placeholder="Đối tượng" />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectItem value="all">Mọi đối tượng</SelectItem>
                            <SelectItem value="pet">Pet</SelectItem>
                            <SelectItem value="char">Nhân vật</SelectItem>
                        </SelectContent>
                    </Select>

                    <Select value={position} onValueChange={setPosition}>
                        <SelectTrigger className="h-9 text-xs">
                            <SelectValue placeholder="Vị trí" />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectItem value="all">Mọi vị trí</SelectItem>
                            {[1, 2, 3, 4, 5].map(pos => (
                                <SelectItem key={pos} value={String(pos)}>
                                    {MEDAL_SLOT_NAMES[pos]}
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>

                    <Select value={level} onValueChange={setLevel}>
                        <SelectTrigger className="h-9 text-xs">
                            <SelectValue placeholder="Cấp" />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectItem value="all">Mọi cấp</SelectItem>
                            {Array.from({ length: 11 }, (_, i) => i).map(lv => (
                                <SelectItem key={lv} value={String(lv)}>
                                    Cấp {lv}
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>

                    <Select value={quality} onValueChange={setQuality}>
                        <SelectTrigger className="h-9 text-xs">
                            <SelectValue placeholder="Phẩm chất" />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectItem value="all">Mọi phẩm chất</SelectItem>
                            {[0, 1, 2, 3, 4].map(q => (
                                <SelectItem key={q} value={String(q)}>
                                    {MEDAL_QUALITY_LABELS[q]} ({q})
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                </div>

                <div className="max-w-xs">
                    <Select value={propType} onValueChange={setPropType}>
                        <SelectTrigger className="h-9 text-xs">
                            <SelectValue placeholder="Lọc thuộc tính" />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectItem value="all">Mọi thuộc tính</SelectItem>
                            {propOptions.map(pt => (
                                <SelectItem key={pt} value={String(pt)}>
                                    {medalPropName(pt)} (#{pt})
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                </div>

                {loading ? (
                    <p className="py-6 text-center text-sm text-muted-foreground">
                        Đang tải danh mục Ấn Chương...
                    </p>
                ) : filtered.length === 0 ? (
                    <p className="py-6 text-center text-sm text-muted-foreground">
                        Không có Ấn Chương khớp bộ lọc.
                    </p>
                ) : (
                    <div className="max-h-96 overflow-auto rounded-md border">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead className="w-16">ID</TableHead>
                                    <TableHead>Ấn Chương</TableHead>
                                    <TableHead className="w-28">Vị trí</TableHead>
                                    <TableHead className="w-20">Cấp</TableHead>
                                    <TableHead>Thuộc tính</TableHead>
                                    <TableHead className="w-28 text-right">
                                        Thêm
                                    </TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {filtered.slice(0, 100).map(item => (
                                    <TableRow key={item.id}>
                                        <TableCell className="font-mono text-xs">
                                            {item.id}
                                        </TableCell>
                                        <TableCell>
                                            <div className="flex items-center gap-2">
                                                <CatalogIcon
                                                    iconCode={item.iconCode}
                                                    name={item.name}
                                                />
                                                <div className="min-w-0">
                                                    <div className="truncate text-sm font-medium">
                                                        {item.name}
                                                    </div>
                                                    <div className="text-[11px] text-muted-foreground">
                                                        {MEDAL_QUALITY_LABELS[item.q] ??
                                                            `Q${item.q}`}{" "}
                                                        · Cần Lv.{item.clevel}
                                                    </div>
                                                </div>
                                            </div>
                                        </TableCell>
                                        <TableCell className="text-xs">
                                            <div>
                                                {medalTargetOfSid(item.sid) === "pet"
                                                    ? "Pet"
                                                    : "Nhân vật"}
                                            </div>
                                            <div className="text-[11px] text-muted-foreground">
                                                {medalSlotName(item.sid)}
                                            </div>
                                        </TableCell>
                                        <TableCell>
                                            <Badge variant="outline">
                                                Cấp {item.level}
                                            </Badge>
                                        </TableCell>
                                        <TableCell className="text-xs text-emerald-700 dark:text-emerald-400">
                                            {formatMedalProp(
                                                item.propType,
                                                item.propVal,
                                                item.preflag
                                            )}
                                        </TableCell>
                                        <TableCell className="text-right">
                                            <Button
                                                type="button"
                                                size="sm"
                                                disabled={submitting}
                                                onClick={() =>
                                                    onAdd(item, parsedCount)
                                                }
                                            >
                                                <Plus className="mr-1 h-3.5 w-3.5" />
                                                Thêm x{parsedCount}
                                            </Button>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </div>
                )}
                {filtered.length > 100 ? (
                    <p className="text-xs text-muted-foreground">
                        Đang hiện 100/{filtered.length} kết quả. Dùng bộ lọc hoặc ô
                        tìm kiếm để thu hẹp.
                    </p>
                ) : null}
            </CardContent>
        </Card>
    )
}
