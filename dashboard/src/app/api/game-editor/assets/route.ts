import { createHash } from "node:crypto"
import { writeFile } from "node:fs/promises"
import { join } from "node:path"
import { NextRequest, NextResponse } from "next/server"

import {
    buildIconIndex,
    buildIconRelativePath,
    computeIconHashedFilename,
    resolveHashedIcon,
    resolveIconDirectory,
} from "@/lib/icons/resolver"
import {
    asInt,
    badRequest,
    internalError,
    requireAdminSession,
} from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

const MAX_UPLOAD_BYTES = 2 * 1024 * 1024

type EffectAssetItem = {
    id: number
    label: string
    logicalPath: string
    category: "effect" | "bullet"
    swfUrl: string
}

let cachedEffects: EffectAssetItem[] | null = null

async function scanEffectAssets(): Promise<EffectAssetItem[]> {
    if (cachedEffects) return cachedEffects

    const dir = await resolveIconDirectory()
    if (!dir) return []

    const index = await buildIconIndex(dir)
    const found: EffectAssetItem[] = []

    const word2Groups: Array<{
        folderCode: number
        folder: string
        word1: string
        w2Code: number
        w2Prefix: string
        category: "effect" | "bullet"
        ranges: Array<[number, number]>
    }> = [
        {
            folderCode: 80,
            folder: "effect/",
            word1: "EFF_",
            w2Code: 130,
            w2Prefix: "PLAYER_",
            category: "effect",
            ranges: [
                [1, 60],
                [10001, 10050],
            ],
        },
        {
            folderCode: 80,
            folder: "effect/",
            word1: "EFF_",
            w2Code: 180,
            w2Prefix: "EFF_",
            category: "effect",
            ranges: [[1, 60]],
        },
        {
            folderCode: 80,
            folder: "effect/",
            word1: "EFF_",
            w2Code: 190,
            w2Prefix: "FIRE_",
            category: "effect",
            ranges: [[1, 40]],
        },
        {
            folderCode: 80,
            folder: "effect/",
            word1: "EFF_",
            w2Code: 200,
            w2Prefix: "NORMAL_",
            category: "effect",
            ranges: [[1, 60]],
        },
        {
            folderCode: 100,
            folder: "bullet/",
            word1: "BLT_",
            w2Code: 200,
            w2Prefix: "NORMAL_",
            category: "bullet",
            ranges: [[1, 50]],
        },
        {
            folderCode: 100,
            folder: "bullet/",
            word1: "BLT_",
            w2Code: 130,
            w2Prefix: "PLAYER_",
            category: "bullet",
            ranges: [[1, 50]],
        },
    ]

    for (const g of word2Groups) {
        for (const [start, end] of g.ranges) {
            for (let num = start; num <= end; num++) {
                const suf = String(num).padStart(6, "0")
                const rel = `${g.folder}${g.word1}${g.w2Prefix}${suf}.swf`
                const hash = createHash("md5")
                    .update(`resource/${rel}`, "utf8")
                    .digest("hex")
                if (index.hashedFiles.has(hash)) {
                    const id =
                        2_000_000_000_000 +
                        g.folderCode * 1_000_000_000 +
                        g.w2Code * 1_000_000 +
                        num
                    found.push({
                        id,
                        label: `${g.word1}${g.w2Prefix}${suf}`,
                        logicalPath: `resource/${rel}`,
                        category: g.category,
                        swfUrl: `/api/game-editor/swf/${id}`,
                    })
                }
            }
        }
    }

    cachedEffects = found
    return found
}

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const sp = request.nextUrl.searchParams
        const inspectCode = asInt(sp.get("inspectCode"), 0)

        if (inspectCode > 0) {
            const dir = await resolveIconDirectory()
            const index = await buildIconIndex(dir)
            const match = resolveHashedIcon(dir, index, inspectCode)
            const logicalPath =
                match?.logicalPath || buildIconRelativePath(inspectCode)
            const isImage = /\.(png|jpe?g|webp)$/i.test(logicalPath)
            const isSwf = /\.swf$/i.test(logicalPath)
            return NextResponse.json({
                ok: true,
                code: inspectCode,
                logicalPath,
                exists: Boolean(match),
                isImage,
                isSwf,
                previewUrl:
                    match && isImage ? `/api/icons/${inspectCode}` : null,
                swfUrl:
                    match && isSwf
                        ? `/api/game-editor/swf/${inspectCode}`
                        : null,
            })
        }

        const kind = (sp.get("kind") || "item").trim()
        const q = (sp.get("q") || "").trim()
        const limit = Math.min(60, Math.max(8, asInt(sp.get("limit"), 36)))

        if (kind === "effect") {
            const effects = await scanEffectAssets()
            const filtered = q
                ? effects.filter(
                      e =>
                          String(e.id).includes(q) ||
                          e.label.toLowerCase().includes(q.toLowerCase()) ||
                          e.logicalPath.toLowerCase().includes(q.toLowerCase())
                  )
                : effects
            return NextResponse.json({
                ok: true,
                kind: "effect",
                items: filtered.slice(0, limit),
                total: filtered.length,
            })
        }

        const admin = createAdminClient()

        if (kind === "equipment_model" || kind === "creature_model") {
            const tableName =
                kind === "equipment_model"
                    ? "data_tbl_equipt_template"
                    : "data_tbl_creature"
            let mQuery = admin
                .schema("data")
                .from(tableName)
                .select("id, name, icon_code, res_code")
                .gt("res_code", 0)

            if (q) {
                const numeric = Number.parseInt(q, 10)
                if (/^\d+$/.test(q) && Number.isFinite(numeric)) {
                    mQuery = mQuery.or(
                        `id.eq.${numeric},res_code.eq.${numeric},name.ilike.%${q}%`
                    )
                } else {
                    mQuery = mQuery.ilike("name", `%${q}%`)
                }
            }

            const { data: modelRows, error: modelErr } = await mQuery
                .order("id", { ascending: true })
                .limit(120)

            if (modelErr) throw new Error(modelErr.message)

            const seenRes = new Set<number>()
            const items: Array<{
                id: number
                iconCode: number
                label: string
                logicalPath: string
                previewUrl: string | null
                swfUrl: string
            }> = []

            for (const row of (modelRows || []) as Array<{
                id: number
                name: string | null
                icon_code: number
                res_code: number
            }>) {
                const resCode = asInt(row.res_code)
                const iconCode = asInt(row.icon_code)
                if (resCode <= 0 || seenRes.has(resCode)) continue
                seenRes.add(resCode)
                items.push({
                    id: resCode,
                    iconCode,
                    label: row.name || `#${row.id}`,
                    logicalPath: buildIconRelativePath(resCode),
                    previewUrl: iconCode > 0 ? `/api/icons/${iconCode}` : null,
                    swfUrl: `/api/game-editor/swf/${resCode}`,
                })
                if (items.length >= limit) break
            }

            return NextResponse.json({
                ok: true,
                kind,
                items,
                total: items.length,
            })
        }
        let tableName = "data_tbl_item_template"
        if (kind === "equipment") tableName = "data_tbl_equipt_template"
        else if (kind === "skill") tableName = "data_tbl_skill"
        else if (kind === "creature") tableName = "data_tbl_creature"
        else if (kind === "buff") tableName = "data_tbl_buff"

        let query = admin
            .schema("data")
            .from(tableName)
            .select("id, name, icon_code")
            .gt("icon_code", 0)

        if (q) {
            const numeric = Number.parseInt(q, 10)
            if (/^\d+$/.test(q) && Number.isFinite(numeric)) {
                query = query.or(
                    `id.eq.${numeric},icon_code.eq.${numeric},name.ilike.%${q}%`
                )
            } else {
                query = query.ilike("name", `%${q}%`)
            }
        }

        const { data, error } = await query
            .order("id", { ascending: true })
            .limit(120)

        if (error) throw new Error(error.message)

        const seen = new Set<number>()
        const items: Array<{
            iconCode: number
            sampleName: string
            sampleId: number
            logicalPath: string
            previewUrl: string
        }> = []

        for (const row of (data || []) as Array<{
            id: number
            name: string | null
            icon_code: number
        }>) {
            const code = asInt(row.icon_code)
            if (code <= 0 || seen.has(code)) continue
            seen.add(code)
            items.push({
                iconCode: code,
                sampleName: row.name || `#${row.id}`,
                sampleId: row.id,
                logicalPath: buildIconRelativePath(code),
                previewUrl: `/api/icons/${code}`,
            })
            if (items.length >= limit) break
        }

        return NextResponse.json({
            ok: true,
            kind,
            items,
        })
    } catch (error) {
        return internalError(error, "Không thể tải thư viện hình ảnh / hiệu ứng")
    }
}

