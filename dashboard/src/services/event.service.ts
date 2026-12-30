import type { GMEvent, GMEventInput } from "@/lib/gm-events"
import { fetchAPI } from "./api"

export const eventService = {
    async list(): Promise<GMEvent[]> {
        const res = await fetchAPI<{ items: GMEvent[] }>("/gm-events")
        return res.items
    },

    async save(id: number | null, event: GMEventInput): Promise<GMEvent> {
        const res = await fetchAPI<{ item: GMEvent }>("/gm-events", {
            method: id === null ? "POST" : "PUT",
            body: JSON.stringify(id === null ? event : { ...event, id }),
        })
        return res.item
    },

    async remove(id: number): Promise<void> {
        await fetchAPI(`/gm-events?id=${id}`, { method: "DELETE" })
    },
}
