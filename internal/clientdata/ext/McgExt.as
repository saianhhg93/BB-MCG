package
{
    import flash.display.DisplayObject;
    import flash.display.Graphics;
    import flash.display.Sprite;
    import flash.events.Event;
    import flash.events.MouseEvent;
    import flash.events.TimerEvent;
    import flash.net.Responder;
    import flash.utils.Timer;
    import flash.utils.getDefinitionByName;

    public class McgExt
    {
        private static const PANEL_BAG:uint = 240;
        private static const GUARD:int = 300;
        private static const BIND:int = 50;
        private static const GEAR:int = 18;
        private static const TARGET_SELF:int = 1;
        private static const BATTLE:int = 5;
        private static const LAST_SLOT:int = 2400;
        private static const BADGE:String = "mcgGuard";
        private static const TIP:String = "Bảo vệ: bấm nút này rồi bấm vào trang bị trong túi. Món được bảo vệ không thể bán, vứt, phân giải, giao dịch, gửi thư hay dùng làm nguyên liệu. Làm lại lần nữa để gỡ.";

        private static const TOOLS:Array = ["button1", "button2", "button3", "button4", "btnPetTrade", "buttonSort"];

        private static var timer:Timer;
        private static var core:Object;
        private static var slotType:Class;
        private static var button:Object;
        public static var started:Boolean = start();

        public function McgExt()
        {
            super();
        }

        private static function start():Boolean
        {
            timer = new Timer(500);
            timer.addEventListener("timer", tick);
            timer.start();
            return true;
        }

        private static function tick(event:TimerEvent):void
        {
            if (!core)
            {
                var game:Object = getDefinitionByName("com.qeedoo.MMOGame");
                if (!game.app)
                {
                    return;
                }
                var found:Object = getDefinitionByName("com.qeedoo.game.system.Core").getInstance();
                if (!found.player)
                {
                    return;
                }
                core = found;
                slotType = getDefinitionByName("com.qeedoo.ui.view.comp.Slot") as Class;
            }
            if (!core.view.isVisible(PANEL_BAG))
            {
                return;
            }
            var bag:Object = core.view.getUI(PANEL_BAG);
            if (!button && bag.buttonSort && bag.buttonSort.stage)
            {
                addButton(bag);
            }
            drawBadges();
        }

        private static function addButton(bag:Object):void
        {
            var near:Object = bag.buttonSort;
            var from:Number = bag[TOOLS[0]].x;
            var step:Number = (near.x - from) / TOOLS.length;
            var last:Number = near.x;
            for (var i:int = 0; i < TOOLS.length; i++)
            {
                bag[TOOLS[i]].x = Math.round(from + i * step);
            }
            var type:Class = getDefinitionByName("mx.core.UIComponent") as Class;
            button = new type();
            button.width = 32;
            button.height = 32;
            button.x = last;
            button.y = near.y;
            button.toolTip = TIP;
            button.buttonMode = true;
            shield(button.graphics);
            button.addEventListener("click", arm);
            near.parent.addChild(button as DisplayObject);
            near.stage.addEventListener("click", pick, true);
        }

        private static function shield(g:Graphics):void
        {
            g.beginFill(0, 0);
            g.drawRect(0, 0, 32, 32);
            g.endFill();
            g.lineStyle(2, 0x5A3A08);
            g.beginFill(0xF2B632);
            g.moveTo(16, 2);
            g.lineTo(28, 6);
            g.lineTo(27, 18);
            g.lineTo(16, 30);
            g.lineTo(5, 18);
            g.lineTo(4, 6);
            g.lineTo(16, 2);
            g.endFill();
            g.lineStyle(3, 0xFFFFFF);
            g.moveTo(10, 15);
            g.lineTo(15, 20);
            g.lineTo(23, 10);
        }

        private static function arm(event:MouseEvent):void
        {
            event.stopImmediatePropagation();
            if (core.state == BATTLE)
            {
                return;
            }
            core.view.showMouse(getDefinitionByName("com.qeedoo.ui.resource.ResManager").MOUSE_ACTION_IMG[BIND]);
            core.view.mouseState = GUARD;
            core.view.mouseTargetType = TARGET_SELF;
        }

        private static function pick(event:MouseEvent):void
        {
            if (core.view.mouseState != GUARD)
            {
                return;
            }
            var at:DisplayObject = event.target as DisplayObject;
            while (at && !(at is slotType))
            {
                at = at.parent;
            }
            if (!at)
            {
                return;
            }
            var data:Object = Object(at).slotData;
            if (data && data.id > 0 && Object(at).giid > 0)
            {
                core.remote.call("changeLock", new Responder(changed), data.id);
            }
        }

        private static function changed(reply:Object):void
        {
            if (!reply)
            {
                return;
            }
            core.data.gameData[GEAR][reply.i] = reply.n;
            core.sysMsg(reply.isLock == 1 ? "Đã bảo vệ món này." : "Đã gỡ bảo vệ món này.");
            drawBadges();
        }

        private static function guarded(slot:Object):Boolean
        {
            if (slot.type != GEAR || !(slot.giid > 0))
            {
                return false;
            }
            var gear:Object = core.data.gameData[GEAR][slot.giid];
            return gear && gear.flag && /["']?isLock["']?\s*:\s*1\b/.test(String(gear.flag));
        }

        private static function drawBadges():void
        {
            for (var sid:int = 0; sid <= LAST_SLOT; sid++)
            {
                var slot:Object = core.view.getSlot(sid);
                if (!slot)
                {
                    continue;
                }
                var badge:DisplayObject = slot.rawChildren.getChildByName(BADGE);
                if (!guarded(slot))
                {
                    if (badge)
                    {
                        slot.rawChildren.removeChild(badge);
                    }
                    continue;
                }
                if (!badge)
                {
                    slot.rawChildren.addChild(padlock());
                }
            }
        }

        private static function padlock():Sprite
        {
            var mark:Sprite = new Sprite();
            mark.name = BADGE;
            mark.mouseEnabled = false;
            mark.mouseChildren = false;
            mark.x = 2;
            mark.y = 2;
            var g:Graphics = mark.graphics;
            g.lineStyle(2, 0xFFE08A);
            g.drawRoundRect(3, 1, 6, 8, 6, 6);
            g.lineStyle(1, 0x5A3A08);
            g.beginFill(0xF2B632);
            g.drawRect(1, 6, 10, 7);
            g.endFill();
            return mark;
        }
    }
}
