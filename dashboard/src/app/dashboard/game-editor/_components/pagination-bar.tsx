"use client"

import { ChevronLeft, ChevronRight } from "lucide-react"

import { Button } from "@/components/ui/button"

type PaginationBarProps = {
    page: number
    pageSize: number
    total: number
    onPageChange: (nextPage: number) => void
}

export function PaginationBar({
    page,
    pageSize,
    total,
    onPageChange,
}: PaginationBarProps) {
    const totalPages = Math.max(1, Math.ceil(total / pageSize))
    const start = total === 0 ? 0 : (page - 1) * pageSize + 1
    const end = Math.min(total, page * pageSize)

    return (
        <div className="flex flex-wrap items-center justify-between gap-2 pt-3 text-xs text-muted-foreground">
            <span>
                Hiển thị {start}–{end} / {total.toLocaleString("vi-VN")} bản ghi
            </span>
            <div className="flex items-center gap-2">
                <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={page <= 1}
                    onClick={() => onPageChange(page - 1)}
                >
                    <ChevronLeft className="h-4 w-4" />
                    Trước
                </Button>
                <span className="min-w-[80px] text-center font-medium text-foreground">
                    Trang {page} / {totalPages}
                </span>
                <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={page >= totalPages}
                    onClick={() => onPageChange(page + 1)}
                >
                    Sau
                    <ChevronRight className="h-4 w-4" />
                </Button>
            </div>
        </div>
    )
}
