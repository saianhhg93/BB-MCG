import { NextRequest, NextResponse } from "next/server"

import { appendDeleteBackup } from "@/lib/server/admin-delete-backup"
import {
    recordRowDeleteOverride,
    recordRowUpsertOverride,
} from "@/lib/server/admin-overrides-seed"
import {
    asInt,
    asString,
    badRequest,
    internalError,
    parsePagination,
    requireAdminSession,
} from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

const BUFF_PROP_FIELDS = [
    "prop1",
    "prop_num1",
    "prop2",
    "prop_num2",
    "prop3",
    "prop_num3",
    "prop4",
    "prop_num4",
    "effect_time",
    "percent_flag",
] as const

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const sp = request.nextUrl.searchParams
        const q = (sp.get("q") || "").trim()
        const { page, pageSize, from, to } = parsePagination(sp, 20)

        const admin = createAdminClient()
        let query = admin
            .schema("data")
            .from("data_tbl_title")
            .select("*", { count: "exact" })

        if (q) {
            const numericId = Number.parseInt(q, 10)
            if (/^\d+$/.test(q) && Number.isFinite(numericId)) {
                query = query.or(
                    `id.eq.${numericId},n.ilike.%${q}%,i.ilike.%${q}%`
                )
            } else {
                query = query.or(`n.ilike.%${q}%,i.ilike.%${q}%`)
            }
        }

        const { data, count, error } = await query
            .order("id", { ascending: true })
            .range(from, to)

        if (error) throw new Error(error.message)

        const rows = (data || []) as Array<Record<string, unknown>>
        const buffIds = Array.from(
            new Set(
                rows.map(r => asInt(r.buff_id ?? r.b)).filter(id => id > 0)
            )
        )

        const buffMap = new Map<number, Record<string, unknown>>()
        if (buffIds.length > 0) {
            const { data: buffRows } = await admin
                .schema("data")
                .from("data_tbl_buff")
                .select(
                    "id, name, description, icon_code, effect_time, percent_flag, prop1, prop_num1, prop2, prop_num2, prop3, prop_num3, prop4, prop_num4"
                )
                .in("id", buffIds)
            for (const b of (buffRows || []) as Array<Record<string, unknown>>) {
                buffMap.set(asInt(b.id), b)
            }
        }

        const items = rows.map(r => {
            const effectiveBuffId = asInt(r.buff_id ?? r.b)
            return {
                ...r,
                effectiveBuffId,
                buff: buffMap.get(effectiveBuffId) || null,
            }
        })

        return NextResponse.json({
            ok: true,
            items,
            total: count ?? 0,
            page,
            pageSize,
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh sách danh hiệu")
    }
}

