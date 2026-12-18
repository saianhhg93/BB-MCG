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
    requireAdminSession,
} from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

const VALID_CATEGORIES = new Set(["all", "NPC", "Vàng", "VIP", "Điểm", "Khác"])

type ScannedShopRow = {
    source_table: "data_tbl_shop" | "data_tbl_credit"
    shop_id: number
    name: string
    shop_type: number
    category: "NPC" | "Vàng" | "VIP" | "Điểm" | "Khác"
    is_enabled: boolean
    slot_count: number
    active_slot_count: number
    sale_slot_count: number
    npc_names: string
    currency_summary: string
}

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    const sp = request.nextUrl.searchParams
    const category = asString(sp.get("category"), "all").trim() || "all"
    const status = asString(sp.get("status"), "all").trim().toLowerCase()
    const currency = asString(sp.get("currency"), "").trim().toLowerCase()
    const q = asString(sp.get("q"), "").trim().toLowerCase()

    if (!VALID_CATEGORIES.has(category)) {
        return badRequest("Danh mục shop không hợp lệ")
    }

    try {
        const admin = createAdminClient()
        const { data, error } = await admin.schema("data").rpc("scan_all_shops")
        if (error) throw new Error(error.message)

        const allRows = ((data || []) as ScannedShopRow[]).map(row => ({
            ...row,
            shop_id: Number(row.shop_id),
            shop_type: Number(row.shop_type),
            slot_count: Number(row.slot_count),
            active_slot_count: Number(row.active_slot_count),
            sale_slot_count: Number(row.sale_slot_count),
            is_enabled: Boolean(row.is_enabled),
            npc_names: row.npc_names || "",
            currency_summary: row.currency_summary || "",
        }))

        const countsByCategory: Record<string, number> = {
            all: allRows.length,
            NPC: 0,
            "Vàng": 0,
            VIP: 0,
            "Điểm": 0,
            "Khác": 0,
        }
        for (const row of allRows) {
            countsByCategory[row.category] =
                (countsByCategory[row.category] || 0) + 1
        }

        const filtered = allRows.filter(row => {
            if (category !== "all" && row.category !== category) {
                return false
            }
            if (status === "open" && !row.is_enabled) {
                return false
            }
            if (status === "closed" && row.is_enabled) {
                return false
            }
            if (
                currency &&
                currency !== "all" &&
                !row.currency_summary.toLowerCase().includes(currency)
            ) {
                return false
            }
            if (q) {
                const haystack = [
                    String(row.shop_id),
                    row.name,
                    row.category,
                    row.npc_names,
                    row.currency_summary,
                    row.source_table,
                ]
                    .join(" ")
                    .toLowerCase()
                if (!haystack.includes(q)) {
                    return false
                }
            }
            return true
        })

        return NextResponse.json({
            ok: true,
            items: filtered,
            total: filtered.length,
            allTotal: allRows.length,
            countsByCategory,
        })
    } catch (error) {
        return internalError(error, "Không thể quét danh sách cửa hàng")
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

    const name = asString(body.name, "").trim()
    if (!name) {
        return badRequest("Tên cửa hàng không được để trống")
    }

    const shopType = Math.max(0, asInt(body.shop_type, 0))
    const isEnabled = body.is_enabled === undefined ? true : Boolean(body.is_enabled)

    try {
        const admin = createAdminClient()
        let shopId = asInt(body.shop_id, 0)
        if (shopId <= 0) {
            const { data: maxRow, error: maxErr } = await admin
                .schema("data")
                .from("data_tbl_shop")
                .select("id")
                .order("id", { ascending: false })
                .limit(1)
                .maybeSingle()
            if (maxErr) throw new Error(maxErr.message)
            shopId = Math.max(1000, Number(maxRow?.id ?? 1000) + 1)
        }

        const { data: saved, error: upsertErr } = await admin
            .schema("data")
            .from("data_tbl_shop")
            .upsert(
                {
                    id: shopId,
                    name,
                    type: shopType,
                    is_enabled: isEnabled,
                },
                { onConflict: "id" }
            )
            .select("*")
            .single()
        if (upsertErr) throw new Error(upsertErr.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: "data_tbl_shop",
            conflictColumn: "id",
            row: saved as Record<string, unknown>,
        })

        return NextResponse.json({
            ok: true,
            item: saved,
            message: `Đã tạo cửa hàng #${shopId} (${name})`,
        })
    } catch (error) {
        return internalError(error, "Không thể tạo cửa hàng mới")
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

    const shopId = asInt(body.shop_id, 0)
    if (shopId <= 0) {
        return badRequest("Thiếu shop_id hợp lệ")
    }
    const sourceTable =
        asString(body.source_table, "data_tbl_shop").trim() === "data_tbl_credit"
            ? "data_tbl_credit"
            : "data_tbl_shop"

    try {
        const admin = createAdminClient()

        if (sourceTable === "data_tbl_credit") {
            const isEnabled = Boolean(body.is_enabled)
            const isSell = isEnabled ? 1 : 0
            const { data: updatedRows, error: updErr } = await admin
                .schema("data")
                .from("data_tbl_credit")
                .update({ is_sell: isSell })
                .eq("shop_id", shopId)
                .select("*")
            if (updErr) throw new Error(updErr.message)

            for (const row of (updatedRows || []) as Array<Record<string, unknown>>) {
                await recordRowUpsertOverride({
                    schema: "data",
                    table: "data_tbl_credit",
                    conflictColumn: "id",
                    row,
                })
            }

            return NextResponse.json({
                ok: true,
                shop_id: shopId,
                is_enabled: isEnabled,
                updatedCount: (updatedRows || []).length,
                message: isEnabled
                    ? `Đã mở Shop Điểm #${shopId}`
                    : `Đã đóng Shop Điểm #${shopId}`,
            })
        }

        const { data: existing } = await admin
            .schema("data")
            .from("data_tbl_shop")
            .select("*")
            .eq("id", shopId)
            .maybeSingle()

        const payload = {
            id: shopId,
            name:
                body.name !== undefined
                    ? asString(body.name, "").trim() || `Shop #${shopId}`
                    : asString(existing?.name, `Shop #${shopId}`),
            type:
                body.shop_type !== undefined
                    ? Math.max(0, asInt(body.shop_type, 0))
                    : Number(existing?.type ?? 0),
            is_enabled:
                body.is_enabled !== undefined
                    ? Boolean(body.is_enabled)
                    : Boolean(existing?.is_enabled ?? true),
        }

        const { data: saved, error: saveErr } = await admin
            .schema("data")
            .from("data_tbl_shop")
            .upsert(payload, { onConflict: "id" })
            .select("*")
            .single()
        if (saveErr) throw new Error(saveErr.message)

        await recordRowUpsertOverride({
            schema: "data",
            table: "data_tbl_shop",
            conflictColumn: "id",
            row: saved as Record<string, unknown>,
        })

        return NextResponse.json({
            ok: true,
            item: saved,
            message:
                body.is_enabled !== undefined && Object.keys(body).length <= 3
                    ? payload.is_enabled
                        ? `Đã mở cửa hàng #${shopId}`
                        : `Đã đóng cửa hàng #${shopId}`
                    : `Đã cập nhật cửa hàng #${shopId}`,
        })
    } catch (error) {
        return internalError(error, "Không thể cập nhật trạng thái cửa hàng")
    }
}

