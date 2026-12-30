import { NextRequest, NextResponse } from "next/server"

import { appendDeleteBackup } from "@/lib/server/admin-delete-backup"
import {
    recordRowDeleteOverride,
    recordRowUpsertOverride,
} from "@/lib/server/admin-overrides-seed"
import {
    asFloat,
    asInt,
    asString,
    badRequest,
    internalError,
    requireAdminSession,
} from "@/lib/server/game-editor-utils"
import { createAdminClient } from "@/lib/supabase/admin"

export const dynamic = "force-dynamic"

const SPECIAL_POINT_LABELS: Record<number, string> = {
    1: "Điểm Đấu Trường (c_type=1)",
    10: "Điểm Vinh Dự (10)",
    11: "Điểm Bang Hội (11)",
    12: "Điểm Thám Hiểm (12)",
    32: "Huy Chương (32)",
    34: "Điểm Tích Lũy (34)",
    41: "Điểm Thủy Cung (41)",
    49: "Điểm Tinh Hồn (49)",
    66: "Điểm Khiêu Chiến (66)",
    67: "Điểm Thần Bí (67)",
    68: "Điểm Ma Vương (68)",
    70: "Điểm Mê Cung (70)",
    72: "Điểm Hoạt Động (72)",
}

function formatCurrencyTypeLabel(kind: string, cType: number): string {
    if (kind === "gold") return "Vàng (Gold)"
    if (kind === "money") return "Bạc / Xu (Money)"
    if (kind === "point") return "Điểm Danh Vọng (Point)"
    if (kind === "credit" || kind === "special") {
        return SPECIAL_POINT_LABELS[cType] || `Điểm loại #${cType} (Không phải Vàng)`
    }
    return "Khác"
}

function parseIsoDatetimeOrNull(raw: unknown): { ok: true; value: string | null } | { ok: false } {
    if (raw === null || raw === undefined || String(raw).trim() === "") {
        return { ok: true, value: null }
    }
    const ms = Date.parse(String(raw).trim())
    if (!Number.isFinite(ms)) {
        return { ok: false }
    }
    return { ok: true, value: new Date(ms).toISOString() }
}

function computeSaleActive(
    salePrice: number | null,
    startAt: string | null,
    endAt: string | null,
    nowMs: number
): boolean {
    if (salePrice === null || !Number.isFinite(salePrice) || salePrice < 0) {
        return false
    }
    if (startAt) {
        const s = Date.parse(startAt)
        if (Number.isFinite(s) && nowMs < s) return false
    }
    if (endAt) {
        const e = Date.parse(endAt)
        if (Number.isFinite(e) && nowMs > e) return false
    }
    return true
}

const EQUIPMENT_TYPE = 19

type ItemMeta = { name: string; iconCode: number; description: string }

function itemKey(type: unknown, itemId: unknown): string {
    const table = Number(type) === EQUIPMENT_TYPE ? "equip" : "item"
    return `${table}:${Number(itemId ?? 0)}`
}

async function resolveItemLookup(
    admin: ReturnType<typeof createAdminClient>,
    rows: Array<Record<string, unknown>>
): Promise<Map<string, ItemMeta>> {
    const map = new Map<string, ItemMeta>()
    const load = async (table: string, prefix: string, ids: number[]) => {
        for (let i = 0; i < ids.length; i += 200) {
            const { data, error } = await admin
                .schema("data")
                .from(table)
                .select("id, name, icon_code, description")
                .in("id", ids.slice(i, i + 200))
            if (error) throw new Error(error.message)
            for (const row of data || []) {
                map.set(`${prefix}:${row.id}`, {
                    name: row.name || "",
                    iconCode: Number(row.icon_code ?? 0),
                    description: row.description || "",
                })
            }
        }
    }
    const idsOf = (equipment: boolean) => [
        ...new Set(
            rows
                .filter(
                    row => (Number(row.type) === EQUIPMENT_TYPE) === equipment
                )
                .map(row => Number(row.item_id ?? 0))
                .filter(id => id > 0)
        ),
    ]
    await Promise.all([
        load("data_tbl_equipt_template", "equip", idsOf(true)),
        load("data_tbl_item_template", "item", idsOf(false)),
    ])
    return map
}

