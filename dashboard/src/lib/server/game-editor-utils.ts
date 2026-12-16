import { NextRequest, NextResponse } from "next/server"

import { API_MESSAGES } from "@/constants/api-messages"
import { HTTP_STATUS } from "@/constants/http-status"
import { resolveErrorMessage } from "@/lib/api/response"
import { readAdminSessionFromRequest } from "@/lib/server/admin-session"
import type { AdminSession } from "@/lib/admin-auth"

export async function requireAdminSession(
    request: NextRequest
): Promise<
    { session: AdminSession; errorResponse?: never } | { session?: never; errorResponse: NextResponse }
> {
    const session = await readAdminSessionFromRequest(request)
    if (!session) {
        return {
            errorResponse: NextResponse.json(
                {
                    ok: false,
                    error_code: "admin_auth_required",
                    message: API_MESSAGES.admin.loginRequired,
                },
                { status: HTTP_STATUS.UNAUTHORIZED }
            ),
        }
    }
    return { session }
}

export function asInt(value: unknown, fallback = 0): number {
    if (typeof value === "number" && Number.isFinite(value)) {
        return Math.trunc(value)
    }
    if (typeof value === "string" && value.trim()) {
        const parsed = Number.parseInt(value.trim(), 10)
        if (Number.isFinite(parsed)) return parsed
    }
    return fallback
}

export function asFloat(value: unknown, fallback = 0): number {
    if (typeof value === "number" && Number.isFinite(value)) {
        return value
    }
    if (typeof value === "string" && value.trim()) {
        const parsed = Number.parseFloat(value.trim())
        if (Number.isFinite(parsed)) return parsed
    }
    return fallback
}

export function asString(value: unknown, fallback = ""): string {
    if (value === null || value === undefined) return fallback
    return String(value)
}

export function parsePagination(searchParams: URLSearchParams, defaultPageSize = 20) {
    const page = Math.max(1, asInt(searchParams.get("page"), 1))
    const pageSize = Math.min(
        100,
        Math.max(5, asInt(searchParams.get("pageSize"), defaultPageSize))
    )
    const from = (page - 1) * pageSize
    const to = from + pageSize - 1
    return { page, pageSize, from, to }
}

export function badRequest(message: string): NextResponse {
    return NextResponse.json(
        { ok: false, error_code: "invalid_request", message },
        { status: HTTP_STATUS.BAD_REQUEST }
    )
}

export function internalError(error: unknown, fallbackMessage: string): NextResponse {
    return NextResponse.json(
        {
            ok: false,
            error_code: "internal_error",
            message: resolveErrorMessage(error, fallbackMessage),
        },
        { status: HTTP_STATUS.INTERNAL_SERVER_ERROR }
    )
}
