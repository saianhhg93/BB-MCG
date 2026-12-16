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
   import mx.controls.LinkButton;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class DailyActPanel_inlineComponent3 extends LinkButton implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindings:Array = [];
      
      mx_internal var _watchers:Array = [];
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _88844982outerDocument:DailyActPanel;
      
      public function DailyActPanel_inlineComponent3()
      {
         super();
         if(!this.styleDeclaration)
         {
            this.styleDeclaration = new CSSStyleDeclaration();
         }
         this.styleDeclaration.defaultFactory = function():void
         {
            this.color = 16711680;
            this.textDecoration = "underline";
            this.fontSize = 12;
            this.fontWeight = "normal";
         };
         this.addEventListener("click",___DailyActPanel_inlineComponent3_LinkButton1_click);
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         DailyActPanel_inlineComponent3._watcherSetupUtil = param1;
      }
      
      public function set outerDocument(param1:DailyActPanel) : void
      {
         var _loc2_:Object = this._88844982outerDocument;
         if(_loc2_ !== param1)
         {
            this._88844982outerDocument = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"outerDocument",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get outerDocument() : DailyActPanel
      {
         return this._88844982outerDocument;
      }
      
      public function ___DailyActPanel_inlineComponent3_LinkButton1_click(param1:MouseEvent) : void
      {
         outerDocument.DBLinkClickEvent(data);
      }
      
      private function _DailyActPanel_inlineComponent3_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = data._npc;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            this.label = param1;
         },"this.label");
         result[0] = binding;
         return result;
      }
      
      override public function initialize() : void
      {
         var i:uint;
         var target:DailyActPanel_inlineComponent3 = null;
         var watcherSetupUtilClass:Object = null;
         var bindings:Array = _DailyActPanel_inlineComponent3_bindingsSetup();
         var watchers:Array = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_DailyActPanel_inlineComponent3WatcherSetupUtil");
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
      
      private function _DailyActPanel_inlineComponent3_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = data._npc;
      }
   }
}

