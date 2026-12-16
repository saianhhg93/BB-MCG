"use client"

import { useCallback, useEffect, useState } from "react"
import { Sparkles } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    Dialog,
    DialogContent,
    DialogHeader,
    DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

type EffectItem = {
    id: number
    label: string
    logicalPath: string
    category: "effect" | "bullet"
}

type EffectSelectorProps = {
    label: string
    value: string
    onChange: (nextVal: string) => void
}

export function EffectSelector({
    label,
    value,
    onChange,
}: EffectSelectorProps) {
    const [open, setOpen] = useState(false)
    const [q, setQ] = useState("")
    const [items, setItems] = useState<EffectItem[]>([])
    const [loading, setLoading] = useState(false)
    const [inspect, setInspect] = useState<{
        logicalPath: string
        exists: boolean
    } | null>(null)

    const numericCode = Number(value || 0)

    useEffect(() => {
        if (!Number.isFinite(numericCode) || numericCode <= 0) {
            setInspect(null)
            return
        }
        let cancelled = false
        fetch(
            buildDashboardAPIPath(
                `${DASHBOARD_API_ENDPOINTS.gameEditorAssets}?inspectCode=${numericCode}`
            ),
            { cache: "no-store" }
        )
            .then(r => r.json())
            .then(data => {
                if (!cancelled && data.ok) {
                    setInspect({
                        logicalPath: data.logicalPath || "",
                        exists: Boolean(data.exists),
                    })
                }
            })
            .catch(() => {})
        return () => {
            cancelled = true
        }
    }, [numericCode])

    const loadEffects = useCallback(async (search: string) => {
        setLoading(true)
        try {
            const params = new URLSearchParams({
                kind: "effect",
                limit: "60",
            })
            if (search.trim()) params.set("q", search.trim())
            const res = await fetch(
                buildDashboardAPIPath(
                    `${DASHBOARD_API_ENDPOINTS.gameEditorAssets}?${params.toString()}`
                ),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (res.ok && data.ok) {
                setItems((data.items || []) as EffectItem[])
            }
        } finally {
            setLoading(false)
        }
    }, [])

    useEffect(() => {
        if (open) {
            void loadEffects(q)
        }
    }, [open, q, loadEffects])

    return (
        <div className="space-y-1">
            <Label className="text-xs">{label}</Label>
            <div className="flex gap-1.5">
                <Input
                    type="number"
                    value={value}
                    onChange={e => onChange(e.target.value)}
                    placeholder="0"
                    className="h-8 font-mono text-xs"
                />
                <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() => setOpen(true)}
                >
                    <Sparkles className="h-3.5 w-3.5" />
                    Chọn SWF
                </Button>
            </div>
            {inspect ? (
                <div className="flex items-center gap-1.5 text-[11px] text-muted-foreground">
                    <span className="truncate font-mono">
                        {inspect.logicalPath}
                    </span>
                    <Badge
                        variant={inspect.exists ? "secondary" : "outline"}
                        className={
                            inspect.exists
                                ? "text-emerald-700"
                                : "text-amber-600"
                        }
                    >
                        {inspect.exists ? "Có SWF" : "Không thấy"}
                    </Badge>
                </div>
            ) : null}

            <Dialog open={open} onOpenChange={setOpen}>
                <DialogContent className="max-h-[85vh] max-w-2xl overflow-y-auto">
                    <DialogHeader>
                        <DialogTitle>
                            Chọn Hiệu ứng SWF trong /s/res ({label})
                        </DialogTitle>
                    </DialogHeader>
                    <Input
                        value={q}
                        onChange={e => setQ(e.target.value)}
                        placeholder="Lọc theo tên (EFF_PLAYER, BLT_...) hoặc mã..."
                    />
                    {loading ? (
                        <div className="py-6 text-center text-sm text-muted-foreground">
                            Đang quét danh sách hiệu ứng...
                        </div>
                    ) : (
                        <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                            {items.map(ef => (
                                <button
                                    key={ef.id}
                                    type="button"
                                    onClick={() => {
                                        onChange(String(ef.id))
                                        setOpen(false)
                                    }}
                                    className="flex items-center justify-between rounded-md border p-2.5 text-left hover:bg-accent"
                                >
                                    <div className="min-w-0">
                                        <div className="text-xs font-semibold">
                                            {ef.label}
                                        </div>
                                        <div className="truncate font-mono text-[11px] text-muted-foreground">
                                            {ef.logicalPath}
                                        </div>
                                    </div>
                                    <Badge
                                        variant="outline"
                                        className="ml-2 shrink-0 font-mono text-[10px]"
                                    >
                                        {ef.id}
                                    </Badge>
                                </button>
                            ))}
                        </div>
                    )}
                </DialogContent>
            </Dialog>
        </div>
    )
}
