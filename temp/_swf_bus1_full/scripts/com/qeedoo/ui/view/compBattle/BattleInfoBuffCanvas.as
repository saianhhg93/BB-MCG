package com.qeedoo.ui.view.compBattle
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.ui.resource.ResManager;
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
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class BattleInfoBuffCanvas extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private var _104387img:Image;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      private var _109446num:Label;
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _3560248tips:String = "";
      
      mx_internal var _watchers:Array = [];
      
      mx_internal var _bindings:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":16,
               "height":16,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":Image,
                  "id":"img",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "scaleX":0.5,
                        "scaleY":0.5
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"num",
                  "stylesFactory":function():void
                  {
                     this.fontSize = 14;
                     this.color = 16777215;
                     this.fontWeight = "bold";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":2,
                        "y":0,
                        "width":16,
                        "height":16
                     };
                  }
               })]
            };
         }
      });
      
      public function BattleInfoBuffCanvas()
      {
         super();
         mx_internal::_document = this;
         this.width = 16;
         this.height = 16;
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         BattleInfoBuffCanvas._watcherSetupUtil = param1;
      }
      
      private function _BattleInfoBuffCanvas_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = tips;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            num.toolTip = param1;
         },"num.toolTip");
         result[0] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT2];
         },function(param1:Array):void
         {
            num.filters = param1;
         },"num.filters");
         result[1] = binding;
         return result;
      }
      
      [Bindable(event="propertyChange")]
      public function get img() : Image
      {
         return this._104387img;
      }
      
      public function set img(param1:Image) : void
      {
         var _loc2_:Object = this._104387img;
         if(_loc2_ !== param1)
         {
            this._104387img = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"img",_loc2_,param1));
         }
      }
      
      private function _BattleInfoBuffCanvas_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = tips;
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT2];
      }
      
      [Bindable(event="propertyChange")]
      public function get num() : Label
      {
         return this._109446num;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:BattleInfoBuffCanvas = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _BattleInfoBuffCanvas_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compBattle_BattleInfoBuffCanvasWatcherSetupUtil");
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
      
      public function set num(param1:Label) : void
      {
         var _loc2_:Object = this._109446num;
         if(_loc2_ !== param1)
         {
            this._109446num = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"num",_loc2_,param1));
         }
      }
      
      private function set tips(param1:String) : void
      {
         var _loc2_:Object = this._3560248tips;
         if(_loc2_ !== param1)
         {
            this._3560248tips = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tips",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      private function get tips() : String
      {
         return this._3560248tips;
      }
      
      public function set refresh(param1:Object) : void
      {
         img.source = ResManager.getIconUrl(param1.data.iconCode);
         num.text = param1.keepRound;
         tips = param1.data.name + Language.BUFFCANVAS_S[0] + param1.data.level + "\n" + param1.data.description + Language.BUFFCANVAS_S[1] + param1.keepRound;
      }
   }
}