function normalizeSlotRow(
    row: Record<string, unknown>,
    isCredit: boolean,
    itemLookup: Map<string, ItemMeta>,
    nowMs: number
) {
    const itemId = Number(row.item_id ?? 0)
    const meta = itemLookup.get(itemKey(row.type, itemId))
    const salePrice =
        row.sale_price === null || row.sale_price === undefined
            ? null
            : Number(row.sale_price)
    const saleStartAt = row.sale_start_at ? String(row.sale_start_at) : null
    const saleEndAt = row.sale_end_at ? String(row.sale_end_at) : null
    const saleActive = computeSaleActive(salePrice, saleStartAt, saleEndAt, nowMs)

    if (isCredit) {
        const cType1 = Number(row.c_type1 ?? 0)
        const cNum1 = Number(row.c_num1 ?? 0)
        const enabled = Number(row.is_sell ?? 1) === 1
        return {
            id: Number(row.id),
            source_table: "data_tbl_credit" as const,
            shop_id: Number(row.shop_id ?? 0),
            tab: Number(row.tab ?? 1),
            position: Number(row.position ?? 0),
            type: Number(row.type ?? 0),
            item_id: itemId,
            item_name: meta?.name || null,
            item_description: meta?.description ?? "",
            icon_code: meta?.iconCode ?? 0,
            quality: Number(row.quality ?? 0),
            currency_kind: "credit",
            currency_type: cType1,
            currency_label: formatCurrencyTypeLabel("credit", cType1),
            price: cNum1,
            money: 0,
            gold: 0,
            point: 0,
            p_type1: cType1,
            p_num1: cNum1,
            p_type2: Number(row.c_type2 ?? 0),
            p_num2: Number(row.c_num2 ?? 0),
            price_all: cNum1,
            amount: Number(row.limit_num ?? 0),
            sale: Number(row.limit_num ?? 0),
            gt: 0,
            r: 0,
            bind: Number(row.bind ?? 0),
            limit_type: Number(row.limit_type ?? 0),
            limit_num: Number(row.limit_num ?? 0),
            is_enabled: enabled,
            sale_price: salePrice,
            sale_start_at: saleStartAt,
            sale_end_at: saleEndAt,
            sale_active_now: saleActive,
            effective_price: saleActive && salePrice !== null ? salePrice : cNum1,
        }
    }

    const pType1 = Number(row.p_type1 ?? 0)
    const pNum1 = Number(row.p_num1 ?? 0)
    const point = Number(row.point ?? 0)
    const gold = Number(row.gold ?? 0)
    const money = Number(row.money ?? 0)

    let currencyKind = "money"
    let currencyType = 0
    let price = money
    if (pType1 > 0 && pNum1 > 0) {
        currencyKind = "special"
        currencyType = pType1
        price = pNum1
    } else if (point > 0) {
        currencyKind = "point"
        price = point
    } else if (gold > 0) {
        currencyKind = "gold"
        price = gold
    }

    const st = Number(row.st ?? 0)
    const enabled = Boolean(row.is_enabled ?? true) && st !== 5

    return {
        id: Number(row.id),
        source_table: "data_tbl_shop_slot" as const,
        shop_id: Number(row.sid ?? 0),
        tab: st,
        position: Number(row.position ?? 0),
        type: Number(row.type ?? 0),
        item_id: itemId,
        item_name: meta?.name || null,
            item_description: meta?.description ?? "",
        icon_code: meta?.iconCode ?? 0,
        quality: Number(row.quality ?? 0),
        currency_kind: currencyKind,
        currency_type: currencyType,
        currency_label: formatCurrencyTypeLabel(currencyKind, currencyType),
        price,
        money,
        gold,
        point,
        p_type1: pType1,
        p_num1: pNum1,
        p_type2: Number(row.p_type2 ?? 0),
        p_num2: Number(row.p_num2 ?? 0),
        price_all: Number(row.price_all ?? price),
        amount: Number(row.amount ?? 0),
        sale: Number(row.sale ?? 0),
        gt: Number(row.gt ?? 0),
        r: Number(row.r ?? 0),
        bind: 0,
        limit_type: 0,
        limit_num: Number(row.amount ?? 0),
        is_enabled: enabled,
        sale_price: salePrice,
        sale_start_at: saleStartAt,
        sale_end_at: saleEndAt,
        sale_active_now: saleActive,
        effective_price: saleActive && salePrice !== null ? salePrice : price,
    }
}

