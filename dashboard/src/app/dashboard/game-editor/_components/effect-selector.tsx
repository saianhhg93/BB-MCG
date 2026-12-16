"use client"

import { useCallback, useEffect, useState } from "react"
import { Check, Sparkles } from "lucide-react"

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
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import { ItemIconThumb } from "./asset-media-picker"
import { SwfPreview } from "./swf-preview"

export type EffectSelectorMode =
    | "effect"
    | "equipment_model"
    | "creature_model"
    | "bright"

type AssetChoice = {
    id: number
    iconCode?: number
    label: string
    logicalPath: string
    previewUrl?: string | null
    swfUrl: string
}

type EffectSelectorProps = {
    label: string
    value: string
    onChange: (nextVal: string) => void
    mode?: EffectSelectorMode
    previewIconCode?: number
}

const BRIGHT_PRESETS = [
    { code: 0, label: "Không phát sáng (0)", glow: "none" },
    { code: 55, label: "Ánh sáng nhẹ (55)", glow: "0 0 10px #60a5fa" },
    { code: 100, label: "Hào quang lam (100)", glow: "0 0 14px #38bdf8" },
    { code: 101, label: "Hào quang lục (101)", glow: "0 0 14px #34d399" },
    { code: 107, label: "Hào quang tím (107)", glow: "0 0 16px #c084fc" },
    { code: 114, label: "Hào quang vàng (114)", glow: "0 0 18px #fbbf24" },
    { code: 130, label: "Hào quang đỏ (130)", glow: "0 0 18px #f87171" },
    { code: 180, label: "Siêu phát sáng (180)", glow: "0 0 22px #f472b6" },
]

