import { NextRequest, NextResponse } from "next/server"

import { checkGood } from "@/lib/gold-digging"
import { recordRowUpsertOverride } from "@/lib/server/admin-overrides-seed"
import { asInt, badRequest, internalError, requireAdminSession } from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

const TABLE = "data_tbl_gold_digging"

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const data = createAdminClient().schema("data")
        const { data: rows, error } = await data
            .from(TABLE)
            .select("item_id,amount,price,weight,is_enabled")
            .order("weight", { ascending: false })
            .order("item_id")
        if (error) throw new Error(error.message)
        const { data: items, error: itemError } = await data
            .from("data_tbl_item_template")
            .select("id,name")
            .in("id", rows.map(row => row.item_id))
        if (itemError) throw new Error(itemError.message)
        const names = new Map(items.map(item => [Number(item.id), String(item.name)]))
        return NextResponse.json({
            ok: true,
            items: rows.map(row => ({
                itemId: row.item_id,
                name: names.get(Number(row.item_id)) ?? `#${row.item_id}`,
                amount: row.amount,
                price: row.price,
                weight: Number(row.weight),
                enabled: row.is_enabled,
            })),
        })
    } catch (error) {
        return internalError(error, "Không thể tải hàng Đào Kim Ma Lực")
    }
}

export async function PUT(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    const body = (await request.json().catch(() => ({}))) as Record<string, unknown>
    const itemId = asInt(body.itemId, 0)
    if (itemId <= 0) return badRequest("Hãy nhập mã vật phẩm")
    const good = {
        amount: Number(body.amount),
        price: Number(body.price),
        weight: Number(body.weight),
    }
    const problem = checkGood(good)
    if (problem) return badRequest(problem)
    try {
        const data = createAdminClient().schema("data")
        const { data: item, error } = await data
            .from("data_tbl_item_template")
            .select("id,name")
            .eq("id", itemId)
            .maybeSingle()
        if (error) throw new Error(error.message)
        if (!item) return badRequest(`Không có vật phẩm #${itemId}`)
        const { data: saved, error: saveError } = await data
            .from(TABLE)
            .upsert({ item_id: itemId, ...good, is_enabled: body.enabled !== false })
            .select("*")
            .single()
        if (saveError) throw new Error(saveError.message)
        await recordRowUpsertOverride({
            schema: "data",
            table: TABLE,
            conflictColumn: "item_id",
            row: saved as Record<string, unknown>,
        })
        return NextResponse.json({ ok: true, message: `Đã lưu ${item.name}` })
    } catch (error) {
        return internalError(error, "Không thể lưu hàng Đào Kim Ma Lực")
    }
}
