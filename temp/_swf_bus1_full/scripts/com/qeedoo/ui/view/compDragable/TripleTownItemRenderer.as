package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.predef.GamePredef;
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
   import mx.controls.listClasses.IListItemRenderer;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class TripleTownItemRenderer extends Canvas implements IBindingClient, IListItemRenderer
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private var _1106754295leader:Label;
      
      private var _1077769574member:Label;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _109264530score:Label;
      
      mx_internal var _watchers:Array = [];
      
      private var _1480355228_color:uint;
      
      private var _100346066index:Label;
      
      mx_internal var _bindings:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "height":22,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":Label,
                  "id":"index",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "0";
                     this.textAlign = "center";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {"width":70};
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"leader",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "0";
                     this.textAlign = "center";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":70,
                        "width":164
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"member",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "0";
                     this.textAlign = "center";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":234,
                        "width":96
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"score",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "0";
                     this.textAlign = "center";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":330,
                        "width":70
                     };
                  }
               })]
            };
         }
      });
      
      public function TripleTownItemRenderer()
      {
         super();
         mx_internal::_document = this;
         this.height = 22;
         this.clipContent = false;
         this.horizontalScrollPolicy = "off";
         this.verticalScrollPolicy = "off";
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         TripleTownItemRenderer._watcherSetupUtil = param1;
      }
      
      private function _TripleTownItemRenderer_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = [GamePredef.FILTER_GLOW_HIGHBLACK];
         _loc1_ = _color;
         _loc1_ = [GamePredef.FILTER_GLOW_HIGHBLACK];
         _loc1_ = _color;
         _loc1_ = [GamePredef.FILTER_GLOW_HIGHBLACK];
         _loc1_ = _color;
         _loc1_ = [GamePredef.FILTER_GLOW_HIGHBLACK];
         _loc1_ = _color;
      }
      
      private function set _color(param1:uint) : void
      {
         var _loc2_:Object = this._1480355228_color;
         if(_loc2_ !== param1)
         {
            this._1480355228_color = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"_color",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get leader() : Label
      {
         return this._1106754295leader;
      }
      
      [Bindable(event="propertyChange")]
      public function get index() : Label
      {
         return this._100346066index;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:TripleTownItemRenderer = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _TripleTownItemRenderer_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_TripleTownItemRendererWatcherSetupUtil");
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
      
      public function set leader(param1:Label) : void
      {
         var _loc2_:Object = this._1106754295leader;
         if(_loc2_ !== param1)
         {
            this._1106754295leader = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"leader",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get member() : Label
      {
         return this._1077769574member;
      }
      
      public function set index(param1:Label) : void
      {
         var _loc2_:Object = this._100346066index;
         if(_loc2_ !== param1)
         {
            this._100346066index = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"index",_loc2_,param1));
         }
      }
      
      public function set score(param1:Label) : void
      {
         var _loc2_:Object = this._109264530score;
         if(_loc2_ !== param1)
         {
            this._109264530score = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"score",_loc2_,param1));
         }
      }
      
      public function set member(param1:Label) : void
      {
         var _loc2_:Object = this._1077769574member;
         if(_loc2_ !== param1)
         {
            this._1077769574member = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"member",_loc2_,param1));
         }
      }
      
      private function _TripleTownItemRenderer_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_HIGHBLACK];
         },function(param1:Array):void
         {
            index.filters = param1;
         },"index.filters");
         result[0] = binding;
         binding = new Binding(this,function():uint
         {
            return _color;
         },function(param1:uint):void
         {
            index.setStyle("color",param1);
         },"index.color");
         result[1] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_HIGHBLACK];
         },function(param1:Array):void
         {
            leader.filters = param1;
         },"leader.filters");
         result[2] = binding;
         binding = new Binding(this,function():uint
         {
            return _color;
         },function(param1:uint):void
         {
            leader.setStyle("color",param1);
         },"leader.color");
         result[3] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_HIGHBLACK];
         },function(param1:Array):void
         {
            member.filters = param1;
         },"member.filters");
         result[4] = binding;
         binding = new Binding(this,function():uint
         {
            return _color;
         },function(param1:uint):void
         {
            member.setStyle("color",param1);
         },"member.color");
         result[5] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_HIGHBLACK];
         },function(param1:Array):void
         {
            score.filters = param1;
         },"score.filters");
         result[6] = binding;
         binding = new Binding(this,function():uint
         {
            return _color;
         },function(param1:uint):void
         {
            score.setStyle("color",param1);
         },"score.color");
         result[7] = binding;
         return result;
      }
      
      override public function set data(param1:Object) : void
      {
         super.data = param1;
         if(!param1)
         {
            return;
         }
         index.htmlText = param1.id;
         leader.htmlText = param1.leader;
         member.htmlText = param1.member;
         score.htmlText = param1.score;
         _color = int(param1.id) % 2 == 0 ? 16750848 : 16777215;
         var _loc2_:uint = int(param1.id) % 2 == 0 ? 6710886 : 3355443;
         this.graphics.clear();
         this.graphics.lineStyle(1,65535);
         this.graphics.beginFill(_loc2_);
         this.graphics.drawRect(-2,-2,398,height + 4);
         this.graphics.endFill();
      }
      
      [Bindable(event="propertyChange")]
      private function get _color() : uint
      {
         return this._1480355228_color;
      }
      
      [Bindable(event="propertyChange")]
      public function get score() : Label
      {
         return this._109264530score;
      }
   }
}

