"use client"

import { useCallback, useEffect, useState } from "react"
import { Plus } from "lucide-react"
import { toast } from "sonner"

import { ItemPicker } from "@/components/items/item-picker"
import { Button } from "@/components/ui/button"
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Switch } from "@/components/ui/switch"
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from "@/components/ui/table"
import { buildDashboardAPIPath } from "@/lib/api/endpoints"
import {
    GOLD_DIGGING_KEY,
    type GoldDiggingGood,
    type GoldDiggingSetting,
    chanceOf,
    checkGood,
    checkSetting,
    isSold,
} from "@/lib/gold-digging"
import { getErrorMessage } from "@/services/api"
import { gameConfigService } from "@/services/game-config.service"

const CLOSED: GoldDiggingSetting = { enabled: false, start: "", end: "" }
const GOLD_DIGGING_TABLES: ReadonlyArray<19 | 29> = [29]

async function call(init?: RequestInit) {
    const response = await fetch(
        buildDashboardAPIPath("/game-editor/gold-digging"),
        { cache: "no-store", ...init }
    )
    const data = await response.json()
    if (!response.ok || !data.ok) {
        throw new Error(data.message || "Không thể lưu hàng Đào Kim Ma Lực")
    }
    return data
}

export function GoldDiggingCard() {
    const [setting, setSetting] = useState(CLOSED)
    const [goods, setGoods] = useState<GoldDiggingGood[] | null>(null)
    const [newItem, setNewItem] = useState("")
    const [newItemLabel, setNewItemLabel] = useState("")
    const [busy, setBusy] = useState(false)

    const loadGoods = useCallback(async () => {
        setGoods((await call()).items)
    }, [])

    useEffect(() => {
        const load = async () => {
            const entries = await gameConfigService.list("tuning")
            const entry = entries.find(item => item.key === GOLD_DIGGING_KEY)
            setSetting({
                ...CLOSED,
                ...((entry?.value ?? {}) as Partial<GoldDiggingSetting>),
            })
            await loadGoods()
        }
        load().catch(error => toast.error(getErrorMessage(error)))
    }, [loadGoods])

    const run = async (work: () => Promise<string>) => {
        setBusy(true)
        try {
            toast.success(await work())
        } catch (error) {
            toast.error(getErrorMessage(error))
        } finally {
            setBusy(false)
        }
    }

    const saveSetting = (next: GoldDiggingSetting) =>
        run(async () => {
            await gameConfigService.upsert("tuning", {
                key: GOLD_DIGGING_KEY,
                value: next,
                description: "Thời gian mở Đào Kim Ma Lực, sửa ở mục Sự kiện & hệ số",
                category: "events",
            })
            setSetting(next)
            return next.enabled ? "Đã lưu thời gian mở" : "Đã đóng Đào Kim Ma Lực"
        })

    const saveGood = (good: GoldDiggingGood) =>
        run(async () => {
            const { message } = await call({
                method: "PUT",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(good),
            })
            await loadGoods()
            return message
        })

    const sold = goods?.filter(isSold).length ?? 0
    const problem = checkSetting({ ...setting, enabled: true }, sold)

    return (
        <Card>
            <CardHeader>
                <CardTitle>Đào Kim Ma Lực</CardTitle>
                <CardDescription>
                    Mỗi người chơi có kệ 4 món trả bằng vàng. Giờ Việt Nam, có
                    hiệu lực ngay. Món có giá 0 hoặc đang tắt thì không ra kệ.
                    Hiện có {sold} món đang bán.
                </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
                <div className="flex flex-wrap items-center gap-3">
                    <Switch
                        checked={setting.enabled}
                        disabled={busy || (!setting.enabled && problem !== null)}
                        aria-label="Mở Đào Kim Ma Lực"
                        onCheckedChange={enabled =>
                            void saveSetting({ ...setting, enabled })
                        }
                    />
                    <Input
                        type="datetime-local"
                        className="w-56"
                        aria-label="Giờ mở"
                        value={setting.start}
                        onChange={event =>
                            setSetting({ ...setting, start: event.target.value })
                        }
                    />
                    <span className="text-sm">đến</span>
                    <Input
                        type="datetime-local"
                        className="w-56"
                        aria-label="Giờ đóng"
                        value={setting.end}
                        onChange={event =>
                            setSetting({ ...setting, end: event.target.value })
                        }
                    />
                    <Button
                        size="sm"
                        disabled={busy || checkSetting(setting, sold) !== null}
                        onClick={() => void saveSetting(setting)}
                    >
                        Lưu thời gian
                    </Button>
                    {problem ? (
                        <p className="text-sm text-destructive">{problem}</p>
                    ) : null}
                </div>
                <form
                    className="flex flex-wrap items-center gap-2"
                    onSubmit={event => {
                        event.preventDefault()
                        void saveGood({
                            itemId: Number(newItem),
                            name: newItemLabel,
                            amount: 1,
                            price: 0,
                            weight: 1,
                            enabled: true,
                        }).then(() => {
                            setNewItem("")
                            setNewItemLabel("")
                        })
                    }}
                >
                    <div className="w-72">
                        <ItemPicker
                            tables={GOLD_DIGGING_TABLES}
                            layout="popover"
                            placeholder="Chọn vật phẩm (bảng 29)..."
                            value={
                                /^\d+$/.test(newItem)
                                    ? {
                                          itemId: Number(newItem),
                                          templateTableId: 29,
                                      }
                                    : null
                            }
                            selectedLabel={
                                /^\d+$/.test(newItem)
                                    ? `#${newItem} — ${newItemLabel || "Vật phẩm"}`
                                    : undefined
                            }
                            onSelect={row => {
                                setNewItem(String(row.itemId))
                                setNewItemLabel(row.name)
                            }}
                        />
                    </div>
                    <Button
                        type="submit"
                        size="sm"
                        variant="outline"
                        disabled={
                            busy ||
                            !/^\d+$/.test(newItem) ||
                            goods?.some(good => good.itemId === Number(newItem))
                        }
                    >
                        <Plus className="mr-1 h-4 w-4" />
                        Thêm món
                    </Button>
                </form>
                {goods === null ? (
                    <p className="text-sm text-muted-foreground">Đang tải…</p>
                ) : (
                    <div className="max-h-[32rem] overflow-auto">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Bán</TableHead>
                                    <TableHead>Vật phẩm</TableHead>
                                    <TableHead>Số lượng</TableHead>
                                    <TableHead>Giá (vàng)</TableHead>
                                    <TableHead>Tỉ trọng</TableHead>
                                    <TableHead>Tỉ lệ ra</TableHead>
                                    <TableHead />
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {goods.map(good => (
                                    <GoodRow
                                        key={JSON.stringify(good)}
                                        saved={good}
                                        chance={chanceOf(good, goods)}
                                        busy={busy}
                                        onSave={saveGood}
                                    />
                                ))}
                            </TableBody>
                        </Table>
                    </div>
                )}
            </CardContent>
        </Card>
    )
}

