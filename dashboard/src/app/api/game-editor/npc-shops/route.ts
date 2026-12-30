import { NextRequest, NextResponse } from "next/server"

import { recordRowUpsertOverride } from "@/lib/server/admin-overrides-seed"
import { asInt, badRequest, internalError, requireAdminSession } from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

const RESULT_LIMIT = 40

type NpcRow = { id: number; name: string; shop_id: number | null; pos_map_id: number | null }

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    const params = request.nextUrl.searchParams
    const shopId = asInt(params.get("shopId"), 0)
    const search = (params.get("q") ?? "").trim()
    try {
        const data = createAdminClient().schema("data")
        let query = data.from("data_tbl_npc").select("id,name,shop_id,pos_map_id")
        if (shopId > 0) query = query.eq("shop_id", shopId)
        else if (/^\d+$/.test(search)) query = query.eq("id", Number(search))
        else query = query.ilike("name", `%${search}%`).gt("pos_map_id", 0)
        const { data: rows, error } = await query.order("id").limit(RESULT_LIMIT)
        if (error) throw new Error(error.message)

        const npcs = rows as NpcRow[]
        const mapIds = [...new Set(npcs.map(npc => Number(npc.pos_map_id ?? 0)))]
        const { data: maps, error: mapError } = await data
            .from("data_tbl_map")
            .select("id,name")
            .in("id", mapIds)
        if (mapError) throw new Error(mapError.message)
        const mapNames = new Map(maps.map(map => [Number(map.id), String(map.name)]))
        return NextResponse.json({
            ok: true,
            items: npcs.map(npc => ({
                id: npc.id,
                name: npc.name,
                shopId: Number(npc.shop_id ?? 0),
                mapName: mapNames.get(Number(npc.pos_map_id ?? 0)) ?? "",
            })),
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh sách NPC")
    }
}

export async function PATCH(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    const body = (await request.json().catch(() => ({}))) as Record<string, unknown>
    const npcId = asInt(body.npcId, 0)
    const shopId = asInt(body.shopId, -1)
    if (npcId <= 0 || shopId < 0) return badRequest("Hãy chọn NPC và shop")
    try {
        const data = createAdminClient().schema("data")
        if (shopId > 0) {
            const { data: shop, error } = await data
                .from("data_tbl_shop")
                .select("id")
                .eq("id", shopId)
                .maybeSingle()
            if (error) throw new Error(error.message)
            if (!shop) return badRequest(`Không có shop #${shopId}`)
        }
        const { data: saved, error } = await data
            .from("data_tbl_npc")
            .update({ shop_id: shopId })
            .eq("id", npcId)
            .select("*")
            .maybeSingle()
        if (error) throw new Error(error.message)
        if (!saved) return badRequest(`Không có NPC #${npcId}`)
        await recordRowUpsertOverride({
            schema: "data",
            table: "data_tbl_npc",
            conflictColumn: "id",
            row: saved as Record<string, unknown>,
        })
        return NextResponse.json({
            ok: true,
            message: shopId > 0 ? `${saved.name} giờ mở shop #${shopId}` : `${saved.name} không còn mở shop`,
        })
    } catch (error) {
        return internalError(error, "Không thể đổi shop của NPC")
    }
}
