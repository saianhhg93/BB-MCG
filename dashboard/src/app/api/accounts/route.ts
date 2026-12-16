import crypto from "crypto"
import { NextRequest } from "next/server"
import { jsonError, jsonSuccess } from "@/lib/api/response"
import { createAdminClient } from "@/lib/supabase/admin"
import { readAdminSessionFromRequest } from "@/lib/server/admin-session"

const USERNAME_PATTERN = /^[a-zA-Z0-9_]{4,20}$/

type AccountRow = {
    id: string
    username: string
    email: string | null
    vip_level: number
    gold: number
    is_banned: boolean
    ban_reason: string | null
    created_at: string
    last_login: string | null
}

type CharacterSummary = {
    id: number
    account_id: string
    name: string
    level: number
    is_online: boolean
}

export async function GET(request: NextRequest) {
    const session = await readAdminSessionFromRequest(request)
    if (!session) {
        return jsonError({
            code: "UNAUTHORIZED",
            message: "Yêu cầu đăng nhập quản trị viên.",
            status: 401,
        })
    }

    const search = (request.nextUrl.searchParams.get("search") ?? "").trim()
    const db = createAdminClient()

    let query = db
        .from("accounts")
        .select(
            "id, username, email, vip_level, gold, is_banned, ban_reason, created_at, last_login"
        )
        .order("created_at", { ascending: false })
        .limit(100)

    if (search) {
        query = query.or(
            `username.ilike.%${search}%,email.ilike.%${search}%`
        )
    }

    const { data: accounts, error } = await query
    if (error) {
        return jsonError({
            code: "DB_ERROR",
            message: "Không thể tải danh sách tài khoản.",
            status: 500,
        })
    }

    const accountRows = (accounts ?? []) as AccountRow[]
    const accountIds = accountRows.map(acc => acc.id)
    const charactersByAccount = new Map<string, CharacterSummary[]>()

    if (accountIds.length > 0) {
        const { data: chars } = await db
            .schema("player")
            .from("characters")
            .select("id, account_id, name, level, is_online")
            .in("account_id", accountIds)

        for (const ch of (chars ?? []) as CharacterSummary[]) {
            const list = charactersByAccount.get(ch.account_id) ?? []
            list.push(ch)
            charactersByAccount.set(ch.account_id, list)
        }
    }

    const result = accountRows.map(acc => ({
        ...acc,
        characters: charactersByAccount.get(acc.id) ?? [],
    }))

    return jsonSuccess({ ok: true, accounts: result })
}

export async function POST(request: NextRequest) {
    const session = await readAdminSessionFromRequest(request)
    if (!session) {
        return jsonError({
            code: "UNAUTHORIZED",
            message: "Yêu cầu đăng nhập quản trị viên.",
            status: 401,
        })
    }

    let body: {
        username?: string
        password?: string
        email?: string
        vip_level?: number
        gold?: number
    }
    try {
        body = await request.json()
    } catch {
        return jsonError({
            code: "BAD_REQUEST",
            message: "Dữ liệu không hợp lệ.",
            status: 400,
        })
    }

    const username = (body.username ?? "").trim()
    const password = body.password ?? ""
    const email = (body.email ?? "").trim()
    const vipLevel = Number.isFinite(body.vip_level)
        ? Math.max(0, Number(body.vip_level))
        : 0
    const gold = Number.isFinite(body.gold) ? Math.max(0, Number(body.gold)) : 0

    if (!USERNAME_PATTERN.test(username)) {
        return jsonError({
            code: "INVALID_USERNAME",
            message: "Tên tài khoản phải dài 4–20 ký tự (chữ cái, số, dấu _).",
            status: 400,
        })
    }
    if (password.length < 6 || password.length > 64) {
        return jsonError({
            code: "INVALID_PASSWORD",
            message: "Mật khẩu phải từ 6 đến 64 ký tự.",
            status: 400,
        })
    }

    const db = createAdminClient()
    const { data: existing } = await db
        .from("accounts")
        .select("id")
        .ilike("username", username)
        .maybeSingle()

    if (existing) {
        return jsonError({
            code: "CONFLICT",
            message: "Tên tài khoản này đã tồn tại.",
            status: 409,
        })
    }

    const passwordHash = crypto.createHash("md5").update(password).digest("hex")
    const secondaryPasswordHash = crypto.createHash("md5").update("123456").digest("hex")
    const { data: created, error } = await db
        .from("accounts")
        .insert({
            username,
            password_hash: passwordHash,
            secondary_password: secondaryPasswordHash,
            email: email || null,
            vip_level: vipLevel,
            gold,
            is_banned: false,
        })
        .select(
            "id, username, email, vip_level, gold, is_banned, ban_reason, created_at, last_login"
        )
        .single()

    if (error) {
        return jsonError({
            code: "DB_ERROR",
            message: "Không thể tạo tài khoản mới.",
            status: 500,
        })
    }

    return jsonSuccess({ ok: true, account: { ...created, characters: [] } }, 201)
}

