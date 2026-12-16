import { NextRequest, NextResponse } from "next/server"

import {
    boxItemAwardAllowsPersistedZeroAwardId,
    boxItemAwardFallbackName,
    boxItemAwardSupportsPreNameType,
    boxItemAwardSupportsQuality,
    boxItemAwardTypeName,
    boxItemAwardUsesFixedCount,
    normalizeBoxItemAwardPayload,
    normalizeBoxItemAwardPreNameType,
    normalizeBoxItemAwardQuality,
    normalizeBoxItemAwardType,
} from "@/lib/box-item-awards"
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

type DbAwardRow = {
    id: number
    item_id: number
    award_id: number
    type: number
    count: number
    rate: number
    quality: number
    pre_name_type: number
    payload: Record<string, unknown> | null
}

function awardKey(type: number, awardId: number): string {
    return `${normalizeBoxItemAwardType(type)}:${awardId}`
}

function canPersistAward(type: number, awardId: number): boolean {
    const normalizedType = normalizeBoxItemAwardType(type)
    if (boxItemAwardAllowsPersistedZeroAwardId(normalizedType)) {
        return normalizedType === 31 || (awardId >= 0 && awardId <= 2)
    }
    return awardId > 0
}

async function resolveAwardNames(
    admin: ReturnType<typeof createAdminClient>,
    awards: Array<{ award_id: number; type: number }>
) {
    const nameMap = new Map<string, { name: string; iconCode: number }>()
    if (awards.length === 0) return nameMap

    const itemIDs: number[] = []
    const equipmentIDs: number[] = []
    const petIDs: number[] = []
    const buffIDs: number[] = []
    const titleIDs: number[] = []
    const skillIDs: number[] = []

    for (const award of awards) {
        const awardId = asInt(award.award_id)
        const awardType = normalizeBoxItemAwardType(asInt(award.type))
        if (!canPersistAward(awardType, awardId) || awardId <= 0) continue

        switch (awardType) {
            case 12:
                petIDs.push(awardId)
                break
            case 19:
                equipmentIDs.push(awardId)
                break
            case 32:
                buffIDs.push(awardId)
                break
            case 33:
                titleIDs.push(awardId)
                break
            case 34:
                skillIDs.push(awardId)
                break
            case 29:
                itemIDs.push(awardId)
                break
            default:
                break
        }
    }

    const [itemRes, equipRes, petRes, buffRes, titleRes, skillRes] =
        await Promise.all([
            itemIDs.length > 0
                ? admin
                      .schema("data")
                      .from("data_tbl_item_template")
                      .select("id, name, icon_code")
                      .in("id", Array.from(new Set(itemIDs)))
                : Promise.resolve({ data: null, error: null }),
            equipmentIDs.length > 0
                ? admin
                      .schema("data")
                      .from("data_tbl_equipt_template")
                      .select("id, name, icon_code")
                      .in("id", Array.from(new Set(equipmentIDs)))
                : Promise.resolve({ data: null, error: null }),
            petIDs.length > 0
                ? admin
                      .schema("data")
                      .from("data_tbl_creature")
                      .select("id, name, icon_code")
                      .in("id", Array.from(new Set(petIDs)))
                : Promise.resolve({ data: null, error: null }),
            buffIDs.length > 0
                ? admin
                      .schema("data")
                      .from("data_tbl_buff")
                      .select("id, name, icon_code")
                      .in("id", Array.from(new Set(buffIDs)))
                : Promise.resolve({ data: null, error: null }),
            titleIDs.length > 0
                ? admin
                      .schema("data")
                      .from("data_tbl_title")
                      .select("id, n")
                      .in("id", Array.from(new Set(titleIDs)))
                : Promise.resolve({ data: null, error: null }),
            skillIDs.length > 0
                ? admin
                      .schema("data")
                      .from("data_tbl_skill")
                      .select("id, name, icon_code")
                      .in("id", Array.from(new Set(skillIDs)))
                : Promise.resolve({ data: null, error: null }),
        ])

    for (const row of (itemRes.data || []) as Array<{
        id: number
        name: string
        icon_code: number
    }>) {
        nameMap.set(awardKey(29, asInt(row.id)), {
            name: row.name,
            iconCode: asInt(row.icon_code),
        })
    }
    for (const row of (equipRes.data || []) as Array<{
        id: number
        name: string
        icon_code: number
    }>) {
        nameMap.set(awardKey(19, asInt(row.id)), {
            name: row.name,
            iconCode: asInt(row.icon_code),
        })
    }
    for (const row of (petRes.data || []) as Array<{
        id: number
        name: string
        icon_code: number
    }>) {
        nameMap.set(awardKey(12, asInt(row.id)), {
            name: row.name,
            iconCode: asInt(row.icon_code),
        })
    }
    for (const row of (buffRes.data || []) as Array<{
        id: number
        name: string
        icon_code: number
    }>) {
        nameMap.set(awardKey(32, asInt(row.id)), {
            name: row.name,
            iconCode: asInt(row.icon_code),
        })
    }
    for (const row of (titleRes.data || []) as Array<{ id: number; n: string }>) {
        nameMap.set(awardKey(33, asInt(row.id)), {
            name: row.n,
            iconCode: 0,
        })
    }
    for (const row of (skillRes.data || []) as Array<{
        id: number
        name: string
        icon_code: number
    }>) {
        nameMap.set(awardKey(34, asInt(row.id)), {
            name: row.name,
            iconCode: asInt(row.icon_code),
        })
    }

    return nameMap
}

