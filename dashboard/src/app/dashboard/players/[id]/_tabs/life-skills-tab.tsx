"use client"

import {
    CharacterFieldForm,
    type CharacterField,
} from "../_components/character-field-form"

const FIELDS: CharacterField[] = [
    { key: "cookDex", label: "Độ thuần thục Nấu ăn", dtoKey: "cookDex" },
    { key: "fishDex", label: "Độ thuần thục Câu cá", dtoKey: "fishDex" },
    { key: "herbDex", label: "Độ thuần thục Hái thảo", dtoKey: "herbDex" },
    { key: "medicineDex", label: "Độ thuần thục Luyện dược", dtoKey: "medicineDex" },
    { key: "plantDex", label: "Độ thuần thục Trồng trọt", dtoKey: "plantDex" },
]

export function LifeSkillsTab({
    char,
    playerId,
}: {
    char: Record<string, unknown>
    playerId: number
}) {
    return (
        <CharacterFieldForm
            title="Kỹ năng sống"
            action="set_life_skills"
            char={char}
            playerId={playerId}
            fields={FIELDS}
            columns={5}
        />
    )
}
