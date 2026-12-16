package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.ui.view.comp.LinkTextArea;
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
   
   public class GameIntroPanel_inlineComponent2 extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      public var _GameIntroPanel_inlineComponent2_LinkTextArea1:LinkTextArea;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindings:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {"childDescriptors":[new UIComponentDescriptor({
               "type":LinkTextArea,
               "id":"_GameIntroPanel_inlineComponent2_LinkTextArea1",
               "stylesFactory":function():void
               {
                  this.horizontalCenter = "0";
                  this.borderStyle = "none";
                  this.backgroundAlpha = 0;
               },
               "propertiesFactory":function():Object
               {
                  return {
                     "height":20,
                     "horizontalScrollPolicy":"off",
                     "verticalScrollPolicy":"off"
                  };
               }
            })]};
         }
      });
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _88844982outerDocument:GameIntroPanel;
      
      mx_internal var _watchers:Array = [];
      
      public function GameIntroPanel_inlineComponent2()
      {
         super();
         mx_internal::_document = this;
         this.percentWidth = 100;
         this.verticalScrollPolicy = "off";
         this.horizontalScrollPolicy = "off";
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         GameIntroPanel_inlineComponent2._watcherSetupUtil = param1;
      }
      
      [Bindable(event="propertyChange")]
      public function get outerDocument() : GameIntroPanel
      {
         return this._88844982outerDocument;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:GameIntroPanel_inlineComponent2 = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _GameIntroPanel_inlineComponent2_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_GameIntroPanel_inlineComponent2WatcherSetupUtil");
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
      
      public function set outerDocument(param1:GameIntroPanel) : void
      {
         var _loc2_:Object = this._88844982outerDocument;
         if(_loc2_ !== param1)
         {
            this._88844982outerDocument = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"outerDocument",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_inlineComponent2_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = data.npcStr;
      }
      
      private function _GameIntroPanel_inlineComponent2_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = data.npcStr;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_inlineComponent2_LinkTextArea1.htmlText = param1;
         },"_GameIntroPanel_inlineComponent2_LinkTextArea1.htmlText");
         result[0] = binding;
         return result;
      }
   }
}