export async function GET(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    const sp = request.nextUrl.searchParams
    const shopId = asInt(sp.get("shopId"), 0)
    if (shopId <= 0) {
        return badRequest("Thiếu shopId hợp lệ")
    }
    const rawSource = asString(sp.get("sourceTable"), "data_tbl_shop_slot").trim()
    const isCredit = rawSource === "data_tbl_credit"
    const q = asString(sp.get("q"), "").trim().toLowerCase()

    try {
        const admin = createAdminClient()
        const table = isCredit ? "data_tbl_credit" : "data_tbl_shop_slot"
        const filterCol = isCredit ? "shop_id" : "sid"
        const { data: rows, error } = await admin
            .schema("data")
            .from(table)
            .select("*")
            .eq(filterCol, shopId)
            .order("position", { ascending: true })
            .order("id", { ascending: true })

        if (error) throw new Error(error.message)

        const rawRows = (rows || []) as Array<Record<string, unknown>>
        const itemLookup = await resolveItemLookup(admin, rawRows)
        const nowMs = Date.now()
        const items = rawRows
            .map(r => normalizeSlotRow(r, isCredit, itemLookup, nowMs))
            .filter(item => {
                if (!q) return true
                return (
                    String(item.id).includes(q) ||
                    String(item.item_id).includes(q) ||
                    (item.item_name || "").toLowerCase().includes(q)
                )
            })

        return NextResponse.json({
            ok: true,
            items,
            total: items.length,
        })
    } catch (error) {
        return internalError(error, "Không thể tải danh sách vật phẩm trong shop")
    }
}

