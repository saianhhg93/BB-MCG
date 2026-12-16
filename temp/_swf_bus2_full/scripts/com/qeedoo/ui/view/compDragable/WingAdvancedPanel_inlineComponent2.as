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
   import mx.containers.Canvas;
   import mx.controls.CheckBox;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class WingAdvancedPanel_inlineComponent2 extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      public var _WingAdvancedPanel_inlineComponent2_CheckBox1:CheckBox;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      mx_internal var _bindings:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":40,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":CheckBox,
                  "id":"_WingAdvancedPanel_inlineComponent2_CheckBox1",
                  "events":{"click":"___WingAdvancedPanel_inlineComponent2_CheckBox1_click"},
                  "stylesFactory":function():void
                  {
                     this.horizontalCenter = "0";
                  }
               })]
            };
         }
      });
      
      private var _88844982outerDocument:WingAdvancedPanel;
      
      mx_internal var _watchers:Array = [];
      
      public function WingAdvancedPanel_inlineComponent2()
      {
         super();
         mx_internal::_document = this;
         this.width = 40;
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         WingAdvancedPanel_inlineComponent2._watcherSetupUtil = param1;
      }
      
      private function _WingAdvancedPanel_inlineComponent2_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = data.selected;
      }
      
      private function _WingAdvancedPanel_inlineComponent2_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Boolean
         {
            return data.selected;
         },function(param1:Boolean):void
         {
            _WingAdvancedPanel_inlineComponent2_CheckBox1.selected = param1;
         },"_WingAdvancedPanel_inlineComponent2_CheckBox1.selected");
         result[0] = binding;
         return result;
      }
      
      public function ___WingAdvancedPanel_inlineComponent2_CheckBox1_click(param1:MouseEvent) : void
      {
         parentDocument.onCheckClick(data);
      }
      
      [Bindable(event="propertyChange")]
      public function get outerDocument() : WingAdvancedPanel
      {
         return this._88844982outerDocument;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:WingAdvancedPanel_inlineComponent2 = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _WingAdvancedPanel_inlineComponent2_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_WingAdvancedPanel_inlineComponent2WatcherSetupUtil");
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
      
      public function set outerDocument(param1:WingAdvancedPanel) : void
      {
         var _loc2_:Object = this._88844982outerDocument;
         if(_loc2_ !== param1)
         {
            this._88844982outerDocument = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"outerDocument",_loc2_,param1));
         }
      }
   }
}

