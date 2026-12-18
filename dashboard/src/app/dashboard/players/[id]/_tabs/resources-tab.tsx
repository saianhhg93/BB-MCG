"use client"

import {
    CharacterFieldForm,
    type CharacterField,
} from "../_components/character-field-form"

const FIELDS: CharacterField[] = [
    { key: "bagSlotNum", label: "Số trang Túi đồ", dtoKey: "bagSlotNum" },
    { key: "bankSlotNum", label: "Số trang Kho đồ", dtoKey: "bankSlotNum" },
    { key: "petSlots", label: "Ô Thú cưng", dtoKey: "petSlots" },
    { key: "tempBagSlots", label: "Ô Túi tạm", dtoKey: "tempBagSlots" },
    {
        key: "mxTempBagSlots",
        label: "Ô Túi tạm tối đa",
        dtoKey: "mxTempBagSlots",
    },
]

export function ResourcesTab({
    char,
    playerId,
}: {
    char: Record<string, unknown>
    playerId: number
}) {
    const bagSlots = Number(char.bagSlots ?? char.bagSlotsBase ?? 0)
    const bankSlots = Number(char.bankSlots ?? char.bankSlotsBase ?? 0)

    return (
        <CharacterFieldForm
            title="Tài nguyên & Ô chứa"
            action="set_resources"
            char={char}
            playerId={playerId}
            fields={FIELDS}
            columns={5}
            description="Số trang Túi đồ áp dụng cho trang 1–7. Số trang Kho đồ áp dụng cho trang 1–5. Ô bỏ trống sẽ được giữ nguyên."
            note={`Mỗi trang túi đồ hoặc kho đồ tương ứng 30 ô. Trang 8 và 9 giữ nguyên cho nhiệm vụ và vật phẩm thú cưng. Tổng hiện tại: Túi ${bagSlots} ô, Kho ${bankSlots} ô.`}
        />
    )
}
