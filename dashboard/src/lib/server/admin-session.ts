import {
    DEFAULT_ADMIN_USER,
    type AdminSession,
    getAdminSecret,
} from "@/lib/admin-auth"
import { createClient } from "@/lib/supabase/server"

export async function readAdminSessionFromCookies(): Promise<AdminSession | null> {
    const supabase = await createClient()
    const {
        data: { user },
    } = await supabase.auth.getUser()
    if (!user) {
        return null
    }

    const { data: isAdmin, error } = await supabase.rpc("is_admin")
    if (error || isAdmin !== true) {
        return null
    }

    return {
        secret: getAdminSecret(),
        user: user.email ?? DEFAULT_ADMIN_USER,
    }
}

export async function readAdminSessionFromRequest(
    _request?: unknown
): Promise<AdminSession | null> {
    return readAdminSessionFromCookies()
}
