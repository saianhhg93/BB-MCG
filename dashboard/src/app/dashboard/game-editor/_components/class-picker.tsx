"use client"

import { Button } from "@/components/ui/button"
import { Label } from "@/components/ui/label"

import {
    CLASS_OPTIONS,
    formatReqClassNames,
    parseReqClass,
    serializeReqClass,
} from "../_lib/constants"

type ClassPickerProps = {
    value: string
    onChange: (nextValue: string) => void
    label?: string
}

export function ClassPicker({
    value,
    onChange,
    label = "Nghề nghiệp yêu cầu (req_class)",
}: ClassPickerProps) {
    const { classIds, extraTokens } = parseReqClass(value)

    const toggleClass = (id: number) => {
        const exists = classIds.includes(id)
        const nextIds = exists
            ? classIds.filter(c => c !== id)
            : [...classIds, id]
        onChange(serializeReqClass(nextIds, extraTokens))
    }

    const selectAll = () => {
        onChange(
            serializeReqClass(
                CLASS_OPTIONS.map(c => c.id),
                extraTokens
            )
        )
    }

    const clearAll = () => {
        onChange(serializeReqClass([], extraTokens))
    }

    return (
        <div className="space-y-2 rounded-md border bg-muted/20 p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <Label className="text-xs font-semibold">{label}</Label>
                <div className="flex gap-1.5">
                    <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        className="h-6 px-2 text-[11px]"
                        onClick={selectAll}
                    >
                        Chọn tất cả (6 nghề)
                    </Button>
                    <Button
                        type="button"
                        size="sm"
                        variant="ghost"
                        className="h-6 px-2 text-[11px]"
                        onClick={clearAll}
                    >
                        Không giới hạn
                    </Button>
                </div>
            </div>

            <div className="flex flex-wrap gap-1.5">
                {CLASS_OPTIONS.map(cls => {
                    const active = classIds.includes(cls.id)
                    return (
                        <Button
                            key={cls.id}
                            type="button"
                            size="sm"
                            variant={active ? "default" : "outline"}
                            onClick={() => toggleClass(cls.id)}
                            className="h-7 px-2.5 text-xs"
                        >
                            {cls.name}
                        </Button>
                    )
                })}
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] text-muted-foreground">
                <span>
                    Hiển thị:{" "}
                    <strong className="text-foreground">
                        {formatReqClassNames(value)}
                    </strong>
                </span>
                <span className="font-mono">
                    Lưu DB: {value || "(trống)"}
                </span>
            </div>
        </div>
    )
}
