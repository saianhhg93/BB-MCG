"use client"

import { useCallback, useEffect, useState } from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import {
    FEATURE_SECTIONS,
    OPERATION_SECTIONS,
    type SettingSection,
    type SettingValue,
} from "@/lib/server-settings"
import { getErrorMessage } from "@/services/api"
import {
    type GameConfigGroup,
    gameConfigService,
} from "@/services/game-config.service"

import { RatesTab } from "../game-editor/_tabs/rates-tab"
import { SettingRow } from "./_components/setting-row"

const GROUPS: GameConfigGroup[] = ["server", "tuning", "gm"]

export default function GameConfigPage() {
    const [values, setValues] = useState<Record<string, SettingValue> | null>(null)
    const [failed, setFailed] = useState<string | null>(null)

    const load = useCallback(async () => {
        setFailed(null)
        try {
            const lists = await Promise.all(
                GROUPS.map(group => gameConfigService.list(group))
            )
            setValues(
                Object.fromEntries(
                    lists
                        .flat()
                        .map(entry => [entry.key, entry.value as SettingValue])
                )
            )
        } catch (error) {
            setFailed(getErrorMessage(error))
            toast.error(getErrorMessage(error))
        }
    }, [])

    useEffect(() => {
        void load()
    }, [load])

    const renderSections = (sections: SettingSection[]) => {
        if (failed) {
            return (
                <div className="space-y-3 text-sm">
                    <p>Không tải được cấu hình: {failed}</p>
                    <Button variant="outline" onClick={() => void load()}>
                        Thử lại
                    </Button>
                </div>
            )
        }
        if (!values) {
            return <p className="text-sm text-muted-foreground">Đang tải…</p>
        }
        return sections.map(section => (
            <Card key={section.title}>
                <CardHeader>
                    <CardTitle>{section.title}</CardTitle>
                </CardHeader>
                <CardContent className="divide-y">
                    {section.settings.map(def => (
                        <SettingRow
                            key={def.key}
                            def={def}
                            saved={values[def.key] ?? def.fallback}
                            onSaved={value =>
                                setValues(current => ({
                                    ...current,
                                    [def.key]: value,
                                }))
                            }
                        />
                    ))}
                </CardContent>
            </Card>
        ))
    }

    return (
        <Tabs defaultValue="operation" className="space-y-4">
            <TabsList>
                <TabsTrigger value="operation">Vận hành</TabsTrigger>
                <TabsTrigger value="features">Tính năng & bảo mật</TabsTrigger>
                <TabsTrigger value="rates">Tỉ lệ & hệ số</TabsTrigger>
            </TabsList>
            <TabsContent value="operation" className="space-y-4">
                {renderSections(OPERATION_SECTIONS)}
            </TabsContent>
            <TabsContent value="features" className="space-y-4">
                {renderSections(FEATURE_SECTIONS)}
            </TabsContent>
            <TabsContent value="rates">
                <RatesTab />
            </TabsContent>
        </Tabs>
    )
}
