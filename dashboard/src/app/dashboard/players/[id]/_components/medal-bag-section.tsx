"use client"

import { useMemo, useState } from "react"
import { Award, Search, Trash2 } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import {
    filterMedalBag,
    formatMedalProp,
    medalSlotName,
    medalTargetOfSid,
    type PlayerMedalEntry,
} from "@/lib/medal-helpers"

function BagMedalIcon({ iconCode, name }: { iconCode: number; name: string }) {
    const [failed, setFailed] = useState(false)
    if (iconCode > 0 && !failed) {
        return (
            <img
                src={`/api/icons/${iconCode}`}
                alt={name}
                width={28}
                height={28}
                className="h-7 w-7 shrink-0 rounded border bg-muted/40 object-contain"
                onError={() => setFailed(true)}
            />
        )
    }
    return (
        <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded border bg-muted/40 text-muted-foreground">
            <Award className="h-3.5 w-3.5" />
        </div>
    )
}

export function MedalBagSection({
    bag,
    onRequestRemove,
}: {
    bag: PlayerMedalEntry[]
    onRequestRemove: (entry: PlayerMedalEntry, isEquipped: boolean) => void
}) {
    const [query, setQuery] = useState("")
    const filtered = useMemo(() => filterMedalBag(bag, query), [bag, query])

    return (
        <Card>
            <CardHeader className="pb-3">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <CardTitle className="text-base">
                        Trong túi ({bag.length} ô đang dùng)
                    </CardTitle>
                    <div className="relative w-full max-w-xs">
                        <Search className="pointer-events-none absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
                        <Input
                            value={query}
                            onChange={e => setQuery(e.target.value)}
                            placeholder="Tìm theo tên hoặc ID..."
                            className="h-9 pl-8 text-sm"
                        />
                    </div>
                </div>
            </CardHeader>
            <CardContent>
                {filtered.length === 0 ? (
                    <p className="py-6 text-center text-sm text-muted-foreground">
                        {bag.length === 0
                            ? "Túi Ấn Chương đang trống."
                            : "Không tìm thấy Ấn Chương khớp từ khóa."}
                    </p>
                ) : (
                    <div className="max-h-96 overflow-auto rounded-md border">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead className="w-16">Ô</TableHead>
                                    <TableHead>Ấn Chương</TableHead>
                                    <TableHead className="w-24">Cấp</TableHead>
                                    <TableHead className="w-24">SL</TableHead>
                                    <TableHead>Thuộc tính</TableHead>
                                    <TableHead className="w-24 text-right">
                                        Thao tác
                                    </TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {filtered.map(entry => {
                                    const target = medalTargetOfSid(entry.sid)
                                    return (
                                        <TableRow key={`${entry.slot}-${entry.medalId}`}>
                                            <TableCell className="font-mono text-xs">
                                                #{entry.slot}
                                            </TableCell>
                                            <TableCell>
                                                <div className="flex items-center gap-2.5">
                                                    <BagMedalIcon
                                                        iconCode={entry.iconCode}
                                                        name={entry.name}
                                                    />
                                                    <div className="min-w-0">
                                                        <div className="truncate text-sm font-medium">
                                                            {entry.name}
                                                        </div>
                                                        <div className="text-[11px] text-muted-foreground">
                                                            ID {entry.medalId} ·{" "}
                                                            {target === "pet"
                                                                ? "Pet"
                                                                : target === "char"
                                                                  ? "Nhân vật"
                                                                  : "?"}{" "}
                                                            · {medalSlotName(entry.sid)}
                                                        </div>
                                                    </div>
                                                </div>
                                            </TableCell>
                                            <TableCell>
                                                <Badge variant="outline">
                                                    Cấp {entry.level}
                                                </Badge>
                                            </TableCell>
                                            <TableCell className="font-mono text-sm">
                                                x{entry.count}
                                            </TableCell>
                                            <TableCell className="text-xs text-emerald-700 dark:text-emerald-400">
                                                {formatMedalProp(
                                                    entry.propType,
                                                    entry.propVal,
                                                    entry.preflag
                                                )}
                                            </TableCell>
                                            <TableCell className="text-right">
                                                <Button
                                                    type="button"
                                                    size="sm"
                                                    variant="ghost"
                                                    className="h-8 text-destructive hover:bg-destructive/10 hover:text-destructive"
                                                    onClick={() =>
                                                        onRequestRemove(entry, false)
                                                    }
                                                >
                                                    <Trash2 className="mr-1 h-3.5 w-3.5" />
                                                    Xóa
                                                </Button>
                                            </TableCell>
                                        </TableRow>
                                    )
                                })}
                            </TableBody>
                        </Table>
                    </div>
                )}
            </CardContent>
        </Card>
    )
}
