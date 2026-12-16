package com.qeedoo.ui.utils
{
   import com.qeedoo.game.event.GameDataEvent;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.game.view.ViewManager;
   import com.qeedoo.ui.view.comp.BasicToolTip;
   import com.qeedoo.ui.view.comp.TipEvent;
   import com.qeedoo.ui.view.comp.TipTitle;
   import flash.net.Responder;
   
   public class ToolTipUtil
   {
      
      private static var _toolTip:Object;
      
      private static var _timeStamp:Object;
      
      private static const FLUSH_DELAY:Number = 5000;
      
      public static var showTip:Boolean = false;
      
      public static var showBtn:Boolean = false;
      
      public function ToolTipUtil()
      {
         super();
      }
      
      private static function showTitleTooltip(param1:uint) : void
      {
         var _loc2_:Core = Core.getInstance();
         var _loc3_:TipTitle = TipTitle(_loc2_.view.getUI(ViewManager.TOOLTIP_TITLE));
         var _loc4_:Object = new Object();
         var _loc5_:Object = _loc2_.data.getGameData(GamePredef.TBL_TITLE,param1);
         if(_loc5_)
         {
            _loc4_.temp = new Object();
            _loc4_.temp.name = _loc5_.n;
            _loc4_.temp.description = _loc5_.i;
            _loc4_.temp.propAdded = BuffParser.parseBuff2(_loc5_.b);
            _loc3_.object = _loc4_;
            _loc3_.show();
         }
      }
      
      public static function hideTooltip() : void
      {
         if(_toolTip)
         {
            _toolTip.hide();
         }
         showTip = false;
         showBtn = false;
      }
      
      public static function showTooltip(param1:int, param2:Number, param3:int = -1, param4:Boolean = false) : void
      {
         var _loc5_:Core = Core.getInstance();
         if(!_timeStamp)
         {
            _timeStamp = {};
         }
         if(!_timeStamp[param1])
         {
            _timeStamp[param1] = {};
         }
         var _loc6_:Number = new Date().getTime();
         if(!_timeStamp[param1][param2])
         {
            _timeStamp[param1][param2] = _loc6_;
         }
         else if(_loc6_ - _timeStamp[param1][param2] > FLUSH_DELAY)
         {
            if(param1 == GamePredef.TBL_PET || param1 == GamePredef.TBL_ITEM_INSTANCE || param1 == GamePredef.TBL_EQUIPT_INSTANCE || param1 == GamePredef.TBL_EQUIPT_INSTANCE)
            {
               _loc5_.data.delData(param1,param2);
            }
            _timeStamp[param1][param2] = _loc6_;
         }
         switch(param1)
         {
            case GamePredef.TBL_ITEM_INSTANCE:
            case GamePredef.TBL_EQUIPT_INSTANCE:
            case GamePredef.TBL_PET:
               showInstToolTip(param1,param2,param4);
               break;
            case GamePredef.TBL_ITEM_TEMPLATE:
            case GamePredef.TBL_EQUIPT_TEMPLATE:
            case GamePredef.TBL_CREATURE:
            case GamePredef.TBL_SKILL:
            case GamePredef.TBL_QUEST:
            case GamePredef.TBL_ACHIEVEMENT:
            case GamePredef.TBL_PET_SOUL:
            case GamePredef.TBL_MEDAL:
            case GamePredef.TBL_PET_TALENT:
               showTempToolTip(param1,param2,param3,param4);
               break;
            case GamePredef.TOOLTIP_EVENT:
               showEventTooltip(param2);
               break;
            case GamePredef.TOOLTIP_TITLE:
               showTitleTooltip(param2);
         }
      }
      
      private static function showInstToolTip(param1:int, param2:Number, param3:Boolean = false) : void
      {
         var _loc5_:Object = null;
         var _loc6_:Object = null;
         var _loc4_:Core = Core.getInstance();
         if(_loc4_.data.hasData(param1,param2))
         {
            _loc5_ = _loc4_.data.getGameData(param1,param2);
            _loc6_ = {};
            _loc6_.type = BasicToolTip.TYPE_INST;
            _loc6_.btnVisible = showBtn;
            _loc6_.soulActived = false;
            _loc6_.inst = _loc5_;
            _loc6_.temp = _loc4_.getTemplateData(param1,param2);
            _toolTip = getToolTip(param1,_loc6_.temp);
            _toolTip.object = _loc6_;
            if(param1 == GamePredef.TBL_ITEM_INSTANCE || param1 == GamePredef.TBL_EQUIPT_INSTANCE)
            {
               _toolTip.currencyHide("inst");
            }
            _toolTip.show();
         }
         else
         {
            _loc4_.data.addEventListener(GameDataEvent.DATA_RECIEVED + "_" + param1 + "_" + param2,dataLoaded);
            _loc4_.data.getGameData(param1,param2);
         }
      }
      
      private static function showEventTooltip(param1:int) : void
      {
         var _loc2_:Core = Core.getInstance();
         var _loc3_:Object = _loc2_.eventTooltipDict[param1];
         var _loc4_:TipEvent = TipEvent(_loc2_.view.getUI(ViewManager.TOOLTIP_EVENT));
         var _loc5_:Object = {};
         if(_loc3_)
         {
            _loc5_.temp = _loc3_;
            _loc4_.object = _loc5_;
            _loc4_.show();
         }
      }
      
      private static function showTempToolTip(param1:int, param2:Number, param3:int = -1, param4:Boolean = false) : void
      {
         var inst:Object = null;
         var temp:Object = null;
         var obj:Object = null;
         var isSpiritLoop:Boolean = false;
         var eachQuest:Object = null;
         var arr:Array = null;
         var subType:uint = 0;
         var onCheckLuckyTime:Function = null;
         var type:int = param1;
         var itemId:Number = param2;
         var q:int = param3;
         var isCallBack:Boolean = param4;
         var _core:Core = Core.getInstance();
         if(_core.data.hasData(type,itemId))
         {
            if(type == GamePredef.TBL_QUEST)
            {
               if(Boolean(_core.player) && Boolean(_core.player.questList))
               {
                  for each(eachQuest in _core.player.questList)
                  {
                     if(parseInt(eachQuest.qid) == itemId)
                     {
                        temp = eachQuest;
                        break;
                     }
                  }
               }
            }
            if(!temp)
            {
               temp = _core.data.getGameData(type,itemId);
            }
            obj = {};
            obj.type = BasicToolTip.TYPE_TEMP;
            obj.btnVisible = showBtn;
            obj.soulActived = false;
            obj.inst = null;
            obj.temp = temp;
            obj.q = q;
            isSpiritLoop = false;
            if(Boolean(temp.data) && ToolKit.isEqual(temp.data.type,GamePredef.QUEST_TYPE_LOOP))
            {
               arr = temp.data.subType.split("-");
               subType = parseInt(arr[1]);
               if(subType == GamePredef.LOOP_TYPE_SPIRITUALITY)
               {
                  isSpiritLoop = true;
               }
            }
            if((Boolean(temp.data && temp.data.type == GamePredef.QUEST_TYPE_LUCKY) || Boolean(isSpiritLoop)) && (!_core.view.getUI(ViewManager.PANEL_QUESTMANAGER) || !_core.view.getUI(ViewManager.PANEL_QUESTMANAGER).getTimerByDic(itemId)))
            {
               onCheckLuckyTime = function(param1:Object):void
               {
                  var _loc2_:Core = null;
                  var _loc3_:Object = null;
                  var _loc4_:Object = null;
                  if(param1.lastTime > 0)
                  {
                     _loc2_ = Core.getInstance();
                     if(!_loc3_)
                     {
                        _loc3_ = _loc2_.data.getGameData(GamePredef.TBL_QUEST,param1.itemId);
                     }
                     _loc4_ = {};
                     _loc4_.type = BasicToolTip.TYPE_TEMP;
                     _loc4_.btnVisible = showBtn;
                     _loc4_.soulActived = false;
                     _loc4_.inst = null;
                     _loc4_.temp = _loc3_;
                     _loc4_.temp.lastTime = param1.lastTime;
                     _toolTip = getToolTip(GamePredef.TBL_QUEST,_loc4_.temp);
                     _toolTip.object = _loc4_;
                     _toolTip.show();
                  }
               };
               _core.remote.call("checkLuckyTime",new Responder(onCheckLuckyTime),itemId);
            }
            else
            {
               _toolTip = getToolTip(type,obj.temp);
               if(type == GamePredef.TBL_PET_SOUL)
               {
                  obj.visible = true;
               }
               _toolTip.object = obj;
               if(type == GamePredef.TBL_ITEM_TEMPLATE || type == GamePredef.TBL_EQUIPT_TEMPLATE)
               {
                  _toolTip.currencyHide("temp");
               }
               _toolTip.show();
            }
         }
         else
         {
            if(isCallBack)
            {
               return;
            }
            _core.data.addEventListener(GameDataEvent.DATA_RECIEVED + "_" + type + "_" + itemId,dataLoaded);
            _core.data.getGameData(type,itemId);
         }
      }
      
      private static function getToolTip(param1:int, param2:Object) : Object
      {
         var _loc3_:Core = Core.getInstance();
         switch(param1)
         {
            case GamePredef.TBL_ITEM_INSTANCE:
            case GamePredef.TBL_ITEM_TEMPLATE:
               return _loc3_.view.getUI(ViewManager.TOOLTIP_ITEM);
            case GamePredef.TBL_EQUIPT_INSTANCE:
            case GamePredef.TBL_EQUIPT_TEMPLATE:
               if(Boolean(param2) && param2.kind == GamePredef.ITEM_KIND_WING)
               {
                  return _loc3_.view.getUI(ViewManager.TOOLTIP_WING);
               }
               return _loc3_.view.getUI(ViewManager.TOOLTIP_EQUIP);
            case GamePredef.TBL_CREATURE:
            case GamePredef.TBL_PET:
               return _loc3_.view.getUI(ViewManager.TOOLTIP_PET);
            case GamePredef.TBL_SKILL:
               return _loc3_.view.getUI(ViewManager.TOOLTIP_SKILL);
            case GamePredef.TBL_QUEST:
               return _loc3_.view.getUI(ViewManager.TOOLTIP_QUEST);
            case GamePredef.TBL_ACHIEVEMENT:
               return _loc3_.view.getUI(ViewManager.TOOLTIP_ACHIEVEMENT);
            case GamePredef.TBL_PET_SOUL:
               return _loc3_.view.getUI(ViewManager.TOOLTIP_PET_SOUL);
            case GamePredef.TBL_MEDAL:
               return _loc3_.view.getUI(ViewManager.TOOLTIP_MEDAL);
            case GamePredef.TBL_PET_TALENT:
               return _loc3_.view.getUI(ViewManager.TOOLTIP_TALENT);
            default:
               return _loc3_.view.getUI(ViewManager.TOOLTIP_ITEM);
         }
      }
      
      private static function dataLoaded(param1:GameDataEvent) : void
      {
         if(param1.data.inst)
         {
            param1.currentTarget.removeEventListener(GameDataEvent.DATA_PACKAGE_RECIEVED + "_" + param1.data.type + "_" + param1.data.index,dataLoaded);
         }
         else
         {
            param1.currentTarget.removeEventListener(GameDataEvent.DATA_RECIEVED + "_" + param1.data.type + "_" + param1.data.index,dataLoaded);
         }
         if(showTip)
         {
            showTooltip(param1.data.type,param1.data.index,-1,true);
         }
      }
   }
}