export async function PATCH(request: NextRequest) {
    const session = await readAdminSessionFromRequest(request)
    if (!session) {
        return jsonError({
            code: "UNAUTHORIZED",
            message: "Yêu cầu đăng nhập quản trị viên.",
            status: 401,
        })
    }

    let body: {
        accountId?: string
        action?: "reset_password" | "ban" | "unban"
        newPassword?: string
        banReason?: string
    }
    try {
        body = await request.json()
    } catch {
        return jsonError({
            code: "BAD_REQUEST",
            message: "Dữ liệu không hợp lệ.",
            status: 400,
        })
    }

    const accountId = (body.accountId ?? "").trim()
    if (!accountId || !body.action) {
        return jsonError({
            code: "BAD_REQUEST",
            message: "Thiếu thông tin tài khoản hoặc thao tác.",
            status: 400,
        })
    }

    const db = createAdminClient()

    if (body.action === "reset_password") {
        const newPassword = body.newPassword ?? ""
        if (newPassword.length < 6 || newPassword.length > 64) {
            return jsonError({
                code: "INVALID_PASSWORD",
                message: "Mật khẩu mới phải từ 6 đến 64 ký tự.",
                status: 400,
            })
        }
        const passwordHash = crypto
            .createHash("md5")
            .update(newPassword)
            .digest("hex")

        const { error } = await db
            .from("accounts")
            .update({ password_hash: passwordHash })
            .eq("id", accountId)

        if (error) {
            return jsonError({
                code: "DB_ERROR",
                message: "Không thể đặt lại mật khẩu.",
                status: 500,
            })
        }
        return jsonSuccess({ ok: true, message: "Đã đặt lại mật khẩu thành công." })
    }

    if (body.action === "ban") {
        const reason = (body.banReason ?? "").trim() || "Khóa bởi quản trị viên"
        const { error } = await db
            .from("accounts")
            .update({ is_banned: true, ban_reason: reason })
            .eq("id", accountId)

        if (error) {
            return jsonError({
                code: "DB_ERROR",
                message: "Không thể khóa tài khoản.",
                status: 500,
            })
        }
        return jsonSuccess({ ok: true, message: "Đã khóa tài khoản." })
    }

    if (body.action === "unban") {
        const { error } = await db
            .from("accounts")
            .update({ is_banned: false, ban_reason: null, ban_expiry: null })
            .eq("id", accountId)

        if (error) {
            return jsonError({
                code: "DB_ERROR",
                message: "Không thể mở khóa tài khoản.",
                status: 500,
            })
        }
        return jsonSuccess({ ok: true, message: "Đã mở khóa tài khoản." })
    }

    return jsonError({
        code: "BAD_REQUEST",
        message: "Thao tác không được hỗ trợ.",
        status: 400,
    })
}