export async function POST(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const formData = await request.formData()
        const file = formData.get("file")
        const category = String(formData.get("category") || "item").trim()

        if (!(file instanceof File)) {
            return badRequest("Thiếu file ảnh tải lên")
        }
        if (file.size <= 0 || file.size > MAX_UPLOAD_BYTES) {
            return badRequest("Dung lượng ảnh phải từ 1 byte đến 2MB")
        }

        const mime = file.type.toLowerCase()
        let extCode = 4 // .png
        if (mime === "image/jpeg" || mime === "image/jpg") {
            extCode = 3 // .jpg
        } else if (mime !== "image/png" && mime !== "image/webp") {
            return badRequest("Chỉ hỗ trợ ảnh PNG, JPG hoặc WEBP")
        }

        const dir = await resolveIconDirectory()
        if (!dir) {
            return badRequest("Không tìm thấy thư mục tài nguyên frontend/s/res")
        }

        let folderCode = 30 // item
        let word2Code = 200 // NORMAL_
        if (category === "equipment") {
            folderCode = 70
            word2Code = 200
        } else if (category === "skill") {
            folderCode = 140
            word2Code = 200
        } else if (category === "creature") {
            folderCode = 60
            word2Code = 100
        }

        const index = await buildIconIndex(dir)
        let selectedCode = 0
        let targetHash = ""
        let logicalPath = ""

        const customCode = asInt(formData.get("customCode"), 0)
        if (customCode > 0) {
            const info = computeIconHashedFilename(customCode, "icon")
            if (!info) return badRequest("Mã icon_code tùy chỉnh không hợp lệ")
            selectedCode = customCode
            targetHash = info.hash
            logicalPath = info.logicalPath
        } else {
            for (let seq = 900001; seq <= 999999; seq++) {
                const candidate =
                    extCode * 1_000_000_000_000 +
                    folderCode * 1_000_000_000 +
                    word2Code * 1_000_000 +
                    seq
                const info = computeIconHashedFilename(candidate, "icon")
                if (info && !index.hashedFiles.has(info.hash)) {
                    selectedCode = candidate
                    targetHash = info.hash
                    logicalPath = info.logicalPath
                    break
                }
            }
        }

        if (!selectedCode || !targetHash) {
            return badRequest("Không thể cấp mã icon_code mới")
        }

        const buffer = Buffer.from(await file.arrayBuffer())
        await writeFile(join(dir, targetHash), buffer)

        return NextResponse.json({
            ok: true,
            iconCode: selectedCode,
            logicalPath,
            hash: targetHash,
            previewUrl: `/api/icons/${selectedCode}`,
            message: `Đã tải ảnh lên thành công (icon_code: ${selectedCode})`,
        })
    } catch (error) {
        return internalError(error, "Không thể tải ảnh minh họa lên")
    }
}
