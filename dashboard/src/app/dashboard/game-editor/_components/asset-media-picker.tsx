"use client"

import { useCallback, useEffect, useRef, useState } from "react"
import { ImageIcon, Search, Upload } from "lucide-react"
import { toast } from "sonner"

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

type AssetOption = {
    iconCode: number
    sampleName: string
    sampleId: number
    logicalPath: string
    previewUrl: string
}

type AssetMediaPickerProps = {
    category: "item" | "equipment" | "skill" | "creature"
    value: string
    onChange: (nextCode: string) => void
    label?: string
}

export function ItemIconThumb({
    iconCode,
    alt = "icon",
    size = 40,
}: {
    iconCode?: number | null
    alt?: string
    size?: number
}) {
    const [failed, setFailed] = useState(false)
    const code = Number(iconCode || 0)

    useEffect(() => {
        setFailed(false)
    }, [code])

    if (code <= 0 || failed) {
        return (
            <div
                style={{ width: size, height: size }}
                className="flex shrink-0 items-center justify-center rounded-md border bg-muted/60 text-muted-foreground"
            >
                <ImageIcon className="h-4 w-4 opacity-50" />
            </div>
        )
    }

    return (
        // eslint-disable-next-line @next/next/no-img-element
        <img
            src={buildDashboardAPIPath(`/icons/${code}`)}
            alt={alt}
            width={size}
            height={size}
            onError={() => setFailed(true)}
            style={{ width: size, height: size }}
            className="shrink-0 rounded-md border bg-background object-contain"
            loading="lazy"
        />
    )
}

export function AssetMediaPicker({
    category,
    value,
    onChange,
    label = "Hình minh họa (icon_code)",
}: AssetMediaPickerProps) {
    const [galleryOpen, setGalleryOpen] = useState(false)
    const [q, setQ] = useState("")
    const [loading, setLoading] = useState(false)
    const [items, setItems] = useState<AssetOption[]>([])
    const [uploading, setUploading] = useState(false)
    const [inspectInfo, setInspectInfo] = useState<{
        logicalPath: string
        exists: boolean
    } | null>(null)
    const fileInputRef = useRef<HTMLInputElement | null>(null)

    const numericCode = Number(value || 0)

    useEffect(() => {
        if (!Number.isFinite(numericCode) || numericCode <= 0) {
            setInspectInfo(null)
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
                    setInspectInfo({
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

    const loadGallery = useCallback(
        async (search: string) => {
            setLoading(true)
            try {
                const params = new URLSearchParams({
                    kind: category,
                    limit: "36",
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
                    setItems((data.items || []) as AssetOption[])
                }
            } finally {
                setLoading(false)
            }
        },
        [category]
    )

    useEffect(() => {
        if (galleryOpen) {
            void loadGallery(q)
        }
    }, [galleryOpen, q, loadGallery])

    const handleUpload = async (file: File) => {
        setUploading(true)
        try {
            const fd = new FormData()
            fd.append("file", file)
            fd.append("category", category)
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorAssets),
                { method: "POST", body: fd }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể tải ảnh lên")
            }
            onChange(String(data.iconCode))
            toast.success(data.message || "Đã tải ảnh lên thành công")
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi tải ảnh lên")
        } finally {
            setUploading(false)
            if (fileInputRef.current) {
                fileInputRef.current.value = ""
            }
        }
    }

    return (
        <div className="space-y-2 rounded-md border bg-muted/20 p-3">
            <Label className="text-xs font-semibold">{label}</Label>
            <div className="flex flex-wrap items-center gap-3">
                <ItemIconThumb iconCode={numericCode} size={56} />
                <div className="min-w-[200px] flex-1 space-y-1.5">
                    <div className="flex flex-wrap gap-2">
                        <Input
                            type="number"
                            value={value}
                            onChange={e => onChange(e.target.value)}
                            placeholder="Nhập mã icon_code (VD: 4030200120001)"
                            className="h-8 flex-1 font-mono text-xs"
                        />
                        <Button
                            type="button"
                            size="sm"
                            variant="outline"
                            onClick={() => setGalleryOpen(true)}
                        >
                            <Search className="h-3.5 w-3.5" />
                            Chọn từ thư viện
                        </Button>
                        <Button
                            type="button"
                            size="sm"
                            variant="secondary"
                            disabled={uploading}
                            onClick={() => fileInputRef.current?.click()}
                        >
                            <Upload className="h-3.5 w-3.5" />
                            {uploading ? "Đang tải..." : "Tải ảnh lên"}
                        </Button>
                        <input
                            ref={fileInputRef}
                            type="file"
                            accept="image/png,image/jpeg,image/webp"
                            className="hidden"
                            onChange={e => {
                                const file = e.target.files?.[0]
                                if (file) void handleUpload(file)
                            }}
                        />
                    </div>
                    {inspectInfo ? (
                        <div className="text-[11px] text-muted-foreground">
                            Đường dẫn:{" "}
                            <span className="font-mono">
                                {inspectInfo.logicalPath || "—"}
                            </span>{" "}
                            ·{" "}
                            <span
                                className={
                                    inspectInfo.exists
                                        ? "font-medium text-emerald-600"
                                        : "text-amber-600"
                                }
                            >
                                {inspectInfo.exists
                                    ? "Đã có file trong /s/res"
                                    : "Chưa tìm thấy file trong /s/res"}
                            </span>
                        </div>
                    ) : null}
                </div>
            </div>

            <Dialog open={galleryOpen} onOpenChange={setGalleryOpen}>
                <DialogContent className="max-h-[85vh] max-w-3xl overflow-y-auto">
                    <DialogHeader>
                        <DialogTitle>
                            Thư viện hình minh họa ({category})
                        </DialogTitle>
                    </DialogHeader>
                    <div className="flex gap-2">
                        <Input
                            value={q}
                            onChange={e => setQ(e.target.value)}
                            placeholder="Tìm theo tên mẫu hoặc icon_code..."
                        />
                    </div>
                    {loading ? (
                        <div className="py-8 text-center text-sm text-muted-foreground">
                            Đang tải thư viện ảnh...
                        </div>
                    ) : (
                        <div className="grid grid-cols-3 gap-2 sm:grid-cols-6">
                            {items.map(item => (
                                <button
                                    key={item.iconCode}
                                    type="button"
                                    onClick={() => {
                                        onChange(String(item.iconCode))
                                        setGalleryOpen(false)
                                    }}
                                    className="flex flex-col items-center gap-1 rounded-md border p-2 text-center transition-colors hover:bg-accent"
                                >
                                    <ItemIconThumb
                                        iconCode={item.iconCode}
                                        alt={item.sampleName}
                                        size={48}
                                    />
                                    <span className="line-clamp-1 text-[11px] font-medium">
                                        {item.sampleName}
                                    </span>
                                    <span className="font-mono text-[10px] text-muted-foreground">
                                        {item.iconCode}
                                    </span>
                                </button>
                            ))}
                        </div>
                    )}
                </DialogContent>
            </Dialog>
        </div>
    )
}
