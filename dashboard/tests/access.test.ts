// Run with: pnpm test
import assert from "node:assert/strict"
import { existsSync, readdirSync, readFileSync } from "node:fs"
import { join, relative, sep } from "node:path"
import test from "node:test"

const root = join(import.meta.dirname, "..")
const load = (path: string) => import(new URL(path, import.meta.url).href)

const EXPECTED_PUBLIC = [
    "DELETE /api/admin/session",
    "POST /api/admin/session",
    "POST /api/change-password",
    "POST /api/register",
]

function listRoutes(): Array<{ method: string; path: string }> {
    const appDir = join(root, "src", "app")
    return readdirSync(appDir, { recursive: true, encoding: "utf8" })
        .filter(file => file.endsWith(`${sep}route.ts`))
        .flatMap(file => {
            const path = `/${relative(appDir, join(appDir, file, "..")).split(sep).join("/")}`
            const source = readFileSync(join(appDir, file), "utf8")
            return ["GET", "POST", "PUT", "PATCH", "DELETE"]
                .filter(method =>
                    new RegExp(
                        `export\\s+(async\\s+function|function|const)\\s+${method}\\b`
                    ).test(source)
                )
                .map(method => ({ method, path }))
        })
}

test("only login, register and change-password work without an admin", async () => {
    const { isPublicRoute } = await load("../src/lib/server/public-routes.ts")
    const routes = listRoutes()
    assert.ok(routes.length > 50, `found only ${routes.length} routes`)
    const open = routes
        .filter(route => isPublicRoute(route.method, route.path))
        .map(route => `${route.method} ${route.path}`)
        .sort()
    assert.deepEqual(open, EXPECTED_PUBLIC)
    for (const path of ["/api/register/", "/api/register/x", "/API/register"]) {
        assert.equal(isPublicRoute("POST", path), false, path)
    }
    assert.equal(isPublicRoute("GET", "/api/admin/session"), false)
})

test("the middleware matcher skips nothing but framework files", () => {
    assert.equal(
        existsSync(join(root, "middleware.ts")),
        false,
        "Next.js ignores a root middleware.ts when the app is in src/"
    )
    const source = readFileSync(join(root, "src", "middleware.ts"), "utf8")
    const pattern = /matcher: \["(.+)"\]/.exec(source)?.[1]
    assert.ok(pattern)
    const matcher = new RegExp(`^${pattern}$`)
    for (const path of [
        "/",
        "/dashboard",
        "/api/accounts",
        "/api/icons/1.png",
        "/api/game-editor/swf/a.swf",
        "/api/x/favicon.ico",
    ]) {
        assert.ok(matcher.test(path), path)
    }
    assert.equal(matcher.test("/_next/static/a.js"), false)
})

test("the limiter blocks after the limit and opens after the window", async () => {
    const { AttemptLimiter } = await load("../src/lib/server/attempt-limiter.ts")
    let now = 0
    const limiter = new AttemptLimiter(2, 100, () => now)
    limiter.record("a")
    assert.equal(limiter.isBlocked("a"), false)
    limiter.record("a")
    assert.equal(limiter.isBlocked("a"), true)
    assert.equal(limiter.isBlocked("b"), false)
    now = 100
    assert.equal(limiter.isBlocked("a"), false)
    limiter.record("a")
    limiter.record("a")
    limiter.clear("a")
    assert.equal(limiter.isBlocked("a"), false)
})
