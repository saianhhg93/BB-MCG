"use client"

import { useEffect, useState } from "react"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { ChevronDown, ChevronUp, Code2, Info, Save } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { Textarea } from "@/components/ui/textarea"
import { useFeatureStates } from "@/hooks/use-feature-states"
import { usePlayerAction } from "@/hooks/use-player-detail"
import { DASHBOARD_API_ENDPOINTS, buildDashboardAPIPath } from "@/lib/api/endpoints"
import {
    FEATURE_SYSTEMS,
    type FeatureState,
    type FeatureSystem,
} from "@/types/player-management"

import { MonsterHeartEditor } from "../_components/feature-editors/monster-heart-editor"
import {
    RuneChipEditor,
    RuneEditor,
} from "../_components/feature-editors/rune-and-chip-editor"
import {
    DecoHoleEditor,
    ExplorerMedalEditor,
    type FeatureCatalogData,
    MagicArrayEditor,
    MysteryTreasureEditor,
    PetPVEEditor,
} from "../_components/feature-editors/system-forms-editor"

async function fetchFeatureCatalog(): Promise<FeatureCatalogData> {
    const res = await fetch(
        buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.playerFeatureCatalog),
        { cache: "no-store" }
    )
    const data = await res.json()
    if (!res.ok || !data.ok) {
        throw new Error(data.message || "Không thể tải danh mục tra cứu")
    }
    return data as FeatureCatalogData
}

