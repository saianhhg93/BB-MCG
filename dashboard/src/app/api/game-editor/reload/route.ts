import { NextRequest, NextResponse } from "next/server"

import { ADMIN_SERVER_ENDPOINTS } from "@/lib/api/endpoints"
import { getOverrideSeedSummary } from "@/lib/server/admin-overrides-seed"
import { proxyAdminServerRequest } from "@/lib/server/admin-server"
import {
    internalError,
    requireAdminSession,
} from "@/lib/server/game-editor-utils"

export const dynamic = "force-dynamic"

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const summary = await getOverrideSeedSummary()
        return NextResponse.json({ ok: true, summary })
    } catch (error) {
        return internalError(error, "Không thể đọc trạng thái file seed bảo lưu")
    }
}

export async function POST(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        return await proxyAdminServerRequest(
            request,
            auth.session,
            ADMIN_SERVER_ENDPOINTS.gamedataReload
        )
    } catch (error) {
        return internalError(error, "Không thể gửi lệnh reload cache tới server")
    }
}
