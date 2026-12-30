"use client"

import { useCallback, useEffect, useState } from "react"
import { Plus, X } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { buildDashboardAPIPath } from "@/lib/api/endpoints"

import { type ComboboxOption, EntityCombobox } from "./entity-combobox"

type ShopNpc = { id: number; name: string; shopId: number; mapName: string }

type ShopNpcsProps = { shopId: number; onChanged: () => void }

async function call(path: string, init?: RequestInit) {
    const response = await fetch(buildDashboardAPIPath(`/game-editor/npc-shops${path}`), {
        cache: "no-store",
        ...init,
    })
    const data = await response.json()
    if (!response.ok || !data.ok) throw new Error(data.message || "Không thể đổi NPC")
    return data
}

export function ShopNpcs({ shopId, onChanged }: ShopNpcsProps) {
    const [npcs, setNpcs] = useState<ShopNpc[]>([])
    const [adding, setAdding] = useState(false)
    const [busy, setBusy] = useState(false)

    const load = useCallback(async () => {
        try {
            setNpcs((await call(`?shopId=${shopId}`)).items)
        } catch (error) {
            toast.error(error instanceof Error ? error.message : "Không thể tải NPC")
        }
    }, [shopId])

    useEffect(() => {
        setNpcs([])
        setAdding(false)
        void load()
    }, [load])

    const search = useCallback(async (query: string): Promise<ComboboxOption[]> => {
        const items = (await call(`?q=${encodeURIComponent(query)}`)).items as ShopNpc[]
        return items.map(npc => ({
            id: npc.id,
            label: npc.name,
            sublabel: [npc.mapName, npc.shopId > 0 ? `đang mở shop #${npc.shopId}` : ""]
                .filter(Boolean)
                .join(" · "),
        }))
    }, [])

    const assign = async (npcId: number, target: number) => {
        setBusy(true)
        try {
            const data = await call("", {
                method: "PATCH",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ npcId, shopId: target }),
            })
            toast.success(data.message)
            setAdding(false)
            await load()
            onChanged()
        } catch (error) {
            toast.error(error instanceof Error ? error.message : "Không thể đổi NPC")
        } finally {
            setBusy(false)
        }
    }

    return (
        <div className="space-y-2 pt-2">
            <div className="flex flex-wrap items-center gap-1.5 text-sm">
                <span className="text-muted-foreground">NPC mở shop này:</span>
                {npcs.length === 0 ? <span>chưa có</span> : null}
                {npcs.map(npc => (
                    <span
                        key={npc.id}
                        className="inline-flex items-center gap-1 rounded-md border px-2 py-0.5"
                    >
                        {npc.name}
                        {npc.mapName ? (
                            <span className="text-xs text-muted-foreground">{npc.mapName}</span>
                        ) : null}
                        <button
                            type="button"
                            disabled={busy}
                            aria-label={`Gỡ ${npc.name} khỏi shop`}
                            onClick={() => void assign(npc.id, 0)}
                        >
                            <X className="h-3.5 w-3.5 text-muted-foreground hover:text-destructive" />
                        </button>
                    </span>
                ))}
                <Button
                    type="button"
                    size="sm"
                    variant="ghost"
                    className="h-7"
                    onClick={() => setAdding(open => !open)}
                >
                    <Plus className="h-4 w-4" />
                    Thêm NPC
                </Button>
            </div>
            {adding ? (
                <div className="space-y-1">
                    <EntityCombobox
                        placeholder="Tìm NPC theo tên hoặc mã số"
                        onSearch={search}
                        onSelect={option => void assign(option.id, shopId)}
                    />
                    <p className="text-xs text-muted-foreground">
                        NPC có menu riêng sẽ mở thẳng shop này thay cho menu cũ.
                    </p>
                </div>
            ) : null}
        </div>
    )
}
