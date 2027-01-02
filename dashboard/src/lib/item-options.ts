export type SelectOption = { value: string; label: string }
export type ColorScaleKind = "none" | "equipment" | "wing" | "material"
export type HoleModeKind = "none" | "equipment" | "wing"
export type ExpiryMode = "template" | "permanent" | "hours" | "days"

export type ItemOptionInputMeta = {
    color?: number
    equipPosition?: number
    socketCount?: number
    bindPropNum?: number
    expireMinutes?: number
    activeEquipId?: number
    stats?: ReadonlyArray<{ type: number; value: number; growth?: number }>
}

export type ItemOptionSubject = {
    itemId: number
    templateTableId: number
    kind: number
    templateType: number
    maxStack: number
    meta?: ItemOptionInputMeta
}

export type ItemOptionProfile = {
    showBinded: boolean
    colorScale: ColorScaleKind
    showPrefix: boolean
    maxStar: number
    starLabel: string
    holeMode: HoleModeKind
    maxEquipHoles: number
    showMaker: boolean
    showElement: boolean
    showSoul: boolean
    showWingLevel: boolean
    showExpiry: boolean
    isEquipment: boolean
    isWing: boolean
    hasActiveEquipPartner: boolean
}

export type ItemOptionsFormState = {
    binded: boolean | null
    color: string
    preNameType: string
    strengthenLevel: string
    holeNum: string
    wingCharHoles: string
    wingPetHoles: string
    maker: string
    element: string
    soulType: string
    soulValue: string
    wingLevel: string
    expiryMode: ExpiryMode
    expiryAmount: string
}

export const MAX_EXPIRY_MINUTES = 5_256_000

export const EQUIP_COLOR_OPTIONS: ReadonlyArray<SelectOption> = [
    { value: "", label: "Theo mẫu" },
    { value: "1", label: "Trắng" },
    { value: "2", label: "Xanh lá" },
    { value: "3", label: "Xanh dương" },
    { value: "4", label: "Tím" },
    { value: "5", label: "Cam" },
]

export const WING_COLOR_OPTIONS: ReadonlyArray<SelectOption> = [
    { value: "", label: "Theo mẫu" },
    { value: "0", label: "Trắng" },
    { value: "1", label: "Xanh lá" },
    { value: "2", label: "Xanh dương" },
    { value: "3", label: "Tím" },
    { value: "4", label: "Cam" },
]

export const MATERIAL_LEVEL_OPTIONS: ReadonlyArray<SelectOption> = [
    { value: "", label: "Theo mẫu" },
    { value: "0", label: "Cấp 1" },
    { value: "1", label: "Cấp 2" },
    { value: "2", label: "Cấp 3" },
    { value: "3", label: "Cấp 4" },
    { value: "4", label: "Cấp 5" },
    { value: "5", label: "Cấp 6" },
]

export const PREFIX_OPTIONS: ReadonlyArray<SelectOption> = [
    { value: "", label: "Theo mẫu" },
    { value: "0", label: "Tự động theo màu" },
    { value: "1", label: "Bình Thường" },
    { value: "2", label: "Cường Hóa" },
    { value: "3", label: "Tinh Xảo" },
    { value: "4", label: "Hoàn Mỹ" },
    { value: "5", label: "Trác Việt" },
]

export const EQUIP_ELEMENT_OPTIONS: ReadonlyArray<SelectOption> = [
    { value: "0", label: "Không" },
    { value: "1", label: "Quang" },
    { value: "2", label: "Ám" },
    { value: "3", label: "Phong" },
    { value: "4", label: "Địa" },
    { value: "5", label: "Thủy" },
    { value: "6", label: "Hỏa" },
]

export const SOUL_ATTACK_POSITIONS = new Set([3, 6, 8, 9, 11])
export const SOUL_DEFENSE_POSITIONS = new Set([1, 2, 4, 5, 10, 12])
export const SOUL_OFFHAND_ATTACK_TYPES = new Set([202, 203, 204])
export const SOUL_OFFHAND_DEFENSE_TYPES = new Set([200, 201, 205])

export const SOUL_OPTIONS: ReadonlyArray<{
    type: number
    label: string
    group: "attack" | "defense"
    min: number
    max: number
}> = [
    { type: 1, label: "Công vật lý", group: "attack", min: 1, max: 14 },
    { type: 2, label: "Công ma pháp", group: "attack", min: 1, max: 14 },
    { type: 3, label: "Bạo kích", group: "attack", min: 1, max: 6 },
    { type: 4, label: "Xuyên Phòng Ngự", group: "attack", min: 1, max: 6 },
    { type: 5, label: "Giảm sát thương vật lý", group: "defense", min: 1, max: 14 },
    { type: 6, label: "Giảm sát thương ma pháp", group: "defense", min: 1, max: 14 },
    { type: 7, label: "Giảm sát thương", group: "defense", min: 1, max: 8 },
    { type: 8, label: "Tăng HP", group: "defense", min: 1, max: 16 },
]

