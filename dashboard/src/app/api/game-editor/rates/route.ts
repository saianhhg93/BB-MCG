import { NextRequest, NextResponse } from "next/server"

import {
    recordRowUpsertOverride,
    removeOverrideBlock,
} from "@/lib/server/admin-overrides-seed"
import {
    asInt,
    badRequest,
    internalError,
    parsePagination,
    requireAdminSession,
} from "@/lib/server/game-editor-utils"
import {
    DB_RATE_TABLE_DEFS,
    EXCLUDED_RATE_TABLES,
    GAME_TUNING_RATE_DEFS,
    RATE_CATEGORIES,
    type DbRateTableDef,
    type GameTuningRateDef,
    type RateCategoryId,
    getDbRateTableDef,
    getGameTuningRateDef,
} from "@/lib/server/rate-registry"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

const VALID_CATEGORIES = new Set<string>([
    "all",
    "equip_upgrade",
    "pet_wing_heart",
    "loot_drop",
    "server_combat",
])

function sanitizeFilterQuery(raw: string): string {
    return raw.replace(/[%(),*\\'"]/g, "").trim()
}

function normalizeTuningValue(
    def: GameTuningRateDef,
    raw: unknown
): number | number[] | null {
    if (def.valueType === "array") {
        const expected = Array.isArray(def.defaultValue)
            ? def.defaultValue
            : []
        if (!Array.isArray(raw) || raw.length !== expected.length) {
            return null
        }
        const out: number[] = []
        for (const item of raw) {
            if (typeof item !== "number" || !Number.isFinite(item)) {
                return null
            }
            const val = def.isInteger ? Math.round(item) : item
            if (val < def.min || val > def.max) {
                return null
            }
            out.push(val)
        }
        return out
    }

    if (typeof raw !== "number" || !Number.isFinite(raw)) {
        return null
    }
    const val = def.isInteger ? Math.round(raw) : raw
    if (val < def.min || val > def.max) {
        return null
    }
    return val
}

function coerceTuningValue(
    def: GameTuningRateDef,
    raw: unknown
): number | number[] {
    if (def.valueType === "array") {
        const expected = Array.isArray(def.defaultValue)
            ? def.defaultValue
            : []
        if (!Array.isArray(raw)) {
            return [...expected]
        }
        return expected.map((fallback, idx) => {
            const candidate = Number(raw[idx])
            if (!Number.isFinite(candidate)) return fallback
            return candidate
        })
    }

    const num = Number(raw)
    if (!Number.isFinite(num)) {
        return def.defaultValue
    }
    return num
}

function valuesEqual(a: number | number[], b: number | number[]): boolean {
    if (Array.isArray(a) && Array.isArray(b)) {
        return a.length === b.length && a.every((v, i) => v === b[i])
    }
    if (!Array.isArray(a) && !Array.isArray(b)) {
        return Math.abs(a - b) < 1e-9
    }
    return false
}

async function resolveNameMaps(
    admin: ReturnType<typeof createAdminClient>,
    itemIds: number[],
    creatureIds: number[]
): Promise<{
    itemNames: Map<number, string>
    creatureNames: Map<number, string>
}> {
    const itemNames = new Map<number, string>()
    const creatureNames = new Map<number, string>()

    const tasks: Array<PromiseLike<void>> = []

    if (itemIds.length > 0) {
        tasks.push(
            admin
                .schema("data")
                .from("data_tbl_item_template")
                .select("id, name")
                .in("id", itemIds)
                .then(({ data }) => {
                    for (const row of (data || []) as Array<
                        Record<string, unknown>
                    >) {
                        const id = asInt(row.id)
                        const name = String(row.name || "").trim()
                        if (id > 0 && name) itemNames.set(id, name)
                    }
                })
        )
        tasks.push(
            admin
                .schema("data")
                .from("data_tbl_equipt_template")
                .select("id, name")
                .in("id", itemIds)
                .then(({ data }) => {
                    for (const row of (data || []) as Array<
                        Record<string, unknown>
                    >) {
                        const id = asInt(row.id)
                        const name = String(row.name || "").trim()
                        if (id > 0 && name && !itemNames.has(id)) {
                            itemNames.set(id, name)
                        }
                    }
                })
        )
    }

    if (creatureIds.length > 0) {
        tasks.push(
            admin
                .schema("data")
                .from("data_tbl_creature")
                .select("id, name")
                .in("id", creatureIds)
                .then(({ data }) => {
                    for (const row of (data || []) as Array<
                        Record<string, unknown>
                    >) {
                        const id = asInt(row.id)
                        const name = String(row.name || "").trim()
                        if (id > 0 && name) creatureNames.set(id, name)
                    }
                })
        )
    }

    await Promise.all(tasks)
    return { itemNames, creatureNames }
}

async function queryDbRateTable(
    admin: ReturnType<typeof createAdminClient>,
    def: DbRateTableDef,
    q: string,
    sp: URLSearchParams
) {
    const { page, pageSize, from, to } = parsePagination(sp, 20)
    const selectCols = Array.from(
        new Set([def.pkColumn, ...def.displayColumns, def.rateColumn])
    ).join(", ")

    let query = admin
        .schema("data")
        .from(def.table)
        .select(selectCols, { count: "exact" })

    const safeQ = sanitizeFilterQuery(q)
    if (safeQ) {
        const numericVal = Number.parseInt(safeQ, 10)
        if (/^\d+$/.test(safeQ) && Number.isFinite(numericVal)) {
            const orParts = [
                `${def.pkColumn}.eq.${numericVal}`,
                ...def.searchableIntColumns.map(
                    col => `${col}.eq.${numericVal}`
                ),
            ]
            query = query.or(orParts.join(","))
        } else {
            const orParts: string[] = def.searchableTextColumns.map(
                col => `${col}.ilike.%${safeQ}%`
            )

            const matchedItemIds: number[] = []
            const matchedCreatureIds: number[] = []
            const lookupTasks: Array<PromiseLike<void>> = []

            if (def.itemLookupColumn) {
                lookupTasks.push(
                    admin
                        .schema("data")
                        .from("data_tbl_item_template")
                        .select("id")
                        .ilike("name", `%${safeQ}%`)
                        .limit(50)
                        .then(({ data }) => {
                            for (const r of (data || []) as Array<
                                Record<string, unknown>
                            >) {
                                const id = asInt(r.id)
                                if (id > 0) matchedItemIds.push(id)
                            }
                        })
                )
                lookupTasks.push(
                    admin
                        .schema("data")
                        .from("data_tbl_equipt_template")
                        .select("id")
                        .ilike("name", `%${safeQ}%`)
                        .limit(50)
                        .then(({ data }) => {
                            for (const r of (data || []) as Array<
                                Record<string, unknown>
                            >) {
                                const id = asInt(r.id)
                                if (id > 0) matchedItemIds.push(id)
                            }
                        })
                )
            }

            if (def.creatureLookupColumn) {
                lookupTasks.push(
                    admin
                        .schema("data")
                        .from("data_tbl_creature")
                        .select("id")
                        .ilike("name", `%${safeQ}%`)
                        .limit(50)
                        .then(({ data }) => {
                            for (const r of (data || []) as Array<
                                Record<string, unknown>
                            >) {
                                const id = asInt(r.id)
                                if (id > 0) matchedCreatureIds.push(id)
                            }
                        })
                )
            }

            if (lookupTasks.length > 0) {
                await Promise.all(lookupTasks)
            }

            if (def.itemLookupColumn && matchedItemIds.length > 0) {
                orParts.push(
                    `${def.itemLookupColumn}.in.(${Array.from(new Set(matchedItemIds)).join(",")})`
                )
            }
            if (def.creatureLookupColumn && matchedCreatureIds.length > 0) {
                orParts.push(
                    `${def.creatureLookupColumn}.in.(${Array.from(new Set(matchedCreatureIds)).join(",")})`
                )
            }

            if (orParts.length > 0) {
                query = query.or(orParts.join(","))
            } else {
                return {
                    ok: true,
                    tableMeta: def,
                    rows: [],
                    total: 0,
                    page,
                    pageSize,
                }
            }
        }
    }

    const { data, count, error } = await query
        .order(def.pkColumn, { ascending: true })
        .range(from, to)

    if (error) {
        throw new Error(error.message)
    }

    const rawRows = (data || []) as unknown as Array<Record<string, unknown>>
    const itemIds = def.itemLookupColumn
        ? Array.from(
              new Set(
                  rawRows
                      .map(r => asInt(r[def.itemLookupColumn!]))
                      .filter(id => id > 0)
              )
          )
        : []
    const creatureIds = def.creatureLookupColumn
        ? Array.from(
              new Set(
                  rawRows
                      .map(r => asInt(r[def.creatureLookupColumn!]))
                      .filter(id => id > 0)
              )
          )
        : []

    const { itemNames, creatureNames } = await resolveNameMaps(
        admin,
        itemIds,
        creatureIds
    )

    const rows = rawRows.map(row => ({
        ...row,
        _itemName: def.itemLookupColumn
            ? itemNames.get(asInt(row[def.itemLookupColumn])) || null
            : null,
        _creatureName: def.creatureLookupColumn
            ? creatureNames.get(asInt(row[def.creatureLookupColumn])) || null
            : null,
    }))

    return {
        ok: true,
        tableMeta: def,
        rows,
        total: count ?? 0,
        page,
        pageSize,
    }
}

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const sp = request.nextUrl.searchParams
        const q = (sp.get("q") || "").trim()
        const categoryRaw = (sp.get("category") || "all").trim()
        const category = VALID_CATEGORIES.has(categoryRaw)
            ? categoryRaw
            : "all"
        const requestedTable = (sp.get("table") || "").trim()

        const admin = createAdminClient()

        if (requestedTable) {
            if (EXCLUDED_RATE_TABLES.has(requestedTable)) {
                return badRequest(
                    `Bảng ${requestedTable} thuộc Tab 2 (Túi quà & Phần thưởng) và bị loại trừ khỏi Tab 6.`
                )
            }
            const def = getDbRateTableDef(requestedTable)
            if (!def) {
                return badRequest(
                    `Bảng dữ liệu tỉ lệ không hợp lệ: ${requestedTable}`
                )
            }
            const result = await queryDbRateTable(admin, def, q, sp)
            return NextResponse.json(result)
        }

        const [{ data: tuningRows, error: tuningErr }, ...countResults] =
            await Promise.all([
                admin.from("game_tuning").select("*"),
                ...DB_RATE_TABLE_DEFS.map(def =>
                    admin
                        .schema("data")
                        .from(def.table)
                        .select(def.pkColumn, { count: "exact", head: true })
                        .then(res => ({
                            table: def.table,
                            count: res.count ?? 0,
                            error: res.error,
                        }))
                ),
            ])

        if (tuningErr) {
            throw new Error(tuningErr.message)
        }

        const tuningMap = new Map<string, Record<string, unknown>>()
        for (const row of (tuningRows || []) as Array<
            Record<string, unknown>
        >) {
            const key = String(row.key || "").trim()
            if (key) tuningMap.set(key, row)
        }

        const tableCountMap = new Map<string, number>()
        for (const res of countResults) {
            tableCountMap.set(res.table, res.error ? 0 : res.count)
        }

        const qLower = q.toLowerCase()
        const matchesQuery = (fields: Array<string | undefined>) => {
            if (!qLower) return true
            return fields.some(f => (f || "").toLowerCase().includes(qLower))
        }

        const tuningItems = GAME_TUNING_RATE_DEFS.filter(def => {
            if (category !== "all" && def.category !== category) return false
            return matchesQuery([def.label, def.description, def.key])
        }).map(def => {
            const row = tuningMap.get(def.key)
            const currentValue = row
                ? coerceTuningValue(def, row.value)
                : def.defaultValue
            return {
                ...def,
                sourceType: "game_tuning" as const,
                sourceName: "public.game_tuning",
                currentValue,
                isModified: !valuesEqual(currentValue, def.defaultValue),
                updatedAt: row?.updated_at ? String(row.updated_at) : null,
            }
        })

        const dbTables = DB_RATE_TABLE_DEFS.filter(def => {
            if (EXCLUDED_RATE_TABLES.has(def.table)) return false
            if (category !== "all" && def.category !== category) return false
            return matchesQuery([
                def.label,
                def.description,
                def.table,
                def.rateColumn,
            ])
        }).map(def => ({
            ...def,
            sourceType: "db_table" as const,
            sourceName: `data.${def.table}`,
            rowCount: tableCountMap.get(def.table) ?? 0,
        }))

        const countsByCategory: Record<RateCategoryId, number> = {
            equip_upgrade: 0,
            pet_wing_heart: 0,
            loot_drop: 0,
            server_combat: 0,
        }
        for (const def of GAME_TUNING_RATE_DEFS) {
            countsByCategory[def.category]++
        }
        for (const def of DB_RATE_TABLE_DEFS) {
            countsByCategory[def.category]++
        }

        return NextResponse.json({
            ok: true,
            categories: RATE_CATEGORIES,
            tuningItems,
            dbTables,
            excludedTables: Array.from(EXCLUDED_RATE_TABLES),
            countsByCategory,
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh sách tỉ lệ & xác suất")
    }
}

export async function PATCH(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    let body: Record<string, unknown>
    try {
        body = (await request.json()) as Record<string, unknown>
    } catch {
        return badRequest("Payload JSON không hợp lệ")
    }

    const action = String(body.action || "").trim()
    const admin = createAdminClient()

    try {
        if (action === "update_tuning") {
            const key = String(body.key || "").trim()
            const def = getGameTuningRateDef(key)
            if (!def) {
                return badRequest(`Khóa game_tuning không hợp lệ: ${key}`)
            }
            const normalized = normalizeTuningValue(def, body.value)
            if (normalized === null) {
                return badRequest(
                    `Giá trị không hợp lệ cho ${def.label} (phạm vi ${def.min}..${def.max})`
                )
            }

            const nowIso = new Date().toISOString()
            const rowPayload = {
                key: def.key,
                value: normalized,
                category: "rates",
                description: def.description,
                updated_at: nowIso,
            }

            const { data, error } = await admin
                .from("game_tuning")
                .upsert(rowPayload, { onConflict: "key" })
                .select("*")
                .single()

            if (error) throw new Error(error.message)

            await recordRowUpsertOverride({
                schema: "public",
                table: "game_tuning",
                conflictColumn: "key",
                row: (data || rowPayload) as Record<string, unknown>,
                jsonbColumns: ["value"],
            })

            return NextResponse.json({
                ok: true,
                key: def.key,
                value: normalized,
                isModified: !valuesEqual(normalized, def.defaultValue),
                message: `Đã lưu "${def.label}". Nhấn Áp dụng/Reload hoặc đợi Notify tự cập nhật server.`,
            })
        }

        if (action === "reset_tuning") {
            const key = String(body.key || "").trim()
            const category = String(body.category || "").trim()

            let targets: GameTuningRateDef[] = []
            if (key) {
                const def = getGameTuningRateDef(key)
                if (!def) {
                    return badRequest(`Khóa game_tuning không hợp lệ: ${key}`)
                }
                targets = [def]
            } else if (category && VALID_CATEGORIES.has(category)) {
                targets = GAME_TUNING_RATE_DEFS.filter(
                    d => category === "all" || d.category === category
                )
            } else {
                return badRequest("Cần chỉ định key hoặc category để khôi phục")
            }

            const nowIso = new Date().toISOString()
            const rows = targets.map(def => ({
                key: def.key,
                value: def.defaultValue,
                category: "rates",
                description: def.description,
                updated_at: nowIso,
            }))

            const { error } = await admin
                .from("game_tuning")
                .upsert(rows, { onConflict: "key" })

            if (error) throw new Error(error.message)

            for (const def of targets) {
                await removeOverrideBlock(`public.game_tuning:${def.key}`)
            }

            return NextResponse.json({
                ok: true,
                resetCount: targets.length,
                message: `Đã khôi phục mặc định ${targets.length} tham số tỉ lệ.`,
            })
        }

        if (action === "update_db_row") {
            const table = String(body.table || "").trim()
            if (EXCLUDED_RATE_TABLES.has(table)) {
                return badRequest(
                    `Bảng ${table} thuộc Tab 2 và không được chỉnh sửa ở Tab 6.`
                )
            }
            const def = getDbRateTableDef(table)
            if (!def) {
                return badRequest(`Bảng DB không hợp lệ: ${table}`)
            }

            const rowId = asInt(body.id, -1)
            const rawVal = Number(body.value)
            if (rowId <= 0 || !Number.isFinite(rawVal)) {
                return badRequest("ID dòng hoặc giá trị tỉ lệ không hợp lệ")
            }
            const nextVal = def.isInteger ? Math.round(rawVal) : rawVal
            if (nextVal < def.min || nextVal > def.max) {
                return badRequest(
                    `Giá trị phải nằm trong khoảng ${def.min}..${def.max} (${def.unit})`
                )
            }

            const { data, error } = await admin
                .schema("data")
                .from(def.table)
                .update({ [def.rateColumn]: nextVal })
                .eq(def.pkColumn, rowId)
                .select("*")
                .single()

            if (error) throw new Error(error.message)

            await recordRowUpsertOverride({
                schema: "data",
                table: def.table,
                conflictColumn: def.pkColumn,
                row: data as Record<string, unknown>,
            })

            return NextResponse.json({
                ok: true,
                row: data,
                message: `Đã cập nhật ${def.table}#${rowId} (${def.rateColumn}=${nextVal}).`,
            })
        }

        if (action === "batch_scale_db_table") {
            const table = String(body.table || "").trim()
            if (EXCLUDED_RATE_TABLES.has(table)) {
                return badRequest(
                    `Bảng ${table} thuộc Tab 2 và không được chỉnh sửa ở Tab 6.`
                )
            }
            const def = getDbRateTableDef(table)
            if (!def) {
                return badRequest(`Bảng DB không hợp lệ: ${table}`)
            }

            const mode = String(body.mode || "").trim()
            const amount = Number(body.amount)
            const rowIds = Array.isArray(body.rowIds)
                ? body.rowIds
                      .map(id => asInt(id, -1))
                      .filter(id => id > 0)
                      .slice(0, 100)
                : []

            if (
                rowIds.length === 0 ||
                !["multiply", "add", "set"].includes(mode) ||
                !Number.isFinite(amount)
            ) {
                return badRequest("Tham số chỉnh sửa hàng loạt không hợp lệ")
            }
            if ((mode === "multiply" || mode === "set") && amount < 0) {
                return badRequest("Giá trị hệ số hoặc cố định không thể âm")
            }

            const { data: currentRows, error: loadErr } = await admin
                .schema("data")
                .from(def.table)
                .select("*")
                .in(def.pkColumn, rowIds)

            if (loadErr) throw new Error(loadErr.message)

            let updatedCount = 0
            for (const row of (currentRows || []) as Array<
                Record<string, unknown>
            >) {
                const pkVal = asInt(row[def.pkColumn], -1)
                const cur = Number(row[def.rateColumn] ?? 0)
                if (pkVal <= 0 || !Number.isFinite(cur)) continue

                let nextVal = cur
                if (mode === "multiply") nextVal = cur * amount
                else if (mode === "add") nextVal = cur + amount
                else if (mode === "set") nextVal = amount

                nextVal = def.isInteger
                    ? Math.round(nextVal)
                    : Math.round(nextVal * 100) / 100
                if (nextVal < def.min) nextVal = def.min
                if (nextVal > def.max) nextVal = def.max

                const { data: savedRow, error: updErr } = await admin
                    .schema("data")
                    .from(def.table)
                    .update({ [def.rateColumn]: nextVal })
                    .eq(def.pkColumn, pkVal)
                    .select("*")
                    .single()

                if (updErr) throw new Error(updErr.message)

                await recordRowUpsertOverride({
                    schema: "data",
                    table: def.table,
                    conflictColumn: def.pkColumn,
                    row: savedRow as Record<string, unknown>,
                })
                updatedCount++
            }

            return NextResponse.json({
                ok: true,
                updatedCount,
                message: `Đã cập nhật hàng loạt ${updatedCount} dòng trong ${def.table}.`,
            })
        }

        return badRequest(`Hành động không hỗ trợ: ${action}`)
    } catch (error) {
        return internalError(error, "Không thể cập nhật cấu hình tỉ lệ")
    }
}