async function upsertSlot(request: NextRequest, isCreate: boolean) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    let body: Record<string, unknown>
    try {
        body = (await request.json()) as Record<string, unknown>
    } catch {
        return badRequest("Payload JSON không hợp lệ")
    }

    const rawSource = asString(body.source_table, "data_tbl_shop_slot").trim()
    const isCredit = rawSource === "data_tbl_credit"
    const shopId = asInt(body.shop_id, 0)
    const itemId = asInt(body.item_id, 0)
    const price = asFloat(body.price, 0)

    if (shopId <= 0) return badRequest("Thiếu shop_id hợp lệ")
    if (itemId <= 0) return badRequest("item_id phải lớn hơn 0")
    if (!Number.isFinite(price) || price < 0) {
        return badRequest("Giá bán không được là số âm")
    }

    let salePrice: number | null = null
    if (body.sale_price !== null && body.sale_price !== undefined && String(body.sale_price).trim() !== "") {
        const parsedSale = asFloat(body.sale_price, -1)
        if (!Number.isFinite(parsedSale) || parsedSale < 0) {
            return badRequest("Giá sale không được là số âm")
        }
        salePrice = Math.round(parsedSale)
    }

    const parsedStart = parseIsoDatetimeOrNull(body.sale_start_at)
    const parsedEnd = parseIsoDatetimeOrNull(body.sale_end_at)
    if (!parsedStart.ok || !parsedEnd.ok) {
        return badRequest("Định dạng thời gian sale không hợp lệ")
    }
    if (parsedStart.value && parsedEnd.value) {
        if (Date.parse(parsedEnd.value) < Date.parse(parsedStart.value)) {
            return badRequest("Thời gian kết thúc sale phải lớn hơn hoặc bằng thời gian bắt đầu")
        }
    }

    const isEnabled = body.is_enabled === undefined ? true : Boolean(body.is_enabled)
    const position = Math.max(0, asInt(body.position, 0))
    const quality = Math.max(0, asInt(body.quality, 0))
    const itemType = Math.max(0, asInt(body.type, 29))

    try {
        const admin = createAdminClient()
        const table = isCredit ? "data_tbl_credit" : "data_tbl_shop_slot"

        let slotId = asInt(body.id, 0)
        if (isCreate && slotId <= 0) {
            const { data: maxRow, error: maxErr } = await admin
                .schema("data")
                .from(table)
                .select("id")
                .order("id", { ascending: false })
                .limit(1)
                .maybeSingle()
            if (maxErr) throw new Error(maxErr.message)
            slotId = Number(maxRow?.id ?? 0) + 1
        }
        if (slotId <= 0) {
            return badRequest("Thiếu id của slot cần cập nhật")
        }

        let existing: Record<string, unknown> | null = null
        if (!isCreate) {
            const { data: found } = await admin
                .schema("data")
                .from(table)
                .select("*")
                .eq("id", slotId)
                .maybeSingle()
            existing = (found as Record<string, unknown> | null) ?? null
        }

        let rowToSave: Record<string, unknown>
        if (isCredit) {
            const cType1 = Math.max(1, asInt(body.currency_type ?? body.p_type1, Number(existing?.c_type1 ?? 12)))
            rowToSave = {
                ...(existing || {}),
                id: slotId,
                shop_id: shopId,
                tab: Math.max(1, asInt(body.tab, Number(existing?.tab ?? 1))),
                position,
                type: itemType || Number(existing?.type ?? 29),
                item_id: itemId,
                quality,
                bind: Math.max(0, asInt(body.bind, Number(existing?.bind ?? 0))),
                c_type1: cType1,
                c_num1: Math.round(price),
                c_type2: Math.max(0, asInt(body.p_type2, Number(existing?.c_type2 ?? 0))),
                c_num2: Math.max(0, asInt(body.p_num2, Number(existing?.c_num2 ?? 0))),
                limit_type: Math.max(0, asInt(body.limit_type, Number(existing?.limit_type ?? 0))),
                limit_num: Math.max(0, asInt(body.limit_num ?? body.amount, Number(existing?.limit_num ?? 0))),
                is_sell: isEnabled ? 1 : 0,
                sale_price: salePrice,
                sale_start_at: salePrice !== null ? parsedStart.value : null,
                sale_end_at: salePrice !== null ? parsedEnd.value : null,
            }
        } else {
            const currencyKind = asString(body.currency_kind, "gold").trim()
            const roundedPrice = Math.round(price)
            let gold = 0
            let money = 0
            let point = 0
            let pType1 = 0
            let pNum1 = 0

            if (currencyKind === "money") {
                money = roundedPrice
            } else if (currencyKind === "point") {
                point = roundedPrice
            } else if (currencyKind === "special") {
                pType1 = Math.max(1, asInt(body.currency_type ?? body.p_type1, 1))
                pNum1 = roundedPrice
            } else {
                gold = roundedPrice
            }

            const existingSt = Number(existing?.st ?? 0)
            const requestedTab = body.tab !== undefined ? asInt(body.tab, existingSt) : existingSt
            const nextSt = isEnabled
                ? requestedTab === 5
                    ? 0
                    : requestedTab
                : 5

            rowToSave = {
                ...(existing || {}),
                id: slotId,
                sid: shopId,
                st: nextSt,
                position,
                type: itemType || Number(existing?.type ?? 29),
                item_id: itemId,
                quality,
                money,
                gold,
                price_all: roundedPrice,
                point,
                amount: Math.max(0, asInt(body.amount, Number(existing?.amount ?? 0))),
                p_type1: pType1,
                p_num1: pNum1,
                p_type2: Math.max(0, asInt(body.p_type2, Number(existing?.p_type2 ?? 0))),
                p_num2: Math.max(0, asInt(body.p_num2, Number(existing?.p_num2 ?? 0))),
                sale: Math.max(0, asInt(body.sale, Number(existing?.sale ?? 0))),
                gt: Math.max(0, asInt(body.gt, Number(existing?.gt ?? 0))),
                r: Math.max(0, asInt(body.r, Number(existing?.r ?? 0))),
                is_enabled: isEnabled,
                sale_price: salePrice,
                sale_start_at: salePrice !== null ? parsedStart.value : null,
                sale_end_at: salePrice !== null ? parsedEnd.value : null,
            }
        }

        const { data: saved, error: saveErr } = await admin
            .schema("data")
            .from(table)
            .upsert(rowToSave, { onConflict: "id" })
            .select("*")
            .single()
        if (saveErr) throw new Error(saveErr.message)

        await recordRowUpsertOverride({
            schema: "data",
            table,
            conflictColumn: "id",
            row: saved as Record<string, unknown>,
        })

        const lookup = await resolveItemLookup(admin, [
            saved as Record<string, unknown>,
        ])
        const normalized = normalizeSlotRow(
            saved as Record<string, unknown>,
            isCredit,
            lookup,
            Date.now()
        )

        return NextResponse.json({
            ok: true,
            item: normalized,
            message: isCreate
                ? `Đã thêm vật phẩm #${itemId} vào Shop #${shopId}`
                : `Đã cập nhật món #${slotId} trong Shop #${shopId}`,
        })
    } catch (error) {
        return internalError(error, "Không thể lưu vật phẩm trong cửa hàng")
    }
}

