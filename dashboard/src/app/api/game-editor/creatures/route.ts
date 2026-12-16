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

const CREATURE_TEXT_FIELDS = ["name", "msg", "skill"] as const
const CREATURE_NUMERIC_FIELDS = [
    "element",
    "color_code",
    "q_level",
    "grow_base",
    "use_lv",
    "life",
    "catchable",
    "is_bind",
    "att_stamina",
    "att_strength",
    "att_agility",
    "att_intelligence",
    "att_energy",
    "att_luck",
    "apt_stamina",
    "apt_strength",
    "apt_agility",
    "apt_intelligence",
    "apt_energy",
    "prop_hit",
    "prop_dodge",
    "prop_critical",
    "prop_speed",
    "prop_combo",
    "prop_counter",
    "prop_defy",
    "prop_reborn",
    "icon_code",
    "res_code",
    "bright_code",
] as const

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const sp = request.nextUrl.searchParams
        const creatureId = asInt(sp.get("creatureId"), 0)
        const admin = createAdminClient()

        if (creatureId > 0) {
            const [creatureRes, skillsRes] = await Promise.all([
                admin
                    .schema("data")
                    .from("data_tbl_creature")
                    .select("*")
                    .eq("id", creatureId)
                    .maybeSingle(),
                admin
                    .schema("data")
                    .from("data_tbl_creature_skill")
                    .select("*")
                    .eq("cid", creatureId)
                    .order("id", { ascending: true }),
            ])

            if (creatureRes.error) throw new Error(creatureRes.error.message)
            if (skillsRes.error) throw new Error(skillsRes.error.message)

            const csRows = (skillsRes.data || []) as Array<
                Record<string, unknown>
            >
            const sids = Array.from(
                new Set(csRows.map(r => asInt(r.sid)).filter(id => id > 0))
            )
            const skillMap = new Map<
                number,
                {
                    name: string
                    description: string
                    use_mp: number
                    icon_code: number
                }
            >()

            if (sids.length > 0) {
                const { data: skillRows } = await admin
                    .schema("data")
                    .from("data_tbl_skill")
                    .select("id, name, description, use_mp, icon_code")
                    .in("id", sids)
                for (const s of (skillRows || []) as Array<{
                    id: number
                    name: string
                    description: string
                    use_mp: number
                    icon_code: number
                }>) {
                    skillMap.set(asInt(s.id), {
                        name: s.name || "",
                        description: s.description || "",
                        use_mp: Number(s.use_mp || 0),
                        icon_code: asInt(s.icon_code),
                    })
                }
            }

            const skills = csRows.map(r => {
                const sid = asInt(r.sid)
                const info = skillMap.get(sid)
                return {
                    ...r,
                    skillName: info?.name || `Skill #${sid}`,
                    skillDescription: info?.description || "",
                    useMp: info?.use_mp ?? 0,
                    iconCode: info?.icon_code ?? 0,
                }
            })

            return NextResponse.json({
                ok: true,
                creature: creatureRes.data || null,
                skills,
            })
        }

        const q = (sp.get("q") || "").trim()
        const element = asInt(sp.get("element"), -1)
        const { page, pageSize, from, to } = parsePagination(sp, 20)

        let query = admin
            .schema("data")
            .from("data_tbl_creature")
            .select("*", { count: "exact" })

        if (element >= 0) {
            query = query.eq("element", element)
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

        return NextResponse.json({
            ok: true,
            items: data || [],
            total: count ?? 0,
            page,
            pageSize,
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh sách Pet & Sinh vật")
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
        return badRequest("ID Pet không hợp lệ")
    }

    const updateData: Record<string, unknown> = {}
    for (const field of CREATURE_TEXT_FIELDS) {
        if (body[field] !== undefined) {
            updateData[field] = asString(body[field])
        }
    }
    for (const field of CREATURE_NUMERIC_FIELDS) {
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
            .from("data_tbl_creature")
            .update(updateData)
            .eq("id", id)
            .select("*")
            .single()

        if (error) throw new Error(error.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: "data_tbl_creature",
            conflictColumn: "id",
            row: updated as Record<string, unknown>,
        })

        return NextResponse.json({
            ok: true,
            creature: updated,
            message: `Đã lưu chỉ số Pet #${id} và đồng bộ file seed bảo lưu`,
        })
    } catch (error) {
        return internalError(error, "Không thể cập nhật thông số Pet")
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

    const admin = createAdminClient()

    if (body.mode === "create_creature") {
        const name = asString(body.name).trim()
        if (!name) {
            return badRequest("Tên Pet / Sinh vật không được để trống")
        }

        try {
            let id = asInt(body.id, 0)
            if (id <= 0) {
                const { data: maxRow } = await admin
                    .schema("data")
                    .from("data_tbl_creature")
                    .select("id")
                    .order("id", { ascending: false })
                    .limit(1)
                    .maybeSingle()
                id = asInt(maxRow?.id, 0) + 1
            } else {
                const { data: existing } = await admin
                    .schema("data")
                    .from("data_tbl_creature")
                    .select("id")
                    .eq("id", id)
                    .maybeSingle()
                if (existing) {
                    return badRequest(`ID Pet #${id} đã tồn tại`)
                }
            }

            const insertRow = {
                id,
                name,
                msg: asString(body.msg),
                skill: asString(body.skill),
                element: asInt(body.element, 1),
                color_code: asInt(body.color_code, 2),
                q_level: asInt(body.q_level, 1),
                grow_base: Number(body.grow_base ?? 1.0),
                use_lv: asInt(body.use_lv, 1),
                life: asInt(body.life, 1000),
                catchable: asInt(body.catchable, 1),
                is_bind: asInt(body.is_bind, 0),
                att_stamina: asInt(body.att_stamina, 20),
                att_strength: asInt(body.att_strength, 20),
                att_agility: asInt(body.att_agility, 20),
                att_intelligence: asInt(body.att_intelligence, 20),
                att_energy: asInt(body.att_energy, 20),
                att_luck: asInt(body.att_luck, 10),
                apt_stamina: asInt(body.apt_stamina, 1000),
                apt_strength: asInt(body.apt_strength, 1000),
                apt_agility: asInt(body.apt_agility, 1000),
                apt_intelligence: asInt(body.apt_intelligence, 1000),
                apt_energy: asInt(body.apt_energy, 1000),
                prop_hit: asInt(body.prop_hit, 0),
                prop_dodge: asInt(body.prop_dodge, 0),
                prop_critical: asInt(body.prop_critical, 0),
                prop_speed: asInt(body.prop_speed, 0),
                prop_combo: asInt(body.prop_combo, 0),
                prop_counter: asInt(body.prop_counter, 0),
                prop_defy: asInt(body.prop_defy, 0),
                prop_reborn: asInt(body.prop_reborn, 0),
                icon_code: asInt(body.icon_code, 0),
                res_code: asInt(body.res_code, 0),
                bright_code: asInt(body.bright_code, 0),
                class_id: 0,
                class_ids: 0,
                show_able: 1,
            }

            const { data: created, error } = await admin
                .schema("data")
                .from("data_tbl_creature")
                .insert(insertRow)
                .select("*")
                .single()

            if (error) throw new Error(error.message)

            await recordRowUpsertOverride({
                schema: "data",
                table: "data_tbl_creature",
                conflictColumn: "id",
                row: created as Record<string, unknown>,
            })

            return NextResponse.json({
                ok: true,
                creature: created,
                message: `Đã tạo mới Pet #${id}`,
            })
        } catch (error) {
            return internalError(error, "Không thể tạo mới Pet")
        }
    }

    const cid = asInt(body.cid)
    const sid = asInt(body.sid)
    if (cid <= 0 || sid <= 0) {
        return badRequest("cid và sid phải lớn hơn 0")
    }

    try {
        let rowId = asInt(body.id)
        if (rowId <= 0) {
            const { data: maxRow } = await admin
                .schema("data")
                .from("data_tbl_creature_skill")
                .select("id")
                .order("id", { ascending: false })
                .limit(1)
                .maybeSingle()
            rowId = asInt(maxRow?.id) + 1
        }

        const position =
            body.position === null ||
            body.position === undefined ||
            body.position === ""
                ? null
                : asInt(body.position)

        const { data: saved, error } = await admin
            .schema("data")
            .from("data_tbl_creature_skill")
            .upsert({ id: rowId, cid, sid, position }, { onConflict: "id" })
            .select("*")
            .single()

        if (error) throw new Error(error.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: "data_tbl_creature_skill",
            conflictColumn: "id",
            row: saved as Record<string, unknown>,
        })

        return NextResponse.json({
            ok: true,
            creatureSkill: saved,
            message: `Đã gắn kỹ năng #${sid} cho Pet #${cid}`,
        })
    } catch (error) {
        return internalError(error, "Không thể lưu kỹ năng cho Pet")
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

    const admin = createAdminClient()

    if (body.mode === "delete_creature") {
        const creatureId = asInt(body.creatureId)
        if (creatureId <= 0) {
            return badRequest("ID Pet không hợp lệ")
        }

        try {
            const [creatureRes, skillsRes] = await Promise.all([
                admin
                    .schema("data")
                    .from("data_tbl_creature")
                    .select("*")
                    .eq("id", creatureId)
                    .maybeSingle(),
                admin
                    .schema("data")
                    .from("data_tbl_creature_skill")
                    .select("*")
                    .eq("cid", creatureId)
                    .order("id", { ascending: true }),
            ])

            if (creatureRes.error) throw new Error(creatureRes.error.message)
            if (skillsRes.error) throw new Error(skillsRes.error.message)
            if (!creatureRes.data) {
                return badRequest(`Không tìm thấy Pet #${creatureId}`)
            }

            const relatedRows = (skillsRes.data || []) as Array<
                Record<string, unknown>
            >
            const backup = await appendDeleteBackup({
                entityType: "creature",
                table: "data_tbl_creature",
                id: creatureId,
                name: asString(
                    (creatureRes.data as Record<string, unknown>).name,
                    `#${creatureId}`
                ),
                row: creatureRes.data as Record<string, unknown>,
                relatedTable: "data_tbl_creature_skill",
                relatedRows,
            })

            if (relatedRows.length > 0) {
                const { error: delSkillsErr } = await admin
                    .schema("data")
                    .from("data_tbl_creature_skill")
                    .delete()
                    .eq("cid", creatureId)
                if (delSkillsErr) throw new Error(delSkillsErr.message)

                for (const r of relatedRows) {
                    await recordRowDeleteOverride({
                        schema: "data",
                        table: "data_tbl_creature_skill",
                        pkColumn: "id",
                        pkValue: asInt(r.id),
                    })
                }
            }

            const { error: delCreatureErr } = await admin
                .schema("data")
                .from("data_tbl_creature")
                .delete()
                .eq("id", creatureId)
            if (delCreatureErr) throw new Error(delCreatureErr.message)

            await recordRowDeleteOverride({
                schema: "data",
                table: "data_tbl_creature",
                pkColumn: "id",
                pkValue: creatureId,
            })

            return NextResponse.json({
                ok: true,
                deletedCreatureId: creatureId,
                backupId: backup.backupId,
                message: `Đã xóa Pet #${creatureId} (${relatedRows.length} kỹ năng con) và đưa vào Backup`,
            })
        } catch (error) {
            return internalError(error, "Không thể xóa Pet")
        }
    }

    const id = asInt(body.id)
    if (id <= 0) {
        return badRequest("ID dòng kỹ năng Pet không hợp lệ")
    }

    try {
        const { error } = await admin
            .schema("data")
            .from("data_tbl_creature_skill")
            .delete()
            .eq("id", id)

        if (error) throw new Error(error.message)

        await recordRowDeleteOverride({
            schema: "data",
            table: "data_tbl_creature_skill",
            pkColumn: "id",
            pkValue: id,
        })

        return NextResponse.json({
            ok: true,
            deletedId: id,
            message: `Đã xóa kỹ năng Pet #${id}`,
        })
    } catch (error) {
        return internalError(error, "Không thể xóa kỹ năng Pet")
    }
}
