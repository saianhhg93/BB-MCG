import { NextRequest, NextResponse } from "next/server"

import { HTTP_STATUS } from "@/constants/http-status"
import { type GMEvent, parseGMEvent } from "@/lib/gm-events"
import { badRequest, requireAdminSession } from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

function internalError(error: unknown): NextResponse {
    return NextResponse.json(
        {
            ok: false,
            error_code: "internal_error",
            message:
                error instanceof Error ? error.message : "Không xử lý được yêu cầu",
        },
        { status: HTTP_STATUS.INTERNAL_SERVER_ERROR }
    )
}

function notFound(): NextResponse {
    return NextResponse.json(
        { ok: false, error_code: "not_found", message: "Sự kiện không còn tồn tại" },
        { status: 404 }
    )
}

function readID(value: unknown): number | null {
    return typeof value === "number" && Number.isSafeInteger(value) && value > 0
        ? value
        : null
}

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse
    try {
        const { data, error } = await createAdminClient().rpc("list_gm_events")
        if (error) throw new Error(error.message)
        return NextResponse.json({ ok: true, items: (data as GMEvent[]) || [] })
    } catch (error) {
        return internalError(error)
    }
}

async function save(request: NextRequest, isUpdate: boolean) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    let id: number | null = null
    let event: ReturnType<typeof parseGMEvent>
    try {
        const body = (await request.json()) as Record<string, unknown>
        event = parseGMEvent(body)
        id = isUpdate ? readID(body.id) : null
    } catch (error) {
        return badRequest(
            error instanceof SyntaxError || !(error instanceof Error)
                ? "Dữ liệu gửi lên không hợp lệ"
                : error.message
        )
    }
    if (isUpdate && id === null) return badRequest("Thiếu mã sự kiện")

    try {
        const { data, error } = await createAdminClient().rpc("save_gm_event", {
            p_id: id,
            p_event: event,
        })
        if (error) throw new Error(error.message)
        const item = (data as GMEvent[] | null)?.[0]
        return item ? NextResponse.json({ ok: true, item }) : notFound()
    } catch (error) {
        return internalError(error)
    }
}

export async function POST(request: NextRequest) {
    return save(request, false)
}

export async function PUT(request: NextRequest) {
    return save(request, true)
}

export async function DELETE(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse
    const id = readID(Number(request.nextUrl.searchParams.get("id")))
    if (id === null) return badRequest("Thiếu mã sự kiện")
    try {
        const { data, error } = await createAdminClient().rpc("delete_gm_event", {
            p_id: id,
        })
        if (error) throw new Error(error.message)
        return data === true ? NextResponse.json({ ok: true }) : notFound()
    } catch (error) {
        return internalError(error)
    }
}