export const EXPIRY_MODE_OPTIONS: ReadonlyArray<{
    value: ExpiryMode
    label: string
}> = [
    { value: "template", label: "Theo mẫu" },
    { value: "permanent", label: "Vĩnh viễn" },
    { value: "hours", label: "Số giờ" },
    { value: "days", label: "Số ngày" },
]

export function getColorOptionsForScale(scale: ColorScaleKind): ReadonlyArray<SelectOption> {
    if (scale === "wing") return WING_COLOR_OPTIONS
    if (scale === "material") return MATERIAL_LEVEL_OPTIONS
    if (scale === "equipment") return EQUIP_COLOR_OPTIONS
    return []
}

export function getItemOptionProfile(item: ItemOptionSubject): ItemOptionProfile {
    const meta = item.meta ?? {}
    if (item.templateTableId === 19) {
        const kind = item.kind
        const isStandard = kind >= 1 && kind <= 4
        const isTool = kind === 12
        const isPetGear = kind === 9
        const isArtifact = kind === 8
        const isWing = kind === 13
        const isMountOrFashion = kind === 10 || kind === 11
        const socketCount = meta.socketCount ?? 0

        return {
            showBinded: true,
            colorScale: isWing ? "wing" : isStandard || isTool || isPetGear ? "equipment" : "none",
            showPrefix: isStandard || isTool || isPetGear,
            maxStar: isArtifact ? 20 : isStandard || isTool || isPetGear || isWing ? 10 : 0,
            starLabel: isArtifact ? "Cấp thần khí" : "Sao",
            holeMode: isWing ? "wing" : isStandard ? "equipment" : "none",
            maxEquipHoles: socketCount >= 1 && socketCount <= 10 ? socketCount : 10,
            showMaker: isStandard || isTool || isPetGear,
            showElement: isStandard || isPetGear,
            showSoul: isStandard,
            showWingLevel: isWing,
            showExpiry: isStandard || isTool || isPetGear || isArtifact || isWing || isMountOrFashion,
            isEquipment: true,
            isWing,
            hasActiveEquipPartner: (meta.activeEquipId ?? 0) > 0,
        }
    }

    const isMaterialColor = item.templateType >= 600 && item.templateType <= 605
    return {
        showBinded: true,
        colorScale: isMaterialColor ? "material" : "none",
        showPrefix: false,
        maxStar: 0,
        starLabel: "Sao",
        holeMode: "none",
        maxEquipHoles: 0,
        showMaker: false,
        showElement: false,
        showSoul: false,
        showWingLevel: false,
        showExpiry: item.maxStack <= 1 || (meta.expireMinutes ?? 0) > 0,
        isEquipment: false,
        isWing: false,
        hasActiveEquipPartner: false,
    }
}

export function getSoulGroupForItem(
    equipPosition: number,
    templateType: number
): "attack" | "defense" | null {
    if (SOUL_ATTACK_POSITIONS.has(equipPosition)) return "attack"
    if (SOUL_DEFENSE_POSITIONS.has(equipPosition)) return "defense"
    if (equipPosition === 7) {
        if (SOUL_OFFHAND_ATTACK_TYPES.has(templateType)) return "attack"
        if (SOUL_OFFHAND_DEFENSE_TYPES.has(templateType)) return "defense"
    }
    return null
}

export function getSoulOptionsForItem(
    equipPosition: number,
    templateType: number,
    templateActiveProp = 0
) {
    const group = getSoulGroupForItem(equipPosition, templateType)
    return SOUL_OPTIONS.filter(
        opt => (group !== null && opt.group === group) || (templateActiveProp > 0 && opt.type === templateActiveProp)
    )
}

export function maxWingHolePerSide(color: number): number {
    if (color >= 4) return 5
    if (color === 3) return 3
    return 2
}

export function encodeWingHoles(
    charHoles: number,
    petHoles: number,
    wingColor: number
): { ok: true; value: number } | { ok: false; error: string } {
    if (!Number.isInteger(charHoles) || !Number.isInteger(petHoles) || charHoles < 0 || petHoles < 0) {
        return { ok: false, error: "Số lỗ cánh phải là số nguyên không âm" }
    }
    const maxPerSide = maxWingHolePerSide(wingColor)
    if (charHoles > maxPerSide || petHoles > maxPerSide) {
        return { ok: false, error: `Màu cánh hiện tại tối đa ${maxPerSide} lỗ mỗi bên (${maxPerSide}${maxPerSide})` }
    }
    const diff = charHoles - petHoles
    if (diff !== 0 && diff !== 1) {
        return { ok: false, error: "Lỗ cánh mở xen kẽ: hiệu (lỗ nhân vật - lỗ pet) phải là 0 hoặc 1" }
    }
    return { ok: true, value: charHoles * 10 + petHoles }
}

export function computeExpiryMinutes(
    mode: ExpiryMode,
    rawAmount: string
): { ok: true; value: number | undefined } | { ok: false; error: string } {
    if (mode === "template") return { ok: true, value: undefined }
    if (mode === "permanent") return { ok: true, value: 0 }
    const parsed = Number.parseInt(rawAmount.trim(), 10)
    if (!Number.isFinite(parsed) || parsed <= 0) {
        return { ok: false, error: "Thời hạn phải lớn hơn 0" }
    }
    const minutes = mode === "days" ? parsed * 1440 : parsed * 60
    if (minutes > MAX_EXPIRY_MINUTES) {
        return { ok: false, error: `Thời hạn tối đa là ${MAX_EXPIRY_MINUTES} phút (10 năm)` }
    }
    return { ok: true, value: minutes }
}

