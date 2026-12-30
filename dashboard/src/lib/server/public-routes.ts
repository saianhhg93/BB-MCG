// Everything under the dashboard needs an admin session except the entries below.
const PUBLIC_ROUTES: ReadonlyArray<{ path: string; methods: readonly string[] }> =
    [
        { path: "/login", methods: ["GET", "HEAD"] },
        { path: "/api/admin/session", methods: ["POST", "DELETE"] },
        { path: "/api/register", methods: ["POST"] },
        { path: "/api/change-password", methods: ["POST"] },
    ]

export function isPublicRoute(method: string, pathname: string): boolean {
    return PUBLIC_ROUTES.some(
        route => route.path === pathname && route.methods.includes(method)
    )
}
