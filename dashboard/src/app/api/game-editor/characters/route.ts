import { NextRequest, NextResponse } from "next/server"

import type { AdminSession } from "@/lib/admin-auth"
import { ADMIN_SERVER_ENDPOINTS } from "@/lib/api/endpoints"
import { fetchAdminServerJSON, proxyAdminServerRequest } from "@/lib/server/admin-server"
import {
    asFloat,
    asInt,
    badRequest,
    internalError,
    parsePagination,
    requireAdminSession,
} from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

type SessionSnapshot = {
    characterId: number
    mapId: number
    channelId: number
}

async function callAdminAction(
    request: NextRequest,
    session: AdminSession,
    action: string,
    targetId: number,
    payload: Record<string, unknown>
): Promise<{ ok: boolean; status: number; data: Record<string, unknown> }> {
    const syntheticReq = new NextRequest(request.url, {
        method: "POST",
        headers: new Headers({ "Content-Type": "application/json" }),
        body: JSON.stringify({ action, targetId, payload }),
    })
    const res = await proxyAdminServerRequest(
        syntheticReq,
        session,
        ADMIN_SERVER_ENDPOINTS.playerAction
    )
    let data: Record<string, unknown> = {}
    try {
        data = (await res.json()) as Record<string, unknown>
    } catch {
        data = {}
    }
    return { ok: res.ok && data.ok === true, status: res.status, data }
}

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    try {
        const sp = request.nextUrl.searchParams
        const q = (sp.get("q") || "").trim()
        const { page, pageSize, from, to } = parsePagination(sp, 15)
        const admin = createAdminClient()

        let accountIds: string[] = []
        if (q && !/^\d+$/.test(q)) {
            const { data: accRows } = await admin
                .schema("public")
                .from("accounts")
                .select("id, username")
                .ilike("username", `%${q}%`)
                .limit(50)
            accountIds = ((accRows || []) as Array<{ id: string }>).map(
                a => a.id
            )
        }

        let charQuery = admin
            .schema("player")
            .from("characters")
            .select(
                "id, account_id, name, class_id, gender, map_id, gm_level, vip_type, last_active, created_at",
                { count: "exact" }
            )

        if (q) {
            const numericId = Number.parseInt(q, 10)
            if (/^\d+$/.test(q) && Number.isFinite(numericId)) {
                charQuery = charQuery.or(`id.eq.${numericId},name.ilike.%${q}%`)
            } else if (accountIds.length > 0) {
                charQuery = charQuery.or(
                    `name.ilike.%${q}%,account_id.in.(${accountIds.join(",")})`
                )
            } else {
                charQuery = charQuery.ilike("name", `%${q}%`)
            }
        }

        const { data: chars, count, error } = await charQuery
            .order("id", { ascending: true })
            .range(from, to)

        if (error) throw new Error(error.message)

        const charRows = (chars || []) as Array<Record<string, unknown>>
        const charIds = charRows.map(c => asInt(c.id))
        const accIdSet = Array.from(
            new Set(charRows.map(c => String(c.account_id || "")).filter(Boolean))
        )

        const [progRes, walletRes, resRes, attrRes, accRes, onlineData] =
            await Promise.all([
                charIds.length > 0
                    ? admin
                          .schema("player")
                          .from("character_progression")
                          .select("*")
                          .in("character_id", charIds)
                    : Promise.resolve({ data: [] }),
                charIds.length > 0
                    ? admin
                          .schema("player")
                          .from("character_wallet")
                          .select("*")
                          .in("character_id", charIds)
                    : Promise.resolve({ data: [] }),
                charIds.length > 0
                    ? admin
                          .schema("player")
                          .from("character_resources")
                          .select("*")
                          .in("character_id", charIds)
                    : Promise.resolve({ data: [] }),
                charIds.length > 0
                    ? admin
                          .schema("player")
                          .from("character_attributes")
                          .select("*")
                          .in("character_id", charIds)
                    : Promise.resolve({ data: [] }),
                accIdSet.length > 0
                    ? admin
                          .schema("public")
                          .from("accounts")
                          .select("id, username")
                          .in("id", accIdSet)
                    : Promise.resolve({ data: [] }),
                fetchAdminServerJSON<{ items?: SessionSnapshot[] }>(
                    auth.session,
                    ADMIN_SERVER_ENDPOINTS.playerSessions
                ).catch(() => ({ items: [] })),
            ])

        const mapByCharId = (rows: unknown) => {
            const m = new Map<number, Record<string, unknown>>()
            for (const row of (rows || []) as Array<Record<string, unknown>>) {
                m.set(asInt(row.character_id), row)
            }
            return m
        }

        const progMap = mapByCharId(progRes.data)
        const walletMap = mapByCharId(walletRes.data)
        const resMap = mapByCharId(resRes.data)
        const attrMap = mapByCharId(attrRes.data)

        const accMap = new Map<string, string>()
        for (const a of (accRes.data || []) as Array<{
            id: string
            username: string
        }>) {
            accMap.set(a.id, a.username)
        }

        const onlineMap = new Map<number, SessionSnapshot>()
        for (const s of onlineData.items || []) {
            onlineMap.set(asInt(s.characterId), s)
        }

        const items = charRows.map(c => {
            const id = asInt(c.id)
            const sessionInfo = onlineMap.get(id)
            return {
                ...c,
                username: accMap.get(String(c.account_id || "")) || "",
                online: Boolean(sessionInfo),
                channelId: sessionInfo?.channelId ?? null,
                progression: progMap.get(id) || null,
                wallet: walletMap.get(id) || null,
                resources: resMap.get(id) || null,
                attributes: attrMap.get(id) || null,
            }
        })

        return NextResponse.json({
            ok: true,
            items,
            total: count ?? 0,
            page,
            pageSize,
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh sách nhân vật")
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

    const characterId = asInt(body.characterId)
    if (characterId <= 0) {
        return badRequest("characterId không hợp lệ")
    }

    try {
        const admin = createAdminClient()
        const progression = (body.progression || {}) as Record<string, unknown>
        const wallet = (body.wallet || {}) as Record<string, unknown>
        const attributes = (body.attributes || {}) as Record<string, unknown>
        const resources = (body.resources || {}) as Record<string, unknown>
        const gmLevel = body.gmLevel

        const warnings: string[] = []
        let pushedLive = false

        if (gmLevel !== undefined) {
            const res = await callAdminAction(
                request,
                auth.session,
                "set_gm_level",
                characterId,
                { gmLevel: asInt(gmLevel) }
            )
            if (res.ok) {
                pushedLive = pushedLive || res.data.deliveryMode === "live_session"
            } else {
                const { error } = await admin
                    .schema("player")
                    .from("characters")
                    .update({ gm_level: asInt(gmLevel) })
                    .eq("id", characterId)
                if (error) throw new Error(error.message)
                warnings.push("GM level lưu trực tiếp DB")
            }
        }

        const progPayload: Record<string, unknown> = {}
        if (progression.level !== undefined)
            progPayload.level = Math.max(1, asInt(progression.level, 1))
        if (progression.experience !== undefined)
            progPayload.experience = Math.max(0, asInt(progression.experience, 0))
        if (progression.rebirth_level !== undefined)
            progPayload.rebirthLevel = Math.max(0, asInt(progression.rebirth_level, 0))
        if (progression.soul_level !== undefined)
            progPayload.soulLevel = Math.max(0, asInt(progression.soul_level, 0))

        if (Object.keys(progPayload).length > 0) {
            const res = await callAdminAction(
                request,
                auth.session,
                "set_progression",
                characterId,
                progPayload
            )
            if (res.ok) {
                pushedLive = pushedLive || res.data.deliveryMode === "live_session"
            } else {
                const dbProg: Record<string, unknown> = {}
                if (progression.level !== undefined)
                    dbProg.level = Math.max(1, asInt(progression.level, 1))
                if (progression.experience !== undefined)
                    dbProg.experience = Math.max(0, asInt(progression.experience, 0))
                if (progression.rebirth_level !== undefined)
                    dbProg.rebirth_level = Math.max(0, asInt(progression.rebirth_level, 0))
                if (progression.soul_level !== undefined)
                    dbProg.soul_level = Math.max(0, asInt(progression.soul_level, 0))
                const { error } = await admin
                    .schema("player")
                    .from("character_progression")
                    .update(dbProg)
                    .eq("character_id", characterId)
                if (error) throw new Error(error.message)
                warnings.push("Tiến độ lưu trực tiếp DB")
            }
        }

        if (progression.class_rank !== undefined) {
            const { error } = await admin
                .schema("player")
                .from("character_progression")
                .update({ class_rank: Math.max(0, asInt(progression.class_rank, 0)) })
                .eq("character_id", characterId)
            if (error) throw new Error(error.message)
        }

        const walletPayload: Record<string, unknown> = {}
        if (wallet.gold !== undefined) walletPayload.gold = Math.max(0, asInt(wallet.gold))
        if (wallet.gold_bind !== undefined)
            walletPayload.goldBind = Math.max(0, asInt(wallet.gold_bind))
        if (wallet.money !== undefined) walletPayload.money = Math.max(0, asInt(wallet.money))
        if (wallet.money_bind !== undefined)
            walletPayload.moneyBind = Math.max(0, asInt(wallet.money_bind))
        if (wallet.honor !== undefined) walletPayload.honor = Math.max(0, asInt(wallet.honor))

        if (Object.keys(walletPayload).length > 0) {
            const res = await callAdminAction(
                request,
                auth.session,
                "set_currency",
                characterId,
                walletPayload
            )
            if (res.ok) {
                pushedLive = pushedLive || res.data.deliveryMode === "live_session"
            } else {
                const dbWallet: Record<string, unknown> = {}
                if (wallet.gold !== undefined) dbWallet.gold = Math.max(0, asInt(wallet.gold))
                if (wallet.gold_bind !== undefined)
                    dbWallet.gold_bind = Math.max(0, asInt(wallet.gold_bind))
                if (wallet.money !== undefined)
                    dbWallet.money = Math.max(0, asInt(wallet.money))
                if (wallet.money_bind !== undefined)
                    dbWallet.money_bind = Math.max(0, asInt(wallet.money_bind))
                if (wallet.honor !== undefined)
                    dbWallet.honor = Math.max(0, asInt(wallet.honor))
                const { error } = await admin
                    .schema("player")
                    .from("character_wallet")
                    .update(dbWallet)
                    .eq("character_id", characterId)
                if (error) throw new Error(error.message)
                warnings.push("Ví tiền lưu trực tiếp DB")
            }
        }

        const attrPayload: Record<string, unknown> = {}
        const attrMap: Array<[string, string]> = [
            ["attr_points", "attrPoints"],
            ["current_hp", "hp"],
            ["current_mp", "mp"],
            ["current_sp", "sp"],
            ["strength", "strength"],
            ["agility", "agility"],
            ["stamina", "stamina"],
            ["intelligence", "intelligence"],
            ["spirit", "spirit"],
        ]
        for (const [dbKey, apiKey] of attrMap) {
            if (attributes[dbKey] !== undefined) {
                attrPayload[apiKey] = Math.max(0, asInt(attributes[dbKey]))
            }
        }

        if (Object.keys(attrPayload).length > 0) {
            const res = await callAdminAction(
                request,
                auth.session,
                "set_attributes",
                characterId,
                attrPayload
            )
            if (res.ok) {
                pushedLive = pushedLive || res.data.deliveryMode === "live_session"
            } else {
                const dbAttr: Record<string, unknown> = {}
                for (const [dbKey] of attrMap) {
                    if (attributes[dbKey] !== undefined) {
                        dbAttr[dbKey] = Math.max(0, asInt(attributes[dbKey]))
                    }
                }
                const { error } = await admin
                    .schema("player")
                    .from("character_attributes")
                    .update(dbAttr)
                    .eq("character_id", characterId)
                if (error) throw new Error(error.message)
                warnings.push("Thuộc tính lưu trực tiếp DB")
            }
        }

        const dbResUpdate: Record<string, unknown> = {}
        for (const key of [
            "move_points",
            "max_move_points",
            "activity_points",
            "max_activity_points",
            "vigor",
            "max_vigor",
        ] as const) {
            if (resources[key] !== undefined) {
                dbResUpdate[key] = Math.max(0, asInt(resources[key]))
            }
        }
        if (Object.keys(dbResUpdate).length > 0) {
            const { error } = await admin
                .schema("player")
                .from("character_resources")
                .update(dbResUpdate)
                .eq("character_id", characterId)
            if (error) throw new Error(error.message)
        }

        return NextResponse.json({
            ok: true,
            characterId,
            pushedLive,
            warnings,
            message: pushedLive
                ? `Đã cập nhật nhân vật #${characterId} và đẩy realtime vào game`
                : `Đã cập nhật nhân vật #${characterId} vào cơ sở dữ liệu`,
        })
    } catch (error) {
        return internalError(error, "Không thể cập nhật thông số nhân vật")
    }
}

export async function POST(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    let body: Record<string, unknown>
    try {
        body = (await request.json()) as Record<string, unknown>
    } catch {
        return badRequest("Payload JSON không hợp lệ")
    }

    const characterId = asInt(body.characterId)
    const grantType = String(body.grantType || "").trim()
    if (characterId <= 0) {
        return badRequest("characterId không hợp lệ")
    }

    try {
        if (grantType === "item") {
            const itemId = asInt(body.itemId)
            const templateTableId = asInt(body.templateTableId, 29)
            const count = Math.max(1, asInt(body.count, 1))
            if (itemId <= 0) {
                return badRequest("itemId không hợp lệ")
            }
            const syntheticReq = new NextRequest(request.url, {
                method: "POST",
                headers: new Headers({ "Content-Type": "application/json" }),
                body: JSON.stringify({
                    playerId: characterId,
                    itemId,
                    templateTableId,
                    count,
                    createdBy: auth.session.user,
                    options:
                        body.color !== undefined || body.binded !== undefined
                            ? {
                                  color:
                                      body.color !== undefined
                                          ? asInt(body.color)
                                          : undefined,
                                  binded:
                                      body.binded !== undefined
                                          ? Boolean(body.binded)
                                          : undefined,
                              }
                            : undefined,
                }),
            })
            return proxyAdminServerRequest(
                syntheticReq,
                auth.session,
                ADMIN_SERVER_ENDPOINTS.playerSendItem
            )
        }

        if (grantType === "pet") {
            const creatureId = asInt(body.creatureId)
            const count = Math.min(10, Math.max(1, asInt(body.count, 1)))
            const quality = Math.max(0, asFloat(body.quality, 0))
            if (creatureId <= 0) {
                return badRequest("creatureId không hợp lệ")
            }
            const res = await callAdminAction(
                request,
                auth.session,
                "grant_pet",
                characterId,
                { creatureId, count, quality }
            )
            return NextResponse.json(res.data, { status: res.status })
        }

        if (grantType === "title") {
            const titleId = asInt(body.titleId)
            if (titleId <= 0) {
                return badRequest("titleId không hợp lệ")
            }
            const res = await callAdminAction(
                request,
                auth.session,
                "grant_title",
                characterId,
                { titleId }
            )
            return NextResponse.json(res.data, { status: res.status })
        }

        return badRequest("grantType phải là item | pet | title")
    } catch (error) {
        return internalError(error, "Không thể gửi quà cho nhân vật")
    }
}