export function createDefaultItemOptionsState(): ItemOptionsFormState {
    return {
        binded: null,
        color: "",
        preNameType: "",
        strengthenLevel: "",
        holeNum: "",
        wingCharHoles: "0",
        wingPetHoles: "0",
        maker: "",
        element: "0",
        soulType: "",
        soulValue: "",
        wingLevel: "0",
        expiryMode: "template",
        expiryAmount: "",
    }
}

export function validateItemOptionsForm(item: ItemOptionSubject, state: ItemOptionsFormState): string | null {
    const profile = getItemOptionProfile(item)

    if (profile.holeMode === "wing") {
        const effectiveColor =
            state.color !== ""
                ? Number.parseInt(state.color, 10)
                : Math.min(Math.max(item.meta?.color ?? 0, 0), 4)
        const enc = encodeWingHoles(
            Number.parseInt(state.wingCharHoles || "0", 10),
            Number.parseInt(state.wingPetHoles || "0", 10),
            effectiveColor
        )
        if (!enc.ok) return enc.error
        if (Number.parseInt(state.wingLevel || "0", 10) > 0 && effectiveColor < 3) {
            return "Cấp cánh lớn hơn 0 yêu cầu màu cánh từ Tím trở lên"
        }
    }

    if (profile.showSoul && state.soulType !== "") {
        const st = Number.parseInt(state.soulType, 10)
        const sv = Number.parseInt(state.soulValue || "0", 10)
        const tplSoul = item.meta?.stats?.[4]
        const isTemplateDefault =
            (tplSoul?.type ?? 0) > 0 &&
            (tplSoul?.value ?? 0) > 0 &&
            st === tplSoul?.type &&
            sv === tplSoul?.value
        if (!isTemplateDefault) {
            const group = getSoulGroupForItem(item.meta?.equipPosition ?? 0, item.templateType)
            const matched = SOUL_OPTIONS.find(o => group !== null && o.group === group && o.type === st)
            if (!matched) return "Loại linh hồn không hợp lệ cho trang bị này"
            if (!Number.isFinite(sv) || sv < matched.min || sv > matched.max) {
                return `Giá trị linh hồn phải từ ${matched.min}% đến ${matched.max}%`
            }
        }
    }

    if (profile.showMaker) {
        const trimmed = state.maker.trim()
        if ([...trimmed].length > 20) return "Chữ ký tối đa 20 ký tự"
        if (/[<>]/.test(trimmed)) return "Chữ ký không được chứa '<' hoặc '>'"
    }

    if (profile.showExpiry) {
        const exp = computeExpiryMinutes(state.expiryMode, state.expiryAmount)
        if (!exp.ok) return exp.error
    }

    return null
}

export function buildSendItemOptionsPayload(
    item: ItemOptionSubject,
    state: ItemOptionsFormState
): Record<string, unknown> {
    const profile = getItemOptionProfile(item)
    const out: Record<string, unknown> = {}

    if (state.binded !== null) out.binded = state.binded
    if (profile.colorScale !== "none" && state.color !== "") out.color = Number.parseInt(state.color, 10)
    if (profile.showPrefix && state.preNameType !== "") out.preNameType = Number.parseInt(state.preNameType, 10)
    if (profile.maxStar > 0 && state.strengthenLevel !== "") {
        const star = Number.parseInt(state.strengthenLevel, 10)
        if (star > 0) out.strengthenLevel = star
    }
    if (profile.holeMode === "equipment" && state.holeNum !== "") {
        const hole = Number.parseInt(state.holeNum, 10)
        if (Number.isFinite(hole) && hole >= 0) out.holeNum = hole
    }
    if (profile.holeMode === "wing") {
        const cH = Number.parseInt(state.wingCharHoles || "0", 10)
        const pH = Number.parseInt(state.wingPetHoles || "0", 10)
        if (cH > 0 || pH > 0) out.holeNum = cH * 10 + pH
    }
    if (profile.showMaker) out.maker = state.maker.trim()
    if (profile.showElement) {
        const elem = Number.parseInt(state.element || "0", 10)
        if (elem > 0) out.element = elem
    }
    if (profile.showSoul && state.soulType !== "") {
        const st = Number.parseInt(state.soulType, 10)
        const sv = Number.parseInt(state.soulValue || "0", 10)
        if (st > 0 && sv > 0) out.propLines = [{ slot: "active", type: st, value: sv }]
    }
    if (profile.showWingLevel) {
        const wl = Number.parseInt(state.wingLevel || "0", 10)
        if (wl > 0) out.wingLevel = wl
    }
    if (profile.showExpiry) {
        const exp = computeExpiryMinutes(state.expiryMode, state.expiryAmount)
        if (exp.ok && exp.value !== undefined) out.expiresInMinutes = exp.value
    }

    return out
}