function FeatureCard({
    system,
    current,
    playerId,
    catalog,
    onSaved,
}: {
    system: FeatureSystem
    current: Record<string, unknown>
    playerId: number
    catalog: FeatureCatalogData
    onSaved: () => void
}) {
    const action = usePlayerAction(playerId)
    const [draftState, setDraftState] = useState<Record<string, unknown>>(current)
    const [jsonText, setJsonText] = useState("")
    const [jsonError, setJsonError] = useState<string | null>(null)
    const [showAdvancedJson, setShowAdvancedJson] = useState(false)

    useEffect(() => {
        setDraftState(current)
        setJsonText(JSON.stringify(current, null, 2))
        setJsonError(null)
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [system.featureKey, JSON.stringify(current)])

    const handleVisualChange = (nextState: Record<string, unknown>) => {
        setDraftState(nextState)
        setJsonText(JSON.stringify(nextState, null, 2))
        setJsonError(null)
    }

    const handleJsonChange = (nextRaw: string) => {
        setJsonText(nextRaw)
        try {
            const parsed =
                nextRaw.trim() === "" ? {} : (JSON.parse(nextRaw) as unknown)
            if (
                typeof parsed !== "object" ||
                parsed === null ||
                Array.isArray(parsed)
            ) {
                setJsonError("Dữ liệu phải là một đối tượng JSON hợp lệ")
                return
            }
            setDraftState(parsed as Record<string, unknown>)
            setJsonError(null)
        } catch (err) {
            setJsonError(
                err instanceof Error ? err.message : "JSON không hợp lệ"
            )
        }
    }

    const handleSave = () => {
        let payloadToSave = draftState
        if (showAdvancedJson) {
            try {
                const parsed =
                    jsonText.trim() === "" ? {} : (JSON.parse(jsonText) as unknown)
                if (
                    typeof parsed !== "object" ||
                    parsed === null ||
                    Array.isArray(parsed)
                ) {
                    toast.error(`${system.label}: Dữ liệu gốc phải là JSON object`)
                    return
                }
                payloadToSave = parsed as Record<string, unknown>
            } catch (err) {
                toast.error(
                    `${system.label}: JSON không hợp lệ — ${
                        err instanceof Error ? err.message : String(err)
                    }`
                )
                return
            }
        }

        action.mutate(
            {
                action: "set_feature_state",
                payload: { featureKey: system.featureKey, state: payloadToSave },
            },
            {
                onSuccess: () => {
                    onSaved()
                },
            }
        )
    }

    const renderVisualEditor = () => {
        switch (system.featureKey) {
            case "monster_heart":
                return (
                    <MonsterHeartEditor
                        state={draftState}
                        onChange={handleVisualChange}
                        hearts={catalog.hearts}
                    />
                )
            case "rune":
                return (
                    <RuneEditor
                        state={draftState}
                        onChange={handleVisualChange}
                        runes={catalog.runes}
                    />
                )
            case "rune_chip":
                return (
                    <RuneChipEditor
                        state={draftState}
                        onChange={handleVisualChange}
                        runeChips={catalog.runeChips}
                    />
                )
            case "magic_array":
                return (
                    <MagicArrayEditor
                        state={draftState}
                        onChange={handleVisualChange}
                    />
                )
            case "mystery_treasure":
                return (
                    <MysteryTreasureEditor
                        state={draftState}
                        onChange={handleVisualChange}
                        mystres={catalog.mystres}
                    />
                )
            case "deco_hole":
                return (
                    <DecoHoleEditor
                        state={draftState}
                        onChange={handleVisualChange}
                        decoShows={catalog.decoShows}
                    />
                )
            case "explorer_medal":
                return (
                    <ExplorerMedalEditor
                        state={draftState}
                        onChange={handleVisualChange}
                    />
                )
            case "pet_pve":
                return (
                    <PetPVEEditor
                        state={draftState}
                        onChange={handleVisualChange}
                    />
                )
            default:
                return null
        }
    }

    return (
        <Card>
            <CardHeader className="pb-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                        <CardTitle className="text-base">{system.label}</CardTitle>
                        <CardDescription className="font-mono text-xs">
                            Mã hệ thống: {system.featureKey}
                        </CardDescription>
                    </div>
                    <Button
                        size="sm"
                        onClick={handleSave}
                        disabled={action.isPending || Boolean(jsonError)}
                        className="gap-1.5"
                    >
                        <Save className="h-3.5 w-3.5" />
                        {action.isPending ? "Đang lưu..." : `Lưu ${system.label}`}
                    </Button>
                </div>
            </CardHeader>
            <CardContent className="space-y-4">
                {renderVisualEditor()}

                <div className="rounded-lg border border-dashed">
                    <button
                        type="button"
                        onClick={() => setShowAdvancedJson(v => !v)}
                        className="flex w-full items-center justify-between px-3 py-2 text-xs font-medium text-muted-foreground hover:text-foreground"
                    >
                        <span className="flex items-center gap-1.5">
                            <Code2 className="h-3.5 w-3.5" />
                            Dữ liệu gốc (JSON) — Nâng cao
                        </span>
                        {showAdvancedJson ? (
                            <ChevronUp className="h-4 w-4" />
                        ) : (
                            <ChevronDown className="h-4 w-4" />
                        )}
                    </button>
                    {showAdvancedJson ? (
                        <div className="space-y-2 border-t p-3">
                            <Textarea
                                rows={7}
                                value={jsonText}
                                onChange={e => handleJsonChange(e.target.value)}
                                className="font-mono text-xs"
                                placeholder="{}"
                            />
                            {jsonError ? (
                                <p className="text-xs text-destructive">
                                    {jsonError}
                                </p>
                            ) : null}
                        </div>
                    ) : null}
                </div>
            </CardContent>
        </Card>
    )
}

export function FeatureStateTab({ playerId }: { playerId: number }) {
    const { data, isLoading, error } = useFeatureStates(playerId)
    const { data: catalogData } = useQuery({
        queryKey: ["player-feature-catalog"],
        queryFn: fetchFeatureCatalog,
        staleTime: 60000,
    })
    const queryClient = useQueryClient()

    const catalog: FeatureCatalogData = catalogData ?? {
        hearts: [],
        runes: [],
        runeChips: [],
        decoShows: [],
        decoHoles: [],
        mystres: [],
        mystreRecipes: [],
        medals: [],
    }

    const handleSaved = () => {
        void queryClient.invalidateQueries({
            queryKey: ["feature-states", String(playerId)],
        })
        void queryClient.invalidateQueries({
            queryKey: ["player-detail", String(playerId)],
        })
    }

    if (isLoading) {
        return (
            <p className="text-sm text-muted-foreground">
                Đang tải trạng thái các hệ thống game...
            </p>
        )
    }
    if (error) {
        return (
            <p className="text-sm text-destructive">
                Không thể tải hệ thống game:{" "}
                {error instanceof Error ? error.message : String(error)}
            </p>
        )
    }

    const byKey = new Map<string, Record<string, unknown>>()
    for (const entry of (data ?? []) as FeatureState[]) {
        byKey.set(entry.featureKey, entry.state ?? {})
    }

    return (
        <div className="space-y-4">
            <div className="flex items-start gap-2 rounded-lg border border-sky-200/70 bg-sky-50/60 px-3 py-2.5 text-xs text-sky-900 dark:border-sky-900/50 dark:bg-sky-950/30 dark:text-sky-200">
                <Info className="mt-0.5 h-4 w-4 shrink-0" />
                <div>
                    Mọi thay đổi ở biểu mẫu trực quan được đồng bộ 2 chiều với{" "}
                    <strong>Dữ liệu gốc (JSON)</strong>. Khi bấm Lưu, dữ liệu được
                    ghi vào PostgreSQL và tự động đẩy trực tiếp tới phiên đang
                    online trên <code>mcgame-server</code> (hoặc áp dụng khi người
                    chơi đăng nhập lại nếu đang ngoại tuyến).
                </div>
            </div>

            {FEATURE_SYSTEMS.map(system => (
                <FeatureCard
                    key={system.featureKey}
                    system={system}
                    current={byKey.get(system.featureKey) ?? {}}
                    playerId={playerId}
                    catalog={catalog}
                    onSaved={handleSaved}
                />
            ))}
        </div>
    )
}