function mapAwardRow(
    row: DbAwardRow,
    nameMap: Map<string, { name: string; iconCode: number }>
) {
    const aid = asInt(row.award_id)
    const aType = normalizeBoxItemAwardType(asInt(row.type))
    const payload = normalizeBoxItemAwardPayload(row.payload)
    const durationDays = asInt(payload.durationDays ?? payload.t, 0)
    const meta = nameMap.get(awardKey(aType, aid))
    return {
        id: asInt(row.id),
        itemId: asInt(row.item_id),
        awardId: aid,
        awardName: meta?.name || boxItemAwardFallbackName(aType, aid),
        awardIconCode: meta?.iconCode || 0,
        type: aType,
        typeName: boxItemAwardTypeName(aType),
        count: asInt(row.count),
        rate: asInt(row.rate),
        quality: boxItemAwardSupportsQuality(aType) ? asInt(row.quality) : 0,
        preNameType: boxItemAwardSupportsPreNameType(aType)
            ? asInt(row.pre_name_type)
            : 0,
        guaranteed: payload.guaranteed === true,
        durationDays,
        payload,
    }
}

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const sp = request.nextUrl.searchParams
        const boxId = asInt(sp.get("boxId"), 0)
        const admin = createAdminClient()

        if (boxId > 0) {
            const [boxRes, awardsRes] = await Promise.all([
                admin
                    .schema("data")
                    .from("data_tbl_item_template")
                    .select("*")
                    .eq("id", boxId)
                    .maybeSingle(),
                admin
                    .schema("data")
                    .from("data_tbl_item_award")
                    .select("*")
                    .eq("item_id", boxId)
                    .order("id", { ascending: true }),
            ])

            if (boxRes.error) throw new Error(boxRes.error.message)
            if (awardsRes.error) throw new Error(awardsRes.error.message)

            const awardRows = (awardsRes.data || []) as DbAwardRow[]
            const nameMap = await resolveAwardNames(admin, awardRows)

            const boxData = boxRes.data as Record<string, unknown> | null
            let simpleRewardItem: {
                id: number
                name: string
                icon_code: number
            } | null = null
            const i1Val = asInt(boxData?.i1, 0)
            if (i1Val > 0) {
                const { data: i1Row } = await admin
                    .schema("data")
                    .from("data_tbl_item_template")
                    .select("id, name, icon_code")
                    .eq("id", i1Val)
                    .maybeSingle()
                if (i1Row) {
                    simpleRewardItem = i1Row as {
                        id: number
                        name: string
                        icon_code: number
                    }
                }
            }

            return NextResponse.json({
                ok: true,
                box: boxData,
                simpleRewardItem,
                awards: awardRows.map(r => mapAwardRow(r, nameMap)),
            })
        }

        const q = (sp.get("q") || "").trim()
        const { page, pageSize, from } = parsePagination(sp, 20)

        const { data: boxRows, error } = await admin.rpc("list_gift_boxes", {
            p_q: q,
            p_limit: pageSize,
            p_offset: from,
        })

        if (error) throw new Error(error.message)

        const rows = (boxRows || []) as Array<Record<string, unknown>>
        const total = rows.length > 0 ? asInt(rows[0].total_count, 0) : 0

        const items = rows.map(rec => ({
            id: asInt(rec.id),
            name: rec.name,
            description: rec.description,
            type: asInt(rec.type),
            kind: asInt(rec.kind),
            use_type: asInt(rec.use_type),
            color: asInt(rec.color),
            icon_code: asInt(rec.icon_code),
            res_code: asInt(rec.res_code),
            i1: asInt(rec.i1),
            i2: asInt(rec.i2),
            i3: asInt(rec.i3),
            t: asInt(rec.t),
            awardCount: asInt(rec.award_count),
            i1ItemName: rec.i1_item_name ? String(rec.i1_item_name) : null,
        }))

        return NextResponse.json({
            ok: true,
            items,
            total,
            page,
            pageSize,
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh sách túi quà")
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

    if (body.mode === "create_box") {
        const name = asString(body.name).trim()
        if (!name) {
            return badRequest("Tên túi quà không được để trống")
        }
        try {
            const admin = createAdminClient()
            let id = asInt(body.id, 0)
            if (id <= 0) {
                const { data: maxRow } = await admin
                    .schema("data")
                    .from("data_tbl_item_template")
                    .select("id")
                    .order("id", { ascending: false })
                    .limit(1)
                    .maybeSingle()
                id = asInt(maxRow?.id, 0) + 1
            } else {
                const { data: existing } = await admin
                    .schema("data")
                    .from("data_tbl_item_template")
                    .select("id")
                    .eq("id", id)
                    .maybeSingle()
                if (existing) {
                    return badRequest(`ID túi quà #${id} đã tồn tại`)
                }
            }

            const insertRow = {
                id,
                name,
                description: asString(body.description),
                info: "",
                req_class: "",
                color: asInt(body.color, 2),
                color_code: asInt(body.color, 2),
                req_level: asInt(body.req_level, 1),
                price: asInt(body.price, 0),
                gold: asInt(body.gold, 0),
                honor: 0,
                t: asInt(body.t, -1),
                type: asInt(body.type, 550),
                kind: 5,
                use_type: asInt(body.use_type, 1),
                prop_type: 0,
                propl_num: 0,
                i1: asInt(body.i1, 0),
                i2: asInt(body.i2, 0),
                i3: asInt(body.i3, 0),
                n1: 0,
                n2: 0,
                n3: 0,
                stack_max: 99,
                bind_type: 0,
                tradable: 1,
                skill_id: 0,
                icon_code: asInt(body.icon_code, 0),
                res_code: asInt(body.res_code, 0),
                is_test: 0,
                item_level: 1,
                level: 1,
                makable: 0,
                next_jewel_tid: 0,
                single_flag: 0,
            }

            const { data: created, error } = await admin
                .schema("data")
                .from("data_tbl_item_template")
                .insert(insertRow)
                .select("*")
                .single()

            if (error) throw new Error(error.message)

            await recordRowUpsertOverride({
                schema: "data",
                table: "data_tbl_item_template",
                conflictColumn: "id",
                row: created as Record<string, unknown>,
            })

            return NextResponse.json({
                ok: true,
                box: created,
                message: `Đã tạo mới túi quà #${id}`,
            })
        } catch (error) {
            return internalError(error, "Không thể tạo mới túi quà")
        }
    }

    const itemId = asInt(body.itemId)
    if (itemId <= 0) {
        return badRequest("ID túi quà không hợp lệ")
    }

    const awardType = normalizeBoxItemAwardType(asInt(body.type, 29))
    const awardId =
        awardType === 31
            ? 0
            : boxItemAwardAllowsPersistedZeroAwardId(awardType)
              ? asInt(body.awardId)
              : Math.max(0, asInt(body.awardId))

    if (!canPersistAward(awardType, awardId)) {
        return badRequest("Loại phần thưởng hoặc ID phần thưởng không hợp lệ")
    }

    try {
        const admin = createAdminClient()
        let targetId = asInt(body.id)
        if (targetId <= 0) {
            const { data: maxRow } = await admin
                .schema("data")
                .from("data_tbl_item_award")
                .select("id")
                .order("id", { ascending: false })
                .limit(1)
                .maybeSingle()
            targetId = asInt(maxRow?.id) + 1
        }

        const basePayload = normalizeBoxItemAwardPayload(body.payload)
        if (body.guaranteed !== undefined) {
            if (body.guaranteed) {
                basePayload.guaranteed = true
            } else {
                delete basePayload.guaranteed
            }
        }
        const durationDays = asInt(body.durationDays, 0)
        if (durationDays > 0) {
            basePayload.durationDays = durationDays
        } else if (body.durationDays !== undefined) {
            delete basePayload.durationDays
        }

        const row = {
            id: targetId,
            item_id: itemId,
            award_id: awardId,
            type: awardType,
            count: boxItemAwardUsesFixedCount(awardType)
                ? 1
                : Math.max(1, asInt(body.count, 1)),
            rate: Math.max(0, asInt(body.rate, 100)),
            quality: boxItemAwardSupportsQuality(awardType)
                ? normalizeBoxItemAwardQuality(body.quality)
                : 0,
            pre_name_type: boxItemAwardSupportsPreNameType(awardType)
                ? normalizeBoxItemAwardPreNameType(body.preNameType)
                : 0,
            payload: basePayload,
        }

        const { data: saved, error } = await admin
            .schema("data")
            .from("data_tbl_item_award")
            .upsert(row, { onConflict: "id" })
            .select("*")
            .single()

        if (error) throw new Error(error.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: "data_tbl_item_award",
            conflictColumn: "id",
            row: saved as Record<string, unknown>,
            jsonbColumns: ["payload"],
        })

        const savedRow = saved as DbAwardRow
        const nameMap = await resolveAwardNames(admin, [savedRow])

        return NextResponse.json({
            ok: true,
            award: mapAwardRow(savedRow, nameMap),
            message: `Đã lưu phần thưởng #${savedRow.id} vào túi quà #${itemId}`,
        })
    } catch (error) {
        return internalError(error, "Không thể lưu phần thưởng túi quà")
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
        return badRequest("ID túi quà không hợp lệ")
    }

    const updateData: Record<string, unknown> = {}
    if (body.name !== undefined) updateData.name = asString(body.name)
    if (body.description !== undefined)
        updateData.description = asString(body.description)
    for (const numField of [
        "use_type",
        "i1",
        "i2",
        "i3",
        "t",
        "color",
        "icon_code",
        "res_code",
    ]) {
        if (body[numField] !== undefined) {
            updateData[numField] = asInt(body[numField])
        }
    }

    if (Object.keys(updateData).length === 0) {
        return badRequest("Không có thông tin túi quà cần cập nhật")
    }

    try {
        const admin = createAdminClient()
        const { data: updated, error } = await admin
            .schema("data")
            .from("data_tbl_item_template")
            .update(updateData)
            .eq("id", id)
            .select("*")
            .single()

        if (error) throw new Error(error.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: "data_tbl_item_template",
            conflictColumn: "id",
            row: updated as Record<string, unknown>,
        })

        return NextResponse.json({
            ok: true,
            box: updated,
            message: `Đã cập nhật cấu hình túi quà #${id}`,
        })
    } catch (error) {
        return internalError(error, "Không thể cập nhật túi quà")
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

    if (body.mode === "delete_box") {
        const boxId = asInt(body.boxId)
        if (boxId <= 0) {
            return badRequest("ID túi quà không hợp lệ")
        }

        try {
            const [boxRes, awardsRes] = await Promise.all([
                admin
                    .schema("data")
                    .from("data_tbl_item_template")
                    .select("*")
                    .eq("id", boxId)
                    .maybeSingle(),
                admin
                    .schema("data")
                    .from("data_tbl_item_award")
                    .select("*")
                    .eq("item_id", boxId)
                    .order("id", { ascending: true }),
            ])

            if (boxRes.error) throw new Error(boxRes.error.message)
            if (awardsRes.error) throw new Error(awardsRes.error.message)
            if (!boxRes.data) {
                return badRequest(`Không tìm thấy túi quà #${boxId}`)
            }

            const relatedRows = (awardsRes.data || []) as Array<
                Record<string, unknown>
            >
            const backup = await appendDeleteBackup({
                entityType: "box",
                table: "data_tbl_item_template",
                id: boxId,
                name: asString(
                    (boxRes.data as Record<string, unknown>).name,
                    `#${boxId}`
                ),
                row: boxRes.data as Record<string, unknown>,
                relatedTable: "data_tbl_item_award",
                relatedJsonbColumns: ["payload"],
                relatedRows,
            })

            if (relatedRows.length > 0) {
                const { error: delAwardsErr } = await admin
                    .schema("data")
                    .from("data_tbl_item_award")
                    .delete()
                    .eq("item_id", boxId)
                if (delAwardsErr) throw new Error(delAwardsErr.message)

                for (const r of relatedRows) {
                    await recordRowDeleteOverride({
                        schema: "data",
                        table: "data_tbl_item_award",
                        pkColumn: "id",
                        pkValue: asInt(r.id),
                    })
                }
            }

            const { error: delBoxErr } = await admin
                .schema("data")
                .from("data_tbl_item_template")
                .delete()
                .eq("id", boxId)
            if (delBoxErr) throw new Error(delBoxErr.message)

            await recordRowDeleteOverride({
                schema: "data",
                table: "data_tbl_item_template",
                pkColumn: "id",
                pkValue: boxId,
            })

            return NextResponse.json({
                ok: true,
                deletedBoxId: boxId,
                backupId: backup.backupId,
                message: `Đã xóa túi quà #${boxId} (${relatedRows.length} phần thưởng con) và đưa vào Backup`,
            })
        } catch (error) {
            return internalError(error, "Không thể xóa túi quà")
        }
    }

    const id = asInt(body.id)
    if (id <= 0) {
        return badRequest("ID dòng phần thưởng không hợp lệ")
    }

    try {
        const { error } = await admin
            .schema("data")
            .from("data_tbl_item_award")
            .delete()
            .eq("id", id)

        if (error) throw new Error(error.message)

        await recordRowDeleteOverride({
            schema: "data",
            table: "data_tbl_item_award",
            pkColumn: "id",
            pkValue: id,
        })

        return NextResponse.json({
            ok: true,
            deletedId: id,
            message: `Đã xóa dòng phần thưởng #${id}`,
        })
    } catch (error) {
        return internalError(error, "Không thể xóa phần thưởng")
    }
}
