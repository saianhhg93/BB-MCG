package com.qeedoo.ui.view.compDragable
{
   import com.adobe.serialization.json.JSON;
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.game.utils.JSONUtil;
   import com.qeedoo.ui.event.DecoEvent;
   import com.qeedoo.ui.view.comp.PageSelectorOnly;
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
   import mx.controls.Label;
   import mx.core.UIComponent;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.FlexEvent;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class DecorateDisplay extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private static const PAGE_NUM:int = 4;
      
      private var _490725074decoItem2:DecorateItem;
      
      mx_internal var _watchers:Array = [];
      
      public var position:Number;
      
      private var _607339634pageSelector:PageSelectorOnly;
      
      public var decoCall:Function;
      
      private var _curPage:int = 1;
      
      private var _490725075decoItem3:DecorateItem;
      
      public var decoAll:Array;
      
      public var decoArray:Array = new Array();
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _490725072decoItem0:DecorateItem;
      
      private var _1870010120titleTxt:Label;
      
      mx_internal var _bindings:Array = [];
      
      private var _490725073decoItem1:DecorateItem;
      
      private var _totalPage:int;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":185,
               "height":320,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":Canvas,
                  "stylesFactory":function():void
                  {
                     this.horizontalCenter = "0";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "styleName":"StandardTitle",
                        "mouseEnabled":false,
                        "y":4,
                        "width":160,
                        "height":15,
                        "mouseChildren":false,
                        "childDescriptors":[new UIComponentDescriptor({
                           "type":Label,
                           "id":"titleTxt",
                           "stylesFactory":function():void
                           {
                              this.color = 16776960;
                              this.textAlign = "center";
                              this.horizontalCenter = "0";
                           }
                        })]
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":DecorateItem,
                  "id":"decoItem0",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":10,
                        "y":28
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":DecorateItem,
                  "id":"decoItem1",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":10,
                        "y":91
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":DecorateItem,
                  "id":"decoItem2",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":10,
                        "y":154
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":DecorateItem,
                  "id":"decoItem3",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":10,
                        "y":217
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":PageSelectorOnly,
                  "id":"pageSelector",
                  "stylesFactory":function():void
                  {
                     this.bottom = "10";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":15,
                        "changeCall":updatePage
                     };
                  }
               })]
            };
         }
      });
      
      public var _core:Core = Core.getInstance();
      
      public function DecorateDisplay()
      {
         super();
         mx_internal::_document = this;
         this.width = 185;
         this.height = 320;
         this.styleName = "CanvasBorder";
         this.addEventListener("creationComplete",___DecorateDisplay_Canvas1_creationComplete);
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         DecorateDisplay._watcherSetupUtil = param1;
      }
      
      public function updateView() : void
      {
         var _loc1_:Number = activeShowNumByPosition(this.position);
         var _loc2_:Number = position ? decoArray.length : decoAll.length;
         titleTxt.text = Language.DECORATE_PANEL[12] + "(" + _loc1_ + "/" + _loc2_ + ")";
         _totalPage = pageSelector.totalPage = Math.ceil(_loc2_ / PAGE_NUM);
         _curPage = pageSelector.curPage;
         var _loc3_:Number = (_curPage - 1) * 4;
         var _loc4_:Number = 0;
         var _loc5_:int = 0;
         while(_loc5_ < PAGE_NUM)
         {
            if(this.position == 0)
            {
               if(_loc3_ + _loc5_ >= decoAll.length)
               {
                  (this["decoItem" + _loc5_] as UIComponent).visible = false;
               }
               else
               {
                  _loc4_ = Number(decoAll[_loc3_ + _loc5_].id);
                  (this["decoItem" + _loc5_] as DecorateItem).updateView(_loc4_);
                  if(!(this["decoItem" + _loc5_] as UIComponent).visible)
                  {
                     (this["decoItem" + _loc5_] as UIComponent).visible = true;
                  }
               }
            }
            else if(_loc3_ + _loc5_ >= decoArray.length)
            {
               (this["decoItem" + _loc5_] as UIComponent).visible = false;
            }
            else
            {
               _loc4_ = Number(decoArray[_loc3_ + _loc5_].id);
               (this["decoItem" + _loc5_] as DecorateItem).updateView(_loc4_);
               if(!(this["decoItem" + _loc5_] as UIComponent).visible)
               {
                  (this["decoItem" + _loc5_] as UIComponent).visible = true;
               }
            }
            _loc5_++;
         }
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:DecorateDisplay = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _DecorateDisplay_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_DecorateDisplayWatcherSetupUtil");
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
      
      [Bindable(event="propertyChange")]
      public function get pageSelector() : PageSelectorOnly
      {
         return this._607339634pageSelector;
      }
      
      public function set pageSelector(param1:PageSelectorOnly) : void
      {
         var _loc2_:Object = this._607339634pageSelector;
         if(_loc2_ !== param1)
         {
            this._607339634pageSelector = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageSelector",_loc2_,param1));
         }
      }
      
      public function set decoItem0(param1:DecorateItem) : void
      {
         var _loc2_:Object = this._490725072decoItem0;
         if(_loc2_ !== param1)
         {
            this._490725072decoItem0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoItem0",_loc2_,param1));
         }
      }
      
      private function _DecorateDisplay_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
      }
      
      public function set decoItem2(param1:DecorateItem) : void
      {
         var _loc2_:Object = this._490725074decoItem2;
         if(_loc2_ !== param1)
         {
            this._490725074decoItem2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoItem2",_loc2_,param1));
         }
      }
      
      private function _DecorateDisplay_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            titleTxt.filters = param1;
         },"titleTxt.filters");
         result[0] = binding;
         return result;
      }
      
      public function ___DecorateDisplay_Canvas1_creationComplete(param1:FlexEvent) : void
      {
         onComplete();
      }
      
      public function set decoItem1(param1:DecorateItem) : void
      {
         var _loc2_:Object = this._490725073decoItem1;
         if(_loc2_ !== param1)
         {
            this._490725073decoItem1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoItem1",_loc2_,param1));
         }
      }
      
      private function onComplete() : void
      {
         var _loc1_:Object = null;
         decoAll = (GameData.d[GamePredef.TBL_DECO_SHOW] as Array).slice(1);
         trace("魂器display创建完毕--------------");
         if(!position)
         {
            decoAll.sortOn("position");
         }
         else
         {
            for each(_loc1_ in decoAll)
            {
               if(_loc1_["position"] == position)
               {
                  decoArray.push(_loc1_);
               }
            }
         }
         (this["decoItem" + 0] as DecorateItem).selected = true;
         addEventListener(DecoEvent.DECO_CLICK,decoHandler);
         trace("hasEvENTlISTENER:>>>" + this.hasEventListener(DecoEvent.DECO_CLICK));
      }
      
      public function set decoItem3(param1:DecorateItem) : void
      {
         var _loc2_:Object = this._490725075decoItem3;
         if(_loc2_ !== param1)
         {
            this._490725075decoItem3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoItem3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get decoItem0() : DecorateItem
      {
         return this._490725072decoItem0;
      }
      
      [Bindable(event="propertyChange")]
      public function get decoItem1() : DecorateItem
      {
         return this._490725073decoItem1;
      }
      
      [Bindable(event="propertyChange")]
      public function get decoItem2() : DecorateItem
      {
         return this._490725074decoItem2;
      }
      
      private function decoHandler(param1:DecoEvent) : void
      {
         trace("接受到decoitem的点击事件！------------");
         if(!(param1.target is DecorateItem))
         {
            return;
         }
         var _loc2_:DecorateItem = param1.target as DecorateItem;
         if(!_loc2_.decoId)
         {
            return;
         }
         var _loc3_:int = 0;
         while(_loc3_ < PAGE_NUM)
         {
            (this["decoItem" + _loc3_] as DecorateItem).selected = false;
            _loc3_++;
         }
         trace("让选中的decoitem显示光环------------");
         _loc2_.selected = true;
         decoCall && decoCall(_loc2_.decoId);
      }
      
      [Bindable(event="propertyChange")]
      public function get decoItem3() : DecorateItem
      {
         return this._490725075decoItem3;
      }
      
      private function activeShowNumByPosition(param1:Number) : Number
      {
         var _loc3_:Object = null;
         var _loc4_:Object = null;
         var _loc5_:Object = null;
         var _loc2_:Number = 0;
         switch(param1)
         {
            case 0:
               for(_loc4_ in _core.player.decoInfo)
               {
                  _loc3_ = com.adobe.serialization.json.JSON.decode(JSONUtil.JSONfy(_core.player.decoInfo[_loc4_].activeFlag));
                  for(_loc5_ in _loc3_["s"])
                  {
                     _loc2_++;
                  }
               }
               break;
            case 1:
               _loc3_ = com.adobe.serialization.json.JSON.decode(JSONUtil.JSONfy(_core.player.decoInfo[param1].activeFlag));
               for(_loc5_ in _loc3_["s"])
               {
                  _loc2_++;
               }
               break;
            case 2:
               _loc3_ = com.adobe.serialization.json.JSON.decode(JSONUtil.JSONfy(_core.player.decoInfo[param1].activeFlag));
               for(_loc5_ in _loc3_["s"])
               {
                  _loc2_++;
               }
               break;
            case 3:
               _loc3_ = com.adobe.serialization.json.JSON.decode(JSONUtil.JSONfy(_core.player.decoInfo[param1].activeFlag));
               for(_loc5_ in _loc3_["s"])
               {
                  _loc2_++;
               }
               break;
            case 4:
               _loc3_ = com.adobe.serialization.json.JSON.decode(JSONUtil.JSONfy(_core.player.decoInfo[param1].activeFlag));
               for(_loc5_ in _loc3_["s"])
               {
                  _loc2_++;
               }
         }
         return _loc2_;
      }
      
      public function set titleTxt(param1:Label) : void
      {
         var _loc2_:Object = this._1870010120titleTxt;
         if(_loc2_ !== param1)
         {
            this._1870010120titleTxt = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"titleTxt",_loc2_,param1));
         }
      }
      
      public function updatePage() : void
      {
         trace("**********更新页面*******");
         this.updateView();
      }
      
      [Bindable(event="propertyChange")]
      public function get titleTxt() : Label
      {
         return this._1870010120titleTxt;
      }
   }
}

