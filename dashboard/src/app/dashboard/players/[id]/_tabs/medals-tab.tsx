"use client"

import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { RefreshCw } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { executePlayerAction } from "@/hooks/use-player-detail"
import {
    buildDashboardAPIPath,
    DASHBOARD_API_ENDPOINTS,
} from "@/lib/api/endpoints"
import {
    medalDeliveryNotice,
    type MedalCatalogItem,
    type PlayerMedalsSnapshot,
} from "@/lib/medal-helpers"

import { MedalAddSection } from "../_components/medal-add-section"
import { MedalBagSection } from "../_components/medal-bag-section"
import {
    MedalDeleteDialog,
    type MedalDeleteTarget,
} from "../_components/medal-delete-dialog"
import { MedalEquippedSection } from "../_components/medal-equipped-section"

async function fetchPlayerMedals(
    playerId: number
): Promise<PlayerMedalsSnapshot> {
    const res = await executePlayerAction(playerId, "get_medals")
    if (!res.ok || !res.data) {
        throw new Error(res.statusMessage || "Không thể tải Ấn Chương của người chơi")
    }
    return res.data as PlayerMedalsSnapshot
}

async function fetchMedalCatalog(): Promise<MedalCatalogItem[]> {
    const res = await fetch(
        buildDashboardAPIPath(DASHBOARD_API_ENDPOINTS.playerMedalCatalog),
        { cache: "no-store" }
    )
    const data = await res.json()
    if (!res.ok || !data.ok) {
        throw new Error(data.message || "Không thể tải danh mục Ấn Chương")
    }
    return (data.medals ?? []) as MedalCatalogItem[]
}

export function MedalsTab({ playerId }: { playerId: number }) {
    const queryClient = useQueryClient()
    const [deleteTarget, setDeleteTarget] = useState<MedalDeleteTarget | null>(
        null
    )

    const medalsQuery = useQuery({
        queryKey: ["player-medals", playerId],
        queryFn: () => fetchPlayerMedals(playerId),
        staleTime: 3000,
    })

    const catalogQuery = useQuery({
        queryKey: ["player-medal-catalog"],
        queryFn: fetchMedalCatalog,
        staleTime: 60000,
    })

    const reloadAll = () => {
        void queryClient.invalidateQueries({
            queryKey: ["player-medals", playerId],
        })
        void queryClient.invalidateQueries({
            queryKey: ["player-detail", String(playerId)],
        })
    }

    const addMutation = useMutation({
        mutationFn: ({
            medal,
            count,
        }: {
            medal: MedalCatalogItem
            count: number
        }) =>
            executePlayerAction(playerId, "add_medal", {
                medalId: medal.id,
                count,
            }),
        onSuccess: (response, vars) => {
            reloadAll()
            toast.success(
                `Đã thêm ${vars.medal.name} (Cấp ${vars.medal.level}) x${vars.count}`,
                { description: medalDeliveryNotice(response.deliveryMode) }
            )
        },
        onError: (err: Error) => {
            toast.error(err.message || "Không thể thêm Ấn Chương")
        },
    })

    const removeMutation = useMutation({
        mutationFn: ({
            target,
            count,
        }: {
            target: MedalDeleteTarget
            count: number
        }) =>
            executePlayerAction(playerId, "remove_medal", {
                slot: target.entry.slot,
                medalId: target.entry.medalId,
                count,
            }),
        onSuccess: (response, vars) => {
            setDeleteTarget(null)
            reloadAll()
            toast.success(
                `Đã xóa ${vars.target.entry.name} (Cấp ${vars.target.entry.level}) x${vars.count}`,
                { description: medalDeliveryNotice(response.deliveryMode) }
            )
        },
        onError: (err: Error) => {
            setDeleteTarget(null)
            reloadAll()
            toast.error(err.message || "Không thể xóa Ấn Chương")
        },
    })

    if (medalsQuery.isLoading) {
        return (
            <p className="text-sm text-muted-foreground">
                Đang tải dữ liệu Ấn Chương...
            </p>
        )
    }

    if (medalsQuery.error) {
        return (
            <p className="text-sm text-destructive">
                Lỗi tải Ấn Chương:{" "}
                {medalsQuery.error instanceof Error
                    ? medalsQuery.error.message
                    : String(medalsQuery.error)}
            </p>
        )
    }

    const snap = medalsQuery.data ?? {
        medalExp: 0,
        bag: [],
        petEquipped: [],
        charEquipped: [],
        petEngrave: null,
        charEngrave: null,
    }

    return (
        <div className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-card px-4 py-3">
                <div className="flex flex-wrap items-center gap-2">
                    <span className="text-sm font-semibold">
                        Quản lý Ấn Chương
                    </span>
                    <Badge variant="secondary">
                        EXP Ấn Chương: {snap.medalExp.toLocaleString("vi-VN")}
                    </Badge>
                    <Badge variant="outline">
                        Đang đeo: {snap.petEquipped.length + snap.charEquipped.length}/10
                    </Badge>
                    <Badge variant="outline">Trong túi: {snap.bag.length}</Badge>
                </div>
                <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() => void medalsQuery.refetch()}
                    disabled={medalsQuery.isFetching}
                >
                    <RefreshCw className="mr-1.5 h-3.5 w-3.5" />
                    Tải lại
                </Button>
            </div>

            <MedalEquippedSection
                petEquipped={snap.petEquipped}
                charEquipped={snap.charEquipped}
                petEngrave={snap.petEngrave}
                charEngrave={snap.charEngrave}
                onRequestRemove={(entry, isEquipped) =>
                    setDeleteTarget({ entry, isEquipped })
                }
            />

            <MedalBagSection
                bag={snap.bag}
                onRequestRemove={(entry, isEquipped) =>
                    setDeleteTarget({ entry, isEquipped })
                }
            />

            <MedalAddSection
                catalog={catalogQuery.data ?? []}
                loading={catalogQuery.isLoading}
                submitting={addMutation.isPending}
                onAdd={(medal, count) => addMutation.mutate({ medal, count })}
            />

            <MedalDeleteDialog
                target={deleteTarget}
                submitting={removeMutation.isPending}
                onClose={() => setDeleteTarget(null)}
                onConfirm={count => {
                    if (deleteTarget) {
                        removeMutation.mutate({ target: deleteTarget, count })
                    }
                }}
            />
        </div>
    )
}
