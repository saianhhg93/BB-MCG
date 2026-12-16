import { NextRequest, NextResponse } from "next/server"

import { recordRowUpsertOverride } from "@/lib/server/admin-overrides-seed"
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

const SKILL_NUMERIC_FIELDS = [
    "use_mp",
    "use_sp",
    "use_hp",
    "exp_skill",
    "dex_skill",
    "attack_num",
    "multi_attack",
    "area_attack",
    "target_type",
    "target_num",
    "buff_id",
    "buff_rate",
    "buff_round",
    "req_level",
    "type",
    "kind",
    "level",
    "price",
] as const

const SKILL_TEXT_FIELDS = ["name", "description", "info", "req_class"] as const

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const sp = request.nextUrl.searchParams
        const buffSearch = sp.get("buffSearch")
        const admin = createAdminClient()

        if (buffSearch !== null) {
            const q = buffSearch.trim()
            let query = admin
                .schema("data")
                .from("data_tbl_buff")
                .select(
                    "id, name, description, prop1, prop_num1, prop2, prop_num2, prop3, prop_num3, prop4, prop_num4, effect_time"
                )
            if (q) {
                const numericId = Number.parseInt(q, 10)
                if (/^\d+$/.test(q) && Number.isFinite(numericId)) {
                    query = query.or(`id.eq.${numericId},name.ilike.%${q}%`)
                } else {
                    query = query.ilike("name", `%${q}%`)
                }
            }
            const { data, error } = await query
                .order("id", { ascending: true })
                .limit(30)
            if (error) throw new Error(error.message)
            return NextResponse.json({ ok: true, buffs: data || [] })
        }

        const q = (sp.get("q") || "").trim()
        const scope = (sp.get("scope") || "all").trim()
        const { page, pageSize, from, to } = parsePagination(sp, 20)

        let query = admin
            .schema("data")
            .from("data_tbl_skill")
            .select("*", { count: "exact" })

        if (scope === "pet") {
            query = query.gte("id", 2000)
        } else if (scope === "player") {
            query = query.lt("id", 2000)
        }

        if (q) {
            const numericId = Number.parseInt(q, 10)
            if (/^\d+$/.test(q) && Number.isFinite(numericId)) {
                query = query.or(`id.eq.${numericId},name.ilike.%${q}%`)
            } else {
                query = query.ilike("name", `%${q}%`)
            }
        }

        const { data, count, error } = await query
            .order("id", { ascending: true })
            .range(from, to)

        if (error) throw new Error(error.message)

        const rows = (data || []) as Array<Record<string, unknown>>
        const buffIds = Array.from(
            new Set(
                rows
                    .map(r => asInt(r.buff_id))
                    .filter(id => id > 0)
            )
        )

        const buffNameMap = new Map<number, string>()
        if (buffIds.length > 0) {
            const { data: buffRows } = await admin
                .schema("data")
                .from("data_tbl_buff")
                .select("id, name")
                .in("id", buffIds)
            for (const b of (buffRows || []) as Array<{ id: number; name: string }>) {
                buffNameMap.set(asInt(b.id), b.name || "")
            }
        }

        const items = rows.map(row => ({
            ...row,
            buff_name: buffNameMap.get(asInt(row.buff_id)) || "",
        }))

        return NextResponse.json({
            ok: true,
            items,
            total: count ?? 0,
            page,
            pageSize,
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh sách kỹ năng")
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
        return badRequest("ID kỹ năng không hợp lệ")
    }

    const updateData: Record<string, unknown> = {}
    for (const field of SKILL_TEXT_FIELDS) {
        if (body[field] !== undefined) {
            updateData[field] = asString(body[field])
        }
    }
    for (const field of SKILL_NUMERIC_FIELDS) {
        if (body[field] === undefined) continue
        const num = Number(body[field])
        if (!Number.isFinite(num)) {
            return badRequest(`Giá trị ${field} phải là số hợp lệ`)
        }
        updateData[field] = num
    }

    if (Object.keys(updateData).length === 0) {
        return badRequest("Không có trường nào cần cập nhật")
    }

    try {
        const admin = createAdminClient()
        const { data: updated, error } = await admin
            .schema("data")
            .from("data_tbl_skill")
            .update(updateData)
            .eq("id", id)
            .select("*")
            .single()

        if (error) throw new Error(error.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: "data_tbl_skill",
            conflictColumn: "id",
            row: updated as Record<string, unknown>,
        })

        return NextResponse.json({
            ok: true,
            skill: updated,
            message: `Đã lưu kỹ năng #${id} và đồng bộ file seed bảo lưu`,
        })
    } catch (error) {
        return internalError(error, "Không thể cập nhật kỹ năng")
    }
}
