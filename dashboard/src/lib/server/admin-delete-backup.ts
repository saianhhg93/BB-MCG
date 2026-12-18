import crypto from "node:crypto"
import fs from "node:fs/promises"
import path from "node:path"

import {
    buildRowUpsertSql,
    resolveOverridesSeedPath,
} from "@/lib/server/admin-overrides-seed"

export type DeletedEntityType =
    | "item"
    | "equipment"
    | "box"
    | "skill"
    | "creature"
    | "title"
    | "shop"
    | "shop_slot"
    | "credit"

export type DeletedBackupEntry = {
    backupId: string
    deletedAt: string
    entityType: DeletedEntityType
    schema: "data"
    table: string
    id: number
    name: string
    row: Record<string, unknown>
    relatedTable?: string
    relatedJsonbColumns?: string[]
    relatedRows?: Array<Record<string, unknown>>
}

let backupQueue: Promise<unknown> = Promise.resolve()

function enqueueBackup<T>(task: () => Promise<T>): Promise<T> {
    const next = backupQueue.then(task, task)
    backupQueue = next.catch(() => {})
    return next
}

export function resolveBackupPaths() {
    const dir = path.join(path.dirname(resolveOverridesSeedPath()), "backups")
    return {
        dir,
        jsonPath: path.join(dir, "deleted_records_backup.json"),
        sqlPath: path.join(dir, "deleted_records_backup.sql"),
    }
}

async function readBackupJson(jsonPath: string): Promise<DeletedBackupEntry[]> {
    try {
        const raw = await fs.readFile(jsonPath, "utf8")
        const parsed = JSON.parse(raw.replace(/^\uFEFF/, ""))
        return Array.isArray(parsed) ? (parsed as DeletedBackupEntry[]) : []
    } catch {
        return []
    }
}

async function writeUtf8NoBom(filePath: string, content: string): Promise<void> {
    await fs.mkdir(path.dirname(filePath), { recursive: true })
    const normalized = content.replace(/^\uFEFF/, "").replace(/\r\n/g, "\n")
    await fs.writeFile(filePath, normalized, { encoding: "utf8" })
}

export async function appendDeleteBackup(params: {
    entityType: DeletedEntityType
    table: string
    id: number
    name: string
    row: Record<string, unknown>
    relatedTable?: string
    relatedJsonbColumns?: string[]
    relatedRows?: Array<Record<string, unknown>>
}): Promise<DeletedBackupEntry> {
    return enqueueBackup(async () => {
        const { dir, jsonPath, sqlPath } = resolveBackupPaths()
        await fs.mkdir(dir, { recursive: true })

        const entry: DeletedBackupEntry = {
            backupId: `${params.entityType}_${params.id}_${Date.now()}_${crypto.randomBytes(2).toString("hex")}`,
            deletedAt: new Date().toISOString(),
            entityType: params.entityType,
            schema: "data",
            table: params.table,
            id: params.id,
            name: params.name || `#${params.id}`,
            row: params.row,
            relatedTable: params.relatedTable,
            relatedJsonbColumns: params.relatedJsonbColumns,
            relatedRows: params.relatedRows,
        }

        const existing = await readBackupJson(jsonPath)
        existing.unshift(entry)
        await writeUtf8NoBom(jsonPath, JSON.stringify(existing, null, 2) + "\n")

        const sqlLines: string[] = [
            `-- [BACKUP ${entry.backupId}] deleted_at=${entry.deletedAt} entity=${entry.entityType} id=${entry.id} name=${entry.name.replace(/[\r\n]+/g, " ")}`,
        ]
        const mainSql = buildRowUpsertSql({
            schema: "data",
            table: params.table,
            conflictColumn: "id",
            row: params.row,
        })
        if (mainSql) sqlLines.push(mainSql)

        if (params.relatedTable && Array.isArray(params.relatedRows)) {
            for (const childRow of params.relatedRows) {
                const childSql = buildRowUpsertSql({
                    schema: "data",
                    table: params.relatedTable,
                    conflictColumn: "id",
                    row: childRow,
                    jsonbColumns: params.relatedJsonbColumns,
                })
                if (childSql) sqlLines.push(childSql)
            }
        }
        sqlLines.push("")

        let prevSql = ""
        try {
            prevSql = await fs.readFile(sqlPath, "utf8")
        } catch {
            prevSql =
                "-- Deleted Game Data Backup SQL (UTF-8 without BOM)\n-- Use to restore deleted records manually or via Dashboard.\n\n"
        }
        await writeUtf8NoBom(sqlPath, prevSql + sqlLines.join("\n") + "\n")

        return entry
    })
}

export async function listDeleteBackups(): Promise<{
    items: DeletedBackupEntry[]
    jsonPath: string
    sqlPath: string
}> {
    const { jsonPath, sqlPath } = resolveBackupPaths()
    const items = await readBackupJson(jsonPath)
    return { items, jsonPath, sqlPath }
}

export async function getAndRemoveDeleteBackupEntry(
    backupId: string
): Promise<DeletedBackupEntry | null> {
    return enqueueBackup(async () => {
        const { jsonPath } = resolveBackupPaths()
        const items = await readBackupJson(jsonPath)
        const idx = items.findIndex(item => item.backupId === backupId)
        if (idx < 0) return null
        const [removed] = items.splice(idx, 1)
        await writeUtf8NoBom(jsonPath, JSON.stringify(items, null, 2) + "\n")
        return removed
    })
}

export async function findDeleteBackupEntry(
    backupId: string
): Promise<DeletedBackupEntry | null> {
    const { jsonPath } = resolveBackupPaths()
    const items = await readBackupJson(jsonPath)
    return items.find(item => item.backupId === backupId) || null
}
