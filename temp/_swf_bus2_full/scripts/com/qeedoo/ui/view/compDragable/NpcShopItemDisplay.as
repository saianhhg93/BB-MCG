package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.game.view.ViewManager;
   import com.qeedoo.ui.utils.LanguageUtil;
   import com.qeedoo.ui.view.comp.FilterButton;
   import com.qeedoo.ui.view.comp.Slot;
   import flash.accessibility.*;
   import flash.debugger.*;
   import flash.display.*;
   import flash.errors.*;
   import flash.events.*;
   import flash.external.*;
   import flash.filters.*;
   import flash.geom.*;
   import flash.media.*;
   import flash.net.*;
   import flash.printing.*;
   import flash.profiler.*;
   import flash.system.*;
   import flash.text.*;
   import flash.ui.*;
   import flash.utils.*;
   import flash.xml.*;
   import mx.binding.*;
   import mx.containers.Canvas;
   import mx.controls.Alert;
   import mx.controls.HRule;
   import mx.controls.Label;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.CloseEvent;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class NpcShopItemDisplay extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private var _1177331774itemName:Label;
      
      private var _1177017728itemCost:Label;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      private var _3533310slot:Slot;
      
      private var _creditId:String;
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      mx_internal var _watchers:Array = [];
      
      private var _1744351112limitText:Label;
      
      mx_internal var _bindings:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":235,
               "height":80,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":Slot,
                  "id":"slot",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":10,
                        "y":10,
                        "styleName":"TransparentSlot",
                        "movable":false,
                        "acceptable":false,
                        "stackNum":1,
                        "width":34,
                        "height":34
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"itemName",
                  "stylesFactory":function():void
                  {
                     this.color = 16777215;
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":50,
                        "y":10,
                        "mouseEnabled":false,
                        "mouseChildren":false
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"itemCost",
                  "stylesFactory":function():void
                  {
                     this.color = 16777215;
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":50,
                        "y":25,
                        "mouseEnabled":false,
                        "mouseChildren":false
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":HRule,
                  "stylesFactory":function():void
                  {
                     this.horizontalCenter = "0";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "width":225,
                        "y":50
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":FilterButton,
                  "id":"_NpcShopItemDisplay_FilterButton1",
                  "events":{"click":"___NpcShopItemDisplay_FilterButton1_click"},
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":165,
                        "y":15,
                        "width":60,
                        "height":23,
                        "styleName":"BtnStdGreen"
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"limitText",
                  "stylesFactory":function():void
                  {
                     this.textAlign = "center";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "percentWidth":100,
                        "mouseEnabled":false,
                        "mouseChildren":false,
                        "y":56
                     };
                  }
               })]
            };
         }
      });
      
      private var _core:Core = Core.getInstance();
      
      public var _NpcShopItemDisplay_FilterButton1:FilterButton;
      
      public function NpcShopItemDisplay()
      {
         super();
         mx_internal::_document = this;
         this.width = 235;
         this.height = 80;
         this.styleName = "InputContent";
         this.clipContent = false;
         this.verticalScrollPolicy = "off";
         this.horizontalScrollPolicy = "off";
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         NpcShopItemDisplay._watcherSetupUtil = param1;
      }
      
      public function set itemName(param1:Label) : void
      {
         var _loc2_:Object = this._1177331774itemName;
         if(_loc2_ !== param1)
         {
            this._1177331774itemName = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"itemName",_loc2_,param1));
         }
      }
      
      private function onExchangeHandler(param1:Number) : void
      {
         var exNum:Number = param1;
         var onExchangeItem:Function = function(param1:Object = null):*
         {
            if(!_creditId || !param1)
            {
               return;
            }
            var _loc2_:Object = GameData.d[GamePredef.TBL_CREDIT][_creditId];
            if(!_loc2_ || int(_loc2_.limitType) < 0)
            {
               return;
            }
            var _loc3_:int = int(_loc2_.limitType);
            if(_loc3_ == 1)
            {
               _core.player.creditDayDict = param1;
            }
            else if(_loc3_ == 2)
            {
               _core.player.creditWeekDict = param1;
            }
            else if(_loc3_ == 3)
            {
               _core.player.creditMonthDict = param1;
            }
            else if(_loc3_ == 4)
            {
               _core.player.creditTotalDict = param1;
            }
            onLimitChange();
         };
         _core.remote.call("exchangeItem",new Responder(onExchangeItem),_creditId,exNum);
      }
      
      private function getLeftNum() : Number
      {
         var _loc4_:Object = null;
         if(!_creditId)
         {
            return 0;
         }
         var _loc1_:Object = GameData.d[GamePredef.TBL_CREDIT][_creditId];
         if(!_loc1_)
         {
            return 0;
         }
         var _loc2_:int = int(_loc1_.limitType);
         var _loc3_:int = int(_loc1_.limitNum);
         if(_loc2_ <= 0)
         {
            return 0;
         }
         if(_loc2_ == 1)
         {
            _loc4_ = _core.player.creditDayDict;
         }
         else if(_loc2_ == 2)
         {
            _loc4_ = _core.player.creditWeekDict;
         }
         else if(_loc2_ == 3)
         {
            _loc4_ = _core.player.creditMonthDict;
         }
         else if(_loc2_ == 4)
         {
            _loc4_ = _core.player.creditTotalDict;
         }
         var _loc5_:int = Boolean(_loc4_) && Boolean(_loc4_[_creditId]) ? int(Number(_loc4_[_creditId])) : 0;
         return _loc3_ >= _loc5_ ? int(_loc3_ - _loc5_) : 0;
      }
      
      public function set slot(param1:Slot) : void
      {
         var _loc2_:Object = this._3533310slot;
         if(_loc2_ !== param1)
         {
            this._3533310slot = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"slot",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get itemName() : Label
      {
         return this._1177331774itemName;
      }
      
      public function updateView(param1:String) : void
      {
         var _loc3_:int = 0;
         var _loc4_:Number = NaN;
         var _loc8_:int = 0;
         var _loc11_:int = 0;
         var _loc12_:int = 0;
         if(!param1)
         {
            this.cleanView();
            return;
         }
         _creditId = param1;
         var _loc2_:Object = GameData.d[GamePredef.TBL_CREDIT][param1];
         if(!_loc2_)
         {
            this.cleanView();
            return;
         }
         _loc3_ = int(_loc2_.type);
         _loc4_ = Number(_loc2_.itemId);
         var _loc5_:int = int(_loc2_.quality);
         var _loc6_:Object = GameData.d[_loc3_];
         if(!_loc6_)
         {
            this.cleanView();
            return;
         }
         var _loc7_:Object = _loc6_[_loc4_];
         if(!_loc7_)
         {
            this.cleanView();
            return;
         }
         this.visible = true;
         _loc8_ = 0;
         if(_loc3_ == GamePredef.TBL_EQUIPT_TEMPLATE)
         {
            _loc8_ = _core.basic.getColorByQuality(_loc5_);
         }
         else if(_loc3_ == GamePredef.TBL_ITEM_TEMPLATE)
         {
            _loc8_ = int(_loc7_.color);
         }
         else if(_loc3_ == GamePredef.TBL_CREATURE)
         {
            _loc8_ = _core.basic.colorByGrowRate(_loc5_ / 10);
         }
         slot.slotData = _loc7_;
         slot.type = _loc3_;
         slot.giid = _loc4_;
         slot.tempColor = _loc8_;
         slot.setStyleName(_loc8_);
         itemName.htmlText = "<font color=\'" + GamePredef.MSG_ITEM_COLOR[_loc8_] + "\'>" + _loc7_.name + "</font>";
         var _loc9_:String = "";
         var _loc10_:int = 1;
         while(_loc10_ <= 2)
         {
            _loc11_ = int(_loc2_["cType" + _loc10_]);
            _loc12_ = int(_loc2_["cNum" + _loc10_]);
            if(Boolean(ViewManager.SCORENAME_CONFIG[_loc11_]) && _loc12_ > 0)
            {
               if(_loc9_)
               {
                  _loc9_ += "";
               }
               _loc9_ += _loc12_ + ViewManager.SCORENAME_CONFIG[_loc11_];
            }
            _loc10_++;
         }
         itemCost.text = _loc9_;
         onLimitChange();
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:NpcShopItemDisplay = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _NpcShopItemDisplay_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_NpcShopItemDisplayWatcherSetupUtil");
            watcherSetupUtilClass["init"](null);
         }
         _watcherSetupUtil.setup(this,function(param1:String):*
         {
            return target[param1];
         },bindings,watchers);
         i = 0;
         while(i < bindings.length)
         {
            Binding(bindings[i]).execute();
            i++;
         }
         mx_internal::_bindings = mx_internal::_bindings.concat(bindings);
         mx_internal::_watchers = mx_internal::_watchers.concat(watchers);
         super.initialize();
      }
      
      public function cleanView() : void
      {
         slot.clean();
         _creditId = null;
         this.visible = false;
      }
      
      private function _NpcShopItemDisplay_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            itemName.filters = param1;
         },"itemName.filters");
         result[0] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            itemCost.filters = param1;
         },"itemCost.filters");
         result[1] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.NPC_SHOP_PANEL[4];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _NpcShopItemDisplay_FilterButton1.label = param1;
         },"_NpcShopItemDisplay_FilterButton1.label");
         result[2] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _NpcShopItemDisplay_FilterButton1.filters = param1;
         },"_NpcShopItemDisplay_FilterButton1.filters");
         result[3] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            limitText.filters = param1;
         },"limitText.filters");
         result[4] = binding;
         return result;
      }
      
      private function _NpcShopItemDisplay_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.NPC_SHOP_PANEL[4];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
      }
      
      [Bindable(event="propertyChange")]
      public function get itemCost() : Label
      {
         return this._1177017728itemCost;
      }
      
      private function exchangeHandler(param1:Event) : void
      {
         var func1:Function;
         var itemId:Number;
         var leftNumH:Number;
         var limitType:int;
         var type:Number;
         var creditMeta:Object;
         var name:String = null;
         var num:Number = NaN;
         var func2:Function = null;
         var event:Event = param1;
         event.stopImmediatePropagation();
         if(!_creditId)
         {
            return;
         }
         creditMeta = GameData.d[GamePredef.TBL_CREDIT][_creditId];
         itemId = Number(creditMeta.itemId);
         type = Number(creditMeta.type);
         name = GameData.d[type][itemId]["name"];
         num = Number(creditMeta.cNum1);
         func1 = function(param1:uint):void
         {
            var result:uint = param1;
            var func:Function = function(param1:CloseEvent):void
            {
               if(param1.detail == Alert.YES)
               {
                  onExchangeHandler(result);
               }
            };
            Alert.show(Language.NPC_SHOP_PANEL[208].toString().replace("{num}",num * result).replace("{num1}",result).replace("{name}",name),"",Alert.YES | Alert.NO,null,func);
         };
         leftNumH = getLeftNum();
         limitType = int(creditMeta.limitType);
         if(limitType <= 0)
         {
            leftNumH = 9999;
         }
         if(leftNumH <= 0 && limitType > 0)
         {
            Alert.show(Language.NPC_SHOP_PANEL[211].toString(),"",Alert.YES);
            return;
         }
         if(type == 19)
         {
            func2 = function(param1:CloseEvent):void
            {
               if(param1.detail == Alert.YES)
               {
                  onExchangeHandler(1);
               }
            };
            Alert.show(Language.NPC_SHOP_PANEL[208].toString().replace("{num}",num).replace("{num1}",1).replace("{name}",name),"",Alert.YES | Alert.NO,null,func2);
         }
         else
         {
            _core.view.getUI(ViewManager.PANEL_INPUT).showInputNum(Language.NPC_SHOP_PANEL[209].toString().replace("{name}",name),Language.NPC_SHOP_PANEL[210],func1,1,1,leftNumH);
         }
      }
      
      public function ___NpcShopItemDisplay_FilterButton1_click(param1:MouseEvent) : void
      {
         exchangeHandler(param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get limitText() : Label
      {
         return this._1744351112limitText;
      }
      
      [Bindable(event="propertyChange")]
      public function get slot() : Slot
      {
         return this._3533310slot;
      }
      
      public function set limitText(param1:Label) : void
      {
         var _loc2_:Object = this._1744351112limitText;
         if(_loc2_ !== param1)
         {
            this._1744351112limitText = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"limitText",_loc2_,param1));
         }
      }
      
      public function set itemCost(param1:Label) : void
      {
         var _loc2_:Object = this._1177017728itemCost;
         if(_loc2_ !== param1)
         {
            this._1177017728itemCost = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"itemCost",_loc2_,param1));
         }
      }
      
      private function onLimitChange() : void
      {
         var _loc5_:Object = null;
         if(!_creditId)
         {
            return;
         }
         var _loc1_:Object = GameData.d[GamePredef.TBL_CREDIT][_creditId];
         if(!_loc1_)
         {
            return;
         }
         var _loc2_:int = int(_loc1_.limitType);
         var _loc3_:int = int(_loc1_.limitNum);
         if(_loc2_ <= 0)
         {
            limitText.htmlText = Language.NPC_SHOP_PANEL[5];
            return;
         }
         var _loc4_:int = 5;
         if(_loc2_ == 1)
         {
            _loc4_ = 6;
            _loc5_ = _core.player.creditDayDict;
         }
         else if(_loc2_ == 2)
         {
            _loc4_ = 7;
            _loc5_ = _core.player.creditWeekDict;
         }
         else if(_loc2_ == 3)
         {
            _loc4_ = 8;
            _loc5_ = _core.player.creditMonthDict;
         }
         else if(_loc2_ == 4)
         {
            _loc4_ = 207;
            _loc5_ = _core.player.creditTotalDict;
         }
         var _loc6_:int = Boolean(_loc5_) && Boolean(_loc5_[_creditId]) ? int(Number(_loc5_[_creditId])) : 0;
         var _loc7_:int = _loc3_ >= _loc6_ ? int(_loc3_ - _loc6_) : 0;
         var _loc8_:String = _loc7_ <= 0 ? "#FF0000" : "#FFFF00";
         limitText.htmlText = LanguageUtil.replace(Language.NPC_SHOP_PANEL[_loc4_],{
            "color":_loc8_,
            "num":_loc7_
         });
      }
   }
}

