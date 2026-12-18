"use client"

import { useCallback, useEffect, useState } from "react"
import { ArchiveRestore, RotateCcw } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    Dialog,
    DialogContent,
    DialogHeader,
    DialogTitle,
} from "@/components/ui/dialog"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"

import type { DeletedBackupItem } from "../_lib/types"

const ENTITY_LABELS: Record<DeletedBackupItem["entityType"], string> = {
    item: "Vật phẩm",
    equipment: "Trang bị",
    box: "Túi quà",
    skill: "Kỹ năng",
    creature: "Pet / Sinh vật",
    title: "Danh hiệu",
    shop: "Cửa hàng",
    shop_slot: "Món trong Shop",
    credit: "Món Shop Điểm",
}

type BackupDrawerDialogProps = {
    open: boolean
    onOpenChange: (open: boolean) => void
    onRestored: () => void
}

export function BackupDrawerDialog({
    open,
    onOpenChange,
    onRestored,
}: BackupDrawerDialogProps) {
    const [loading, setLoading] = useState(false)
    const [items, setItems] = useState<DeletedBackupItem[]>([])
    const [sqlPath, setSqlPath] = useState("")
    const [restoringId, setRestoringId] = useState<string | null>(null)

    const loadBackups = useCallback(async () => {
        setLoading(true)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorBackups),
                { cache: "no-store" }
            )
            const data = await res.json()
            if (res.ok && data.ok) {
                setItems((data.items || []) as DeletedBackupItem[])
                setSqlPath(data.sqlPath || "")
            }
        } catch {
            toast.error("Không thể tải danh sách backup")
        } finally {
            setLoading(false)
        }
    }, [])

    useEffect(() => {
        if (open) {
            void loadBackups()
        }
    }, [open, loadBackups])

    const handleRestore = async (backupId: string) => {
        setRestoringId(backupId)
        try {
            const res = await fetch(
                buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.gameEditorBackups),
                {
                    method: "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ backupId }),
                }
            )
            const data = await res.json()
            if (!res.ok || !data.ok) {
                throw new Error(data.message || "Không thể khôi phục bản ghi")
            }
            toast.success(data.message || "Đã khôi phục dữ liệu thành công")
            onRestored()
            void loadBackups()
        } catch (err) {
            toast.error(err instanceof Error ? err.message : "Lỗi khôi phục")
        } finally {
            setRestoringId(null)
        }
    }

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-h-[85vh] max-w-4xl overflow-y-auto">
                <DialogHeader>
                    <DialogTitle className="flex items-center gap-2">
                        <ArchiveRestore className="h-5 w-5" />
                        Kho Backup bản ghi đã xóa ({items.length})
                    </DialogTitle>
                </DialogHeader>

                {sqlPath ? (
                    <p className="text-xs text-muted-foreground">
                        File SQL dự phòng:{" "}
                        <span className="font-mono">{sqlPath}</span>
                    </p>
                ) : null}

                <div className="rounded-md border">
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead className="w-28">Loại</TableHead>
                                <TableHead className="w-20">ID gốc</TableHead>
                                <TableHead>Tên bản ghi</TableHead>
                                <TableHead className="w-44">Thời điểm xóa</TableHead>
                                <TableHead className="w-28 text-right">
                                    Khôi phục
                                </TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {loading ? (
                                <TableRow>
                                    <TableCell
                                        colSpan={5}
                                        className="py-6 text-center text-muted-foreground"
                                    >
                                        Đang tải kho backup...
                                    </TableCell>
                                </TableRow>
                            ) : items.length === 0 ? (
                                <TableRow>
                                    <TableCell
                                        colSpan={5}
                                        className="py-6 text-center text-muted-foreground"
                                    >
                                        Chưa có bản ghi nào bị xóa
                                    </TableCell>
                                </TableRow>
                            ) : (
                                items.map(item => (
                                    <TableRow key={item.backupId}>
                                        <TableCell>
                                            <Badge variant="outline">
                                                {ENTITY_LABELS[item.entityType] ||
                                                    item.entityType}
                                            </Badge>
                                        </TableCell>
                                        <TableCell className="font-mono text-xs">
                                            #{item.id}
                                        </TableCell>
                                        <TableCell>
                                            <div className="font-medium">
                                                {item.name}
                                            </div>
                                            {item.relatedRows &&
                                            item.relatedRows.length > 0 ? (
                                                <div className="text-xs text-muted-foreground">
                                                    Kèm {item.relatedRows.length}{" "}
                                                    dòng con ({item.relatedTable})
                                                </div>
                                            ) : null}
                                        </TableCell>
                                        <TableCell className="text-xs text-muted-foreground">
                                            {new Date(
                                                item.deletedAt
                                            ).toLocaleString("vi-VN")}
                                        </TableCell>
                                        <TableCell className="text-right">
                                            <Button
                                                type="button"
                                                size="sm"
                                                disabled={
                                                    restoringId === item.backupId
                                                }
                                                onClick={() =>
                                                    void handleRestore(
                                                        item.backupId
                                                    )
                                                }
                                            >
                                                <RotateCcw className="h-3.5 w-3.5" />
                                                {restoringId === item.backupId
                                                    ? "Đang phục hồi..."
                                                    : "Khôi phục"}
                                            </Button>
                                        </TableCell>
                                    </TableRow>
                                ))
                            )}
                        </TableBody>
                    </Table>
                </div>
            </DialogContent>
        </Dialog>
    )
}
