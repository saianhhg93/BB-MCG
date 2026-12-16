"use client"

import { useEffect, useRef, useState } from "react"
import { Sparkles } from "lucide-react"

declare global {
    interface Window {
        RufflePlayer?: {
            newest: () => {
                createPlayer: () => HTMLElement & {
                    load: (opts: {
                        url: string
                        autoplay?: string
                        backgroundColor?: string
                        letterbox?: string
                        contextMenu?: string
                    }) => Promise<void>
                }
            }
            config?: Record<string, unknown>
        }
    }
}

let ruffleScriptPromise: Promise<void> | null = null

function ensureRuffleLoaded(): Promise<void> {
    if (typeof window === "undefined") return Promise.resolve()
    if (window.RufflePlayer) return Promise.resolve()
    if (ruffleScriptPromise) return ruffleScriptPromise

    ruffleScriptPromise = new Promise((resolve, reject) => {
        window.RufflePlayer = window.RufflePlayer || ({} as never)
        window.RufflePlayer.config = {
            publicPath: "/ruffle/",
            autoplay: "on",
            unmuteOverlay: "hidden",
            contextMenu: "off",
            splashScreen: false,
        }
        const script = document.createElement("script")
        script.src = "/ruffle/ruffle.js"
        script.async = true
        script.onload = () => resolve()
        script.onerror = () => reject(new Error("Không thể tải Ruffle SWF"))
        document.head.appendChild(script)
    })

    return ruffleScriptPromise
}

type SwfPreviewProps = {
    swfUrl: string | null
    width?: number
    height?: number
    emptyLabel?: string
}

export function SwfPreview({
    swfUrl,
    width = 180,
    height = 180,
    emptyLabel = "Chưa có hiệu ứng SWF",
}: SwfPreviewProps) {
    const containerRef = useRef<HTMLDivElement | null>(null)
    const [status, setStatus] = useState<"idle" | "loading" | "ready" | "error">(
        "idle"
    )

    useEffect(() => {
        if (!swfUrl) {
            setStatus("idle")
            return
        }

        const container = containerRef.current
        let cancelled = false
        setStatus("loading")

        ensureRuffleLoaded()
            .then(async () => {
                if (cancelled || !container || !window.RufflePlayer) {
                    return
                }
                const ruffle = window.RufflePlayer.newest()
                const player = ruffle.createPlayer()
                player.style.width = `${width}px`
                player.style.height = `${height}px`
                player.style.display = "block"

                container.innerHTML = ""
                container.appendChild(player)

                await player.load({
                    url: swfUrl,
                    autoplay: "on",
                    backgroundColor: "#090d16",
                    letterbox: "on",
                    contextMenu: "off",
                })
                if (!cancelled) setStatus("ready")
            })
            .catch(() => {
                if (!cancelled) setStatus("error")
            })

        return () => {
            cancelled = true
            if (container) {
                container.innerHTML = ""
            }
        }
    }, [swfUrl, width, height])

    return (
        <div
            style={{ width, height }}
            className="relative flex shrink-0 items-center justify-center overflow-hidden rounded-lg border bg-[#090d16] text-xs text-slate-400"
        >
            <div ref={containerRef} className="h-full w-full" />
            {!swfUrl || status === "idle" ? (
                <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center gap-1 p-2 text-center">
                    <Sparkles className="h-5 w-5 opacity-40" />
                    <span className="text-[11px]">{emptyLabel}</span>
                </div>
            ) : status === "loading" ? (
                <div className="pointer-events-none absolute inset-0 flex items-center justify-center bg-[#090d16]/70 text-[11px]">
                    Đang chạy SWF...
                </div>
            ) : status === "error" ? (
                <div className="pointer-events-none absolute inset-0 flex items-center justify-center p-2 text-center text-[11px] text-amber-400">
                    Không thể phát SWF này
                </div>
            ) : null}
        </div>
    )
}
