package com.qeedoo.ui.view.compDragable
{
   import com.adobe.serialization.json.JSON;
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.ui.event.DressEvent;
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
   import mx.controls.Image;
   import mx.controls.Label;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.FlexEvent;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   import style.Assets;
   
   use namespace mx_internal;
   
   public class DressItem extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private var _1715996377selectImg:Image;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":160,
               "height":45,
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
                  "id":"dressName",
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
               })]
            };
         }
      });
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _3533310slot:Slot;
      
      private var _dressId:Number;
      
      private var _695368350dressName:Label;
      
      mx_internal var _watchers:Array = [];
      
      private var _1062418133activeState:Label;
      
      mx_internal var _bindings:Array = [];
      
      private var _selected:Boolean;
      
      private var _core:Core = Core.getInstance();
      
      public function DressItem()
      {
         super();
         mx_internal::_document = this;
         this.width = 160;
         this.height = 45;
         this.styleName = "InputContent";
         this.horizontalScrollPolicy = "off";
         this.verticalScrollPolicy = "off";
         this.addEventListener("creationComplete",___DressItem_Canvas1_creationComplete);
         this.addEventListener("rollOver",___DressItem_Canvas1_rollOver);
         this.addEventListener("rollOut",___DressItem_Canvas1_rollOut);
         this.addEventListener("click",___DressItem_Canvas1_click);
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         DressItem._watcherSetupUtil = param1;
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
      
      public function set dressName(param1:Label) : void
      {
         var _loc2_:Object = this._695368350dressName;
         if(_loc2_ !== param1)
         {
            this._695368350dressName = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"dressName",_loc2_,param1));
         }
      }
      
      private function _DressItem_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            dressName.filters = param1;
         },"dressName.filters");
         result[0] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            activeState.filters = param1;
         },"activeState.filters");
         result[1] = binding;
         binding = new Binding(this,function():Object
         {
            return Assets.SELECTED_IMG;
         },function(param1:Object):void
         {
            selectImg.source = param1;
         },"selectImg.source");
         result[2] = binding;
         return result;
      }
      
      private function _DressItem_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Assets.SELECTED_IMG;
      }
      
      public function updateView(param1:Number) : void
      {
         var _loc4_:Boolean = false;
         var _loc7_:Object = null;
         var _loc8_:Object = null;
         _dressId = param1;
         if(!_dressId)
         {
            this.cleanView();
            return;
         }
         var _loc2_:Object = GameData.d[GamePredef.TBL_DRESS][_dressId];
         if(!_loc2_)
         {
            this.cleanView();
            return;
         }
         var _loc3_:Object = GameData.d[GamePredef.TBL_EQUIPT_TEMPLATE][_loc2_.equiptId];
         if(!_loc3_)
         {
            this.cleanView();
            return;
         }
         if(_core.player.dressInfo)
         {
            _loc7_ = com.adobe.serialization.json.JSON.decode(_core.player.dressInfo);
            if((Boolean(_loc7_)) && Boolean(_loc7_.book))
            {
               _loc8_ = _loc7_.book;
               if(_loc8_[_dressId])
               {
                  _loc4_ = true;
               }
            }
         }
         var _loc5_:int = int(_loc3_.color);
         if(_loc5_ < 0)
         {
            _loc5_ = 0;
         }
         var _loc6_:* = _loc4_ ? GamePredef.MSG_ITEM_COLOR[_loc5_] : "#999999";
         dressName.htmlText = "<font color=\'" + _loc6_ + "\'>" + _loc3_.name + "</font>";
         activeState.htmlText = Language.DRESS_PANEL[_loc4_ ? 8 : 9];
         slot.clean();
         slot.slotData = _loc3_;
         slot.type = GamePredef.TBL_EQUIPT_TEMPLATE;
         slot.giid = _loc3_.id;
         slot.gray = !_loc4_;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:DressItem = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _DressItem_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_DressItemWatcherSetupUtil");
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
      
      public function ___DressItem_Canvas1_creationComplete(param1:FlexEvent) : void
      {
         onComplete(param1);
      }
      
      public function ___DressItem_Canvas1_rollOver(param1:MouseEvent) : void
      {
         slot.showTooltip();
      }
      
      public function get selected() : Boolean
      {
         return _selected;
      }
      
      public function cleanView() : void
      {
         _dressId = null;
         slot.clean();
         dressName.text = "";
         activeState.text = "";
         selectImg.visible = false;
      }
      
      [Bindable(event="propertyChange")]
      public function get slot() : Slot
      {
         return this._3533310slot;
      }
      
      private function clickHandler(param1:Event) : void
      {
         if(!_dressId)
         {
            return;
         }
         var _loc2_:DressEvent = new DressEvent(DressEvent.DRESS_CLICK);
         this.dispatchEvent(_loc2_);
      }
      
      [Bindable(event="propertyChange")]
      public function get selectImg() : Image
      {
         return this._1715996377selectImg;
      }
      
      [Bindable(event="propertyChange")]
      public function get dressName() : Label
      {
         return this._695368350dressName;
      }
      
      [Bindable(event="propertyChange")]
      public function get activeState() : Label
      {
         return this._1062418133activeState;
      }
      
      public function ___DressItem_Canvas1_click(param1:MouseEvent) : void
      {
         clickHandler(param1);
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
      
      public function get dressId() : Number
      {
         return _dressId;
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
      
      public function ___DressItem_Canvas1_rollOut(param1:MouseEvent) : void
      {
         slot.hideTooltip();
      }
      
      private function onComplete(param1:Event) : void
      {
         selectImg.visible = _selected;
      }
      
      public function set selected(param1:Boolean) : void
      {
         _selected = param1;
         if(selectImg)
         {
            selectImg.visible = param1;
         }
      }
   }
}

