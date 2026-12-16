import crypto from "crypto"
import { NextRequest } from "next/server"
import { jsonError, jsonSuccess } from "@/lib/api/response"
import { createAdminClient } from "@/lib/supabase/admin"

const USERNAME_PATTERN = /^[a-zA-Z0-9_]{4,20}$/

export async function POST(request: NextRequest) {
    let body: {
        username?: string
        password?: string
        confirmPassword?: string
        email?: string
    }
    try {
        body = await request.json()
    } catch {
        return jsonError({
            code: "BAD_REQUEST",
            message: "Dữ liệu gửi lên không hợp lệ.",
            status: 400,
        })
    }

    const username = (body.username ?? "").trim()
    const password = body.password ?? ""
    const confirmPassword = body.confirmPassword ?? ""
    const email = (body.email ?? "").trim()

    if (!USERNAME_PATTERN.test(username)) {
        return jsonError({
            code: "INVALID_USERNAME",
            message:
                "Tên tài khoản phải dài từ 4 đến 20 ký tự, chỉ gồm chữ cái, số hoặc dấu gạch dưới (_).",
            status: 400,
        })
    }

    if (password.length < 6 || password.length > 64) {
        return jsonError({
            code: "INVALID_PASSWORD",
            message: "Mật khẩu phải có độ dài từ 6 đến 64 ký tự.",
            status: 400,
        })
    }

    if (password !== confirmPassword) {
        return jsonError({
            code: "PASSWORD_MISMATCH",
            message: "Mật khẩu xác nhận không khớp.",
            status: 400,
        })
    }

    if (email && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
        return jsonError({
            code: "INVALID_EMAIL",
            message: "Địa chỉ email không đúng định dạng.",
            status: 400,
        })
    }

    const db = createAdminClient()
    const { data: existing, error: lookupError } = await db
        .from("accounts")
        .select("id")
        .ilike("username", username)
        .maybeSingle()

    if (lookupError) {
        return jsonError({
            code: "DB_ERROR",
            message: "Không thể kiểm tra tài khoản lúc này.",
            status: 500,
        })
    }

    if (existing) {
        return jsonError({
            code: "CONFLICT",
            message: "Tên tài khoản này đã tồn tại. Vui lòng chọn tên khác.",
            status: 409,
        })
    }

    const passwordHash = crypto.createHash("md5").update(password).digest("hex")
    const secondaryPasswordHash = crypto.createHash("md5").update("123456").digest("hex")

    const { error: insertError } = await db.from("accounts").insert({
        username,
        password_hash: passwordHash,
        secondary_password: secondaryPasswordHash,
        email: email || null,
        vip_level: 0,
        gold: 0,
        is_banned: false,
    })

    if (insertError) {
        if (insertError.code === "23505") {
            return jsonError({
                code: "CONFLICT",
                message: "Tên tài khoản này đã tồn tại.",
                status: 409,
            })
        }
        return jsonError({
            code: "DB_ERROR",
            message: "Không thể tạo tài khoản. Vui lòng thử lại.",
            status: 500,
        })
    }

    return jsonSuccess(
        {
            ok: true,
            username,
            message:
                "Đăng ký tài khoản thành công! Bạn có thể đăng nhập vào game ngay.",
        },
        201
    )
}