export async function POST(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    let body: Record<string, unknown>
    try {
        body = (await request.json()) as Record<string, unknown>
    } catch {
        return badRequest("Payload JSON không hợp lệ")
    }

    const n = asString(body.n).trim()
    if (!n) {
        return badRequest("Tên danh hiệu không được để trống")
    }

    try {
        const admin = createAdminClient()
        let id = asInt(body.id, 0)
        if (id <= 0) {
            const { data: maxRow } = await admin
                .schema("data")
                .from("data_tbl_title")
                .select("id")
                .order("id", { ascending: false })
                .limit(1)
                .maybeSingle()
            id = asInt(maxRow?.id, 0) + 1
        } else {
            const { data: existing } = await admin
                .schema("data")
                .from("data_tbl_title")
                .select("id")
                .eq("id", id)
                .maybeSingle()
            if (existing) {
                return badRequest(`ID danh hiệu #${id} đã tồn tại`)
            }
        }

        const insertRow = {
            id,
            n,
            i: asString(body.i),
            a: asString(body.a, "0xff3737|◆|◆"),
            b: asInt(body.b, 0),
            buff_id:
                body.buff_id === null ||
                body.buff_id === undefined ||
                body.buff_id === ""
                    ? null
                    : asInt(body.buff_id),
            k: asInt(body.k, 1),
            l: asInt(body.l, 1),
            s: asInt(body.s, -1),
            t: asInt(body.t, 0),
        }

        const { data: created, error } = await admin
            .schema("data")
            .from("data_tbl_title")
            .insert(insertRow)
            .select("*")
            .single()

        if (error) throw new Error(error.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: "data_tbl_title",
            conflictColumn: "id",
            row: created as Record<string, unknown>,
        })

        return NextResponse.json({
            ok: true,
            title: created,
            message: `Đã tạo mới danh hiệu #${id}`,
        })
    } catch (error) {
        return internalError(error, "Không thể tạo mới danh hiệu")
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

    const id = asInt(body.id)
    if (id <= 0) {
        return badRequest("ID danh hiệu không hợp lệ")
    }

    const titleUpdate: Record<string, unknown> = {}
    for (const field of ["n", "i", "a"] as const) {
        if (body[field] !== undefined) {
            titleUpdate[field] = asString(body[field])
        }
    }
    for (const field of ["b", "k", "l", "s", "t"] as const) {
        if (body[field] !== undefined) {
            titleUpdate[field] = asInt(body[field])
        }
    }
    if (body.buff_id !== undefined) {
        titleUpdate.buff_id =
            body.buff_id === null || body.buff_id === ""
                ? null
                : asInt(body.buff_id)
    }

    const buffProps =
        body.buffProps && typeof body.buffProps === "object"
            ? (body.buffProps as Record<string, unknown>)
            : null

    if (Object.keys(titleUpdate).length === 0 && !buffProps) {
        return badRequest("Không có trường nào cần cập nhật")
    }

    try {
        const admin = createAdminClient()
        let updatedTitle: Record<string, unknown> | null = null

        if (Object.keys(titleUpdate).length > 0) {
            const { data, error } = await admin
                .schema("data")
                .from("data_tbl_title")
                .update(titleUpdate)
                .eq("id", id)
                .select("*")
                .single()
            if (error) throw new Error(error.message)
            updatedTitle = data as Record<string, unknown>
            await recordRowUpsertOverride({
                schema: "data",
                table: "data_tbl_title",
                conflictColumn: "id",
                row: updatedTitle,
            })
        } else {
            const { data, error } = await admin
                .schema("data")
                .from("data_tbl_title")
                .select("*")
                .eq("id", id)
                .single()
            if (error) throw new Error(error.message)
            updatedTitle = data as Record<string, unknown>
        }

        const effectiveBuffId = asInt(updatedTitle.buff_id ?? updatedTitle.b)
        let updatedBuff: Record<string, unknown> | null = null

        if (buffProps && effectiveBuffId > 0) {
            const buffUpdate: Record<string, unknown> = {}
            for (const field of BUFF_PROP_FIELDS) {
                if (buffProps[field] !== undefined) {
                    const num = Number(buffProps[field])
                    if (!Number.isFinite(num)) {
                        return badRequest(`Giá trị ${field} của buff không hợp lệ`)
                    }
                    buffUpdate[field] = num
                }
            }
            if (Object.keys(buffUpdate).length > 0) {
                const { data: bData, error: bErr } = await admin
                    .schema("data")
                    .from("data_tbl_buff")
                    .update(buffUpdate)
                    .eq("id", effectiveBuffId)
                    .select("*")
                    .single()
                if (bErr) throw new Error(bErr.message)
                updatedBuff = bData as Record<string, unknown>
                await recordRowUpsertOverride({
                    schema: "data",
                    table: "data_tbl_buff",
                    conflictColumn: "id",
                    row: updatedBuff,
                })
            }
        }

        return NextResponse.json({
            ok: true,
            title: {
                ...updatedTitle,
                effectiveBuffId,
                buff: updatedBuff,
            },
            message: `Đã lưu danh hiệu #${id} và đồng bộ file seed bảo lưu`,
        })
    } catch (error) {
        return internalError(error, "Không thể cập nhật danh hiệu")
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

    const id = asInt(body.id)
    if (id <= 0) {
        return badRequest("ID danh hiệu không hợp lệ")
    }

    try {
        const admin = createAdminClient()
        const { data: existing, error: findErr } = await admin
            .schema("data")
            .from("data_tbl_title")
            .select("*")
            .eq("id", id)
            .maybeSingle()

        if (findErr) throw new Error(findErr.message)
        if (!existing) {
            return badRequest(`Không tìm thấy danh hiệu #${id}`)
        }

        const backup = await appendDeleteBackup({
            entityType: "title",
            table: "data_tbl_title",
            id,
            name: asString((existing as Record<string, unknown>).n, `#${id}`),
            row: existing as Record<string, unknown>,
        })

        const { error: delErr } = await admin
            .schema("data")
            .from("data_tbl_title")
            .delete()
            .eq("id", id)
        if (delErr) throw new Error(delErr.message)

        await recordRowDeleteOverride({
            schema: "data",
            table: "data_tbl_title",
            pkColumn: "id",
            pkValue: id,
        })

        return NextResponse.json({
            ok: true,
            deletedId: id,
            backupId: backup.backupId,
            message: `Đã xóa danh hiệu #${id} và lưu vào Backup`,
        })
    } catch (error) {
        return internalError(error, "Không thể xóa danh hiệu")
    }
}
