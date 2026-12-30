type Entry = { count: number; resetAt: number }

const MAX_TRACKED_KEYS = 10_000

export class AttemptLimiter {
    private readonly entries = new Map<string, Entry>()
    private readonly limit: number
    private readonly windowMs: number
    private readonly now: () => number

    constructor(
        limit: number,
        windowMs: number,
        now: () => number = Date.now
    ) {
        this.limit = limit
        this.windowMs = windowMs
        this.now = now
    }

    isBlocked(key: string): boolean {
        const entry = this.entries.get(key)
        if (!entry) {
            return false
        }
        if (entry.resetAt <= this.now()) {
            this.entries.delete(key)
            return false
        }
        return entry.count >= this.limit
    }

    record(key: string): void {
        const now = this.now()
        const entry = this.entries.get(key)
        if (entry && entry.resetAt > now) {
            entry.count += 1
            return
        }
        if (this.entries.size >= MAX_TRACKED_KEYS) {
            this.prune(now)
        }
        this.entries.set(key, { count: 1, resetAt: now + this.windowMs })
    }

    clear(key: string): void {
        this.entries.delete(key)
    }

    private prune(now: number): void {
        for (const [key, entry] of this.entries) {
            if (entry.resetAt <= now) {
                this.entries.delete(key)
            }
        }
        while (this.entries.size >= MAX_TRACKED_KEYS) {
            const oldest = this.entries.keys().next().value
            if (oldest === undefined) {
                return
            }
            this.entries.delete(oldest)
        }
    }
}

const FIFTEEN_MINUTES = 15 * 60 * 1000

export const adminLoginLimiter = new AttemptLimiter(10, FIFTEEN_MINUTES)
export const changePasswordLimiter = new AttemptLimiter(5, FIFTEEN_MINUTES)
