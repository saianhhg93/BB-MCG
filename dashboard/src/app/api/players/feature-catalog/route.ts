import { NextRequest, NextResponse } from "next/server"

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
        const [
            { data: hearts, error: hErr },
            { data: runes, error: rErr },
            { data: chips, error: cErr },
            { data: decoShows, error: dsErr },
            { data: decoHoles, error: dhErr },
            { data: mystres, error: mErr },
            { data: recipes, error: mrErr },
            { data: medals, error: emErr },
        ] = await Promise.all([
            admin
                .schema("data")
                .from("data_tbl_creatureh_heart")
                .select("id, name, type, color, icon_code")
                .order("id", { ascending: true }),
            admin
                .schema("data")
                .from("data_tbl_deco_rune")
                .select("id, name, kind, level, icon_code")
                .order("id", { ascending: true }),
            admin
                .schema("data")
                .from("data_tbl_rune_chip")
                .select("id, name, kind, rid, icon_code")
                .order("id", { ascending: true }),
            admin
                .schema("data")
                .from("data_tbl_deco_show")
                .select("id, name, position, icon_code")
                .order("id", { ascending: true }),
            admin
                .schema("data")
                .from("data_tbl_deco_hole")
                .select("id, position, level, rate")
                .order("id", { ascending: true }),
            admin
                .schema("data")
                .from("data_tbl_mystre")
                .select("id, name, kind, level, icon_code")
                .order("id", { ascending: true }),
            admin
                .schema("data")
                .from("data_tbl_mystre_recipe")
                .select("id, name, level, icon_code")
                .order("id", { ascending: true }),
            admin
                .schema("data")
                .from("data_tbl_explorer_medal")
                .select("id, name, cost, cost_gold")
                .order("id", { ascending: true }),
        ])

        const firstErr =
            hErr || rErr || cErr || dsErr || dhErr || mErr || mrErr || emErr
        if (firstErr) throw new Error(firstErr.message)

        return NextResponse.json({
            ok: true,
            hearts: (hearts || []).map(row => ({
                id: Number(row.id),
                name: row.name || `Ma Năng #${row.id}`,
                type: Number(row.type ?? 0),
                color: Number(row.color ?? 0),
                iconCode: Number(row.icon_code ?? 0),
            })),
            runes: (runes || []).map(row => ({
                id: Number(row.id),
                name: row.name || `Phù Văn #${row.id}`,
                kind: Number(row.kind ?? 0),
                level: Number(row.level ?? 0),
                iconCode: Number(row.icon_code ?? 0),
            })),
            runeChips: (chips || []).map(row => ({
                id: Number(row.id),
                name: row.name || `Mảnh Phù Văn #${row.id}`,
                kind: Number(row.kind ?? 0),
                rid: Number(row.rid ?? 0),
                iconCode: Number(row.icon_code ?? 0),
            })),
            decoShows: (decoShows || []).map(row => ({
                id: Number(row.id),
                name: row.name || `Trang Trí #${row.id}`,
                position: Number(row.position ?? 0),
                iconCode: Number(row.icon_code ?? 0),
            })),
            decoHoles: (decoHoles || []).map(row => ({
                id: Number(row.id),
                position: Number(row.position ?? 0),
                level: Number(row.level ?? 0),
                rate: Number(row.rate ?? 0),
            })),
            mystres: (mystres || []).map(row => ({
                id: Number(row.id),
                name: row.name || `Bí Bảo #${row.id}`,
                kind: Number(row.kind ?? 0),
                level: Number(row.level ?? 0),
                iconCode: Number(row.icon_code ?? 0),
            })),
            mystreRecipes: (recipes || []).map(row => ({
                id: Number(row.id),
                name: row.name || `Công thức #${row.id}`,
                level: Number(row.level ?? 0),
                iconCode: Number(row.icon_code ?? 0),
            })),
            medals: (medals || []).map(row => ({
                id: Number(row.id),
                name: row.name || `Huy Chương Cấp ${row.id}`,
                cost: Number(row.cost ?? 0),
                costGold: Number(row.cost_gold ?? 0),
            })),
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh mục tra cứu tính năng")
    }
}
