"use client"

import { useCallback, useMemo, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { usePlayerAction } from "@/hooks/use-player-detail"
import {
    dressPanelService,
    type DressPanelBookOption,
    type DressPanelRecipeOption,
} from "@/services/dress-panel.service"

import {
    CounterEditorSection,
    type CounterEditorOption,
    CounterOverviewSection,
    type CounterEntryDraft,
} from "./dress-panel-map-sections"

type DressPanelTabProps = {
    char: Record<string, unknown>
    playerId: number
}

type CounterMap = Record<string, number>

function currentNumber(value: unknown) {
    const num = Number(value)
    return Number.isFinite(num) ? num : 0
}

function sortCounterMap(value: CounterMap): CounterMap {
    return Object.fromEntries(
        Object.entries(value).sort(
            ([left], [right]) => Number(left) - Number(right)
        )
    ) as CounterMap
}

function normalizeCounterMap(value: unknown): CounterMap {
    if (!value || typeof value !== "object" || Array.isArray(value)) {
        return {}
    }

    const out: CounterMap = {}
    for (const [key, raw] of Object.entries(value as Record<string, unknown>)) {
        if (!/^\d+$/.test(key)) continue
        const parsed = Number(raw)
        if (!Number.isFinite(parsed) || parsed <= 0) continue
        out[key] = Math.trunc(parsed)
    }

    return sortCounterMap(out)
}

function mapToDraftEntries(value: CounterMap): CounterEntryDraft[] {
    return Object.entries(sortCounterMap(value)).map(([id, count]) => ({
        id,
        value: String(count),
    }))
}

function mapsEqual(left: CounterMap, right: CounterMap): boolean {
    const leftEntries = Object.entries(sortCounterMap(left))
    const rightEntries = Object.entries(sortCounterMap(right))

    if (leftEntries.length !== rightEntries.length) {
        return false
    }

    return leftEntries.every(([key, value], index) => {
        const [otherKey, otherValue] = rightEntries[index]
        return key === otherKey && value === otherValue
    })
}

function normalizeDraftEntries(
    name: string,
    entries: CounterEntryDraft[]
): { map?: CounterMap; error?: string } {
    const out: CounterMap = {}

    for (const [index, entry] of entries.entries()) {
        const rawID = entry.id.trim()
        const rawValue = entry.value.trim()

        if (!rawID && !rawValue) {
            continue
        }
        if (!rawID) {
            return { error: `${name} dòng ${index + 1} đang thiếu ID` }
        }
        if (!/^\d+$/.test(rawID)) {
            return { error: `${name} dòng ${index + 1} phải dùng ID dạng số` }
        }
        if (!rawValue) {
            return { error: `${name} dòng ${index + 1} đang thiếu giá trị` }
        }

        const parsedValue = Number(rawValue)
        if (!Number.isFinite(parsedValue) || parsedValue < 0) {
            return {
                error: `${name} dòng ${index + 1} phải có giá trị lớn hơn hoặc bằng 0`,
            }
        }

        const id = String(Math.trunc(Number(rawID)))
        if (Object.prototype.hasOwnProperty.call(out, id)) {
            return { error: `${name} dòng ${index + 1} bị trùng ID ${id}` }
        }

        const nextValue = Math.trunc(parsedValue)
        if (nextValue > 0) {
            out[id] = nextValue
        }
    }

    return { map: sortCounterMap(out) }
}

function formatBookState(value: number): string {
    switch (value) {
        case 1:
            return "1 · Đã kích hoạt"
        case 2:
            return "2 · Đã nhận thưởng"
        default:
            return String(value)
    }
}

function formatBookPrimary(
    id: string,
    lookup: Map<string, DressPanelBookOption>
): string {
    const option = lookup.get(id)
    return option ? `${option.name} (#${id})` : `Thời trang #${id}`
}

function formatBookSecondary(
    id: string,
    lookup: Map<string, DressPanelBookOption>
): string {
    const option = lookup.get(id)
    if (!option) {
        return "Không tra cứu được tên"
    }

    const parts = [`${option.type === 2 ? "Phi hành" : "Thời trang"}`]
    if (option.itemName) {
        parts.push(`vật phẩm: ${option.itemName}`)
    } else if (option.itemId > 0) {
        parts.push(`vật phẩm #${option.itemId}`)
    }
    if (option.recipeName) {
        parts.push(`công thức: ${option.recipeName}`)
    } else if (option.recipeId > 0) {
        parts.push(`công thức #${option.recipeId}`)
    }
    return parts.join(" · ")
}

function formatRecipePrimary(
    id: string,
    lookup: Map<string, DressPanelRecipeOption>
): string {
    const option = lookup.get(id)
    return option ? `${option.name} (#${id})` : `Công thức #${id}`
}

function formatRecipeSecondary(
    id: string,
    lookup: Map<string, DressPanelRecipeOption>
): string {
    const option = lookup.get(id)
    if (!option) {
        return "Không tra cứu được tên"
    }

    const parts = [option.type === 2 ? "Mảnh" : "Công thức"]
    if (option.productName) {
        parts.push(`tạo: ${option.productName}`)
    } else if (option.product > 0) {
        parts.push(`tạo công thức #${option.product}`)
    }
    return parts.join(" · ")
}

function formatBookOptionLabel(option: DressPanelBookOption): string {
    const parts = [`#${option.id} - ${option.name}`]
    if (option.itemName) {
        parts.push(`vật phẩm: ${option.itemName}`)
    } else if (option.itemId > 0) {
        parts.push(`vật phẩm #${option.itemId}`)
    }
    if (option.recipeName) {
        parts.push(`công thức: ${option.recipeName}`)
    } else if (option.recipeId > 0) {
        parts.push(`công thức #${option.recipeId}`)
    }
    return parts.join(" · ")
}

function formatRecipeOptionLabel(option: DressPanelRecipeOption): string {
    const parts = [
        `#${option.id} - ${option.name}`,
        option.type === 2 ? "mảnh" : "công thức",
    ]
    if (option.productName) {
        parts.push(`tạo: ${option.productName}`)
    } else if (option.product > 0) {
        parts.push(`tạo #${option.product}`)
    }
    return parts.join(" · ")
}

function FieldCard({ label, value }: { label: string; value: unknown }) {
    return (
        <div className="space-y-1 rounded-lg border border-border/60 bg-muted/20 p-3">
            <p className="text-xs uppercase tracking-wide text-muted-foreground">
                {label}
            </p>
            <p className="font-medium">
                {value === null || value === undefined || value === ""
                    ? "-"
                    : String(value)}
            </p>
        </div>
    )
}

export function DressPanelTab({ char, playerId }: DressPanelTabProps) {
    const action = usePlayerAction(playerId)
    const [bagCrystal, setBagCrystal] = useState("")
    const [bagJewel, setBagJewel] = useState("")
    const [extract, setExtract] = useState("")
    const [score, setScore] = useState("")
    const [fakeDressId, setFakeDressId] = useState("")
    const [fakeFlyDressId, setFakeFlyDressId] = useState("")

    const currentBookMap = useMemo(
        () => normalizeCounterMap(char.dressBook),
        [char.dressBook]
    )
    const currentRecipeMap = useMemo(
        () => normalizeCounterMap(char.dressRecipe),
        [char.dressRecipe]
    )

    const [bookEntries, setBookEntries] = useState<CounterEntryDraft[]>(() =>
        mapToDraftEntries(currentBookMap)
    )
    const [recipeEntries, setRecipeEntries] = useState<CounterEntryDraft[]>(
        () => mapToDraftEntries(currentRecipeMap)
    )

    const { data: catalogData, error: catalogError } = useQuery({
        queryKey: ["dress-panel-catalog"],
        queryFn: () => dressPanelService.getCatalog(),
        staleTime: 5 * 60_000,
    })

    const bookOptions = useMemo(
        () => catalogData?.bookOptions ?? [],
        [catalogData]
    )
    const recipeOptions = useMemo(
        () => catalogData?.recipeOptions ?? [],
        [catalogData]
    )

    const bookLookup = useMemo(
        () => new Map(bookOptions.map(option => [String(option.id), option])),
        [bookOptions]
    )
    const recipeLookup = useMemo(
        () => new Map(recipeOptions.map(option => [String(option.id), option])),
        [recipeOptions]
    )
    const bookSelectOptions = useMemo<CounterEditorOption[]>(
        () =>
            bookOptions.map(option => ({
                id: String(option.id),
                label: formatBookOptionLabel(option),
            })),
        [bookOptions]
    )
    const recipeSelectOptions = useMemo<CounterEditorOption[]>(
        () =>
            recipeOptions.map(option => ({
                id: String(option.id),
                label: formatRecipeOptionLabel(option),
            })),
        [recipeOptions]
    )

    const currentBookEntries = useMemo(
        () => Object.entries(currentBookMap),
        [currentBookMap]
    )
    const currentRecipeEntries = useMemo(
        () => Object.entries(currentRecipeMap),
        [currentRecipeMap]
    )

    const resetEditors = useCallback(() => {
        setBagCrystal("")
        setBagJewel("")
        setExtract("")
        setScore("")
        setFakeDressId("")
        setFakeFlyDressId("")
        setBookEntries(mapToDraftEntries(currentBookMap))
        setRecipeEntries(mapToDraftEntries(currentRecipeMap))
    }, [currentBookMap, currentRecipeMap])

    const updateBookEntry = useCallback(
        (index: number, patch: Partial<CounterEntryDraft>) => {
            setBookEntries(current =>
                current.map((entry, entryIndex) =>
                    entryIndex === index ? { ...entry, ...patch } : entry
                )
            )
        },
        []
    )

    const updateRecipeEntry = useCallback(
        (index: number, patch: Partial<CounterEntryDraft>) => {
            setRecipeEntries(current =>
                current.map((entry, entryIndex) =>
                    entryIndex === index ? { ...entry, ...patch } : entry
                )
            )
        },
        []
    )

    const removeBookEntry = useCallback((index: number) => {
        setBookEntries(current =>
            current.filter((_, entryIndex) => entryIndex !== index)
        )
    }, [])

    const removeRecipeEntry = useCallback((index: number) => {
        setRecipeEntries(current =>
            current.filter((_, entryIndex) => entryIndex !== index)
        )
    }, [])

    const addBookEntry = useCallback(() => {
        setBookEntries(current => [...current, { id: "", value: "" }])
    }, [])

    const addRecipeEntry = useCallback(() => {
        setRecipeEntries(current => [...current, { id: "", value: "" }])
    }, [])

    const resolveBookPrimary = useCallback(
        (id: string) => formatBookPrimary(id, bookLookup),
        [bookLookup]
    )
    const resolveBookSecondary = useCallback(
        (id: string) => formatBookSecondary(id, bookLookup),
        [bookLookup]
    )
    const resolveRecipePrimary = useCallback(
        (id: string) => formatRecipePrimary(id, recipeLookup),
        [recipeLookup]
    )
    const resolveRecipeSecondary = useCallback(
        (id: string) => formatRecipeSecondary(id, recipeLookup),
        [recipeLookup]
    )

    const handleApply = () => {
        const payload: Record<string, unknown> = {}
        const numericFields: Array<[string, string]> = [
            ["bagCrystal", bagCrystal],
            ["bagJewel", bagJewel],
            ["extract", extract],
            ["score", score],
            ["fakeDressId", fakeDressId],
            ["fakeFlyDressId", fakeFlyDressId],
        ]

        for (const [key, raw] of numericFields) {
            if (raw === "") continue
            const value = Number(raw)
            if (!Number.isFinite(value)) {
                toast.error(`Giá trị không hợp lệ cho ${key}`)
                return
            }
            payload[key] = Math.trunc(value)
        }

        const normalizedBook = normalizeDraftEntries("Sổ sưu tầm", bookEntries)
        if (normalizedBook.error) {
            toast.error(normalizedBook.error)
            return
        }

        const normalizedRecipe = normalizeDraftEntries("Công thức / Mảnh", recipeEntries)
        if (normalizedRecipe.error) {
            toast.error(normalizedRecipe.error)
            return
        }

        if (!mapsEqual(normalizedBook.map || {}, currentBookMap)) {
            payload.book = normalizedBook.map || {}
        }

        if (!mapsEqual(normalizedRecipe.map || {}, currentRecipeMap)) {
            payload.recipe = normalizedRecipe.map || {}
        }

        if (Object.keys(payload).length === 0) {
            toast.error("Chưa có thay đổi thời trang nào để áp dụng")
            return
        }

        action.mutate(
            { action: "set_dress_panel", payload },
            {
                onSuccess: response => {
                    const responseData =
                        response.data && typeof response.data === "object"
                            ? (response.data as Record<string, unknown>)
                            : {}

                    setBagCrystal("")
                    setBagJewel("")
                    setExtract("")
                    setScore("")
                    setFakeDressId("")
                    setFakeFlyDressId("")
                    setBookEntries(
                        mapToDraftEntries(
                            normalizeCounterMap(responseData.dressBook)
                        )
                    )
                    setRecipeEntries(
                        mapToDraftEntries(
                            normalizeCounterMap(responseData.dressRecipe)
                        )
                    )
                },
            }
        )
    }

    return (
        <div className="space-y-6">
            <Card>
                <CardHeader className="pb-3">
                    <CardTitle className="text-base">
                        Dữ liệu Thời trang hiện tại
                    </CardTitle>
                    <CardDescription>
                        Các giá trị này lưu trữ trạng thái Bảng Thời Trang (DRESS_PANEL) và nguyên liệu kích hoạt/ghép đồ thời trang.
                    </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-6">
                        <FieldCard
                            label="Pha lê (Crystal)"
                            value={currentNumber(char.dressBagCrystal)}
                        />
                        <FieldCard
                            label="Đá quý (Jewel)"
                            value={currentNumber(char.dressBagJewel)}
                        />
                        <FieldCard
                            label="Tinh chất (Extract)"
                            value={currentNumber(char.dressExtract)}
                        />
                        <FieldCard
                            label="Điểm Thời Trang"
                            value={currentNumber(char.dressScore)}
                        />
                        <FieldCard
                            label="ID Thời Trang Ảo"
                            value={currentNumber(char.dressFakeDressId)}
                        />
                        <FieldCard
                            label="ID Phi Hành Ảo"
                            value={currentNumber(char.dressFakeFlyDressId)}
                        />
                    </div>
                    <div className="grid gap-4 lg:grid-cols-2">
                        <CounterOverviewSection
                            title="Sổ sưu tầm Thời trang (Book)"
                            description="Dùng ID thời trang/phi hành đã lưu làm khóa. Giá trị 1 = Đã kích hoạt, 2 = Đã nhận thưởng."
                            entries={currentBookEntries}
                            formatPrimary={resolveBookPrimary}
                            formatSecondary={resolveBookSecondary}
                            formatValue={formatBookState}
                            emptyLabel="Chưa lưu mục thời trang hoặc phi hành nào."
                        />
                        <CounterOverviewSection
                            title="Công thức & Mảnh ghép (Recipe)"
                            description="Lưu số lượng công thức hoặc mảnh thời trang đang sở hữu theo ID công thức."
                            entries={currentRecipeEntries}
                            formatPrimary={resolveRecipePrimary}
                            formatSecondary={resolveRecipeSecondary}
                            formatValue={value => `Đang có ${value}`}
                            emptyLabel="Chưa lưu công thức hoặc mảnh ghép nào."
                        />
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardHeader className="pb-3">
                    <CardTitle className="text-base">
                        Cập nhật dữ liệu Thời trang
                    </CardTitle>
                    <CardDescription>
                        Bỏ trống ô số nếu muốn giữ nguyên giá trị cũ. Các dòng Sổ sưu tầm và Công thức chỉnh trực tiếp danh sách cặp khóa/giá trị đã lưu.
                    </CardDescription>
                </CardHeader>
                <CardContent className="space-y-4">
                    <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-6">
                        <div className="space-y-1">
                            <Label className="text-xs">Pha lê (Crystal)</Label>
                            <Input
                                type="number"
                                placeholder={String(
                                    currentNumber(char.dressBagCrystal)
                                )}
                                value={bagCrystal}
                                onChange={event =>
                                    setBagCrystal(event.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">Đá quý (Jewel)</Label>
                            <Input
                                type="number"
                                placeholder={String(
                                    currentNumber(char.dressBagJewel)
                                )}
                                value={bagJewel}
                                onChange={event =>
                                    setBagJewel(event.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">Tinh chất (Extract)</Label>
                            <Input
                                type="number"
                                placeholder={String(
                                    currentNumber(char.dressExtract)
                                )}
                                value={extract}
                                onChange={event =>
                                    setExtract(event.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">Điểm Thời Trang</Label>
                            <Input
                                type="number"
                                placeholder={String(
                                    currentNumber(char.dressScore)
                                )}
                                value={score}
                                onChange={event => setScore(event.target.value)}
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">ID Thời Trang Ảo</Label>
                            <Input
                                type="number"
                                placeholder={String(
                                    currentNumber(char.dressFakeDressId)
                                )}
                                value={fakeDressId}
                                onChange={event =>
                                    setFakeDressId(event.target.value)
                                }
                            />
                        </div>
                        <div className="space-y-1">
                            <Label className="text-xs">ID Phi Hành Ảo</Label>
                            <Input
                                type="number"
                                placeholder={String(
                                    currentNumber(char.dressFakeFlyDressId)
                                )}
                                value={fakeFlyDressId}
                                onChange={event =>
                                    setFakeFlyDressId(event.target.value)
                                }
                            />
                        </div>
                    </div>
                    <div className="grid gap-4 lg:grid-cols-2">
                        <CounterEditorSection
                            title="Mục Sổ sưu tầm (Book)"
                            description="Chọn mẫu thời trang hoặc phi hành theo tên rồi đặt trạng thái."
                            emptyLabel="Chưa có dòng sổ sưu tầm nháp. Bấm Thêm dòng để chỉnh sửa."
                            valueLabel="Trạng thái"
                            valueHint="Dùng 1 = Đã kích hoạt, 2 = Đã nhận thưởng."
                            selectPlaceholder="Chọn thời trang hoặc phi hành"
                            entries={bookEntries}
                            options={bookSelectOptions}
                            formatSecondary={resolveBookSecondary}
                            onAdd={addBookEntry}
                            onChange={updateBookEntry}
                            onRemove={removeBookEntry}
                            fallbackInputLabel="ID Thời trang"
                        />
                        <CounterEditorSection
                            title="Mục Công thức / Mảnh ghép (Recipe)"
                            description="Chọn công thức hoặc mảnh ghép theo tên rồi nhập số lượng đang có."
                            emptyLabel="Chưa có dòng công thức nháp. Bấm Thêm dòng để chỉnh sửa."
                            valueLabel="Số lượng"
                            valueHint="Nhập số lượng công thức hoặc mảnh ghép hiện sở hữu."
                            selectPlaceholder="Chọn công thức hoặc mảnh"
                            entries={recipeEntries}
                            options={recipeSelectOptions}
                            formatSecondary={resolveRecipeSecondary}
                            onAdd={addRecipeEntry}
                            onChange={updateRecipeEntry}
                            onRemove={removeRecipeEntry}
                            fallbackInputLabel="ID Công thức"
                        />
                    </div>
                    {catalogError ? (
                        <p className="rounded-lg border border-amber-200/60 bg-amber-50/50 px-3 py-2 text-xs text-amber-900 dark:border-amber-900/40 dark:bg-amber-950/30 dark:text-amber-200">
                            Hiện không tra cứu được tên mẫu nên bộ chỉnh sửa sẽ hiển thị theo ID số.{" "}
                            {catalogError instanceof Error
                                ? catalogError.message
                                : ""}
                        </p>
                    ) : null}
                    <p className="rounded-lg border border-amber-200/60 bg-amber-50/50 px-3 py-2 text-xs text-amber-900 dark:border-amber-900/40 dark:bg-amber-950/30 dark:text-amber-200">
                        Cập nhật Pha lê và Đá quý tại đây sẽ lưu trực tiếp vào túi thời trang (<code>dressInfo.bag</code>). Người chơi đang trực tuyến sẽ nhận ngay callback đồng bộ <code>onUpdateDressInto</code> để cập nhật giao diện.
                    </p>
                    <div className="flex flex-wrap gap-2">
                        <Button
                            size="sm"
                            onClick={handleApply}
                            disabled={action.isPending}
                        >
                            Áp dụng thay đổi Thời trang
                        </Button>
                        <Button
                            variant="outline"
                            size="sm"
                            onClick={resetEditors}
                            disabled={action.isPending}
                        >
                            Đặt lại biểu mẫu
                        </Button>
                    </div>
                </CardContent>
            </Card>
        </div>
    )
}
