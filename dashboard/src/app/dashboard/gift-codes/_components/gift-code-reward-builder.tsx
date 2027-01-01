"use client"

import * as React from "react"
import { PackageSearch, Plus, Trash2 } from "lucide-react"
import Image from "next/image"
import { ItemPicker } from "@/components/items/item-picker"
import { Badge } from "@/components/ui/badge"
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
import {
    Select,
    SelectContent,
    SelectGroup,
    SelectItem,
    SelectLabel,
    SelectTrigger,
    SelectValue,
} from "@/components/ui/select"
import {
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from "@/components/ui/tooltip"
import type { ItemBrowserRow } from "@/services/item.service"
import {
    GIFT_CODE_REWARD_OPTIONS,
    NUMERIC_GIFT_CODE_REWARD_OPTIONS,
    type GiftCodeRewardDraft,
    type GiftCodeRewardType,
    getRewardOption,
    isNumericRewardType,
    summarizeRewardDraft,
} from "../_lib/rewards"

type GiftCodeRewardBuilderProps = {
    rewards: GiftCodeRewardDraft[]
    disabled: boolean
    onAddReward: (type: GiftCodeRewardType) => void
    onRewardChange: (
        rewardId: string,
        patch: Partial<GiftCodeRewardDraft>
    ) => void
    onRewardTypeChange: (rewardId: string, type: GiftCodeRewardType) => void
    onRemoveReward: (rewardId: string) => void
}

const GIFT_CODE_TABLES: ReadonlyArray<19 | 29> = [19, 29]

export function GiftCodeRewardBuilder({
    rewards,
    disabled,
    onAddReward,
    onRewardChange,
    onRewardTypeChange,
    onRemoveReward,
}: GiftCodeRewardBuilderProps) {
    const applySelectedItem = React.useCallback(
        (rewardId: string, item: ItemBrowserRow) => {
            onRewardChange(rewardId, {
                itemId: String(item.itemId),
                templateTableId: item.templateTableId,
                itemName: item.name || `Item #${item.itemId}`,
                itemIconPath: item.iconDataUrl || item.iconPath || "",
                itemSearch: item.name || String(item.itemId),
            })
        },
        [onRewardChange]
    )

    return (
        <Card>
            <CardHeader className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
                <div className="flex flex-col gap-1.5">
                    <CardTitle>Rewards</CardTitle>
                    <CardDescription>
                        Configure each reward using the form. Numeric rewards
                        require an amount, while items have a separate form.
                    </CardDescription>
                </div>

                <div className="flex flex-wrap gap-2">
                    <Button
                        type="button"
                        variant="outline"
                        onClick={() => onAddReward("gold")}
                        disabled={disabled}
                    >
                        <Plus data-icon="inline-start" />
                        Add numeric reward
                    </Button>
                    <Button
                        type="button"
                        variant="outline"
                        onClick={() => onAddReward("item")}
                        disabled={disabled}
                    >
                        <PackageSearch data-icon="inline-start" />
                        Add item
                    </Button>
                </div>
            </CardHeader>

            <CardContent className="flex flex-col gap-4">
                {rewards.length === 0 ? (
                    <div className="rounded-lg border border-dashed px-4 py-8 text-center text-sm text-muted-foreground">
                        No rewards yet. You can add numeric rewards or items
                        above.
                    </div>
                ) : null}

                {rewards.map((reward, index) => {
                    const selectedType = getRewardOption(reward.type)
                    const numericSelectedType = isNumericRewardType(reward.type)
                        ? NUMERIC_GIFT_CODE_REWARD_OPTIONS.find(
                              option => option.value === reward.type
                          )
                        : undefined

                    return (
                        <Card key={reward.id} className="border-dashed">
                            <CardHeader className="gap-3 pb-4">
                                <div className="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
                                    <div className="flex flex-col gap-2">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <Badge variant="secondary">
                                                Reward {index + 1}
                                            </Badge>
                                            <Badge variant="outline">
                                                {selectedType?.label ||
                                                    reward.type}
                                            </Badge>
                                            {reward.meta &&
                                            Object.keys(reward.meta).length >
                                                0 ? (
                                                <Badge variant="outline">
                                                    Has meta
                                                </Badge>
                                            ) : null}
                                        </div>
                                        <CardDescription>
                                            {summarizeRewardDraft(reward)}
                                        </CardDescription>
                                    </div>

                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="sm"
                                        onClick={() =>
                                            onRemoveReward(reward.id)
                                        }
                                        disabled={
                                            disabled || rewards.length <= 1
                                        }
                                    >
                                        <Trash2 data-icon="inline-start" />
                                        Remove reward
                                    </Button>
                                </div>
                            </CardHeader>

                            <CardContent className="flex flex-col gap-4">
                                <div className="grid gap-4 md:grid-cols-2">
                                    <div className="flex flex-col gap-2">
                                        <Label>Reward type</Label>
                                        <Select
                                            value={reward.type}
                                            onValueChange={value =>
                                                onRewardTypeChange(
                                                    reward.id,
                                                    value as GiftCodeRewardType
                                                )
                                            }
                                            disabled={disabled}
                                        >
                                            <SelectTrigger>
                                                <SelectValue placeholder="Select reward type" />
                                            </SelectTrigger>
                                            <SelectContent>
                                                <SelectGroup>
                                                    <SelectLabel>
                                                        Numeric rewards
                                                    </SelectLabel>
                                                    {NUMERIC_GIFT_CODE_REWARD_OPTIONS.map(
                                                        option => (
                                                            <SelectItem
                                                                key={
                                                                    option.value
                                                                }
                                                                value={
                                                                    option.value
                                                                }
                                                            >
                                                                {option.label}
                                                            </SelectItem>
                                                        )
                                                    )}
                                                </SelectGroup>
                                                <SelectGroup>
                                                    <SelectLabel>
                                                        Special rewards
                                                    </SelectLabel>
                                                    {GIFT_CODE_REWARD_OPTIONS.filter(
                                                        option =>
                                                            !isNumericRewardType(
                                                                option.value
                                                            )
                                                    ).map(option => (
                                                        <SelectItem
                                                            key={option.value}
                                                            value={option.value}
                                                        >
                                                            {option.label}
                                                        </SelectItem>
                                                    ))}
                                                </SelectGroup>
                                            </SelectContent>
                                        </Select>
                                    </div>
                                    {isNumericRewardType(reward.type) ? (
                                        <div className="flex flex-col gap-2">
                                            <Label>
                                                {numericSelectedType?.amountLabel ||
                                                    "Amount"}
                                            </Label>
                                            <Input
                                                type="number"
                                                min={0}
                                                value={reward.amount}
                                                onChange={event =>
                                                    onRewardChange(reward.id, {
                                                        amount: event.target
                                                            .value,
                                                    })
                                                }
                                                disabled={disabled}
                                            />
                                        </div>
                                    ) : null}
                                </div>

                                {reward.type === "item" ? (
                                    <div className="flex flex-col gap-4">
                                        <div className="flex flex-col gap-2">
                                            <Label>Chọn vật phẩm / trang bị</Label>
                                            <ItemPicker
                                                tables={GIFT_CODE_TABLES}
                                                layout="popover"
                                                disabled={disabled}
                                                value={
                                                    Number(reward.itemId) > 0
                                                        ? {
                                                              itemId: Number(reward.itemId),
                                                              templateTableId:
                                                                  reward.templateTableId,
                                                          }
                                                        : null
                                                }
                                                selectedLabel={
                                                    reward.itemId
                                                        ? `#${reward.itemId} — ${reward.itemName || "Vật phẩm"}${reward.templateTableId ? ` (${reward.templateTableId === 19 ? "Trang bị" : "Vật phẩm"})` : ""}`
                                                        : undefined
                                                }
                                                onSelect={item =>
                                                    applySelectedItem(
                                                        reward.id,
                                                        item
                                                    )
                                                }
                                            />
                                        </div>

                                        <div className="grid gap-4 md:grid-cols-[minmax(0,1fr)_160px]">
                                            <div className="flex flex-col gap-2">
                                                <Label>Item ID</Label>
                                                <Input
                                                    type="number"
                                                    min={1}
                                                    value={reward.itemId}
                                                    onChange={event =>
                                                        onRewardChange(
                                                            reward.id,
                                                            {
                                                                itemId: event
                                                                    .target
                                                                    .value,
                                                            }
                                                        )
                                                    }
                                                    disabled={disabled}
                                                />
                                            </div>
                                            <div className="flex flex-col gap-2">
                                                <Label>Quantity</Label>
                                                <Input
                                                    type="number"
                                                    min={1}
                                                    value={reward.count}
                                                    onChange={event =>
                                                        onRewardChange(
                                                            reward.id,
                                                            {
                                                                count: event
                                                                    .target
                                                                    .value,
                                                            }
                                                        )
                                                    }
                                                    disabled={disabled}
                                                />
                                            </div>
                                        </div>

                                        <div className="rounded-lg border bg-muted/30 px-4 py-3">
                                            <div className="flex items-start gap-3">
                                                {reward.itemIconPath ? (
                                                    <Image
                                                        src={
                                                            reward.itemIconPath
                                                        }
                                                        alt={
                                                            reward.itemName ||
                                                            `Item ${reward.itemId}`
                                                        }
                                                        width={48}
                                                        height={48}
                                                        unoptimized
                                                        className="size-12 rounded-md border object-contain bg-background"
                                                    />
                                                ) : (
                                                    <div className="flex size-12 items-center justify-center rounded-md border bg-background text-muted-foreground">
                                                        <PackageSearch className="h-5 w-5" />
                                                    </div>
                                                )}
                                                <div className="min-w-0 flex-1">
                                                    <div className="flex flex-wrap items-center gap-2">
                                                        <span className="font-medium">
                                                            Selected item
                                                        </span>
                                                        {reward.itemId ? (
                                                            <Badge variant="outline">
                                                                #{reward.itemId}
                                                            </Badge>
                                                        ) : null}
                                                        {reward.templateTableId ? (
                                                            <Badge variant="secondary">
                                                                {reward.templateTableId ===
                                                                19
                                                                    ? "Trang bị"
                                                                    : "Vật phẩm"}
                                                            </Badge>
                                                        ) : null}
                                                    </div>
                                                    <Tooltip>
                                                        <TooltipTrigger asChild>
                                                            <p className="mt-1 truncate text-sm text-muted-foreground">
                                                                {reward.itemName ||
                                                                    "No item selected."}
                                                            </p>
                                                        </TooltipTrigger>
                                                        <TooltipContent>
                                                            {reward.itemName ||
                                                                "No item selected."}
                                                        </TooltipContent>
                                                    </Tooltip>
                                                </div>
                                            </div>
                                        </div>
                                    </div>
                                ) : null}
                            </CardContent>
                        </Card>
                    )
                })}
            </CardContent>
        </Card>
    )
}
