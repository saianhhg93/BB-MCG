package
{
    import flash.display.DisplayObject;
    import flash.display.Graphics;
    import flash.display.Sprite;
    import flash.events.Event;
    import flash.events.MouseEvent;
    import flash.events.TimerEvent;
    import flash.net.Responder;
    import flash.utils.Dictionary;
    import flash.utils.Timer;
    import flash.utils.getDefinitionByName;

    public class McgExt
    {
        private static const PANEL_BAG:uint = 240;
        private static const GUARD:int = 300;
        private static const BIND:int = 50;
        private static const GEAR:int = 18;
        private static const TARGET_SELF:int = 1;
        private static const BATTLE:int = 2;
        private static const LAST_SLOT:int = 2400;
        private static const BADGE:String = "mcgGuard";
        private static const TIP:String = "Bảo vệ: bấm nút này rồi bấm vào trang bị trong túi. Món được bảo vệ không thể bán, vứt, phân giải, giao dịch, gửi thư hay dùng làm nguyên liệu. Làm lại lần nữa để gỡ.";

        private static const TOOLS:Array = ["button1", "button2", "button3", "button4", "btnPetTrade", "buttonSort"];

        private static var timer:Timer;
        private static var core:Object;
        private static var slotType:Class;
        private static var button:Object;
        private static const PANEL_ARENA:uint = 834;
        private static const LAYER_MAIN:uint = 1600;
        private static const LAYER_PANEL:uint = 1610;
        private static const ITEM:int = 29;
        private static const KING:String = "king";
        private static const TEAM:String = "team";
        private static const GOLD:String = "gold";
        private static const YELLOW:uint = 0xFFE08A;
        private static const WHITE:uint = 0xFFFFFF;
        private static const GREEN:uint = 0x9CFF7A;
        private static const ROWS:int = 12;

        private static var panels:Object = {};
        private static var actions:Dictionary = new Dictionary(true);
        private static var canvas:Object;
        private static var arenaButton:Object;
        private static var goldButton:Object;
        private static var king:Object;
        private static var waitEnds:Number = 0;
        private static var waitLabel:Object;
        private static var team:Object;
        private static var picked:String = "";
        private static var petPage:int = 0;
        private static var gold:Object;
        private static var goods:Array;
        private static var goodsPage:int = 0;
        private static var goldTicks:int = 0;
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
            tickArena();
            tickGold();
            if (waitLabel)
            {
                waitLabel.text = "Chờ: " + clock(waiting());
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

        private static function make(name:String):Object
        {
            var type:Class = getDefinitionByName(name) as Class;
            return new type();
        }

        private static function place(part:Object, x:int, y:int, width:int):Object
        {
            part.x = x;
            part.y = y;
            part.width = width;
            canvas.addChild(part as DisplayObject);
            return part;
        }

        private static function box(x:int, y:int, width:int, height:int):void
        {
            var part:Object = make("mx.containers.Canvas");
            part.styleName = "CanvasBorder";
            part.height = height;
            place(part, x, y, width);
        }

        private static function text(x:int, y:int, width:int, words:String, color:uint):Object
        {
            var part:Object = make("mx.controls.Label");
            part.setStyle("color", color);
            part.text = words;
            return place(part, x, y, width);
        }

        private static function item(x:int, y:int, id:int):void
        {
            var part:Object = make("com.qeedoo.ui.view.comp.ItemSlot");
            part.movable = false;
            part.acceptable = false;
            part.x = x;
            part.y = y;
            canvas.addChild(part as DisplayObject);
            part.type = ITEM;
            part.giid = id;
        }

        private static function press(x:int, y:int, width:int, label:String, action:Function, values:Array):Object
        {
            var part:Object = make("com.qeedoo.ui.view.comp.BasicGlowButton");
            part.styleName = "BtnStdRed";
            part.label = label;
            actions[part] = [action, values];
            part.addEventListener("click", pressed);
            return place(part, x, y, width);
        }

        private static function pressed(event:MouseEvent):void
        {
            var action:Array = actions[event.currentTarget];
            (action[0] as Function).apply(null, action[1]);
        }

        private static function open(name:String, title:String, width:int, height:int):void
        {
            var old:Object = panels[name];
            var panel:Object = make("com.qeedoo.ui.view.comp.DragableCanvas");
            panel.width = width;
            panel.height = height;
            panel.styleName = "StandardContent";
            panel.x = old ? old.x : 190;
            panel.y = old ? old.y : 120;
            canvas = panel;
            core.view.getUI(LAYER_PANEL).addChild(panel as DisplayObject);
            var head:Object = make("com.qeedoo.ui.view.comp.BasicTitleCanvas");
            head.closeFunc = (name == KING) ? closeKing : ((name == TEAM) ? drawKing : closeGold);
            panel.addChild(head as DisplayObject);
            head.text = title;
            close(name);
            panels[name] = panel;
        }

        private static function close(name:String):void
        {
            var panel:Object = panels[name];
            if (name == KING)
            {
                waitLabel = null;
            }
            if (panel && panel.parent)
            {
                panel.parent.removeChild(panel as DisplayObject);
            }
            panels[name] = null;
        }

        private static function closeKing():void
        {
            close(KING);
        }

        private static function closeGold():void
        {
            close(GOLD);
        }

        private static function clock(seconds:int):String
        {
            var rest:int = seconds % 60;
            return int(seconds / 60) + ":" + (rest < 10 ? "0" : "") + rest;
        }

        private static function waiting():int
        {
            return Math.max(Math.ceil((waitEnds - new Date().getTime()) / 1000), 0);
        }

        private static function short(words:String, length:int):String
        {
            return words.length > length ? words.substr(0, length - 1) + "…" : words;
        }

        private static function takeKing(view:Object):void
        {
            king = view;
            waitEnds = new Date().getTime() + Number(view.wait ? view.wait : 0) * 1000;
        }

        private static function kingReply(view:Object):void
        {
            if (!view)
            {
                return;
            }
            takeKing(view);
            drawKing();
        }

        private static function fightReply(view:Object):void
        {
            kingReply(view);
            if (view && view.bid)
            {
                replay(view.bid);
            }
        }

        private static function replay(bid:String):void
        {
            close(KING);
            core.remote.call("replayPetFight", null, bid);
        }

        private static function openKing():void
        {
            core.view.changeVisible(PANEL_ARENA);
            askKing("getPetArenaKingData");
        }

        private static function askKing(method:String):void
        {
            core.remote.call(method, new Responder(kingReply));
        }

        private static function addTurn(max:int):void
        {
            core.remote.call("addPetFightNumKing", new Responder(kingReply), max);
        }

        private static function fight(cid:String):void
        {
            core.remote.call("petArenaKingFight", new Responder(fightReply), cid);
        }

        private static function drawKing():void
        {
            close(TEAM);
            open(KING, "Thú Vương Tranh Bá", 700, 440);
            box(20, 39, 272, 190);
            box(20, 232, 272, 196);
            box(300, 39, 380, 389);
            text(30, 48, 250, king.rank > 0 ? "Hạng hiện tại: " + king.rank : "Chưa có hạng", YELLOW);
            var i:int;
            var lines:Array = String(king.time ? king.time : "").split(", ");
            for (i = 0; i < lines.length; i++)
            {
                text(30, 178 + i * 22, 255, lines[i], WHITE);
            }
            if (king.paid && king.state == 1)
            {
                text(30, 74, 130, "Lượt hôm nay: " + king.today + "/" + king.max, WHITE);
                press(165, 72, 118, "Thêm (" + king.turnPrice + " vàng)", addTurn, [king.max]);
                waitLabel = text(30, 100, 130, "Chờ: " + clock(waiting()), WHITE);
                if (waiting() > 0)
                {
                    press(165, 98, 118, "Bỏ chờ (" + Math.ceil(waiting() / 30) + " vàng)", askKing, ["clearKingArenaCD"]);
                }
                text(30, 126, 250, "Chuỗi thắng: " + (king.streak ? king.streak : 0), WHITE);
            }
            text(30, 152, 250, "Điểm đấu pet: " + (king.pnt ? king.pnt : 0), WHITE);
            var log:Array = king.log ? king.log : [];
            for (i = 0; i < log.length && i < 7; i++)
            {
                text(28, 242 + i * 26, 205, log[i].text, WHITE);
                press(235, 240 + i * 26, 50, "Xem", replay, [log[i].bid]);
            }
            if (king.state == 1)
            {
                if (king.paid)
                {
                    press(320, 52, 120, "Xếp đội hình", askTeam, []);
                }
                else
                {
                    press(320, 52, 190, "Mua vé (" + king.ticketPrice + " kim phiếu)", askKing, ["payKingTicket"]);
                }
            }
            if (king.state == 2 && king.award > 0)
            {
                text(320, 54, 200, "Thưởng hạng: " + king.award + " điểm", YELLOW);
                if (!king.claimed)
                {
                    press(540, 52, 110, "Nhận thưởng", askKing, ["getPetRankAwardKing"]);
                }
            }
            text(312, 82, 358, king.note ? king.note : "", GREEN);
            text(315, 106, 40, "Hạng", YELLOW);
            text(360, 106, 160, "Người chơi", YELLOW);
            text(530, 106, 70, "Tỉ lệ thắng", YELLOW);
            var rows:Array = king.rows ? king.rows : [];
            for (i = 0; i < rows.length; i++)
            {
                var row:Object = rows[i];
                var color:uint = row.me ? GREEN : WHITE;
                text(315, 130 + i * 26, 40, String(row.rank), color);
                text(360, 130 + i * 26, 170, row.name, color);
                text(530, 130 + i * 26, 60, row.rate, color);
                if (king.state == 1 && king.placed && !row.me)
                {
                    press(605, 128 + i * 26, 60, "Đấu", fight, [row.cid]);
                }
            }
        }

        private static function askTeam():void
        {
            core.remote.call("getPetArenaKingConf", new Responder(teamReply));
        }

        private static function teamReply(conf:Object):void
        {
            if (!conf || !conf.pets)
            {
                return;
            }
            team = {pets: conf.pets, limit: conf.limit, seats: {}};
            for (var key:String in conf.seats)
            {
                team.seats[key] = conf.seats[key];
            }
            picked = "";
            petPage = 0;
            close(KING);
            drawTeam("");
        }

        private static function petOf(id:String):Object
        {
            for (var i:int = 0; i < team.pets.length; i++)
            {
                if (team.pets[i].id == id)
                {
                    return team.pets[i];
                }
            }
            return {kind: -1, name: "?"};
        }

        private static function usedSeats():Object
        {
            var used:Object = {};
            for (var key:String in team.seats)
            {
                used[team.seats[key]] = true;
            }
            return used;
        }

        private static function countSeats():int
        {
            var count:int = 0;
            for (var key:String in team.seats)
            {
                count++;
            }
            return count;
        }

        private static function seat(index:String):void
        {
            if (picked == "")
            {
                delete team.seats[index];
                drawTeam("");
                return;
            }
            var kind:int = petOf(picked).kind;
            for (var i:int = 0; i < 10; i++)
            {
                var key:String = String(i);
                if (team.seats[key] && (key == index || petOf(team.seats[key]).kind == kind))
                {
                    delete team.seats[key];
                }
            }
            if (countSeats() >= team.limit)
            {
                drawTeam("Chỉ xếp được tối đa " + team.limit + " pet.");
                return;
            }
            team.seats[index] = picked;
            picked = "";
            drawTeam("");
        }

        private static function choose(id:String):void
        {
            picked = (picked == id) ? "" : id;
            drawTeam("");
        }

        private static function turnPets(page:int):void
        {
            petPage = page;
            drawTeam("");
        }

        private static function saveTeam():void
        {
            core.remote.call("petArenaKingTicket", new Responder(saved), team.seats);
        }

        private static function saved(view:Object):void
        {
            if (!view)
            {
                return;
            }
            takeKing(view);
            if (view.saved)
            {
                drawKing();
            }
            else
            {
                drawTeam(view.note);
            }
        }

        private static function drawTeam(note:String):void
        {
            open(TEAM, "Đội hình Thú Vương", 600, 430);
            box(20, 39, 250, 379);
            box(278, 39, 302, 379);
            var used:Object = usedSeats();
            var last:int = Math.max(Math.ceil(team.pets.length / ROWS) - 1, 0);
            var i:int;
            for (i = 0; i < ROWS && petPage * ROWS + i < team.pets.length; i++)
            {
                var pet:Object = team.pets[petPage * ROWS + i];
                text(28, 50 + i * 27, 165, "[" + pet.level + "] " + pet.name + " " + pet.grow, used[pet.id] ? GREEN : WHITE);
                press(200, 48 + i * 27, 62, picked == pet.id ? "Đang chọn" : "Chọn", choose, [pet.id]);
            }
            if (last > 0)
            {
                press(40, 384, 60, "Trước", turnPets, [Math.max(petPage - 1, 0)]);
                text(125, 386, 50, (petPage + 1) + "/" + (last + 1), WHITE);
                press(185, 384, 60, "Sau", turnPets, [Math.min(petPage + 1, last)]);
            }
            text(290, 48, 130, "Hàng sau", YELLOW);
            text(435, 48, 130, "Hàng trước", YELLOW);
            for (i = 0; i < 10; i++)
            {
                var id:String = team.seats[String(i)];
                press(i < 5 ? 288 : 432, 72 + (i % 5) * 40, 138, id ? petOf(id).name : "Trống", seat, [String(i)]);
            }
            text(290, 280, 280, "Chọn pet bên trái rồi bấm vào ô muốn đặt.", WHITE);
            text(290, 300, 280, "Bấm vào ô đã có pet để bỏ ra.", WHITE);
            text(290, 326, 280, note, GREEN);
            text(290, 360, 120, "Đã xếp: " + countSeats() + "/" + team.limit, WHITE);
            press(430, 356, 138, "Lưu đội hình", saveTeam, []);
        }

        private static function goldReply(view:Object):void
        {
            if (!view)
            {
                return;
            }
            gold = view;
            goods = null;
            if (view.open)
            {
                drawGold();
                return;
            }
            close(GOLD);
            if (view.note)
            {
                core.sysMsg(view.note);
            }
        }

        private static function goldSeen(view:Object):void
        {
            if (view)
            {
                gold = view;
            }
        }

        private static function openGold():void
        {
            core.remote.call("initTreasureTaojin", new Responder(goldReply));
        }

        private static function openGoods():void
        {
            core.remote.call("initTreasureTaojinWithList", new Responder(goodsReply));
        }

        private static function goodsReply(reply:Object):void
        {
            if (reply && reply.open)
            {
                goods = reply.list;
                turnGoods(0);
            }
        }

        private static function turnGoods(page:int):void
        {
            goodsPage = page;
            drawGold();
        }

        private static function showShelf():void
        {
            goods = null;
            drawGold();
        }

        private static function refresh(cost:int):void
        {
            core.remote.call("freshCharTreasureTaojin", new Responder(goldReply), cost);
        }

        private static function swap(index:int):void
        {
            core.remote.call("freshCharTreasureTaojinSingle", new Responder(goldReply), index);
        }

        private static function buy(index:int, id:int, price:int):void
        {
            core.remote.call("buyTreasureTaojinItem", new Responder(goldReply), index, id, price);
        }

        private static function buyAll(price:int):void
        {
            core.remote.call("buyTreasureTaojinItemWithDiscount", new Responder(goldReply), price);
        }

        private static function drawGold():void
        {
            open(GOLD, "Đào Kim Ma Lực", 600, 430);
            press(25, 40, 110, "Kệ hàng", showShelf, []);
            press(140, 40, 130, "Tất cả mặt hàng", openGoods, []);
            text(290, 43, 290, "Mở đến " + gold.until, YELLOW);
            box(20, 68, 560, 350);
            if (goods)
            {
                drawGoods();
            }
            else
            {
                drawShelf();
            }
        }

        private static function drawShelf():void
        {
            for (var i:int = 0; i < gold.rows.length; i++)
            {
                var row:Object = gold.rows[i];
                var x:int = 30 + i * 136;
                box(x, 80, 130, 210);
                item(x + 47, 95, row.id);
                text(x + 6, 145, 118, short(row.name, 18), YELLOW).toolTip = row.name;
                text(x + 6, 168, 118, "Số lượng: " + row.num, WHITE);
                text(x + 6, 190, 118, row.bought ? "Đã mua" : "Giá: " + row.price + " vàng", row.bought ? GREEN : WHITE);
                if (!row.bought)
                {
                    press(x + 15, 220, 100, "Mua", buy, [i, row.id, row.price]);
                    press(x + 15, 252, 100, "Đổi (6 vàng)", swap, [i]);
                }
            }
            var cost:int = gold.free > 0 ? 0 : 20;
            press(60, 310, 210, cost ? "Làm mới cả kệ (20 vàng)" : "Làm mới miễn phí (còn " + gold.free + ")", refresh, [cost]);
            if (gold.canBundle)
            {
                press(320, 310, 210, "Mua cả 4 (" + gold.bundle + " vàng)", buyAll, [gold.bundle]);
            }
            text(40, 350, 520, gold.note ? gold.note : "", GREEN);
            text(40, 380, 520, "Mua cả 4 món cùng lúc được giảm 10%. Mua hết kệ sẽ được xếp hàng mới miễn phí.", WHITE);
        }

        private static function drawGoods():void
        {
            text(40, 76, 250, "Vật phẩm", YELLOW);
            text(330, 76, 100, "Giá (vàng)", YELLOW);
            text(450, 76, 100, "Tỉ lệ ra", YELLOW);
            for (var i:int = 0; i < ROWS && goodsPage * ROWS + i < goods.length; i++)
            {
                var row:Object = goods[goodsPage * ROWS + i];
                text(40, 98 + i * 23, 280, row.name + " x" + row.num, WHITE);
                text(330, 98 + i * 23, 100, String(row.price), WHITE);
                text(450, 98 + i * 23, 100, row.rate, WHITE);
            }
            var last:int = Math.max(Math.ceil(goods.length / ROWS) - 1, 0);
            if (last > 0)
            {
                press(190, 384, 70, "Trước", turnGoods, [Math.max(goodsPage - 1, 0)]);
                text(285, 386, 50, (goodsPage + 1) + "/" + (last + 1), WHITE);
                press(340, 384, 70, "Sau", turnGoods, [Math.min(goodsPage + 1, last)]);
            }
        }

        private static function tickArena():void
        {
            if (arenaButton || !core.view.isVisible(PANEL_ARENA))
            {
                return;
            }
            canvas = core.view.getUI(PANEL_ARENA);
            arenaButton = press(25, 6, 90, "Thú Vương", openKing, []);
        }

        private static function tickGold():void
        {
            if (goldTicks % 600 == 0)
            {
                core.remote.call("initTreasureTaojin", new Responder(goldSeen));
            }
            goldTicks++;
            var shown:Boolean = gold && gold.open;
            if (!goldButton && shown)
            {
                canvas = core.view.getUI(LAYER_MAIN);
                goldButton = press(320, 60, 90, "Đào Kim", openGold, []);
            }
            if (goldButton)
            {
                goldButton.visible = shown && core.state != BATTLE;
            }
        }
    }
}
