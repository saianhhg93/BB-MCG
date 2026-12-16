package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.ui.view.comp.BasicGlowButton;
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
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class WeddingBookPanel_inlineComponent1 extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindings:Array = [];
      
      mx_internal var _watchers:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {"childDescriptors":[new UIComponentDescriptor({
               "type":BasicGlowButton,
               "id":"_WeddingBookPanel_inlineComponent1_BasicGlowButton1",
               "events":{"click":"___WeddingBookPanel_inlineComponent1_BasicGlowButton1_click"},
               "propertiesFactory":function():Object
               {
                  return {"styleName":"BtnNormalRed"};
               }
            })]};
         }
      });
      
      private var _88844982outerDocument:WeddingBookPanel;
      
      public var _WeddingBookPanel_inlineComponent1_BasicGlowButton1:BasicGlowButton;
      
      public function WeddingBookPanel_inlineComponent1()
      {
         super();
         mx_internal::_document = this;
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         WeddingBookPanel_inlineComponent1._watcherSetupUtil = param1;
      }
      
      [Bindable(event="propertyChange")]
      public function get outerDocument() : WeddingBookPanel
      {
         return this._88844982outerDocument;
      }
      
      private function _WeddingBookPanel_inlineComponent1_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.WEDDING_BOOK_PANEL_U[11];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _WeddingBookPanel_inlineComponent1_BasicGlowButton1.label = param1;
         },"_WeddingBookPanel_inlineComponent1_BasicGlowButton1.label");
         result[0] = binding;
         return result;
      }
      
      public function ___WeddingBookPanel_inlineComponent1_BasicGlowButton1_click(param1:MouseEvent) : void
      {
         enterWeddingHall();
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:WeddingBookPanel_inlineComponent1 = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _WeddingBookPanel_inlineComponent1_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_WeddingBookPanel_inlineComponent1WatcherSetupUtil");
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
      
      private function _WeddingBookPanel_inlineComponent1_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = Language.WEDDING_BOOK_PANEL_U[11];
      }
      
      private function enterWeddingHall() : void
      {
         Core.getInstance().remote.enterWeddingHall(data.cid);
      }
      
      public function set outerDocument(param1:WeddingBookPanel) : void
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

