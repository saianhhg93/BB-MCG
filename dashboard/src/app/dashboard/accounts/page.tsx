import { redirect } from "next/navigation"
import { AccountsManager } from "@/components/accounts/accounts-manager"
import { APP_ROUTES } from "@/lib/routes"
import { readAdminSessionFromCookies } from "@/lib/server/admin-session"

export default async function AccountsPage() {
    const session = await readAdminSessionFromCookies()
    if (!session) {
        redirect(APP_ROUTES.dashboard)
    }

    return <AccountsManager />
}
