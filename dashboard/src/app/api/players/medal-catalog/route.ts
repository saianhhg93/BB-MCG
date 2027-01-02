import { NextRequest, NextResponse } from "next/server"

import {
    EQUIPPABLE_MEDAL_SIDS,
    filterEquippableMedalCatalog,
    type MedalCatalogItem,
} from "@/lib/medal-helpers"
import {
    internalError,
    requireAdminSession,
} from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const admin = createAdminClient()
        const { data, error } = await admin
            .schema("data")
            .from("data_tbl_medal")
            .select(
                "id, name, sid, level, q, clevel, prop_type, prop_val, preflag, icon_code, basic_tid"
            )
            .in("sid", [...EQUIPPABLE_MEDAL_SIDS])
            .order("id", { ascending: true })

        if (error) {
            throw new Error(error.message)
        }

        const mapped: MedalCatalogItem[] = (data ?? []).map(row => ({
            id: Number(row.id),
            name: row.name || `Ấn Chương #${row.id}`,
            sid: Number(row.sid ?? 0),
            level: Number(row.level ?? 0),
            q: Number(row.q ?? 0),
            clevel: Number(row.clevel ?? 0),
            propType: Number(row.prop_type ?? 0),
            propVal: Number(row.prop_val ?? 0),
            preflag: Number(row.preflag ?? 0),
            iconCode: Number(row.icon_code ?? 0),
            basicTid: Number(row.basic_tid ?? 0),
        }))

        return NextResponse.json({
            ok: true,
            medals: filterEquippableMedalCatalog(mapped),
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh mục Ấn Chương")
    }
}
