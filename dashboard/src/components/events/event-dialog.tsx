"use client"

import { type FormEvent, useState } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
    Select,
    SelectContent,
    SelectItem,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import {
    type GMEvent,
    type GMEventInput,
    fromGameInput,
    parseGMEvent,
    toGameInput,
} from "@/lib/gm-events"
import { getErrorMessage } from "@/services/api"

const EFFECTS = [
    { key: "exp_multiplier", label: "Kinh nghiệm (×)", min: 1, max: 10, step: 0.1 },
    { key: "silver_multiplier", label: "Bạc (×)", min: 1, max: 10, step: 0.1 },
    { key: "drop_multiplier", label: "Rơi đồ (×)", min: 1, max: 10, step: 0.1 },
    { key: "upgrade_multiplier", label: "Tỉ lệ cường hoá (×)", min: 1, max: 3, step: 0.05 },
    { key: "shop_discount", label: "Giảm giá shop vàng (%)", min: 0, max: 90, step: 1 },
] as const

type EventDialogProps = {
    open: boolean
    event: GMEvent | null
    busy: boolean
    onOpenChange: (open: boolean) => void
    onSave: (input: GMEventInput) => Promise<void>
}

export function EventDialog({
    open,
    event,
    busy,
    onOpenChange,
    onSave,
}: EventDialogProps) {
    const [form, setForm] = useState<Record<string, string>>(() => ({
        name: event?.name ?? "",
        message: event?.message ?? "",
        starts_at: toGameInput(event?.starts_at ?? null),
        ends_at: toGameInput(event?.ends_at ?? null),
        repeat_days: String(event?.repeat_days ?? 0),
        repeat_until: toGameInput(event?.repeat_until ?? null),
        ...Object.fromEntries(
            EFFECTS.map(({ key, min }) => [key, String(event?.[key] ?? min)])
        ),
    }))
    const set = (key: string, value: string) =>
        setForm(current => ({ ...current, [key]: value }))

    const submit = (submitted: FormEvent) => {
        submitted.preventDefault()
        try {
            const input = parseGMEvent({
                name: form.name,
                message: form.message,
                starts_at: fromGameInput(form.starts_at),
                ends_at: fromGameInput(form.ends_at),
                repeat_days: Number(form.repeat_days),
                repeat_until: fromGameInput(form.repeat_until),
                enabled: event?.enabled ?? true,
                ...Object.fromEntries(
                    EFFECTS.map(({ key }) => [
                        key,
                        form[key] === "" ? Number.NaN : Number(form[key]),
                    ])
                ),
            })
            void onSave(input)
        } catch (error) {
            toast.error(getErrorMessage(error))
        }
    }

    const field = (
        key: string,
        label: string,
        props: React.ComponentProps<typeof Input> = {}
    ) => (
        <div className="space-y-1.5" key={key}>
            <Label htmlFor={`event-${key}`}>{label}</Label>
            <Input
                id={`event-${key}`}
                value={form[key]}
                onChange={change => set(key, change.target.value)}
                {...props}
            />
        </div>
    )

    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-h-[90vh] max-w-2xl overflow-y-auto">
                <form onSubmit={submit} className="space-y-4">
                    <DialogHeader>
                        <DialogTitle>
                            {event ? "Sửa sự kiện" : "Tạo sự kiện"}
                        </DialogTitle>
                        <DialogDescription>
                            Nhập theo giờ Việt Nam. Có hiệu lực ngay trong game,
                            không cần khởi động lại máy chủ.
                        </DialogDescription>
                    </DialogHeader>
                    {field("name", "Tên sự kiện", { maxLength: 80, required: true })}
                    <div className="grid gap-4 sm:grid-cols-2">
                        {field("starts_at", "Bắt đầu", {
                            type: "datetime-local",
                            required: true,
                        })}
                        {field("ends_at", "Kết thúc", {
                            type: "datetime-local",
                            required: true,
                        })}
                        <div className="space-y-1.5">
                            <Label htmlFor="event-repeat">Lặp lại</Label>
                            <Select
                                value={form.repeat_days}
                                onValueChange={value => set("repeat_days", value)}
                            >
                                <SelectTrigger id="event-repeat">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectItem value="0">Một lần</SelectItem>
                                    <SelectItem value="1">Hàng ngày</SelectItem>
                                    <SelectItem value="7">Hàng tuần</SelectItem>
                                </SelectContent>
                            </Select>
                        </div>
                        {form.repeat_days === "0"
                            ? null
                            : field("repeat_until", "Ngừng lặp từ (để trống: mãi mãi)", {
                                  type: "datetime-local",
                              })}
                        {EFFECTS.map(({ key, label, min, max, step }) =>
                            field(key, label, { type: "number", min, max, step })
                        )}
                    </div>
                    <div className="space-y-1.5">
                        <Label htmlFor="event-message">
                            Thông báo trong game (tuỳ chọn)
                        </Label>
                        <Textarea
                            id="event-message"
                            value={form.message}
                            maxLength={200}
                            onChange={change => set("message", change.target.value)}
                        />
                    </div>
                    <p className="text-xs text-muted-foreground">
                        Giảm giá áp dụng cho các shop bán bằng vàng. Hộp mở ra vàng
                        hoặc Kim Phiếu luôn giữ nguyên giá.
                    </p>
                    <DialogFooter>
                        <Button type="submit" disabled={busy}>
                            Lưu
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    )
}
