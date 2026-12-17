import fs from "node:fs/promises"
import path from "node:path"

const HEADER = [
    "-- Admin Dashboard Game Data & Config Overrides (auto-maintained by /dashboard/game-editor)",
    "-- Encoding: UTF-8 without BOM. Safe for repeated execution (idempotent UPSERT/DELETE).",
    "",
].join("\n")

const BLOCK_REGEX =
    /-- @override-start key=([^\s]+) updated_at=([^\s]+)\r?\n([\s\S]*?)\r?\n-- @override-end/g

let writeQueue: Promise<unknown> = Promise.resolve()

function enqueue<T>(task: () => Promise<T>): Promise<T> {
    const next = writeQueue.then(task, task)
    writeQueue = next.catch(() => {})
    return next
}

export function resolveOverridesSeedPath(): string {
    const configured = (process.env.ADMIN_OVERRIDES_SEED_PATH || "").trim()
    if (configured) {
        return configured
    }
    return path.resolve(
        process.cwd(),
        "..",
        "supabase",
        "seeds",
        "zz_admin_panel_overrides.sql"
    )
}

function quoteIdent(ident: string): string {
    if (!/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(ident)) {
        throw new Error(`Invalid SQL identifier: ${ident}`)
    }
    return `"${ident}"`
}

export function sqlLiteral(value: unknown, isJsonb = false): string {
    if (value === null || value === undefined) {
        return "NULL"
    }
    if (isJsonb) {
        const json = JSON.stringify(value)
        return `'${json.replace(/'/g, "''")}'::jsonb`
    }
    if (typeof value === "boolean") {
        return value ? "TRUE" : "FALSE"
    }
    if (typeof value === "number") {
        if (!Number.isFinite(value)) {
            throw new Error(`Non-finite numeric value: ${value}`)
        }
        return String(value)
    }
    if (typeof value === "object") {
        const json = JSON.stringify(value)
        return `'${json.replace(/'/g, "''")}'::jsonb`
    }
    const str = String(value)
    return `'${str.replace(/'/g, "''")}'`
}

type OverrideBlock = {
    key: string
    updatedAt: string
    sql: string
}

function parseSeedFile(content: string): Map<string, OverrideBlock> {
    const map = new Map<string, OverrideBlock>()
    const cleaned = content.replace(/^\uFEFF/, "")
    let match: RegExpExecArray | null
    BLOCK_REGEX.lastIndex = 0
    while ((match = BLOCK_REGEX.exec(cleaned)) !== null) {
        const key = match[1].trim()
        const updatedAt = match[2].trim()
        const sql = match[3].trim()
        if (key && sql) {
            map.set(key, { key, updatedAt, sql })
        }
    }
    return map
}

function serializeSeedFile(blocks: Map<string, OverrideBlock>): string {
    const sortedKeys = Array.from(blocks.keys()).sort()
    const body = sortedKeys
        .map(key => {
            const block = blocks.get(key)!
            return [
                `-- @override-start key=${block.key} updated_at=${block.updatedAt}`,
                block.sql,
                `-- @override-end`,
            ].join("\n")
        })
        .join("\n\n")

    return body ? `${HEADER}${body}\n` : HEADER
}

async function writeSeedAtomic(filePath: string, content: string): Promise<void> {
    await fs.mkdir(path.dirname(filePath), { recursive: true })
    const normalized = content.replace(/^\uFEFF/, "").replace(/\r\n/g, "\n")
    const tmpPath = `${filePath}.tmp`
    try {
        await fs.writeFile(tmpPath, normalized, { encoding: "utf8" })
        await fs.rename(tmpPath, filePath)
    } catch {
        await fs.rm(tmpPath, { force: true }).catch(() => {})
        await fs.writeFile(filePath, normalized, { encoding: "utf8" })
    }
}

