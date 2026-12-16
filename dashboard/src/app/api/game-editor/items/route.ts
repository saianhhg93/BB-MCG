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

const ITEM_GROUP_VALUES = new Set([
    "all",
    "equipment",
    "consumable",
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

        if (!isEquipment) {
            if (group === "consumable") {
                query = query.in("type", [500, 501, 502, 503, 504])
            } else if (group === "box") {
                query = query.or("type.in.(508,550,551,552),use_type.eq.1")
            } else if (group === "material") {
                query = query.eq("kind", 6)
            } else if (group === "skillbook") {
                query = query.in("type", [505, 506])
            } else if (group === "other") {
                query = query.eq("kind", 14)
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
