import { createServerClient } from "@supabase/ssr"
import { NextResponse, type NextRequest } from "next/server"

import {
    getSupabaseServerUrl,
    getSupabasePublishableKey,
} from "@/lib/supabase/env"

function hasAuthCookies(request: NextRequest): boolean {
    return request.cookies
        .getAll()
        .some(c => c.name.startsWith("sb-") && c.name.includes("-auth-token"))
}

function clearAuthCookies(request: NextRequest, response: NextResponse) {
    request.cookies
        .getAll()
        .filter(c => c.name.startsWith("sb-"))
        .forEach(({ name }) => {
            request.cookies.delete(name)
            response.cookies.set(name, "", { maxAge: 0, path: "/" })
        })
}

export async function updateSession(request: NextRequest) {
    let supabaseResponse = NextResponse.next({ request })

    if (!hasAuthCookies(request)) {
        return { isAdmin: false, supabaseResponse }
    }

    const supabase = createServerClient(
        getSupabaseServerUrl(),
        getSupabasePublishableKey(),
        {
            cookies: {
                getAll() {
                    return request.cookies.getAll()
                },
                setAll(cookiesToSet) {
                    cookiesToSet.forEach(({ name, value }) =>
                        request.cookies.set(name, value)
                    )
                    supabaseResponse = NextResponse.next({ request })
                    cookiesToSet.forEach(({ name, value, options }) =>
                        supabaseResponse.cookies.set(name, value, options)
                    )
                },
            },
        }
    )

    const {
        data: { user },
        error,
    } = await supabase.auth.getUser()

    if (error) {
        if (error.status === 401 || error.status === 403) {
            clearAuthCookies(request, supabaseResponse)
        }
        return { isAdmin: false, supabaseResponse }
    }
    if (!user) {
        return { isAdmin: false, supabaseResponse }
    }

    const { data: isAdmin, error: adminError } = await supabase.rpc("is_admin")
    return { isAdmin: !adminError && isAdmin === true, supabaseResponse }
}
