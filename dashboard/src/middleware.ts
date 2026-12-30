import { NextResponse, type NextRequest } from "next/server"

import { APP_ROUTES } from "@/lib/routes"
import { isPublicRoute } from "@/lib/server/public-routes"
import { updateSession } from "@/lib/supabase/middleware"

export async function middleware(request: NextRequest) {
    const { pathname } = request.nextUrl
    if (isPublicRoute(request.method, pathname)) {
        return NextResponse.next()
    }

    const { isAdmin, supabaseResponse } = await updateSession(request)
    if (isAdmin) {
        return supabaseResponse
    }

    const denied =
        pathname === "/api" || pathname.startsWith("/api/")
            ? NextResponse.json(
                  {
                      ok: false,
                      error_code: "admin_auth_required",
                      message: "Yêu cầu đăng nhập quản trị viên.",
                  },
                  { status: 401 }
              )
            : NextResponse.redirect(
                  new URL(APP_ROUTES.login, request.nextUrl),
                  303
              )
    supabaseResponse.cookies.getAll().forEach(cookie => {
        denied.cookies.set(cookie)
    })
    return denied
}

export const config = {
    runtime: "nodejs",
    matcher: ["/((?!_next/static/|_next/image|favicon.ico$).*)"],
}