export function EffectSelector({
    label,
    value,
    onChange,
    mode = "effect",
    previewIconCode = 0,
}: EffectSelectorProps) {
    const [open, setOpen] = useState(false)
    const [q, setQ] = useState("")
    const [items, setItems] = useState<AssetChoice[]>([])
    const [loading, setLoading] = useState(false)
    const [selectedChoice, setSelectedChoice] = useState<AssetChoice | null>(
        null
    )
    const [brightTab, setBrightTab] = useState<"swf" | "level">("swf")
    const [inspect, setInspect] = useState<{
        logicalPath: string
        exists: boolean
        swfUrl: string | null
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
                        swfUrl: data.swfUrl || null,
                    })
                }
            })
            .catch(() => {})
        return () => {
            cancelled = true
        }
    }, [numericCode])

    const loadChoices = useCallback(
        async (search: string) => {
            setLoading(true)
            try {
                const apiKind =
                    mode === "equipment_model"
                        ? "equipment_model"
                        : mode === "creature_model"
                          ? "creature_model"
                          : "effect"
                const params = new URLSearchParams({
                    kind: apiKind,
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
                    const list = (data.items || []) as AssetChoice[]
                    setItems(list)
                    if (list.length > 0 && !selectedChoice) {
                        const match =
                            list.find(i => i.id === numericCode) || list[0]
                        setSelectedChoice(match)
                    }
                }
            } finally {
                setLoading(false)
            }
        },
        [mode, numericCode, selectedChoice]
    )

    useEffect(() => {
        if (open) {
            void loadChoices(q)
        }
    }, [open, q, loadChoices])

    const activePreviewSwf =
        selectedChoice?.swfUrl || inspect?.swfUrl || null
    const activePreviewIcon =
        selectedChoice?.iconCode || previewIconCode || 0

    const brightPreset =
        mode === "bright"
            ? BRIGHT_PRESETS.find(b => b.code === numericCode)
            : undefined

    return (
        <div className="space-y-1.5 rounded-md border bg-muted/15 p-2.5">
            <Label className="text-xs font-medium">{label}</Label>
            <div className="flex items-center gap-2">
                {previewIconCode > 0 ? (
                    <div
                        className="rounded-md"
                        style={{
                            boxShadow:
                                brightPreset && brightPreset.glow !== "none"
                                    ? brightPreset.glow
                                    : undefined,
                        }}
                    >
                        <ItemIconThumb iconCode={previewIconCode} size={34} />
                    </div>
                ) : null}
                <Input
                    type="number"
                    value={value}
                    onChange={e => onChange(e.target.value)}
                    placeholder="0"
                    className="h-8 flex-1 font-mono text-xs"
                />
                <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() => {
                        setSelectedChoice(null)
                        setOpen(true)
                    }}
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
                        {inspect.exists ? "Có SWF" : "Mã số / Chưa có file"}
                    </Badge>
                </div>
            ) : null}

            <Dialog open={open} onOpenChange={setOpen}>
                <DialogContent className="max-h-[90vh] max-w-4xl overflow-y-auto">
                    <DialogHeader>
                        <DialogTitle>
                            Xem trước Hình ảnh & Hiệu ứng SWF ({label})
                        </DialogTitle>
                    </DialogHeader>

                    <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
                        <div className="space-y-3 lg:col-span-7">
                            {mode === "bright" ? (
                                <Tabs
                                    value={brightTab}
                                    onValueChange={v =>
                                        setBrightTab(v as "swf" | "level")
                                    }
                                >
                                    <TabsList className="grid w-full grid-cols-2">
                                        <TabsTrigger value="swf">
                                            Hiệu ứng SWF
                                        </TabsTrigger>
                                        <TabsTrigger value="level">
                                            Mức phát sáng số
                                        </TabsTrigger>
                                    </TabsList>
                                    <TabsContent
                                        value="level"
                                        className="grid grid-cols-2 gap-2 pt-2"
                                    >
                                        {BRIGHT_PRESETS.map(p => (
                                            <button
                                                key={p.code}
                                                type="button"
                                                onClick={() => {
                                                    onChange(String(p.code))
                                                    setOpen(false)
                                                }}
                                                className="flex items-center gap-2 rounded-md border p-2 text-left hover:bg-accent"
                                            >
                                                <div
                                                    className="rounded-md"
                                                    style={{
                                                        boxShadow: p.glow,
                                                    }}
                                                >
                                                    <ItemIconThumb
                                                        iconCode={
                                                            previewIconCode
                                                        }
                                                        size={32}
                                                    />
                                                </div>
                                                <span className="text-xs font-medium">
                                                    {p.label}
                                                </span>
                                            </button>
                                        ))}
                                    </TabsContent>
                                    <TabsContent value="swf" className="pt-2">
                                        <Input
                                            value={q}
                                            onChange={e => setQ(e.target.value)}
                                            placeholder="Tìm hiệu ứng SWF..."
                                            className="mb-2"
                                        />
                                        <div className="max-h-72 space-y-1.5 overflow-y-auto pr-1">
                                            {loading ? (
                                                <div className="py-6 text-center text-xs text-muted-foreground">
                                                    Đang tải...
                                                </div>
                                            ) : (
                                                items.map(item => (
                                                    <button
                                                        key={item.id}
                                                        type="button"
                                                        onClick={() =>
                                                            setSelectedChoice(
                                                                item
                                                            )
                                                        }
                                                        className={`flex w-full items-center justify-between rounded-md border p-2 text-left hover:bg-accent ${
                                                            selectedChoice?.id ===
                                                            item.id
                                                                ? "border-primary bg-accent"
                                                                : ""
                                                        }`}
                                                    >
                                                        <div className="min-w-0">
                                                            <div className="truncate text-xs font-semibold">
                                                                {item.label}
                                                            </div>
                                                            <div className="truncate font-mono text-[10px] text-muted-foreground">
                                                                {
                                                                    item.logicalPath
                                                                }
                                                            </div>
                                                        </div>
                                                        <Badge
                                                            variant="outline"
                                                            className="ml-2 font-mono text-[10px]"
                                                        >
                                                            {item.id}
                                                        </Badge>
                                                    </button>
                                                ))
                                            )}
                                        </div>
                                    </TabsContent>
                                </Tabs>
                            ) : (
                                <>
                                    <Input
                                        value={q}
                                        onChange={e => setQ(e.target.value)}
                                        placeholder="Tìm theo tên hoặc mã..."
                                    />
                                    <div className="grid max-h-80 grid-cols-1 gap-2 overflow-y-auto pr-1 sm:grid-cols-2">
                                        {loading ? (
                                            <div className="col-span-full py-6 text-center text-xs text-muted-foreground">
                                                Đang quét danh sách...
                                            </div>
                                        ) : items.length === 0 ? (
                                            <div className="col-span-full py-6 text-center text-xs text-muted-foreground">
                                                Không tìm thấy mẫu phù hợp
                                            </div>
                                        ) : (
                                            items.map(item => (
                                                <button
                                                    key={item.id}
                                                    type="button"
                                                    onClick={() =>
                                                        setSelectedChoice(item)
                                                    }
                                                    className={`flex items-center gap-2.5 rounded-md border p-2 text-left transition-colors hover:bg-accent ${
                                                        selectedChoice?.id ===
                                                        item.id
                                                            ? "border-primary bg-accent"
                                                            : ""
                                                    }`}
                                                >
                                                    <ItemIconThumb
                                                        iconCode={
                                                            item.iconCode ||
                                                            previewIconCode
                                                        }
                                                        size={36}
                                                    />
                                                    <div className="min-w-0 flex-1">
                                                        <div className="truncate text-xs font-semibold">
                                                            {item.label}
                                                        </div>
                                                        <div className="truncate font-mono text-[10px] text-muted-foreground">
                                                            {item.id}
                                                        </div>
                                                    </div>
                                                </button>
                                            ))
                                        )}
                                    </div>
                                </>
                            )}
                        </div>

                        <div className="flex flex-col items-center justify-between gap-3 rounded-lg border bg-muted/20 p-4 lg:col-span-5">
                            <div className="w-full text-center text-xs font-semibold uppercase text-muted-foreground">
                                Sân khấu xem trước (Hình ảnh + SWF)
                            </div>

                            <div className="flex items-center gap-3">
                                <div className="flex flex-col items-center gap-1">
                                    <ItemIconThumb
                                        iconCode={activePreviewIcon}
                                        size={64}
                                    />
                                    <span className="text-[10px] text-muted-foreground">
                                        Hình ảnh
                                    </span>
                                </div>
                                <div className="flex flex-col items-center gap-1">
                                    <SwfPreview
                                        swfUrl={activePreviewSwf}
                                        width={180}
                                        height={180}
                                    />
                                    <span className="text-[10px] text-muted-foreground">
                                        Hiệu ứng / Model SWF
                                    </span>
                                </div>
                            </div>

                            {selectedChoice ? (
                                <div className="w-full space-y-2 text-center">
                                    <div className="text-xs font-medium">
                                        {selectedChoice.label} (
                                        <span className="font-mono">
                                            {selectedChoice.id}
                                        </span>
                                        )
                                    </div>
                                    <Button
                                        type="button"
                                        className="w-full"
                                        onClick={() => {
                                            onChange(String(selectedChoice.id))
                                            setOpen(false)
                                        }}
                                    >
                                        <Check className="h-4 w-4" />
                                        Chọn mẫu này
                                    </Button>
                                </div>
                            ) : null}
                        </div>
                    </div>

                    <DialogFooter>
                        <Button
                            type="button"
                            variant="outline"
                            onClick={() => setOpen(false)}
                        >
                            Đóng
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    )
}