export async function POST(request: NextRequest) {
    return upsertSlot(request, true)
}

export async function PATCH(request: NextRequest) {
    return upsertSlot(request, false)
}

export async function DELETE(request: NextRequest) {
    const auth = await requireAdminSession(request)
    if (auth.errorResponse) return auth.errorResponse

    const sp = request.nextUrl.searchParams
    const id = asInt(sp.get("id"), 0)
    const isCredit = asString(sp.get("sourceTable"), "").trim() === "data_tbl_credit"
    if (id <= 0) {
        return badRequest("Thiếu id vật phẩm shop cần xóa")
    }

    const table = isCredit ? "data_tbl_credit" : "data_tbl_shop_slot"

    try {
        const admin = createAdminClient()
        const { data: existing, error: fetchErr } = await admin
            .schema("data")
            .from(table)
            .select("*")
            .eq("id", id)
            .maybeSingle()
        if (fetchErr) throw new Error(fetchErr.message)
        if (!existing) {
            return badRequest(`Không tìm thấy bản ghi #${id} trong ${table}`)
        }

        const itemLookup = await resolveItemLookup(admin, [existing])
        const itemName =
            itemLookup.get(itemKey(existing.type, existing.item_id))?.name ||
            `Item #${existing.item_id}`

        await appendDeleteBackup({
            entityType: isCredit ? "credit" : "shop_slot",
            table,
            id,
            name: `${itemName} (Shop #${isCredit ? existing.shop_id : existing.sid})`,
            row: existing as Record<string, unknown>,
        })

        const { error: delErr } = await admin
            .schema("data")
            .from(table)
            .delete()
            .eq("id", id)
        if (delErr) throw new Error(delErr.message)

        await recordRowDeleteOverride({
            schema: "data",
            table,
            pkColumn: "id",
            pkValue: id,
        })

        return NextResponse.json({
            ok: true,
            message: `Đã xóa món #${id} (${itemName}) khỏi ${table} và lưu backup`,
        })
    } catch (error) {
        return internalError(error, "Không thể xóa vật phẩm khỏi cửa hàng")
    }
}
