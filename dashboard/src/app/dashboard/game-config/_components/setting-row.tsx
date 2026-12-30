"use client"

import { useState } from "react"
import { Plus, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import {
    type RepeatNotice,
    type SettingDef,
    type SettingValue,
    checkSetting,
    newNotice,
} from "@/lib/server-settings"
import { getErrorMessage } from "@/services/api"
import { gameConfigService } from "@/services/game-config.service"

type SettingRowProps = {
    def: SettingDef
    saved: SettingValue
    onSaved: (value: SettingValue) => void
}

export function SettingRow({ def, saved, onSaved }: SettingRowProps) {
    const [draft, setDraft] = useState<SettingValue>(saved)
    const [busy, setBusy] = useState(false)
    const id = `setting-${def.key}`
    const changed = JSON.stringify(draft) !== JSON.stringify(saved)
    const problem = changed ? checkSetting(def, draft) : null

    const save = async (value: SettingValue) => {
        setBusy(true)
        try {
            await gameConfigService.upsert(def.group, {
                key: def.key,
                value,
                description: def.help.slice(0, 200),
                category: def.category,
            })
            onSaved(value)
            setDraft(value)
            toast.success(
                def.restart
                    ? `Đã lưu "${def.label}". Có hiệu lực sau khi khởi động lại máy chủ.`
                    : `Đã lưu "${def.label}"`
            )
        } catch (error) {
            setDraft(saved)
            toast.error(getErrorMessage(error))
        } finally {
            setBusy(false)
        }
    }

    return (
        <div className="grid gap-3 py-4 md:grid-cols-[1fr_minmax(16rem,24rem)]">
            <div>
                <Label htmlFor={id} className="flex flex-wrap items-center gap-2">
                    {def.label}
                    {def.restart ? (
                        <Badge variant="outline">Cần khởi động lại</Badge>
                    ) : null}
                </Label>
                <p className="mt-1 text-sm text-muted-foreground">{def.help}</p>
            </div>
            <div className="space-y-2">
                {def.kind === "switch" ? (
                    <Switch
                        id={id}
                        checked={draft === true}
                        disabled={busy}
                        onCheckedChange={next => {
                            setDraft(next)
                            void save(next)
                        }}
                    />
                ) : def.kind === "notices" ? (
                    <NoticeList
                        value={draft as RepeatNotice[]}
                        onChange={setDraft}
                    />
                ) : (
                    <div className="flex items-center gap-2">
                        <Input
                            id={id}
                            type={def.kind}
                            value={
                                Number.isNaN(draft) ? "" : String(draft)
                            }
                            min={def.kind === "number" ? def.min : undefined}
                            max={def.kind === "number" ? def.max : undefined}
                            maxLength={
                                def.kind === "text" ? def.maxLength : undefined
                            }
                            onChange={event =>
                                setDraft(
                                    def.kind === "number"
                                        ? event.target.valueAsNumber
                                        : event.target.value
                                )
                            }
                        />
                        {def.kind === "number" ? (
                            <span className="shrink-0 text-sm text-muted-foreground">
                                {def.unit}
                            </span>
                        ) : null}
                    </div>
                )}
                {problem ? (
                    <p className="text-sm text-destructive">{problem}</p>
                ) : null}
                {def.kind !== "switch" && changed ? (
                    <div className="flex gap-2">
                        <Button
                            size="sm"
                            disabled={busy || problem !== null}
                            onClick={() => void save(draft)}
                        >
                            Lưu
                        </Button>
                        <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => setDraft(saved)}
                        >
                            Bỏ thay đổi
                        </Button>
                    </div>
                ) : null}
                {def.kind === "number" ? (
                    <p className="text-xs text-muted-foreground">
                        Mặc định: {def.fallback} {def.unit}
                    </p>
                ) : null}
            </div>
        </div>
    )
}

function NoticeList({
    value,
    onChange,
}: {
    value: RepeatNotice[]
    onChange: (next: RepeatNotice[]) => void
}) {
    const update = (index: number, notice: RepeatNotice) =>
        onChange(value.map((old, i) => (i === index ? notice : old)))

    return (
        <div className="space-y-2">
            {value.map((notice, index) => (
                <div key={index} className="flex items-center gap-2">
                    <Input
                        aria-label={`Nội dung thông báo ${index + 1}`}
                        value={notice.info}
                        maxLength={200}
                        onChange={event =>
                            update(
                                index,
                                newNotice(event.target.value, notice.t, notice.end)
                            )
                        }
                    />
                    <Input
                        aria-label={`Số giây giữa hai lần của thông báo ${index + 1}`}
                        type="number"
                        min={10}
                        className="w-24 shrink-0"
                        value={Number.isNaN(notice.t) ? "" : notice.t}
                        onChange={event =>
                            update(
                                index,
                                newNotice(
                                    notice.info,
                                    event.target.valueAsNumber,
                                    notice.end
                                )
                            )
                        }
                    />
                    <span className="text-sm text-muted-foreground">giây</span>
                    <Button
                        variant="ghost"
                        size="icon"
                        aria-label={`Xoá thông báo ${index + 1}`}
                        onClick={() =>
                            onChange(value.filter((_, i) => i !== index))
                        }
                    >
                        <Trash2 className="h-4 w-4" />
                    </Button>
                </div>
            ))}
            <Button
                variant="outline"
                size="sm"
                onClick={() => onChange([...value, newNotice("", 300)])}
            >
                <Plus className="mr-1 h-4 w-4" />
                Thêm thông báo
            </Button>
        </div>
    )
}
