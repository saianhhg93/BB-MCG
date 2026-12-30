import { NextRequest, NextResponse } from "next/server"

import { ITEM_TABLES, type ItemFactRow, parseFactKeys, toFacts } from "@/lib/item-facts"
import { internalError, requireAdminSession } from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const wanted = parseFactKeys(request.nextUrl.searchParams.get("keys") ?? "")
        const admin = createAdminClient()
        const lists = await Promise.all(
            Array.from(wanted, async ([type, ids]) => {
                const table = ITEM_TABLES[type]
                const { data, error } = await admin
                    .schema("data")
                    .from(table.name)
                    .select(table.columns)
                    .in("id", ids)
                if (error) throw new Error(error.message)
                return (data as unknown as ItemFactRow[]).map(row => toFacts(type, row))
            })
        )
        return NextResponse.json({ ok: true, items: lists.flat() })
    } catch (error) {
        return internalError(error, "Không thể tải thông tin vật phẩm")
    }
}