async function upsertOverrideBlock(key: string, sql: string): Promise<void> {
    await enqueue(async () => {
        const filePath = resolveOverridesSeedPath()
        let existing = ""
        try {
            existing = await fs.readFile(filePath, "utf8")
        } catch {
            existing = ""
        }
        const blocks = parseSeedFile(existing)
        blocks.set(key, {
            key,
            updatedAt: new Date().toISOString(),
            sql: sql.trim(),
        })
        await writeSeedAtomic(filePath, serializeSeedFile(blocks))
    })
}

export function buildRowUpsertSql(params: {
    schema: "data" | "public"
    table: string
    conflictColumn: string
    row: Record<string, unknown>
    jsonbColumns?: string[]
}): string {
    const schemaIdent = quoteIdent(params.schema)
    const tableIdent = quoteIdent(params.table)
    const conflictIdent = quoteIdent(params.conflictColumn)
    const jsonbSet = new Set(params.jsonbColumns || [])

    const columns = Object.keys(params.row).filter(
        col => params.row[col] !== undefined
    )
    if (columns.length === 0) {
        return ""
    }

    const colIdents = columns.map(quoteIdent).join(", ")
    const values = columns
        .map(col => sqlLiteral(params.row[col], jsonbSet.has(col)))
        .join(", ")

    const updateCols = columns.filter(col => col !== params.conflictColumn)
    const updateClause =
        updateCols.length > 0
            ? `DO UPDATE SET ${updateCols
                  .map(col => `${quoteIdent(col)} = EXCLUDED.${quoteIdent(col)}`)
                  .join(", ")}`
            : "DO NOTHING"

    return `INSERT INTO ${schemaIdent}.${tableIdent} (${colIdents}) VALUES (${values}) ON CONFLICT (${conflictIdent}) ${updateClause};`
}

export async function recordRowUpsertOverride(params: {
    schema: "data" | "public"
    table: string
    conflictColumn: string
    row: Record<string, unknown>
    jsonbColumns?: string[]
    overrideKey?: string
}): Promise<void> {
    const sql = buildRowUpsertSql(params)
    if (!sql) return
    const pkVal = params.row[params.conflictColumn]
    const key =
        params.overrideKey || `${params.schema}.${params.table}:${String(pkVal)}`

    await upsertOverrideBlock(key, sql)
}

export async function recordRowDeleteOverride(params: {
    schema: "data" | "public"
    table: string
    pkColumn: string
    pkValue: string | number
    overrideKey?: string
}): Promise<void> {
    const schemaIdent = quoteIdent(params.schema)
    const tableIdent = quoteIdent(params.table)
    const pkIdent = quoteIdent(params.pkColumn)
    const sql = `DELETE FROM ${schemaIdent}.${tableIdent} WHERE ${pkIdent} = ${sqlLiteral(params.pkValue)};`
    const key =
        params.overrideKey ||
        `${params.schema}.${params.table}:${String(params.pkValue)}`

    await upsertOverrideBlock(key, sql)
}

export async function removeOverrideBlock(overrideKey: string): Promise<void> {
    if (!overrideKey.trim()) return
    await enqueue(async () => {
        const filePath = resolveOverridesSeedPath()
        let existing = ""
        try {
            existing = await fs.readFile(filePath, "utf8")
        } catch {
            return
        }
        const blocks = parseSeedFile(existing)
        if (!blocks.delete(overrideKey)) {
            return
        }
        await writeSeedAtomic(filePath, serializeSeedFile(blocks))
    })
}

export async function getOverrideSeedSummary(): Promise<{
    filePath: string
    overrideCount: number
    updatedAt: string | null
    exists: boolean
}> {
    const filePath = resolveOverridesSeedPath()
    try {
        const [content, stat] = await Promise.all([
            fs.readFile(filePath, "utf8"),
            fs.stat(filePath),
        ])
        const blocks = parseSeedFile(content)
        return {
            filePath,
            overrideCount: blocks.size,
            updatedAt: stat.mtime.toISOString(),
            exists: true,
        }
    } catch {
        return {
            filePath,
            overrideCount: 0,
            updatedAt: null,
            exists: false,
        }
    }
}
