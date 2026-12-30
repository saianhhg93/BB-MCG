"use client"

import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"

type StatSelectProps = {
    label: string
    names: Record<number, string>
    stat: string
    amount: string
    onStatChange: (value: string) => void
    onAmountChange: (value: string) => void
}

export function StatSelect({
    label,
    names,
    stat,
    amount,
    onStatChange,
    onAmountChange,
}: StatSelectProps) {
    const current = stat || "0"
    const known = current === "0" || names[Number(current)] !== undefined
    return (
        <div className="space-y-1">
            <Label>{label}</Label>
            <div className="grid grid-cols-[2fr_1fr] gap-2">
                <Select value={current} onValueChange={onStatChange}>
                    <SelectTrigger>
                        <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                        <SelectItem value="0">Không có</SelectItem>
                        {known ? null : (
                            <SelectItem value={current}>
                                Chỉ số số {current}
                            </SelectItem>
                        )}
                        {Object.entries(names).map(([id, name]) => (
                            <SelectItem key={id} value={id}>
                                {name}
                            </SelectItem>
                        ))}
                    </SelectContent>
                </Select>
                <Input
                    type="number"
                    value={amount || "0"}
                    disabled={current === "0"}
                    onChange={e => onAmountChange(e.target.value)}
                    aria-label={`Giá trị ${label}`}
                />
            </div>
        </div>
    )
}
