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

const ITEM_GROUP_VALUES = new Set([
    "all",
    "equipment",
    "consumable",
    "gem",
    "box",
    "material",
    "skillbook",
    "other",
])

const ITEM_TEMPLATE_FIELDS = [
    "name",
    "description",
    "info",
    "color",
    "color_code",
    "req_level",
    "req_class",
    "price",
    "gold",
    "honor",
    "t",
    "type",
    "kind",
    "use_type",
    "prop_type",
    "propl_num",
    "i1",
    "i2",
    "i3",
    "n1",
    "n2",
    "n3",
    "stack_max",
    "bind_type",
    "tradable",
    "skill_id",
    "icon_code",
    "res_code",
] as const

const EQUIPT_TEMPLATE_FIELDS = [
    "name",
    "description",
    "info",
    "color",
    "color_code",
    "req_level",
    "req_class",
    "price",
    "gold",
    "kind",
    "position",
    "endure_max",
    "hole_num",
    "main_prop1",
    "main_prop_num1",
    "main_prop2",
    "main_prop_num2",
    "prop1",
    "prop_num1",
    "prop2",
    "prop_num2",
    "bind_type",
    "item_level",
    "icon_code",
    "res_code",
    "bright_code",
] as const

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const sp = request.nextUrl.searchParams
        const q = (sp.get("q") || "").trim()
        const groupRaw = (sp.get("group") || "all").trim()
        const group = ITEM_GROUP_VALUES.has(groupRaw) ? groupRaw : "all"
        const typeFilter = asInt(sp.get("type"), -1)
        const kindFilter = asInt(sp.get("kind"), -1)
        const { page, pageSize, from, to } = parsePagination(sp, 20)

        const admin = createAdminClient()
        const isEquipment = group === "equipment"
        const tableName = isEquipment
            ? "data_tbl_equipt_template"
            : "data_tbl_item_template"

        let query = admin
            .schema("data")
            .from(tableName)
            .select("*", { count: "exact" })

        if (!isEquipment && group === "box") {
            const { data: boxRows, error: boxErr } = await admin.rpc(
                "list_gift_boxes",
                {
                    p_q: q,
                    p_limit: pageSize,
                    p_offset: from,
                }
            )
            if (boxErr) throw new Error(boxErr.message)
            const rows = (boxRows || []) as Array<Record<string, unknown>>
            const total = rows.length > 0 ? asInt(rows[0].total_count, 0) : 0
            return NextResponse.json({
                ok: true,
                source: "item",
                items: rows,
                total,
                page,
                pageSize,
            })
        }

        if (!isEquipment) {
            if (group === "consumable") {
                query = query.in("type", [501, 502])
            } else if (group === "gem") {
                query = query.in("type", [503, 504, 507])
            } else if (group === "material") {
                query = query.eq("kind", 6)
            } else if (group === "skillbook") {
                query = query.in("type", [505, 506])
            } else if (group === "other") {
                query = query
                    .neq("kind", 6)
                    .not("type", "in", "(501,502,503,504,505,506,507,550,551,552)")
            }
        }

        if (typeFilter >= 0 && !isEquipment) {
            query = query.eq("type", typeFilter)
        }
        if (kindFilter >= 0) {
            query = query.eq("kind", kindFilter)
        }

        if (q) {
            const numericId = Number.parseInt(q, 10)
            if (/^\d+$/.test(q) && Number.isFinite(numericId)) {
                query = query.or(
                    `id.eq.${numericId},name.ilike.%${q}%${isEquipment ? "" : `,type.eq.${numericId}`}`
                )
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
            source: isEquipment ? "equipment" : "item",
            items: data || [],
            total: count ?? 0,
            page,
            pageSize,
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh sách vật phẩm")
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
        return badRequest("Tên vật phẩm không được để trống")
    }

    const source = body.source === "equipment" ? "equipment" : "item"
    const tableName =
        source === "equipment"
            ? "data_tbl_equipt_template"
            : "data_tbl_item_template"

    try {
        const admin = createAdminClient()
        let id = asInt(body.id, 0)
        if (id <= 0) {
            const { data: maxRow } = await admin
                .schema("data")
                .from(tableName)
                .select("id")
                .order("id", { ascending: false })
                .limit(1)
                .maybeSingle()
            id = asInt(maxRow?.id, 0) + 1
        } else {
            const { data: existing } = await admin
                .schema("data")
                .from(tableName)
                .select("id")
                .eq("id", id)
                .maybeSingle()
            if (existing) {
                return badRequest(`ID #${id} đã tồn tại trong ${tableName}`)
            }
        }

        const insertRow: Record<string, unknown> =
            source === "equipment"
                ? {
                      id,
                      name,
                      description: asString(body.description),
                      info: asString(body.info),
                      req_class: asString(body.req_class),
                      color: asInt(body.color, 0),
                      color_code: asInt(body.color, 0),
                      req_level: asInt(body.req_level, 1),
                      price: asInt(body.price, 0),
                      gold: asInt(body.gold, 0),
                      kind: asInt(body.kind, 1),
                      position: asInt(body.position, 1),
                      endure_max: asInt(body.endure_max, 100),
                      hole_num: asInt(body.hole_num, 0),
                      main_prop1: asInt(body.main_prop1, 0),
                      main_prop_num1: asInt(body.main_prop_num1, 0),
                      main_prop2: asInt(body.main_prop2, 0),
                      main_prop_num2: asInt(body.main_prop_num2, 0),
                      prop1: asInt(body.prop1, 0),
                      prop_num1: asInt(body.prop_num1, 0),
                      prop2: asInt(body.prop2, 0),
                      prop_num2: asInt(body.prop_num2, 0),
                      bind_type: asInt(body.bind_type, 0),
                      item_level: asInt(body.item_level, 1),
                      icon_code: asInt(body.icon_code, 0),
                      res_code: asInt(body.res_code, 0),
                      bright_code: asInt(body.bright_code, 0),
                      active_equip_id: 0,
                      active_prop_num: 0,
                      active_prop_type: 0,
                      bind_prop_num: 0,
                      is_test: 0,
                      makable: 0,
                      next_equ_tid: 0,
                      repairable: 1,
                      require_item1: 0,
                      require_item2: 0,
                      require_item3: 0,
                      require_num1: 0,
                      require_num2: 0,
                      require_num3: 0,
                      stack_max: 1,
                      succ_rate: 100,
                      suit_id: 0,
                      t: -1,
                      tradable: 1,
                      type: asInt(body.type, 100),
                      use_type: 0,
                      wav_code: 0,
                  }
                : {
                      id,
                      name,
                      description: asString(body.description),
                      info: asString(body.info),
                      req_class: asString(body.req_class),
                      color: asInt(body.color, 0),
                      color_code: asInt(body.color, 0),
                      req_level: asInt(body.req_level, 1),
                      price: asInt(body.price, 0),
                      gold: asInt(body.gold, 0),
                      honor: asInt(body.honor, 0),
                      t: asInt(body.t, -1),
                      type: asInt(body.type, 500),
                      kind: asInt(body.kind, 5),
                      use_type: asInt(body.use_type, 0),
                      prop_type: asInt(body.prop_type, 0),
                      propl_num: asInt(body.propl_num, 0),
                      i1: asInt(body.i1, 0),
                      i2: asInt(body.i2, 0),
                      i3: asInt(body.i3, 0),
                      n1: asInt(body.n1, 0),
                      n2: asInt(body.n2, 0),
                      n3: asInt(body.n3, 0),
                      stack_max: Math.max(1, asInt(body.stack_max, 99)),
                      bind_type: asInt(body.bind_type, 0),
                      tradable: asInt(body.tradable, 1),
                      skill_id: asInt(body.skill_id, 0),
                      icon_code: asInt(body.icon_code, 0),
                      res_code: asInt(body.res_code, 0),
                      is_test: 0,
                      item_level: 1,
                      level: 1,
                      makable: 0,
                      next_jewel_tid: 0,
                      single_flag: 0,
                  }

        const copyFrom = asInt(body.copyFrom, 0)
        let newRow = insertRow
        if (copyFrom > 0) {
            const { data: original, error: copyError } = await admin
                .schema("data")
                .from(tableName)
                .select("*")
                .eq("id", copyFrom)
                .maybeSingle()
            if (copyError) throw new Error(copyError.message)
            if (!original) return badRequest("Không tìm thấy vật phẩm gốc để nhân bản")
            const changed = Object.fromEntries(
                Object.entries(insertRow).filter(([key]) => body[key] !== undefined)
            )
            newRow = { ...original, ...changed, id }
        }

        const { data: created, error } = await admin
            .schema("data")
            .from(tableName)
            .insert(newRow)
            .select("*")
            .single()

        if (error) throw new Error(error.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: tableName,
            conflictColumn: "id",
            row: created as Record<string, unknown>,
        })

        return NextResponse.json({
            ok: true,
            source,
            item: created,
            message: `Đã tạo mới ${source === "equipment" ? "trang bị" : "vật phẩm"} #${id}`,
        })
    } catch (error) {
        return internalError(error, "Không thể tạo mới vật phẩm")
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
        return badRequest("ID vật phẩm không hợp lệ")
    }

    const source = body.source === "equipment" ? "equipment" : "item"
    const tableName =
        source === "equipment"
            ? "data_tbl_equipt_template"
            : "data_tbl_item_template"
    const allowedFields =
        source === "equipment" ? EQUIPT_TEMPLATE_FIELDS : ITEM_TEMPLATE_FIELDS

    const textFields = new Set(["name", "description", "info", "req_class"])
    const updateData: Record<string, unknown> = {}

    for (const field of allowedFields) {
        if (body[field] === undefined) continue
        if (textFields.has(field)) {
            updateData[field] = asString(body[field])
        } else {
            const num = Number(body[field])
            if (!Number.isFinite(num)) {
                return badRequest(`Giá trị trường ${field} phải là số hợp lệ`)
            }
            updateData[field] = num
        }
    }

    if (Object.keys(updateData).length === 0) {
        return badRequest("Không có trường nào cần cập nhật")
    }

    try {
        const admin = createAdminClient()
        const { data: updated, error } = await admin
            .schema("data")
            .from(tableName)
            .update(updateData)
            .eq("id", id)
            .select("*")
            .single()

        if (error) throw new Error(error.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: tableName,
            conflictColumn: "id",
            row: updated as Record<string, unknown>,
        })

        return NextResponse.json({
            ok: true,
            source,
            item: updated,
            message: `Đã lưu vật phẩm #${id} và đồng bộ file seed bảo lưu`,
        })
    } catch (error) {
        return internalError(error, "Không thể cập nhật vật phẩm")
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
        return badRequest("ID vật phẩm không hợp lệ")
    }

    const source = body.source === "equipment" ? "equipment" : "item"
    const tableName =
        source === "equipment"
            ? "data_tbl_equipt_template"
            : "data_tbl_item_template"

    try {
        const admin = createAdminClient()
        const { data: existing, error: findErr } = await admin
            .schema("data")
            .from(tableName)
            .select("*")
            .eq("id", id)
            .maybeSingle()

        if (findErr) throw new Error(findErr.message)
        if (!existing) {
            return badRequest(`Không tìm thấy vật phẩm #${id}`)
        }

        const backup = await appendDeleteBackup({
            entityType: source,
            table: tableName,
            id,
            name: asString((existing as Record<string, unknown>).name, `#${id}`),
            row: existing as Record<string, unknown>,
        })

        const { error: delErr } = await admin
            .schema("data")
            .from(tableName)
            .delete()
            .eq("id", id)
        if (delErr) throw new Error(delErr.message)

        await recordRowDeleteOverride({
            schema: "data",
            table: tableName,
            pkColumn: "id",
            pkValue: id,
        })

        return NextResponse.json({
            ok: true,
            deletedId: id,
            backupId: backup.backupId,
            message: `Đã xóa vật phẩm #${id} và lưu bản sao lưu (${backup.backupId})`,
        })
    } catch (error) {
        return internalError(error, "Không thể xóa vật phẩm")
    }
}
