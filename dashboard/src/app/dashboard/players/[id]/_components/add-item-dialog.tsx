"use client"

import { useEffect, useState } from "react"
import { Package } from "lucide-react"

import { ItemOptionsForm } from "@/components/items/item-options-form"
import { ItemPicker } from "@/components/items/item-picker"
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
import { usePlayerDetail } from "@/hooks/use-player-detail"
import {
    type ItemOptionsFormState,
    buildSendItemOptionsPayload,
    createDefaultItemOptionsState,
    validateItemOptionsForm,
} from "@/lib/item-options"
import type { ItemBrowserRow } from "@/services/item.service"
import {
    playerService,
    type SendPlayerItemResult,
} from "@/services/player.service"

type AddItemDialogProps = {
    open: boolean
    playerId: number
    onOpenChange: (open: boolean) => void
    onSuccess: () => void
}

const SEND_TABLES: ReadonlyArray<19 | 29> = [19, 29]

function summarizeAppliedOptions(res: SendPlayerItemResult): string {
    const opt = res.appliedOptions
    if (!opt) return res.statusMessage || "Đã thêm vật phẩm."
    const parts: string[] = [
        `Màu: ${opt.color}`,
        opt.binded ? "Khóa" : "Không khóa",
    ]
    if (opt.preNameType && opt.preNameType > 0) parts.push(`Tiền tố: ${opt.preNameType}`)
    if (opt.strengthenLevel > 0) parts.push(`Sao/Cấp: ${opt.strengthenLevel}`)
    if (opt.holeNum > 0) parts.push(`Lỗ: ${opt.holeNum}`)
    if (opt.element && opt.element > 0) parts.push(`Nguyên tố: ${opt.element}`)
    if (opt.soulType && opt.soulType > 0) parts.push(`Linh hồn: loại ${opt.soulType} (${opt.soulValue ?? 0}%)`)
    if (opt.wingLevel && opt.wingLevel > 0) parts.push(`Cấp cánh: ${opt.wingLevel}`)
    if (opt.maker) parts.push(`Chữ ký: ${opt.maker}`)
    if (opt.expiresAt) parts.push(`Hết hạn (ms): ${opt.expiresAt}`)
    return `${res.statusMessage} (${parts.join(" · ")})`
}

export function AddItemDialog({
    open,
    playerId,
    onOpenChange,
    onSuccess,
}: AddItemDialogProps) {
    const { data: detailData } = usePlayerDetail(String(playerId))
    const recipientName = String(detailData?.character?.name ?? "").trim()

    const [selected, setSelected] = useState<ItemBrowserRow | null>(null)
    const [count, setCount] = useState("1")
    const [options, setOptions] = useState<ItemOptionsFormState>(
        createDefaultItemOptionsState
    )
    const [sending, setSending] = useState(false)
    const [status, setStatus] = useState("")
    const [isError, setIsError] = useState(false)

    useEffect(() => {
        if (!open) {
            setSelected(null)
            setCount("1")
            setOptions(createDefaultItemOptionsState())
            setStatus("")
            setIsError(false)
        }
    }, [open])

    const handleSelectItem = (row: ItemBrowserRow) => {
        const changed =
            !selected ||
            selected.itemId !== row.itemId ||
            selected.templateTableId !== row.templateTableId
        setSelected(row)
        if (changed) {
            setOptions(createDefaultItemOptionsState())
            setCount("1")
            setStatus("")
            setIsError(false)
        }
    }

    const handleSubmit = async () => {
        if (!selected) {
            setIsError(true)
            setStatus("Vui lòng chọn vật phẩm trước.")
            return
        }
        const n = Number(count)
        if (!Number.isFinite(n) || n <= 0) {
            setIsError(true)
            setStatus("Số lượng phải lớn hơn 0.")
            return
        }
        const maxAllowed = selected.maxStack * 30
        if (n > maxAllowed) {
            setIsError(true)
            setStatus(`Số lượng quá lớn — tối đa ${maxAllowed} trong 30 ô.`)
            return
        }

        const validationError = validateItemOptionsForm(selected, options)
        if (validationError) {
            setIsError(true)
            setStatus(validationError)
            return
        }

        setSending(true)
        setIsError(false)
        setStatus("Đang gửi vật phẩm...")
        try {
            const payloadOptions = buildSendItemOptionsPayload(selected, options)
            const res = await playerService.sendItem({
                playerId,
                itemId: selected.itemId,
                templateTableId: selected.templateTableId,
                count: Math.trunc(n),
                createdBy: "admin-dashboard",
                options: payloadOptions,
            })
            if (!res.ok) {
                setIsError(true)
                setStatus(res.statusMessage || "Gửi vật phẩm thất bại.")
                return
            }
            setIsError(false)
            setStatus(summarizeAppliedOptions(res))
            onSuccess()
        } catch (err) {
            setIsError(true)
            setStatus(err instanceof Error ? err.message : String(err))
        } finally {
            setSending(false)
        }
    }

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-h-[92vh] max-w-3xl overflow-y-auto">
                <DialogHeader>
                    <DialogTitle className="flex items-center gap-2">
                        <Package className="h-5 w-5" /> Thêm vật phẩm vào túi nhân vật
                    </DialogTitle>
                </DialogHeader>

                <div className="space-y-3">
                    <ItemPicker
                        tables={SEND_TABLES}
                        layout="inline"
                        autoFocus
                        listHeightClassName="h-56"
                        value={
                            selected
                                ? {
                                      itemId: selected.itemId,
                                      templateTableId: selected.templateTableId,
                                  }
                                : null
                        }
                        onSelect={handleSelectItem}
                    />

                    {selected ? (
                        <div className="space-y-3">
                            <div className="flex flex-wrap items-center justify-between gap-2 rounded-md border border-border/60 bg-muted/15 px-3 py-2 text-sm">
                                <div>
                                    <p className="font-medium">{selected.name}</p>
                                    <p className="text-xs text-muted-foreground">
                                        {selected.templateTableId === 19
                                            ? "Trang bị"
                                            : "Vật phẩm"}{" "}
                                        · Mẫu #{selected.itemId} · Xếp chồng tối đa:{" "}
                                        {selected.maxStack}
                                    </p>
                                </div>
                                <div className="w-28 space-y-1">
                                    <Label className="text-xs">Số lượng</Label>
                                    <Input
                                        type="number"
                                        className="h-8 text-xs"
                                        min={1}
                                        max={selected.maxStack * 30}
                                        value={count}
                                        onChange={e => setCount(e.target.value)}
                                    />
                                </div>
                            </div>

                            <ItemOptionsForm
                                item={selected}
                                state={options}
                                recipientName={recipientName}
                                onChange={setOptions}
                            />
                        </div>
                    ) : null}

                    {status ? (
                        <p
                            className={
                                isError
                                    ? "rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-xs text-destructive"
                                    : "rounded-md border border-primary/30 bg-primary/10 px-3 py-2 text-xs text-primary"
                            }
                        >
                            {status}
                        </p>
                    ) : null}
                </div>

                <DialogFooter>
                    <Button
                        variant="outline"
                        size="sm"
                        onClick={() => onOpenChange(false)}
                        disabled={sending}
                    >
                        Đóng
                    </Button>
                    <Button
                        size="sm"
                        onClick={() => void handleSubmit()}
                        disabled={sending || !selected}
                    >
                        {sending ? "Đang gửi…" : "Thêm vào túi"}
                    </Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    )
}
