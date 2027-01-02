"use client"

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import { fetchAPI } from "@/services/api"
import { DASHBOARD_API_ENDPOINTS } from "@/lib/api/endpoints"
import type {
    PlayerActionRequest,
    PlayerActionResponse,
    PlayerDetailData,
} from "@/types/player-management"

async function fetchPlayerDetail(playerId: string): Promise<PlayerDetailData> {
    const actionPayload: PlayerActionRequest = {
        action: "player_detail",
        targetId: Number(playerId),
    }

    const response = await fetchAPI<PlayerActionResponse>(
        DASHBOARD_API_ENDPOINTS.playerAction(playerId),
        {
            method: "POST",
            body: JSON.stringify(actionPayload),
        }
    )

    if (!response.ok || !response.data) {
        throw new Error(
            response.statusMessage || "Không thể tải thông tin nhân vật"
        )
    }

    return response.data as PlayerDetailData
}

export async function executePlayerAction(
    playerId: number,
    action: string,
    payload?: Record<string, unknown>
): Promise<PlayerActionResponse> {
    const actionPayload: PlayerActionRequest = {
        action,
        targetId: playerId,
        payload,
    }

    return fetchAPI<PlayerActionResponse>(
        DASHBOARD_API_ENDPOINTS.playerAction(String(playerId)),
        {
            method: "POST",
            body: JSON.stringify(actionPayload),
        }
    )
}

export function usePlayerDetail(playerId: string) {
    return useQuery({
        queryKey: ["player-detail", playerId],
        queryFn: () => fetchPlayerDetail(playerId),
        refetchInterval: 5000,
        staleTime: 3000,
        enabled: Boolean(playerId),
    })
}

const ACTION_LABELS: Record<string, string> = {
    kick: "Đuổi khỏi phòng",
    transport: "Dịch chuyển",
    set_currency: "Cập nhật tiền tệ",
    set_attributes: "Cập nhật thuộc tính",
    advance_progression: "Tăng cấp / EXP",
    set_progression: "Cập nhật tiến trình",
    set_combat_stats: "Làm mới chỉ số chiến đấu",
    set_resources: "Cập nhật tài nguyên",
    set_dress_panel: "Cập nhật thời trang",
    set_life_skills: "Cập nhật kỹ năng sống",
    set_gm_level: "Cập nhật cấp GM",
    remove_item: "Xóa vật phẩm",
    update_item: "Cập nhật vật phẩm",
    update_pet: "Cập nhật thú cưng",
    delete_pet: "Xóa thú cưng",
    set_feature_state: "Lưu hệ thống game",
    set_relationship: "Cập nhật quan hệ",
    delete_relationship: "Xóa quan hệ",
    get_medals: "Tải Ấn Chương",
    add_medal: "Thêm Ấn Chương",
    remove_medal: "Xóa Ấn Chương",
}

function humanizeAction(action: string): string {
    if (ACTION_LABELS[action]) return ACTION_LABELS[action]
    const words = action.replace(/[_-]+/g, " ").trim().split(/\s+/)
    return words
        .map(word => word.charAt(0).toUpperCase() + word.slice(1))
        .join(" ")
}

export function usePlayerAction(playerId: number) {
    const queryClient = useQueryClient()

    return useMutation({
        mutationFn: ({
            action,
            payload,
        }: {
            action: string
            payload?: Record<string, unknown>
        }) => executePlayerAction(playerId, action, payload),
        onSuccess: response => {
            void queryClient.invalidateQueries({
                queryKey: ["player-detail", String(playerId)],
            })
            toast.success(`${humanizeAction(response.action)} thành công`, {
                description: response.statusMessage,
            })
        },
        onError: (error: Error) => {
            toast.error(error.message)
        },
    })
}
