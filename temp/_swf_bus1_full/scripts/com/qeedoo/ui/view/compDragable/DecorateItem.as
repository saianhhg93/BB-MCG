package com.qeedoo.ui.view.compDragable
{
   import com.adobe.serialization.json.JSON;
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.game.utils.JSONUtil;
   import com.qeedoo.ui.event.DecoEvent;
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
   import mx.controls.Image;
   import mx.controls.Label;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.CloseEvent;
   import mx.events.FlexEvent;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   import style.Assets;
   
   use namespace mx_internal;
   
   public class DecorateItem extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private var _1715996377selectImg:Image;
      
      private var _core:Core = Core.getInstance();
      
      private var _selected:Boolean;
      
      private var _570150104decoName:Label;
      
      mx_internal var _watchers:Array = [];
      
      private var _1062418133activeState:Label;
      
      private var _747804969position:Label;
      
      private var isEquiped:Boolean;
      
      private var isTimeLimmit:Boolean;
      
      private var _decoId:Number;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _3533310slot:Slot;
      
      private var isActive:Boolean;
      
      private var _1313942207timeOut:Label;
      
      mx_internal var _bindings:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":165,
               "height":55,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":Slot,
                  "id":"slot",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "0";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "styleName":"TransparentSlot",
                        "movable":false,
                        "acceptable":false,
                        "stackNum":1,
                        "x":5,
                        "width":34,
                        "height":34
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"decoName",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "-8";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":45,
                        "mouseEnabled":false,
                        "mouseChildren":false
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"activeState",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "8";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":45,
                        "mouseEnabled":false,
                        "mouseChildren":false
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"timeOut",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "8";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":88,
                        "mouseEnabled":false,
                        "mouseChildren":false
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"position",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "-8";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":130,
                        "mouseEnabled":false,
                        "mouseChildren":false
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Image,
                  "id":"selectImg",
                  "stylesFactory":function():void
                  {
                     this.left = "-1";
                     this.right = "-1";
                     this.top = "-1";
                     this.bottom = "-1";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "mouseEnabled":false,
                        "visible":false,
                        "mouseChildren":false,
                        "maintainAspectRatio":false
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":FilterButton,
                  "id":"activeBtn",
                  "events":{"click":"__activeBtn_click"},
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "10";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "styleName":"BtnStdGreen",
                        "x":118,
                        "width":40,
                        "height":23
                     };
                  }
               })]
            };
         }
      });
      
      private var _204464502activeBtn:FilterButton;
      
      public function DecorateItem()
      {
         super();
         mx_internal::_document = this;
         this.width = 165;
         this.height = 55;
         this.styleName = "InputContent";
         this.horizontalScrollPolicy = "off";
         this.verticalScrollPolicy = "off";
         this.addEventListener("creationComplete",___DecorateItem_Canvas1_creationComplete);
         this.addEventListener("rollOver",___DecorateItem_Canvas1_rollOver);
         this.addEventListener("rollOut",___DecorateItem_Canvas1_rollOut);
         this.addEventListener("click",___DecorateItem_Canvas1_click);
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         DecorateItem._watcherSetupUtil = param1;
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
      public function get slot() : Slot
      {
         return this._3533310slot;
      }
      
      private function _DecorateItem_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            decoName.filters = param1;
         },"decoName.filters");
         result[0] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            activeState.filters = param1;
         },"activeState.filters");
         result[1] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            timeOut.filters = param1;
         },"timeOut.filters");
         result[2] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            position.filters = param1;
         },"position.filters");
         result[3] = binding;
         binding = new Binding(this,function():Object
         {
            return Assets.SELECTED_IMG;
         },function(param1:Object):void
         {
            selectImg.source = param1;
         },"selectImg.source");
         result[4] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            activeBtn.filters = param1;
         },"activeBtn.filters");
         result[5] = binding;
         return result;
      }
      
      public function set timeOut(param1:Label) : void
      {
         var _loc2_:Object = this._1313942207timeOut;
         if(_loc2_ !== param1)
         {
            this._1313942207timeOut = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"timeOut",_loc2_,param1));
         }
      }
      
      public function updateView(param1:Number) : void
      {
         var _loc3_:Object = null;
         var _loc7_:Object = null;
         var _loc8_:Object = null;
         trace("更新形象id为" + param1);
         _decoId = param1;
         if(!_decoId)
         {
            this.cleanView();
            return;
         }
         var _loc2_:Object = GameData.d[GamePredef.TBL_DECO_SHOW][_decoId];
         if(!_loc2_)
         {
            this.cleanView();
            return;
         }
         if(!_core.player.decoInfo)
         {
            return;
         }
         _loc3_ = _core.player.decoInfo[_loc2_["position"]];
         if(Boolean(_loc3_) && Boolean(_loc3_.activeFlag))
         {
            _loc7_ = com.adobe.serialization.json.JSON.decode(JSONUtil.JSONfy(_loc3_.activeFlag));
            _loc8_ = _loc7_["s"];
            if(_loc8_[param1])
            {
               isActive = true;
               if(Number(_loc2_["t"]) > 1)
               {
                  isTimeLimmit = true;
               }
               else
               {
                  isTimeLimmit = false;
               }
            }
            else
            {
               isActive = false;
               if(Number(_loc2_["t"]) > 1)
               {
                  isTimeLimmit = true;
               }
               else
               {
                  isTimeLimmit = false;
               }
            }
            if(_loc3_.did == _decoId)
            {
               isEquiped = true;
            }
            else
            {
               isEquiped = false;
            }
         }
         var _loc4_:String = isActive ? "#FFFF00" : "#999999";
         decoName.htmlText = "<font color=\'" + _loc4_ + "\'>" + _loc2_.name + "</font>";
         var _loc5_:String = isActive ? "#00FF00" : "#999999";
         activeState.htmlText = "<font color=\'" + _loc5_ + "\'>" + Language.DECORATE_PANEL[isActive ? 5 : 4] + "</font>";
         position.htmlText = "<font color=\'#D6D6D6\'>" + Language.DECORATE_PANEL[6][_loc2_.position - 1] + "</font>";
         var _loc6_:String = isActive ? "#D6D6D6" : "#999999";
         timeOut.htmlText = "<font color=\'" + _loc6_ + "\'>" + Language.DECORATE_PANEL[isTimeLimmit ? 7 : 8] + "</font>";
         activeBtn.label = Language.DECORATE_PANEL[!isActive ? 9 : (isEquiped ? 10 : 11)];
         slot.clean();
         slot.slotData = _loc2_;
         slot.type = GamePredef.TBL_DECO_SHOW;
         slot.giid = _loc2_.id;
         slot.gray = !isActive;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:DecorateItem = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _DecorateItem_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_DecorateItemWatcherSetupUtil");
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
      
      private function _DecorateItem_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Assets.SELECTED_IMG;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
      }
      
      public function cleanView() : void
      {
         _decoId = 0;
         slot.clean();
         decoName.text = "";
         activeState.text = "";
         timeOut.text = "";
         position.text = "";
         activeBtn.visible = false;
         selectImg.visible = false;
      }
      
      public function get selected() : Boolean
      {
         return _selected;
      }
      
      public function ___DecorateItem_Canvas1_rollOver(param1:MouseEvent) : void
      {
         slot.showTooltip();
      }
      
      public function get decoId() : Number
      {
         return _decoId;
      }
      
      public function clickHandler(param1:Event) : void
      {
         var decoMeta:Object = null;
         var activeGold:int = 0;
         var func:Function = null;
         var e:Event = param1;
         decoMeta = GameData.d[GamePredef.TBL_DECO_SHOW][_decoId];
         if(!isActive)
         {
            activeGold = int(decoMeta["activeGold"]);
            func = function(param1:CloseEvent):void
            {
               if(param1.detail == Alert.YES)
               {
                  _core.remote.call("activeDecoShow",new Responder(updateDecoInfo),decoMeta.id,decoMeta.position);
               }
            };
            if(activeGold)
            {
               Alert.show(Language.DECORATE_PANEL[63].toString().replace("{num}",activeGold),"",Alert.YES | Alert.NO,null,func);
               return;
            }
            Alert.show(Language.DECORATE_PANEL[62]);
            return;
         }
         if(!isEquiped)
         {
            trace("装备形象");
            _core.remote.call("equipDecoShow",new Responder(updateDecoInfo),decoMeta.id,decoMeta.position);
         }
         else
         {
            trace("卸载形象");
            _core.remote.call("equipOffDecoShow",new Responder(updateDecoInfo),decoMeta.id,decoMeta.position);
         }
      }
      
      public function ___DecorateItem_Canvas1_rollOut(param1:MouseEvent) : void
      {
         slot.hideTooltip();
      }
      
      public function __activeBtn_click(param1:MouseEvent) : void
      {
         clickHandler(param1);
      }
      
      public function set decoName(param1:Label) : void
      {
         var _loc2_:Object = this._570150104decoName;
         if(_loc2_ !== param1)
         {
            this._570150104decoName = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoName",_loc2_,param1));
         }
      }
      
      public function ___DecorateItem_Canvas1_click(param1:MouseEvent) : void
      {
         decoClick(param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get activeState() : Label
      {
         return this._1062418133activeState;
      }
      
      public function set selected(param1:Boolean) : void
      {
         _selected = param1;
         if(selectImg)
         {
            selectImg.visible = param1;
         }
      }
      
      private function onComplete() : void
      {
         trace("魂器item创建完毕------------");
         selectImg.visible = _selected = false;
      }
      
      [Bindable(event="propertyChange")]
      public function get position() : Label
      {
         return this._747804969position;
      }
      
      [Bindable(event="propertyChange")]
      public function get selectImg() : Image
      {
         return this._1715996377selectImg;
      }
      
      public function set selectImg(param1:Image) : void
      {
         var _loc2_:Object = this._1715996377selectImg;
         if(_loc2_ !== param1)
         {
            this._1715996377selectImg = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"selectImg",_loc2_,param1));
         }
      }
      
      public function set position(param1:Label) : void
      {
         var _loc2_:Object = this._747804969position;
         if(_loc2_ !== param1)
         {
            this._747804969position = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"position",_loc2_,param1));
         }
      }
      
      public function set activeState(param1:Label) : void
      {
         var _loc2_:Object = this._1062418133activeState;
         if(_loc2_ !== param1)
         {
            this._1062418133activeState = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"activeState",_loc2_,param1));
         }
      }
      
      public function set decoId(param1:Number) : void
      {
         _decoId = param1;
      }
      
      [Bindable(event="propertyChange")]
      public function get decoName() : Label
      {
         return this._570150104decoName;
      }
      
      [Bindable(event="propertyChange")]
      public function get timeOut() : Label
      {
         return this._1313942207timeOut;
      }
      
      private function decoClick(param1:Event) : void
      {
         trace("进入点击事件 ----------");
         if(!_decoId)
         {
            return;
         }
         var _loc2_:DecoEvent = new DecoEvent(DecoEvent.DECO_CLICK);
         this.dispatchEvent(_loc2_);
         trace("派发点击事件--------");
      }
      
      public function ___DecorateItem_Canvas1_creationComplete(param1:FlexEvent) : void
      {
         onComplete();
      }
      
      public function updateDecoInfo(param1:Object) : void
      {
         DecorateLogic.updateDecoInfo(param1);
      }
      
      public function set activeBtn(param1:FilterButton) : void
      {
         var _loc2_:Object = this._204464502activeBtn;
         if(_loc2_ !== param1)
         {
            this._204464502activeBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"activeBtn",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get activeBtn() : FilterButton
      {
         return this._204464502activeBtn;
      }
   }
}

