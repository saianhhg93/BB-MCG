"use client"

import { FormEvent, useCallback, useEffect, useState } from "react"
import Link from "next/link"
import { Ban, KeyRound, Plus, Search, Unlock, UserPlus } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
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
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"

type CharacterSummary = {
    id: number
    name: string
    level: number
    is_online: boolean
}

type AccountRecord = {
    id: string
    username: string
    email: string | null
    vip_level: number
    gold: number
    is_banned: boolean
    ban_reason: string | null
    created_at: string
    last_login: string | null
    characters: CharacterSummary[]
}

export function AccountsManager() {
    const [accounts, setAccounts] = useState<AccountRecord[]>([])
    const [search, setSearch] = useState("")
    const [loading, setLoading] = useState(true)
    const [createOpen, setCreateOpen] = useState(false)
    const [resetTarget, setResetTarget] = useState<AccountRecord | null>(null)
    const [newUsername, setNewUsername] = useState("")
    const [newPassword, setNewPassword] = useState("")
    const [newEmail, setNewEmail] = useState("")
    const [resetPassword, setResetPassword] = useState("")
    const [submitting, setSubmitting] = useState(false)

    const loadAccounts = useCallback(async (query: string) => {
        setLoading(true)
        try {
            const url = query
                ? `/api/accounts?search=${encodeURIComponent(query)}`
                : "/api/accounts"
            const res = await fetch(url, { cache: "no-store" })
            const json = await res.json()
            if (!res.ok || !json.ok) {
                toast.error(json.message || json.error || "Không thể tải danh sách tài khoản")
                return
            }
            setAccounts(json.accounts ?? [])
        } catch {
            toast.error("Lỗi kết nối máy chủ khi tải tài khoản")
        } finally {
            setLoading(false)
        }
    }, [])

    useEffect(() => {
        loadAccounts("")
    }, [loadAccounts])

    async function handleCreate(e: FormEvent) {
        e.preventDefault()
        setSubmitting(true)
        try {
            const res = await fetch("/api/accounts", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({
                    username: newUsername.trim(),
                    password: newPassword,
                    email: newEmail.trim(),
                }),
            })
            const json = await res.json()
            if (!res.ok || !json.ok) {
                toast.error(json.message || json.error || "Không thể tạo tài khoản")
                return
            }
            toast.success(`Đã tạo tài khoản ${newUsername.trim()}`)
            setCreateOpen(false)
            setNewUsername("")
            setNewPassword("")
            setNewEmail("")
            await loadAccounts(search)
        } catch {
            toast.error("Không thể tạo tài khoản")
        } finally {
            setSubmitting(false)
        }
    }

    async function handleResetPassword(e: FormEvent) {
        e.preventDefault()
        if (!resetTarget) return
        setSubmitting(true)
        try {
            const res = await fetch("/api/accounts", {
                method: "PATCH",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({
                    accountId: resetTarget.id,
                    action: "reset_password",
                    newPassword: resetPassword,
                }),
            })
            const json = await res.json()
            if (!res.ok || !json.ok) {
                toast.error(json.message || json.error || "Không thể đặt lại mật khẩu")
                return
            }
            toast.success(`Đã đặt lại mật khẩu cho ${resetTarget.username}`)
            setResetTarget(null)
            setResetPassword("")
        } catch {
            toast.error("Lỗi khi đặt lại mật khẩu")
        } finally {
            setSubmitting(false)
        }
    }

    async function handleToggleBan(acc: AccountRecord) {
        try {
            const res = await fetch("/api/accounts", {
                method: "PATCH",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({
                    accountId: acc.id,
                    action: acc.is_banned ? "unban" : "ban",
                    banReason: acc.is_banned
                        ? undefined
                        : "Khóa từ bảng quản trị tài khoản",
                }),
            })
            const json = await res.json()
            if (!res.ok || !json.ok) {
                toast.error(json.message || json.error || "Không thể cập nhật trạng thái")
                return
            }
            toast.success(
                acc.is_banned
                    ? `Đã mở khóa tài khoản ${acc.username}`
                    : `Đã khóa tài khoản ${acc.username}`
            )
            await loadAccounts(search)
        } catch {
            toast.error("Lỗi khi cập nhật trạng thái tài khoản")
        }
    }

    return (
        <div className="space-y-6 p-6">
            <div className="flex flex-wrap items-center justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold tracking-tight">
                        Quản lý tài khoản
                    </h1>
                    <p className="text-sm text-muted-foreground">
                        Xem danh sách tài khoản, tạo tài khoản mới, đặt lại mật khẩu và khóa/mở khóa người chơi.
                    </p>
                </div>
                <Button onClick={() => setCreateOpen(true)}>
                    <UserPlus className="mr-2 h-4 w-4" />
                    Tạo tài khoản mới
                </Button>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Danh sách tài khoản ({accounts.length})</CardTitle>
                    <CardDescription>
                        Tìm kiếm theo tên tài khoản hoặc email.
                    </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <form
                        className="flex gap-2"
                        onSubmit={e => {
                            e.preventDefault()
                            loadAccounts(search)
                        }}
                    >
                        <div className="relative flex-1 max-w-sm">
                            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                            <Input
                                value={search}
                                onChange={e => setSearch(e.target.value)}
                                placeholder="Nhập tên tài khoản hoặc email..."
                                className="pl-9"
                            />
                        </div>
                        <Button type="submit" variant="secondary">
                            Tìm kiếm
                        </Button>
                    </form>

                    <div className="rounded-md border">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Tài khoản</TableHead>
                                    <TableHead>Email</TableHead>
                                    <TableHead>Nhân vật</TableHead>
                                    <TableHead>Trạng thái</TableHead>
                                    <TableHead className="text-right">
                                        Thao tác
                                    </TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {loading ? (
                                    <TableRow>
                                        <TableCell
                                            colSpan={5}
                                            className="py-8 text-center text-muted-foreground"
                                        >
                                            Đang tải danh sách tài khoản...
                                        </TableCell>
                                    </TableRow>
                                ) : accounts.length === 0 ? (
                                    <TableRow>
                                        <TableCell
                                            colSpan={5}
                                            className="py-8 text-center text-muted-foreground"
                                        >
                                            Chưa có tài khoản nào phù hợp.
                                        </TableCell>
                                    </TableRow>
                                ) : (
                                    accounts.map(acc => (
                                        <TableRow key={acc.id}>
                                            <TableCell className="font-medium">
                                                {acc.username}
                                            </TableCell>
                                            <TableCell className="text-muted-foreground">
                                                {acc.email || "—"}
                                            </TableCell>
                                            <TableCell>
                                                {acc.characters.length === 0 ? (
                                                    <span className="text-xs text-muted-foreground">
                                                        Chưa tạo nhân vật
                                                    </span>
                                                ) : (
                                                    <div className="flex flex-wrap gap-1.5">
                                                        {acc.characters.map(
                                                            ch => (
                                                                <Link
                                                                    key={ch.id}
                                                                    href={`/dashboard/players/${ch.id}`}
                                                                >
                                                                    <Badge
                                                                        variant={
                                                                            ch.is_online
                                                                                ? "default"
                                                                                : "secondary"
                                                                        }
                                                                    >
                                                                        {ch.name}{" "}
                                                                        (Lv.
                                                                        {
                                                                            ch.level
                                                                        }
                                                                        )
                                                                    </Badge>
                                                                </Link>
                                                            )
                                                        )}
                                                    </div>
                                                )}
                                            </TableCell>
                                            <TableCell>
                                                {acc.is_banned ? (
                                                    <Badge variant="destructive">
                                                        Đang khóa
                                                    </Badge>
                                                ) : (
                                                    <Badge variant="outline">
                                                        Hoạt động
                                                    </Badge>
                                                )}
                                            </TableCell>
                                            <TableCell className="text-right">
                                                <div className="flex justify-end gap-2">
                                                    <Button
                                                        size="sm"
                                                        variant="outline"
                                                        onClick={() =>
                                                            setResetTarget(acc)
                                                        }
                                                    >
                                                        <KeyRound className="mr-1.5 h-3.5 w-3.5" />
                                                        Đổi MK
                                                    </Button>
                                                    <Button
                                                        size="sm"
                                                        variant={
                                                            acc.is_banned
                                                                ? "secondary"
                                                                : "destructive"
                                                        }
                                                        onClick={() =>
                                                            handleToggleBan(acc)
                                                        }
                                                    >
                                                        {acc.is_banned ? (
                                                            <>
                                                                <Unlock className="mr-1.5 h-3.5 w-3.5" />
                                                                Mở khóa
                                                            </>
                                                        ) : (
                                                            <>
                                                                <Ban className="mr-1.5 h-3.5 w-3.5" />
                                                                Khóa
                                                            </>
                                                        )}
                                                    </Button>
                                                </div>
                                            </TableCell>
                                        </TableRow>
                                    ))
                                )}
                            </TableBody>
                        </Table>
                    </div>
                </CardContent>
            </Card>

            <Dialog open={createOpen} onOpenChange={setCreateOpen}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>Tạo tài khoản người chơi mới</DialogTitle>
                        <DialogDescription>
                            Tài khoản tạo từ đây có thể đăng nhập trực tiếp vào game.
                        </DialogDescription>
                    </DialogHeader>
                    <form onSubmit={handleCreate} className="space-y-4">
                        <div className="space-y-2">
                            <Label htmlFor="create-username">
                                Tên tài khoản (4–20 ký tự)
                            </Label>
                            <Input
                                id="create-username"
                                value={newUsername}
                                onChange={e => setNewUsername(e.target.value)}
                                minLength={4}
                                maxLength={20}
                                pattern="[a-zA-Z0-9_]{4,20}"
                                required
                            />
                        </div>
                        <div className="space-y-2">
                            <Label htmlFor="create-password">Mật khẩu</Label>
                            <Input
                                id="create-password"
                                type="password"
                                value={newPassword}
                                onChange={e => setNewPassword(e.target.value)}
                                minLength={6}
                                maxLength={64}
                                required
                            />
                        </div>
                        <div className="space-y-2">
                            <Label htmlFor="create-email">
                                Email (tùy chọn)
                            </Label>
                            <Input
                                id="create-email"
                                type="email"
                                value={newEmail}
                                onChange={e => setNewEmail(e.target.value)}
                            />
                        </div>
                        <DialogFooter>
                            <Button
                                type="button"
                                variant="outline"
                                onClick={() => setCreateOpen(false)}
                            >
                                Hủy
                            </Button>
                            <Button type="submit" disabled={submitting}>
                                <Plus className="mr-1.5 h-4 w-4" />
                                {submitting ? "Đang tạo..." : "Tạo tài khoản"}
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>

            <Dialog
                open={Boolean(resetTarget)}
                onOpenChange={open => !open && setResetTarget(null)}
            >
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>
                            Đặt lại mật khẩu: {resetTarget?.username}
                        </DialogTitle>
                        <DialogDescription>
                            Nhập mật khẩu mới cho tài khoản này (tối thiểu 6 ký tự).
                        </DialogDescription>
                    </DialogHeader>
                    <form onSubmit={handleResetPassword} className="space-y-4">
                        <div className="space-y-2">
                            <Label htmlFor="reset-pw">Mật khẩu mới</Label>
                            <Input
                                id="reset-pw"
                                type="password"
                                value={resetPassword}
                                onChange={e => setResetPassword(e.target.value)}
                                minLength={6}
                                maxLength={64}
                                required
                            />
                        </div>
                        <DialogFooter>
                            <Button
                                type="button"
                                variant="outline"
                                onClick={() => setResetTarget(null)}
                            >
                                Hủy
                            </Button>
                            <Button type="submit" disabled={submitting}>
                                {submitting
                                    ? "Đang lưu..."
                                    : "Xác nhận đổi mật khẩu"}
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>
        </div>
    )
}
