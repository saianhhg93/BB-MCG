"use client"

import {
    CharacterFieldForm,
    type CharacterField,
} from "../_components/character-field-form"

const BASE_FIELDS: CharacterField[] = [
    { key: "strength", label: "Sức mạnh (STR)", dtoKey: "attStrength" },
    { key: "agility", label: "Nhanh nhẹn (AGI)", dtoKey: "attAgility" },
    { key: "stamina", label: "Thể lực (STA)", dtoKey: "attStamina" },
    {
        key: "intelligence",
        label: "Trí lực (INT)",
        dtoKey: "attIntelligence",
    },
    { key: "spirit", label: "Tinh thần (Energy)", dtoKey: "attEnergy" },
    { key: "attrPoints", label: "Điểm tiềm năng dư", dtoKey: "attLastPoint" },
    { key: "hp", label: "HP hiện tại", dtoKey: "currentHp" },
    { key: "mp", label: "MP hiện tại", dtoKey: "currentMp" },
    { key: "sp", label: "SP hiện tại", dtoKey: "currentSp" },
]

const APTITUDE_FIELDS: CharacterField[] = [
    { key: "aptStrength", label: "Tư chất Sức mạnh", dtoKey: "aptStrength" },
    {
        key: "aptStrengthEvolution",
        label: "Tư chất SM tiến hóa",
        dtoKey: "aptStrengthEvolution",
    },
    { key: "aptAgility", label: "Tư chất Nhanh nhẹn", dtoKey: "aptAgility" },
    {
        key: "aptAgilityEvolution",
        label: "Tư chất NN tiến hóa",
        dtoKey: "aptAgilityEvolution",
    },
    { key: "aptStamina", label: "Tư chất Thể lực", dtoKey: "aptStamina" },
    {
        key: "aptStaminaEvolution",
        label: "Tư chất TL tiến hóa",
        dtoKey: "aptStaminaEvolution",
    },
    {
        key: "aptIntelligence",
        label: "Tư chất Trí lực",
        dtoKey: "aptIntelligence",
    },
    {
        key: "aptIntelligenceEvolution",
        label: "Tư chất Trí tiến hóa",
        dtoKey: "aptIntelligenceEvolution",
    },
    { key: "aptEnergy", label: "Tư chất Tinh thần", dtoKey: "aptEnergy" },
    {
        key: "aptEnergyEvolution",
        label: "Tư chất TT tiến hóa",
        dtoKey: "aptEnergyEvolution",
    },
]

export function AttributesTab({
    char,
    playerId,
}: {
    char: Record<string, unknown>
    playerId: number
}) {
    return (
        <div className="space-y-6">
            <CharacterFieldForm
                title="Thuộc tính cơ bản"
                action="set_attributes"
                char={char}
                playerId={playerId}
                fields={BASE_FIELDS}
                columns={5}
                note="Chỉ số chiến đấu sẽ tự động tính toán lại sau khi lưu."
            />
            <CharacterFieldForm
                title="Tư chất (Aptitudes)"
                action="set_attributes"
                char={char}
                playerId={playerId}
                fields={APTITUDE_FIELDS}
                columns={5}
            />
        </div>
    )
}
