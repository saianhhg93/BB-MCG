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
