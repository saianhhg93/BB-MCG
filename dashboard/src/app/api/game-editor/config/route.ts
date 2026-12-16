import { NextRequest, NextResponse } from "next/server"

import {
    recordRowDeleteOverride,
    recordRowUpsertOverride,
} from "@/lib/server/admin-overrides-seed"
import {
    badRequest,
    internalError,
    requireAdminSession,
} from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

type GroupName = "tuning" | "server" | "gm"

const GROUP_TABLES: Record<GroupName, string> = {
    tuning: "game_tuning",
    server: "server_settings",
    gm: "gm_settings",
}

function assertGroup(value: unknown): GroupName {
    if (value === "tuning" || value === "server" || value === "gm") {
        return value
    }
    throw new Error("Nhóm cấu hình không hợp lệ (tuning | server | gm)")
}

function validateKey(raw: unknown): string {
    const key = String(raw || "").trim()
    if (!key) throw new Error("Khóa cấu hình (key) không được để trống")
    if (key.length > 64) throw new Error("Khóa cấu hình tối đa 64 ký tự")
    if (!/^[a-z0-9_]+$/i.test(key)) {
        throw new Error("Khóa cấu hình chỉ cho phép [a-z0-9_]")
    }
    return key
}

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const admin = createAdminClient()
        const [tuningRes, serverRes, gmRes] = await Promise.all([
            admin.rpc("list_game_tuning"),
            admin.rpc("list_server_settings"),
            admin.rpc("list_gm_settings"),
        ])

        if (tuningRes.error) throw new Error(tuningRes.error.message)
        if (serverRes.error) throw new Error(serverRes.error.message)
        if (gmRes.error) throw new Error(gmRes.error.message)

        return NextResponse.json({
            ok: true,
            tuning: tuningRes.data || [],
            server: serverRes.data || [],
            gm: gmRes.data || [],
        })
    } catch (error) {
        return internalError(error, "Không thể tải cấu hình server")
    }
}

export async function PATCH(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    let body: Record<string, unknown>
    try {
        body = (await request.json()) as Record<string, unknown>
    } catch {
        return badRequest("Payload JSON không hợp lệ")
    }

    let group: GroupName
    let key: string
    try {
        group = assertGroup(body.group)
        key = validateKey(body.key)
    } catch (err) {
        return badRequest(err instanceof Error ? err.message : "Tham số không hợp lệ")
    }

    if (body.value === undefined) {
        return badRequest("Thiếu giá trị cấu hình (value)")
    }

    const description =
        body.description !== undefined
            ? String(body.description).trim() || null
            : null
    let category: string | null = null
    if (group === "tuning") {
        const rawCat = String(body.category || "rates").trim()
        if (!["rates", "events", "features"].includes(rawCat)) {
            return badRequest("category của game_tuning phải là rates | events | features")
        }
        category = rawCat
    }

    try {
        const admin = createAdminClient()
        const table = GROUP_TABLES[group]
        const { error: setError } = await admin.rpc("set_kv_setting", {
            p_table: table,
            p_key: key,
            p_value: body.value,
            p_description: description,
            p_category: category,
        })
        if (setError) throw new Error(setError.message)

        const { data: row, error: fetchError } = await admin
            .from(table)
            .select("*")
            .eq("key", key)
            .single()
        if (fetchError) throw new Error(fetchError.message)

        await recordRowUpsertOverride({
            schema: "public",
            table,
            conflictColumn: "key",
            row: row as Record<string, unknown>,
            jsonbColumns: ["value"],
        })

        return NextResponse.json({
            ok: true,
            group,
            item: row,
            message: `Đã lưu cấu hình ${table}.${key} và đồng bộ file seed bảo lưu`,
        })
    } catch (error) {
        return internalError(error, "Không thể cập nhật cấu hình server")
    }
}

export async function DELETE(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    let body: Record<string, unknown>
    try {
        body = (await request.json()) as Record<string, unknown>
    } catch {
        return badRequest("Payload JSON không hợp lệ")
    }

    let group: GroupName
    let key: string
    try {
        group = assertGroup(body.group)
        key = validateKey(body.key)
    } catch (err) {
        return badRequest(err instanceof Error ? err.message : "Tham số không hợp lệ")
    }

    try {
        const admin = createAdminClient()
        const table = GROUP_TABLES[group]
        const { data, error } = await admin.rpc("delete_kv_setting", {
            p_table: table,
            p_key: key,
        })
        if (error) throw new Error(error.message)
        if (data !== true) {
            return badRequest(`Không tìm thấy khóa ${key} trong ${table}`)
        }

        await recordRowDeleteOverride({
            schema: "public",
            table,
            pkColumn: "key",
            pkValue: key,
        })

        return NextResponse.json({
            ok: true,
            group,
            key,
            message: `Đã xóa cấu hình ${table}.${key}`,
        })
    } catch (error) {
        return internalError(error, "Không thể xóa cấu hình server")
    }
}
