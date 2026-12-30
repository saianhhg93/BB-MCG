import { NextRequest } from "next/server"

import { jsonError, jsonSuccess } from "@/lib/api/response"
import { adminLoginLimiter } from "@/lib/server/attempt-limiter"
import { createClient } from "@/lib/supabase/server"

export async function POST(request: NextRequest) {
    let body: { email?: unknown; password?: unknown }
    try {
        body = await request.json()
    } catch {
        body = {}
    }
    const email =
        typeof body?.email === "string" ? body.email.trim().toLowerCase() : ""
    const password = typeof body?.password === "string" ? body.password : ""
    if (!email || !password) {
        return jsonError({
            code: "BAD_REQUEST",
            message: "Vui lòng nhập email và mật khẩu.",
            status: 400,
        })
    }

    if (adminLoginLimiter.isBlocked(email)) {
        return jsonError({
            code: "TOO_MANY_ATTEMPTS",
            message: "Sai quá nhiều lần. Vui lòng thử lại sau 15 phút.",
            status: 429,
        })
    }
    adminLoginLimiter.record(email)

    const supabase = await createClient()
    const { error } = await supabase.auth.signInWithPassword({
        email,
        password,
    })
    if (error) {
        const unavailable = !error.status || error.status >= 500
        return jsonError({
            code: unavailable ? "AUTH_UNAVAILABLE" : "UNAUTHORIZED",
            message: unavailable
                ? "Không kết nối được máy chủ xác thực."
                : "Email hoặc mật khẩu không chính xác.",
            status: unavailable ? 502 : 401,
        })
    }

    const { data: isAdmin } = await supabase.rpc("is_admin")
    if (isAdmin !== true) {
        await supabase.auth.signOut({ scope: "local" })
        return jsonError({
            code: "FORBIDDEN",
            message: "Tài khoản này không có quyền quản trị.",
            status: 403,
        })
    }

    adminLoginLimiter.clear(email)
    return jsonSuccess({ ok: true })
}

export async function DELETE() {
    const supabase = await createClient()
    await supabase.auth.signOut({ scope: "local" })
    return jsonSuccess({ ok: true })
}