type GoodRowProps = {
    saved: GoldDiggingGood
    chance: number
    busy: boolean
    onSave: (good: GoldDiggingGood) => Promise<void>
}

function GoodRow({ saved, chance, busy, onSave }: GoodRowProps) {
    const [draft, setDraft] = useState({
        amount: String(saved.amount),
        price: String(saved.price),
        weight: String(saved.weight),
    })
    const next = {
        ...saved,
        amount: Number(draft.amount),
        price: draft.price === "" ? Number.NaN : Number(draft.price),
        weight: Number(draft.weight),
    }
    const changed = (["amount", "price", "weight"] as const).some(
        field => next[field] !== saved[field]
    )
    const problem = checkGood(next)

    const field = (name: "amount" | "price" | "weight", label: string) => (
        <Input
            className="h-8 w-24"
            inputMode="decimal"
            aria-label={`${label} ${saved.name}`}
            value={draft[name]}
            onChange={event => setDraft({ ...draft, [name]: event.target.value })}
        />
    )

    return (
        <TableRow>
            <TableCell>
                <Switch
                    checked={saved.enabled}
                    disabled={busy}
                    aria-label={`Bán ${saved.name}`}
                    onCheckedChange={enabled => void onSave({ ...saved, enabled })}
                />
            </TableCell>
            <TableCell>
                {saved.name}
                <span className="ml-1 text-xs text-muted-foreground">
                    #{saved.itemId}
                </span>
            </TableCell>
            <TableCell>{field("amount", "Số lượng")}</TableCell>
            <TableCell>{field("price", "Giá")}</TableCell>
            <TableCell>{field("weight", "Tỉ trọng")}</TableCell>
            <TableCell>{chance > 0 ? `${chance.toFixed(2)}%` : "Không bán"}</TableCell>
            <TableCell>
                {changed ? (
                    <Button
                        size="sm"
                        disabled={busy || problem !== null}
                        title={problem ?? undefined}
                        onClick={() => void onSave(next)}
                    >
                        Lưu
                    </Button>
                ) : null}
            </TableCell>
        </TableRow>
    )
}
