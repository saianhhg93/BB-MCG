"use client"

import { useEffect, useState } from "react"
import { AlertTriangle } from "lucide-react"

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
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { medalSlotName, type PlayerMedalEntry } from "@/lib/medal-helpers"

export type MedalDeleteTarget = {
    entry: PlayerMedalEntry
    isEquipped: boolean
}

export function MedalDeleteDialog({
    target,
    submitting,
    onClose,
    onConfirm,
}: {
    target: MedalDeleteTarget | null
    submitting: boolean
    onClose: () => void
    onConfirm: (count: number) => void
}) {
    const [countRaw, setCountRaw] = useState("1")

    useEffect(() => {
        if (target) {
            setCountRaw(String(target.entry.count))
        }
    }, [target])

    if (!target) return null
    const { entry, isEquipped } = target
    const maxCount = Math.max(1, entry.count)
    const count = Math.max(
        1,
        Math.min(maxCount, Math.floor(Number(countRaw) || 1))
    )

    return (
        <AlertDialog open={Boolean(target)} onOpenChange={open => !open && onClose()}>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>Xác nhận xóa Ấn Chương</AlertDialogTitle>
                    <AlertDialogDescription asChild>
                        <div className="space-y-3 text-sm">
                            <p>
                                Bạn sắp xóa{" "}
                                <strong>
                                    {entry.name} (Cấp {entry.level})
                                </strong>{" "}
                                — số lượng: <strong>{count}</strong> (đang có{" "}
                                {entry.count} tại ô #{entry.slot}
                                {isEquipped ? `, ${medalSlotName(entry.slot)}` : ""}
                                ).
                            </p>

                            {isEquipped ? (
                                <div className="flex items-start gap-2 rounded-md border border-amber-500/50 bg-amber-500/10 p-2.5 text-xs text-amber-800 dark:text-amber-300">
                                    <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" />
                                    <span>
                                        Cảnh báo: Ấn Chương này{" "}
                                        <strong>đang được đeo</strong>. Xóa sẽ làm
                                        giảm chỉ số và có thể tắt Khắc Ấn đang kích
                                        hoạt!
                                    </span>
                                </div>
                            ) : null}

                            {!isEquipped && maxCount > 1 ? (
                                <div className="flex items-center gap-2 pt-1">
                                    <Label
                                        htmlFor="medal-delete-count"
                                        className="text-xs text-foreground"
                                    >
                                        Số lượng cần xóa (1–{maxCount}):
                                    </Label>
                                    <Input
                                        id="medal-delete-count"
                                        type="number"
                                        min={1}
                                        max={maxCount}
                                        value={countRaw}
                                        onChange={e => setCountRaw(e.target.value)}
                                        className="h-8 w-24 text-sm text-foreground"
                                    />
                                </div>
                            ) : null}
                        </div>
                    </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel disabled={submitting}>Hủy</AlertDialogCancel>
                    <AlertDialogAction
                        disabled={submitting}
                        className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
                        onClick={e => {
                            e.preventDefault()
                            onConfirm(count)
                        }}
                    >
                        {submitting ? "Đang xóa..." : `Xóa x${count}`}
                    </AlertDialogAction>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    )
}