export async function DELETE(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    const shopId = asInt(request.nextUrl.searchParams.get("shopId"), 0)
    if (shopId <= 0) {
        return badRequest("Thiếu shopId cần xóa")
    }

    try {
        const admin = createAdminClient()
        const { data: existing, error: fetchErr } = await admin
            .schema("data")
            .from("data_tbl_shop")
            .select("*")
            .eq("id", shopId)
            .maybeSingle()
        if (fetchErr) throw new Error(fetchErr.message)
        if (!existing) {
            return badRequest(`Không tìm thấy cửa hàng #${shopId} trong data_tbl_shop`)
        }

        const { data: childSlots, error: childErr } = await admin
            .schema("data")
            .from("data_tbl_shop_slot")
            .select("*")
            .eq("sid", shopId)
        if (childErr) throw new Error(childErr.message)

        const slots = (childSlots || []) as Array<Record<string, unknown>>
        await appendDeleteBackup({
            entityType: "shop",
            table: "data_tbl_shop",
            id: shopId,
            name: asString(existing.name, `Shop #${shopId}`),
            row: existing as Record<string, unknown>,
            relatedTable: slots.length > 0 ? "data_tbl_shop_slot" : undefined,
            relatedRows: slots.length > 0 ? slots : undefined,
        })

        if (slots.length > 0) {
            const { error: delSlotsErr } = await admin
                .schema("data")
                .from("data_tbl_shop_slot")
                .delete()
                .eq("sid", shopId)
            if (delSlotsErr) throw new Error(delSlotsErr.message)

            for (const slot of slots) {
                await recordRowDeleteOverride({
                    schema: "data",
                    table: "data_tbl_shop_slot",
                    pkColumn: "id",
                    pkValue: Number(slot.id),
                })
            }
        }

        const { error: delShopErr } = await admin
            .schema("data")
            .from("data_tbl_shop")
            .delete()
            .eq("id", shopId)
        if (delShopErr) throw new Error(delShopErr.message)

        await recordRowDeleteOverride({
            schema: "data",
            table: "data_tbl_shop",
            pkColumn: "id",
            pkValue: shopId,
        })

        return NextResponse.json({
            ok: true,
            message: `Đã xóa cửa hàng #${shopId} cùng ${slots.length} vật phẩm (đã lưu backup)`,
        })
    } catch (error) {
        return internalError(error, "Không thể xóa cửa hàng")
    }
}
