"use client"

import { useState } from "react"
import { Megaphone } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { getErrorMessage } from "@/services/api"
import { adminNoticeService } from "@/services/admin-notice.service"

const MAX_LENGTH = 1024
const SENDER_COLOR = "#3399FF"
const MESSAGE_COLOR = "#FFFFFF"

export default function BroadcastPage() {
    const [message, setMessage] = useState("")
    const [senderColor, setSenderColor] = useState(SENDER_COLOR)
    const [messageColor, setMessageColor] = useState(MESSAGE_COLOR)
    const [sending, setSending] = useState(false)

    const send = async () => {
        setSending(true)
        try {
            await adminNoticeService.broadcast({
                message: message.trim(),
                senderColor,
                messageColor,
            })
            toast.success("Đã gửi thông báo tới mọi người đang chơi")
            setMessage("")
        } catch (error) {
            toast.error(getErrorMessage(error))
        } finally {
            setSending(false)
        }
    }

    return (
        <Card className="max-w-2xl">
            <CardHeader>
                <CardTitle>Gửi thông báo ngay</CardTitle>
                <CardDescription>
                    Hiện trong khung chat của mọi người đang chơi. Muốn hẹn giờ
                    hoặc lặp lại, dùng mục Sự kiện & hệ số.
                </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
                <div className="space-y-1.5">
                    <Label htmlFor="notice">Nội dung</Label>
                    <Textarea
                        id="notice"
                        rows={4}
                        maxLength={MAX_LENGTH}
                        value={message}
                        onChange={event => setMessage(event.target.value)}
                    />
                    <p className="text-xs text-muted-foreground">
                        Còn {MAX_LENGTH - message.length} ký tự
                    </p>
                </div>
                <div className="flex flex-wrap gap-6">
                    {(
                        [
                            ["Màu người gửi", senderColor, setSenderColor],
                            ["Màu nội dung", messageColor, setMessageColor],
                        ] as const
                    ).map(([label, value, change]) => (
                        <Label key={label} className="flex items-center gap-2">
                            {label}
                            <Input
                                type="color"
                                className="h-9 w-14 p-1"
                                value={value}
                                onChange={event => change(event.target.value)}
                            />
                        </Label>
                    ))}
                </div>
                <div className="rounded-md bg-neutral-900 p-3 text-sm">
                    <span style={{ color: senderColor }}>[Hệ thống] </span>
                    <span style={{ color: messageColor }}>
                        {message.trim() || "Nội dung xem trước"}
                    </span>
                </div>
                <Button
                    disabled={sending || !message.trim()}
                    onClick={() => void send()}
                >
                    <Megaphone className="mr-2 h-4 w-4" />
                    {sending ? "Đang gửi…" : "Gửi"}
                </Button>
            </CardContent>
        </Card>
    )
}
