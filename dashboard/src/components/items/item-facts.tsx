"use client"

import { useEffect, useState } from "react"

import {
    ITEM_KIND_LABELS,
    ITEM_TYPE_LABELS,
} from "@/app/dashboard/items/_lib/shared"
import { buildDashboardAPIPath } from "@/lib/api/endpoints"
import { type ItemFactsData, MAX_FACT_KEYS, factKey } from "@/lib/item-facts"
import { cn } from "@/lib/utils"

const QUALITY: Record<number, { name: string; className: string }> = {
    1: { name: "Xanh lá", className: "text-emerald-600" },
    2: { name: "Xanh dương", className: "text-sky-600" },
    3: { name: "Tím", className: "text-purple-600" },
    4: { name: "Cam", className: "text-amber-600" },
    5: { name: "Đỏ", className: "text-rose-600" },
}

type Waiter = (facts: ItemFactsData | null) => void

const KEEP_MS = 60_000
const known = new Map<string, { facts: ItemFactsData | null; at: number }>()
const waiting = new Map<string, Waiter[]>()
let timer: ReturnType<typeof setTimeout> | null = null

async function loadBatch(keys: string[]): Promise<void> {
    let items: ItemFactsData[] | null = null
    try {
        const response = await fetch(
            buildDashboardAPIPath(`/item-facts?keys=${keys.join(",")}`),
            { cache: "no-store" }
        )
        if (response.ok) items = (await response.json()).items
    } catch {
        items = null
    }
    const found = new Map(
        (items ?? []).map(item => [factKey(item.type, item.id), item])
    )
    for (const key of keys) {
        const facts = found.get(key) ?? null
        if (items) known.set(key, { facts, at: Date.now() })
        waiting.get(key)?.forEach(done => done(facts))
        waiting.delete(key)
    }
}

function request(key: string, done: Waiter): void {
    const cached = known.get(key)
    if (cached && Date.now() - cached.at < KEEP_MS) {
        done(cached.facts)
        return
    }
    const queue = waiting.get(key)
    if (queue) {
        queue.push(done)
        return
    }
    waiting.set(key, [done])
    timer ??= setTimeout(() => {
        timer = null
        const keys = Array.from(waiting.keys())
        for (let at = 0; at < keys.length; at += MAX_FACT_KEYS) {
            void loadBatch(keys.slice(at, at + MAX_FACT_KEYS))
        }
    }, 30)
}

type ItemFactsProps = {
    type: number
    id: number
    className?: string
    hideId?: boolean
}

export function ItemFacts({ type, id, className, hideId }: ItemFactsProps) {
    const [facts, setFacts] = useState<ItemFactsData | null>(null)

    useEffect(() => {
        let current = true
        setFacts(null)
        request(factKey(type, id), next => {
            if (current) setFacts(next)
        })
        return () => {
            current = false
        }
    }, [type, id])

    const quality = facts ? QUALITY[facts.quality] : undefined
    const kind = facts
        ? (ITEM_TYPE_LABELS[facts.itemType] ?? ITEM_KIND_LABELS[facts.kind])
        : undefined

    return (
        <span
            className={cn("block text-xs text-muted-foreground", className)}
            title={facts?.description || undefined}
        >
            <span className="block truncate">
                {hideId ? null : `#${id}`}
                {quality ? (
                    <span className={cn("font-medium", quality.className)}>
                        {hideId ? "" : " · "}
                        {quality.name}
                    </span>
                ) : null}
                {kind ? `${!hideId || quality ? " · " : ""}${kind}` : null}
                {facts && facts.level > 1
                    ? `${!hideId || quality || kind ? " · " : ""}Cấp ${facts.level}`
                    : null}
                {facts && facts.stats.length > 0
                    ? `${!hideId || quality || kind || (facts && facts.level > 1) ? " · " : ""}${facts.stats.join(", ")}`
                    : null}
            </span>
            {facts?.description ? (
                <span className="line-clamp-2">{facts.description}</span>
            ) : null}
        </span>
    )
}
