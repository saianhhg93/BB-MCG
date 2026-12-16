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
    "element",
    "use_env",
    "icon_code",
    "front_eff_id",
    "attack_eff_id",
    "skill_eff_id",
    "bullet_id",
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
                    "id, name, description, icon_code, prop1, prop_num1, prop2, prop_num2, prop3, prop_num3, prop4, prop_num4, effect_time"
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
            new Set(rows.map(r => asInt(r.buff_id)).filter(id => id > 0))
        )

        const buffMap = new Map<
            number,
            { name: string; icon_code: number }
        >()
        if (buffIds.length > 0) {
            const { data: buffRows } = await admin
                .schema("data")
                .from("data_tbl_buff")
                .select("id, name, icon_code")
                .in("id", buffIds)
            for (const b of (buffRows || []) as Array<{
                id: number
                name: string
                icon_code: number
            }>) {
                buffMap.set(asInt(b.id), {
                    name: b.name || "",
                    icon_code: asInt(b.icon_code),
                })
            }
        }

        const items = rows.map(row => {
            const bInfo = buffMap.get(asInt(row.buff_id))
            return {
                ...row,
                buff_name: bInfo?.name || "",
                buff_icon_code: bInfo?.icon_code || 0,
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
        return internalError(error, "Không thể tải danh sách kỹ năng")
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

    const name = asString(body.name).trim()
    if (!name) {
        return badRequest("Tên kỹ năng không được để trống")
    }

    try {
        const admin = createAdminClient()
        let id = asInt(body.id, 0)
        if (id <= 0) {
            const { data: maxRow } = await admin
                .schema("data")
                .from("data_tbl_skill")
                .select("id")
                .order("id", { ascending: false })
                .limit(1)
                .maybeSingle()
            id = asInt(maxRow?.id, 0) + 1
        } else {
            const { data: existing } = await admin
                .schema("data")
                .from("data_tbl_skill")
                .select("id")
                .eq("id", id)
                .maybeSingle()
            if (existing) {
                return badRequest(`ID kỹ năng #${id} đã tồn tại`)
            }
        }

        const insertRow = {
            id,
            name,
            description: asString(body.description),
            info: asString(body.info),
            req_class: asString(body.req_class),
            code_name: "",
            cre_kind: "",
            script_req_l: "",
            type: asInt(body.type, 1),
            kind: asInt(body.kind, 1),
            level: asInt(body.level, 1),
            req_level: asInt(body.req_level, 1),
            req_c_l: 0,
            use_mp: Number(body.use_mp ?? 0),
            use_sp: Number(body.use_sp ?? 0),
            use_hp: Number(body.use_hp ?? 0),
            exp_skill: Number(body.exp_skill ?? 0),
            dex_skill: Number(body.dex_skill ?? 1),
            attack_num: asInt(body.attack_num, 1),
            multi_attack: asInt(body.multi_attack, 0),
            area_attack: asInt(body.area_attack, -1),
            target_type: asInt(body.target_type, 4),
            target_num: asInt(body.target_num, 1),
            buff_id: asInt(body.buff_id, 0),
            buff_rate: Number(body.buff_rate ?? 0),
            buff_round: asInt(body.buff_round, 0),
            price: asInt(body.price, 0),
            gold: 0,
            cost_guild_contrib: 0,
            guild_dev_exp: 0,
            guild_dev_money: 0,
            element: asInt(body.element, 0),
            ex_sid1: 0,
            ex_sid2: 0,
            ex_sid3: 0,
            icon_code: asInt(body.icon_code, 0),
            is_test: 0,
            restore_sid: 0,
            use_env: asInt(body.use_env, 0),
            use_item_id: 0,
            use_item_num: 0,
            use_item_type: 0,
            front_eff_id: asInt(body.front_eff_id, 0),
            attack_eff_id: asInt(body.attack_eff_id, 0),
            skill_eff_id: asInt(body.skill_eff_id, 0),
            bullet_id: asInt(body.bullet_id, 0),
        }

        const { data: created, error } = await admin
            .schema("data")
            .from("data_tbl_skill")
            .insert(insertRow)
            .select("*")
            .single()

        if (error) throw new Error(error.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: "data_tbl_skill",
            conflictColumn: "id",
            row: created as Record<string, unknown>,
        })

        return NextResponse.json({
            ok: true,
            skill: created,
            message: `Đã tạo mới kỹ năng #${id}`,
        })
    } catch (error) {
        return internalError(error, "Không thể tạo mới kỹ năng")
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
        return badRequest("ID kỹ năng không hợp lệ")
    }

    try {
        const admin = createAdminClient()
        const { data: existing, error: findErr } = await admin
            .schema("data")
            .from("data_tbl_skill")
            .select("*")
            .eq("id", id)
            .maybeSingle()

        if (findErr) throw new Error(findErr.message)
        if (!existing) {
            return badRequest(`Không tìm thấy kỹ năng #${id}`)
        }

        const backup = await appendDeleteBackup({
            entityType: "skill",
            table: "data_tbl_skill",
            id,
            name: asString((existing as Record<string, unknown>).name, `#${id}`),
            row: existing as Record<string, unknown>,
        })

        const { error: delErr } = await admin
            .schema("data")
            .from("data_tbl_skill")
            .delete()
            .eq("id", id)
        if (delErr) throw new Error(delErr.message)

        await recordRowDeleteOverride({
            schema: "data",
            table: "data_tbl_skill",
            pkColumn: "id",
            pkValue: id,
        })

        return NextResponse.json({
            ok: true,
            deletedId: id,
            backupId: backup.backupId,
            message: `Đã xóa kỹ năng #${id} và lưu vào Backup`,
        })
    } catch (error) {
        return internalError(error, "Không thể xóa kỹ năng")
    }
}
