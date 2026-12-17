import crypto from "crypto"
import { NextRequest } from "next/server"
import { jsonError, jsonSuccess } from "@/lib/api/response"
import { createAdminClient } from "@/lib/supabase/admin"

export async function POST(request: NextRequest) {
    let body: {
        username?: string
        oldPassword?: string
        newPassword?: string
        confirmPassword?: string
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
    const oldPassword = body.oldPassword ?? ""
    const newPassword = body.newPassword ?? ""
    const confirmPassword = body.confirmPassword ?? ""

    if (!username || !oldPassword) {
        return jsonError({
            code: "BAD_REQUEST",
            message: "Vui lòng nhập đầy đủ tên tài khoản và mật khẩu cũ.",
            status: 400,
        })
    }

    if (newPassword.length < 6 || newPassword.length > 64) {
        return jsonError({
            code: "INVALID_PASSWORD",
            message: "Mật khẩu mới phải có độ dài từ 6 đến 64 ký tự.",
            status: 400,
        })
    }

    if (newPassword !== confirmPassword) {
        return jsonError({
            code: "PASSWORD_MISMATCH",
            message: "Mật khẩu mới xác nhận không khớp.",
            status: 400,
        })
    }

    const oldMd5 = crypto.createHash("md5").update(oldPassword).digest("hex")
    const newMd5 = crypto.createHash("md5").update(newPassword).digest("hex")

    const db = createAdminClient()
    const { data: verified, error: rpcError } = await db.rpc(
        "verify_account_password",
        {
            p_username: username,
            p_md5_password: oldMd5,
        }
    )

    if (rpcError) {
        return jsonError({
            code: "DB_ERROR",
            message: "Không thể xác thực mật khẩu cũ.",
            status: 500,
        })
    }

    if (!verified) {
        return jsonError({
            code: "UNAUTHORIZED",
            message: "Tên tài khoản hoặc mật khẩu cũ không chính xác.",
            status: 401,
        })
    }

    const { error: updateError } = await db
        .from("accounts")
        .update({ password_hash: newMd5 })
        .or(
            `username.ilike.${username.replace(/[%(),*\\]/g, "")},email.ilike.${username.replace(/[%(),*\\]/g, "")}`
        )

    if (updateError) {
        return jsonError({
            code: "DB_ERROR",
            message: "Không thể cập nhật mật khẩu mới.",
            status: 500,
        })
    }

    return jsonSuccess({
        ok: true,
        message:
            "Đổi mật khẩu thành công! Vui lòng sử dụng mật khẩu mới khi đăng nhập.",
    })
}
