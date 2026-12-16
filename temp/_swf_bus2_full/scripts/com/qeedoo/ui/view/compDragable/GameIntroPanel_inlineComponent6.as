package com.qeedoo.ui.view.compDragable
{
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
   import mx.controls.Text;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class GameIntroPanel_inlineComponent6 extends Text implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindings:Array = [];
      
      mx_internal var _watchers:Array = [];
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _88844982outerDocument:GameIntroPanel;
      
      public function GameIntroPanel_inlineComponent6()
      {
         super();
         this.selectable = false;
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         GameIntroPanel_inlineComponent6._watcherSetupUtil = param1;
      }
      
      public function set outerDocument(param1:GameIntroPanel) : void
      {
         var _loc2_:Object = this._88844982outerDocument;
         if(_loc2_ !== param1)
         {
            this._88844982outerDocument = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"outerDocument",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_inlineComponent6_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():uint
         {
            return data._st == 0 ? 16777215 : 65280;
         },function(param1:uint):void
         {
            this.setStyle("color",param1);
         },"this.color");
         result[0] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = data.info;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            this.toolTip = param1;
         },"this.toolTip");
         result[1] = binding;
         return result;
      }
      
      private function _GameIntroPanel_inlineComponent6_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = data._st == 0 ? 16777215 : 65280;
         _loc1_ = data.info;
      }
      
      [Bindable(event="propertyChange")]
      public function get outerDocument() : GameIntroPanel
      {
         return this._88844982outerDocument;
      }
      
      override public function initialize() : void
      {
         var i:uint;
         var target:GameIntroPanel_inlineComponent6 = null;
         var watcherSetupUtilClass:Object = null;
         var bindings:Array = _GameIntroPanel_inlineComponent6_bindingsSetup();
         var watchers:Array = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_GameIntroPanel_inlineComponent6WatcherSetupUtil");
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
   }
}

