/** The "Bảo vệ" button of the bag for the H5 client. It is added from outside with the client's own objects, so nothing in the bundle changes. */
;(() => {
    type Any = any
    const GUARD = 300
    const BIND = 50
    const GEAR = 18
    const BUTTON = "mcgGuardButton"
    const BADGE = "mcgGuard"
    const TOOLS = ["button1", "button2", "button3", "button4", "btnPetTrade", "buttonSort"]
    const page = window as Any
    let bag: Any = null

    const engine = (name: string): Any => page.cc.js.getClassByName(`cc.${name}`)
    const color = (hex: number): Any => new (page.cc.Color ?? engine("Color"))((hex >> 16) & 255, (hex >> 8) & 255, hex & 255, 255)

    function child(parent: Any, name: string, width: number, height: number, x: number, y: number): Any {
        const node = new parent.constructor(name)
        node.layer = parent.layer
        const box = node.addComponent(engine("UITransform"))
        box.setAnchorPoint(0, 1)
        box.setContentSize(width, height)
        parent.addChild(node)
        node.setPosition(x, y, 0)
        return node
    }

    function shield(node: Any, size: number): void {
        const g = node.addComponent(engine("Graphics"))
        const k = size / 32
        const line = (points: number[][]): void => points.forEach(([x, y], i) => (i ? g.lineTo(x * k, -y * k) : g.moveTo(x * k, -y * k)))
        g.lineWidth = 2 * k
        g.strokeColor = color(0x5a3a08)
        g.fillColor = color(0xf2b632)
        line([[16, 2], [28, 6], [27, 18], [16, 30], [5, 18], [4, 6]])
        g.close()
        g.fill()
        g.stroke()
        g.lineWidth = 3 * k
        g.strokeColor = color(0xffffff)
        line([[10, 15], [15, 20], [23, 10]])
        g.stroke()
    }

    function padlock(seat: Any): void {
        const node = child(seat, BADGE, 14, 14, 2, -2)
        const g = node.addComponent(engine("Graphics"))
        g.lineWidth = 2
        g.strokeColor = color(0xffe08a)
        g.roundRect(3, -9, 6, 8, 3)
        g.stroke()
        g.lineWidth = 1
        g.strokeColor = color(0x5a3a08)
        g.fillColor = color(0xf2b632)
        g.rect(1, -13, 10, 7)
        g.fill()
        g.stroke()
    }

    function addButton(world: Any, control: Any): void {
        const ids = control.win.built.ids
        const tools = TOOLS.map((id) => ids.get(id))
        const last = tools[tools.length - 1]
        const from = tools[0].position.x
        const step = (last.position.x - from) / tools.length
        tools.forEach((tool, i) => tool.setPosition(from + i * step, tool.position.y, 0))
        const bind = ids.get("btnPetTrade")
        const button = page.cc.instantiate(bind)
        button.name = BUTTON
        bind.parent.addChild(button)
        button.setPosition(from + tools.length * step, last.position.y, 0)
        const box = button.getComponent(engine("UITransform"))
        for (const part of [button, ...button.children]) {
            const sprite = part.getComponent(engine("Sprite"))
            if (sprite) sprite.enabled = false
        }
        const label = button.getChildByName("toolName")?.getComponent(engine("Label"))
        if (label) label.string = "Bảo vệ"
        shield(child(button, "shield", box.width, box.height, 0, 0), Math.min(box.width, box.height))
        button.on("click", () => {
            world.cursor.set(BIND)
            world.cursor.mode = GUARD
        })
        const act = control.actOnSeat
        control.actOnSeat = function (sid: number, mode: number): void {
            if (mode === GUARD) void toggle(world, sid)
            else act.call(this, sid, mode)
        }
    }

    async function toggle(world: Any, sid: number): Promise<void> {
        const game = world.game
        const row = game.slots.at(sid)
        if (!row || !(row.itemId > 0)) return
        const reply = await game.net.call("changeLock", [row.id])
        if (!reply) return
        game.data.set(GEAR, Number(reply.i), reply.n)
        game.sysMidNoteText(reply.isLock === 1 ? "Đã bảo vệ món này." : "Đã gỡ bảo vệ món này.")
        drawBadges(world)
    }

    function guarded(world: Any, sid: number): boolean {
        const row = world.game.slots.at(sid)
        if (!row || row.type !== GEAR || !(row.itemId > 0)) return false
        const gear = world.game.data.get(GEAR, row.itemId)
        return /["']?isLock["']?\s*:\s*1\b/.test(String(gear?.flag ?? ""))
    }

    function drawBadges(world: Any): void {
        for (const [sid, seat] of bag.seats as Map<number, Any>) {
            const badge = seat.node.getChildByName(BADGE)
            if (!guarded(world, sid)) badge?.destroy()
            else if (!badge) padlock(seat.node)
        }
    }

    function tick(): void {
        const flow = page.__mc?.flow
        if (!flow?.inWorld || !page.cc) return
        const world = page.__mc.screens.current
        const views = world?.vm
        if (!views) return
        const panel = views.created(views.id("PANEL_BAG"))
        if (!panel?.visible || !panel.controller) return
        if (bag !== panel.controller) {
            bag = panel.controller
            addButton(world, bag)
        }
        drawBadges(world)
    }

    setInterval(tick, 500)
})()

/** The panels of Thú Vương Tranh Bá and Đào Kim Ma Lực. Each reply of the server is a whole view, so a panel is built again from every reply. */
;(() => {
    type Any = any
    type Part = { type: string; id: string | null; events: object; styles: object; props: object; children: Part[] }
    const MAIN_BUTTON = "mcgGoldButton"
    const ARENA_BUTTON = "mcgKingButton"
    const YELLOW = 0xffe08a
    const WHITE = 0xffffff
    const GREEN = 0x9cff7a
    const ITEM = 29
    const PET_ROWS = 12
    const GOODS_ROWS = 12
    const page = window as Any
    const views = new Map<string, Any>()
    let parts: Part[] = []
    let taps = new Map<string, () => void>()
    let icons = new Map<string, number>()
    let king: Any = null
    let waitEnds = 0
    let team: Any = null
    let picked = ""
    let petPage = 0
    let gold: Any = null
    let goods: Any[] | null = null
    let goodsPage = 0
    let hint = ""
    let asked = 0

    const world = (): Any => page.__mc.screens.current
    const layer = (name: string): Any => page.cc.director.getScene()?.getChildByPath(`Canvas/world/${name}`)
    const sizeOf = (node: Any): Any => node.components.find((c: Any) => c.contentSize).contentSize

    function part(type: string, props: object, styles: object = {}, id: string | null = null): string {
        const name = id ?? `${type}${parts.length}`
        parts.push({ type, id: name, events: {}, styles, props, children: [] })
        return name
    }

    const box = (x: number, y: number, width: number, height: number): string => part("Canvas", { x, y, width, height, styleName: "CanvasBorder" })
    const text = (x: number, y: number, width: number, words: string, color = WHITE, id: string | null = null): string =>
        part("Label", { x, y, width, text: words }, { color }, id)
    const item = (x: number, y: number, id: number): Map<string, number> => icons.set(part("Canvas", { x, y, width: 42, height: 42, styleName: "CanvasBorder" }), id)

    function press(x: number, y: number, width: number, label: string, action: () => void): void {
        taps.set(part("BasicGlowButton", { x, y, width, label, styleName: "BtnStdRed" }), action)
    }

    function build(name: string, width: number, height: number, target: Any, at: object, base: string, children: object[], title = ""): Any {
        const root = { type: base, id: null, events: {}, styles: {}, props: { width, height }, children }
        const style = base === "DragableCanvas" ? { styleName: "StandardContent" } : {}
        const bindings = title ? [{ target: "title", prop: "text", expr: JSON.stringify(title) }] : []
        page.__mc.ui.data.layouts[name] = { class: name, path: "", base, ctor: { width, height, ...style }, root, bindings }
        const size = sizeOf(target)
        const view = page.__mc.ui.build(name, { at: { pw: size.width, ph: size.height, props: at, styles: {} } })
        view.root.name = name
        target.addChild(view.root)
        return view
    }

    function open(name: string, title: string, width: number, height: number, draw: () => void): void {
        const old = views.get(name)
        parts = []
        taps = new Map()
        icons = new Map()
        part("BasicTitleCanvas", {}, {}, "title")
        draw()
        const target = layer("PanelLayer")
        const view = build(name, width, height, target, { x: 290, y: 90 }, "DragableCanvas", parts, title)
        if (old?.root.isValid) {
            view.root.setPosition(old.root.position)
            old.root.destroy()
        }
        views.set(name, view)
        for (const [id, action] of taps) view.ids.get(id).on("click", action)
        for (const [id, goodsId] of icons) drawIcon(view.ids.get(id), goodsId)
        view.composites.get("title").get("btnClose").getChildByName("tapClose").on("click", () => {
            close(name)
            if (name === "mcgKingTeam") drawKing()
        })
    }

    function drawIcon(node: Any, id: number): void {
        const row = world().game.data.templates.get(ITEM, id)
        if (!row) return
        const tip = world().tip
        tip.icon(node, "icon", row.iconCode, tip.ticket, row.colorCode)
        node.on("touch-end", () => {
            hint = `${row.name}: ${row.description}`
            drawGold()
        })
    }

    function close(name: string): void {
        views.get(name)?.root.destroy()
        views.delete(name)
    }

    async function ask(method: string, ...args: Any[]): Promise<Any> {
        try {
            return await world().game.net.call(method, args)
        } catch {
            return null
        }
    }

    const clock = (seconds: number): string => `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`
    const waiting = (): number => Math.max(Math.ceil((waitEnds - Date.now()) / 1000), 0)

    async function kingCall(method: string, ...args: Any[]): Promise<Any> {
        const view = await ask(method, ...args)
        if (!view) return null
        takeKing(view)
        drawKing()
        return view
    }

    function takeKing(view: Any): void {
        king = { rows: [], log: [], note: "", time: "", pnt: 0, ...view }
        waitEnds = Date.now() + Number(view.wait ?? 0) * 1000
    }

    async function fight(cid: string): Promise<void> {
        const view = await kingCall("petArenaKingFight", cid)
        if (view?.bid) replay(view.bid)
    }

    function replay(bid: string): void {
        close("mcgKing")
        void ask("replayPetFight", bid)
    }

    function drawKing(): void {
        open("mcgKing", "Thú Vương Tranh Bá", 700, 440, () => {
            box(20, 39, 272, 190)
            box(20, 232, 272, 196)
            box(300, 39, 380, 389)
            text(30, 48, 250, king.rank > 0 ? `Hạng hiện tại: ${king.rank}` : "Chưa có hạng", YELLOW)
            king.time.split(", ").forEach((line: string, i: number) => text(30, 178 + i * 22, 255, line))
            if (king.paid && king.state === 1) {
                text(30, 74, 130, `Lượt hôm nay: ${king.today}/${king.max}`)
                press(165, 72, 118, `Thêm (${king.turnPrice} vàng)`, () => void kingCall("addPetFightNumKing", king.max))
                text(30, 100, 130, `Chờ: ${clock(waiting())}`, WHITE, "wait")
                if (waiting() > 0) press(165, 98, 118, `Bỏ chờ (${Math.ceil(waiting() / 30)} vàng)`, () => void kingCall("clearKingArenaCD"))
                text(30, 126, 250, `Chuỗi thắng: ${king.streak ?? 0}`)
            }
            text(30, 152, 250, `Điểm đấu pet: ${king.pnt}`)
            king.log.slice(0, 7).forEach((row: Any, i: number) => {
                text(28, 242 + i * 26, 205, row.text)
                press(235, 240 + i * 26, 50, "Xem", () => replay(row.bid))
            })
            if (king.state === 1 && !king.paid) press(320, 52, 190, `Mua vé (${king.ticketPrice} kim phiếu)`, () => void kingCall("payKingTicket"))
            if (king.state === 1 && king.paid) press(320, 52, 120, "Xếp đội hình", () => void openTeam())
            if (king.state === 2 && king.award > 0) {
                text(320, 54, 200, `Thưởng hạng: ${king.award} điểm`, YELLOW)
                if (!king.claimed) press(540, 52, 110, "Nhận thưởng", () => void kingCall("getPetRankAwardKing"))
            }
            text(312, 82, 358, king.note, GREEN)
            text(315, 106, 40, "Hạng", YELLOW)
            text(360, 106, 160, "Người chơi", YELLOW)
            text(530, 106, 60, "Tỉ lệ thắng", YELLOW)
            king.rows.forEach((row: Any, i: number) => {
                const y = 130 + i * 26
                const color = row.me ? GREEN : WHITE
                text(315, y, 40, String(row.rank), color)
                text(360, y, 170, row.name, color)
                text(530, y, 60, row.rate, color)
                if (king.state === 1 && king.placed && !row.me) press(605, y - 2, 60, "Đấu", () => void fight(row.cid))
            })
        })
    }

    async function openTeam(): Promise<void> {
        const conf = await ask("getPetArenaKingConf")
        if (!conf?.pets) return
        team = conf
        team.seats = { ...conf.seats }
        picked = ""
        petPage = 0
        close("mcgKing")
        drawTeam("")
    }

    const petOf = (id: string): Any => team.pets.find((pet: Any) => pet.id === id)

    function seat(index: string): void {
        if (!picked) delete team.seats[index]
        else {
            const kind = petOf(picked)?.kind
            for (const key of Object.keys(team.seats)) {
                if (key === index || petOf(team.seats[key])?.kind === kind) delete team.seats[key]
            }
            if (Object.keys(team.seats).length >= team.limit) return drawTeam(`Chỉ xếp được tối đa ${team.limit} pet.`)
            team.seats[index] = picked
            picked = ""
        }
        drawTeam("")
    }

    async function saveTeam(): Promise<void> {
        const view = await ask("petArenaKingTicket", team.seats)
        if (!view) return
        takeKing(view)
        if (!view.saved) return drawTeam(view.note)
        close("mcgKingTeam")
        drawKing()
    }

    function drawTeam(note: string): void {
        open("mcgKingTeam", "Đội hình Thú Vương", 600, 430, () => {
            box(20, 39, 250, 379)
            box(278, 39, 302, 379)
            const last = Math.max(Math.ceil(team.pets.length / PET_ROWS) - 1, 0)
            const used = new Set(Object.values(team.seats))
            team.pets.slice(petPage * PET_ROWS, (petPage + 1) * PET_ROWS).forEach((pet: Any, i: number) => {
                const y = 48 + i * 27
                text(28, y + 2, 165, `[${pet.level}] ${pet.name} ${pet.grow}`, used.has(pet.id) ? GREEN : WHITE)
                press(200, y, 62, picked === pet.id ? "Đang chọn" : "Chọn", () => {
                    picked = picked === pet.id ? "" : pet.id
                    drawTeam("")
                })
            })
            if (last > 0) {
                press(40, 384, 60, "Trước", () => { petPage = Math.max(petPage - 1, 0); drawTeam("") })
                text(125, 386, 50, `${petPage + 1}/${last + 1}`)
                press(185, 384, 60, "Sau", () => { petPage = Math.min(petPage + 1, last); drawTeam("") })
            }
            text(290, 48, 130, "Hàng sau", YELLOW)
            text(435, 48, 130, "Hàng trước", YELLOW)
            for (let i = 0; i < 10; i++) {
                const id = team.seats[String(i)]
                press(i < 5 ? 288 : 432, 72 + (i % 5) * 40, 138, id ? (petOf(id)?.name ?? "?") : "Trống", () => seat(String(i)))
            }
            text(290, 280, 280, "Chọn pet bên trái rồi bấm vào ô muốn đặt.")
            text(290, 300, 280, "Bấm vào ô đã có pet để bỏ ra.")
            text(290, 326, 280, note, GREEN)
            text(290, 360, 120, `Đã xếp: ${used.size}/${team.limit}`)
            press(430, 356, 138, "Lưu đội hình", () => void saveTeam())
        })
    }

    async function goldCall(method: string, ...args: Any[]): Promise<void> {
        const view = await ask(method, ...args)
        if (!view) return
        gold = view
        hint = ""
        if (gold.open) drawGold()
        else {
            close("mcgGold")
            if (view.note) world().game.sysMidNoteText(view.note)
        }
    }

    async function openGoods(): Promise<void> {
        const reply = await ask("initTreasureTaojinWithList")
        if (!reply?.open) return
        goods = reply.list
        goodsPage = 0
        drawGold()
    }

    function drawGold(): void {
        open("mcgGold", "Đào Kim Ma Lực", 600, 430, () => {
            press(25, 40, 110, "Kệ hàng", () => { goods = null; drawGold() })
            press(140, 40, 130, "Tất cả mặt hàng", () => void openGoods())
            text(290, 43, 290, `Mở đến ${gold.until}`, YELLOW)
            box(20, 68, 560, 350)
            if (goods) drawGoods(goods)
            else drawShelf()
        })
    }

    function drawShelf(): void {
        gold.rows.forEach((row: Any, i: number) => {
            const x = 30 + i * 136
            box(x, 80, 130, 210)
            item(x + 47, 95, row.id)
            text(x + 6, 145, 118, row.name, YELLOW)
            text(x + 6, 168, 118, `Số lượng: ${row.num}`)
            text(x + 6, 190, 118, row.bought ? "Đã mua" : `Giá: ${row.price} vàng`, row.bought ? GREEN : WHITE)
            if (row.bought) return
            press(x + 15, 220, 100, "Mua", () => void goldCall("buyTreasureTaojinItem", i, row.id, row.price))
            press(x + 15, 252, 100, "Đổi (6 vàng)", () => void goldCall("freshCharTreasureTaojinSingle", i))
        })
        const cost = gold.free > 0 ? 0 : 20
        press(60, 310, 210, cost ? "Làm mới cả kệ (20 vàng)" : `Làm mới miễn phí (còn ${gold.free})`, () => void goldCall("freshCharTreasureTaojin", cost))
        if (gold.canBundle) press(320, 310, 210, `Mua cả 4 (${gold.bundle} vàng)`, () => void goldCall("buyTreasureTaojinItemWithDiscount", gold.bundle))
        text(40, 350, 520, hint || gold.note || "Bấm vào hình để xem công dụng.", GREEN)
        text(40, 380, 520, "Mua cả 4 món cùng lúc được giảm 10%. Mua hết kệ sẽ được xếp hàng mới miễn phí.")
    }

    function drawGoods(list: Any[]): void {
        const last = Math.max(Math.ceil(list.length / GOODS_ROWS) - 1, 0)
        text(40, 76, 250, "Vật phẩm", YELLOW)
        text(330, 76, 100, "Giá (vàng)", YELLOW)
        text(450, 76, 100, "Tỉ lệ ra", YELLOW)
        list.slice(goodsPage * GOODS_ROWS, (goodsPage + 1) * GOODS_ROWS).forEach((row: Any, i: number) => {
            const y = 98 + i * 23
            text(40, y, 280, `${row.name} x${row.num}`)
            text(330, y, 100, String(row.price))
            text(450, y, 100, row.rate)
        })
        if (last === 0) return
        press(190, 384, 70, "Trước", () => { goodsPage = Math.max(goodsPage - 1, 0); drawGold() })
        text(285, 386, 50, `${goodsPage + 1}/${last + 1}`)
        press(340, 384, 70, "Sau", () => { goodsPage = Math.min(goodsPage + 1, last); drawGold() })
    }

    function button(name: string, target: Any, x: number, y: number, label: string, action: () => void): void {
        const inner = { type: "BasicGlowButton", id: "button", events: {}, styles: {}, props: { width: 90, label, styleName: "BtnStdRed" }, children: [] }
        build(name, 90, 28, target, { x, y }, "Canvas", [inner]).ids.get("button").on("click", action)
    }

    function tickArena(): void {
        const panels = world().vm
        const panel = panels?.created(panels.id("PANEL_PET_ARENA"))
        const root = panel?.built?.root
        if (!panel?.visible || !root || root.getChildByName(ARENA_BUTTON)) return
        button(ARENA_BUTTON, root, 20, 8, "Thú Vương", () => {
            panels.changeVisible(panels.id("PANEL_PET_ARENA"))
            void kingCall("getPetArenaKingData")
        })
    }

    async function tickGold(): Promise<void> {
        const main = layer("MainLayer")
        if (!main) return
        if (Date.now() - asked > 300000) {
            asked = Date.now()
            const view = await ask("initTreasureTaojin")
            if (view) gold = view
        }
        const shown = main.getChildByName(MAIN_BUTTON)
        if (!gold?.open || world().inBattle) shown?.destroy()
        else if (!shown) button(MAIN_BUTTON, main, 320, 60, "Đào Kim", () => { goods = null; void goldCall("initTreasureTaojin") })
    }

    function tickWait(): void {
        const label = views.get("mcgKing")?.ids.get("wait")?.components.find((c: Any) => typeof c.string === "string")
        if (label) label.string = `Chờ: ${clock(waiting())}`
    }

    function tick(): void {
        if (!page.__mc?.flow?.inWorld || !page.cc || !world()?.game) {
            asked = 0
            return
        }
        tickArena()
        tickWait()
        void tickGold()
    }

    setInterval(tick, 500)
})()
