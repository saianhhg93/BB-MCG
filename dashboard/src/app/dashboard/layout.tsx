import { Suspense } from "react"

import { Sidebar } from "@/components/sidebar"
import { Header } from "@/components/header"
import { DEFAULT_ADMIN_USER } from "@/lib/admin-auth"

export default function DashboardLayout({
    children,
}: {
    children: React.ReactNode
}) {
    const adminUser = DEFAULT_ADMIN_USER

    return (
        <div className="flex h-screen overflow-hidden">
            <Suspense fallback={<div className="w-64 border-r" />}>
                <Sidebar adminUser={adminUser} />
            </Suspense>
            <div className="flex flex-1 flex-col overflow-hidden">
                <Suspense fallback={<div className="h-16 border-b" />}>
                    <Header adminUser={adminUser} />
                </Suspense>
                <main className="flex-1 overflow-y-auto bg-muted/40 p-6">
                    {children}
                </main>
            </div>
        </div>
    )
}
