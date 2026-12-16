import { readFile } from "fs/promises"
import { NextRequest, NextResponse } from "next/server"

import {
    buildIconIndex,
    resolveHashedIcon,
    resolveIconDirectory,
} from "@/lib/icons/resolver"

export const dynamic = "force-dynamic"

export async function GET(
    _req: NextRequest,
    context: { params: Promise<{ code: string }> }
) {
    const { code } = await context.params
    const resCode = Number(code)
    if (!Number.isFinite(resCode) || resCode <= 0) {
        return new NextResponse(null, { status: 404 })
    }

    const dir = await resolveIconDirectory()
    if (!dir) return new NextResponse(null, { status: 404 })

    const index = await buildIconIndex(dir)
    const match = resolveHashedIcon(dir, index, resCode)
    if (!match) return new NextResponse(null, { status: 404 })

    try {
        const binary = await readFile(match.path)
        return new NextResponse(new Uint8Array(binary), {
            status: 200,
            headers: {
                "Content-Type": "application/x-shockwave-flash",
                "Cache-Control": "public, max-age=86400",
            },
        })
    } catch {
        return new NextResponse(null, { status: 404 })
    }
}
