package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.ui.view.comp.BasicGlowButton;
   import com.qeedoo.ui.view.comp.BasicTitleCanvas;
   import com.qeedoo.ui.view.comp.DelayButton;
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
   import mx.containers.HBox;
   import mx.containers.VBox;
   import mx.controls.Label;
   import mx.controls.TextInput;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   import mx.managers.PopUpManager;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class GrouponSendPanel extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private static var _instance:GrouponSendPanel;
      
      private var _1247465186sendType:Label;
      
      public var _GrouponSendPanel_DelayButton1:DelayButton;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _1247263283sendName:TextInput;
      
      private var _1247092271sendHint:Label;
      
      mx_internal var _watchers:Array = [];
      
      public var _GrouponSendPanel_BasicGlowButton1:BasicGlowButton;
      
      private var _itemId:String;
      
      mx_internal var _bindings:Array = [];
      
      public var _GrouponSendPanel_BasicTitleCanvas1:BasicTitleCanvas;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":250,
               "height":180,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":BasicTitleCanvas,
                  "id":"_GrouponSendPanel_BasicTitleCanvas1",
                  "propertiesFactory":function():Object
                  {
                     return {"closeFunc":closeHandler};
                  }
               }),new UIComponentDescriptor({
                  "type":VBox,
                  "stylesFactory":function():void
                  {
                     this.horizontalAlign = "center";
                     this.horizontalCenter = "0";
                     this.verticalGap = 20;
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "y":45,
                        "mouseEnabled":false,
                        "childDescriptors":[new UIComponentDescriptor({
                           "type":Label,
                           "id":"sendHint",
                           "stylesFactory":function():void
                           {
                              this.color = 16777215;
                           }
                        }),new UIComponentDescriptor({
                           "type":HBox,
                           "stylesFactory":function():void
                           {
                              this.verticalAlign = "middle";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "mouseEnabled":false,
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"sendType",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {"mouseEnabled":false};
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":TextInput,
                                    "id":"sendName",
                                    "propertiesFactory":function():Object
                                    {
                                       return {"width":130};
                                    }
                                 })]
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":HBox,
                           "stylesFactory":function():void
                           {
                              this.horizontalGap = 30;
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "mouseEnabled":false,
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":DelayButton,
                                    "id":"_GrouponSendPanel_DelayButton1",
                                    "events":{"click":"___GrouponSendPanel_DelayButton1_click"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "clickDelay":2000,
                                          "styleName":"CrystalYellowButton",
                                          "width":80,
                                          "height":30
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":BasicGlowButton,
                                    "id":"_GrouponSendPanel_BasicGlowButton1",
                                    "events":{"click":"___GrouponSendPanel_BasicGlowButton1_click"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "styleName":"CrystalYellowButton",
                                          "width":80,
                                          "height":30
                                       };
                                    }
                                 })]
                              };
                           }
                        })]
                     };
                  }
               })]
            };
         }
      });
      
      private var _core:Core = Core.getInstance();
      
      public function GrouponSendPanel()
      {
         super();
         mx_internal::_document = this;
         this.width = 250;
         this.height = 180;
         this.clipContent = false;
         this.styleName = "StandardContent";
      }
      
      public static function get instance() : GrouponSendPanel
      {
         _instance = _instance || new GrouponSendPanel();
         return _instance;
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         GrouponSendPanel._watcherSetupUtil = param1;
      }
      
      public function set sendType(param1:Label) : void
      {
         var _loc2_:Object = this._1247465186sendType;
         if(_loc2_ !== param1)
         {
            this._1247465186sendType = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sendType",_loc2_,param1));
         }
      }
      
      public function updateView(param1:String) : void
      {
         _itemId = param1;
      }
      
      public function ___GrouponSendPanel_BasicGlowButton1_click(param1:MouseEvent) : void
      {
         sendName.text = "";
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:GrouponSendPanel = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _GrouponSendPanel_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_GrouponSendPanelWatcherSetupUtil");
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
      
      public function set sendHint(param1:Label) : void
      {
         var _loc2_:Object = this._1247092271sendHint;
         if(_loc2_ !== param1)
         {
            this._1247092271sendHint = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sendHint",_loc2_,param1));
         }
      }
      
      private function _GrouponSendPanel_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.GROUPON_PANEL[37];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GrouponSendPanel_BasicTitleCanvas1.text = param1;
         },"_GrouponSendPanel_BasicTitleCanvas1.text");
         result[0] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.GROUPON_PANEL[27];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            sendHint.text = param1;
         },"sendHint.text");
         result[1] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_SHADOW_TEXT];
         },function(param1:Array):void
         {
            sendHint.filters = param1;
         },"sendHint.filters");
         result[2] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.GROUPON_PANEL[28];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            sendType.text = param1;
         },"sendType.text");
         result[3] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_SHADOW_TEXT];
         },function(param1:Array):void
         {
            sendType.filters = param1;
         },"sendType.filters");
         result[4] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_SHADOW_TEXT];
         },function(param1:Array):void
         {
            sendName.filters = param1;
         },"sendName.filters");
         result[5] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.GROUPON_PANEL[25];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GrouponSendPanel_DelayButton1.label = param1;
         },"_GrouponSendPanel_DelayButton1.label");
         result[6] = binding;
         binding = new Binding(this,function():Boolean
         {
            return sendName.text;
         },function(param1:Boolean):void
         {
            _GrouponSendPanel_DelayButton1.enabled = param1;
         },"_GrouponSendPanel_DelayButton1.enabled");
         result[7] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_TITLE];
         },function(param1:Array):void
         {
            _GrouponSendPanel_DelayButton1.filters = param1;
         },"_GrouponSendPanel_DelayButton1.filters");
         result[8] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.GROUPON_PANEL[26];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GrouponSendPanel_BasicGlowButton1.label = param1;
         },"_GrouponSendPanel_BasicGlowButton1.label");
         result[9] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_TITLE];
         },function(param1:Array):void
         {
            _GrouponSendPanel_BasicGlowButton1.filters = param1;
         },"_GrouponSendPanel_BasicGlowButton1.filters");
         result[10] = binding;
         return result;
      }
      
      private function sendHandler(param1:Event) : void
      {
         param1.stopImmediatePropagation();
         _core.remote.call("sendGiftTo",null,sendName.text,_itemId);
      }
      
      public function ___GrouponSendPanel_DelayButton1_click(param1:MouseEvent) : void
      {
         sendHandler(param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get sendHint() : Label
      {
         return this._1247092271sendHint;
      }
      
      private function closeHandler() : void
      {
         PopUpManager.removePopUp(this);
      }
      
      public function set sendName(param1:TextInput) : void
      {
         var _loc2_:Object = this._1247263283sendName;
         if(_loc2_ !== param1)
         {
            this._1247263283sendName = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sendName",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sendType() : Label
      {
         return this._1247465186sendType;
      }
      
      [Bindable(event="propertyChange")]
      public function get sendName() : TextInput
      {
         return this._1247263283sendName;
      }
      
      private function _GrouponSendPanel_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = Language.GROUPON_PANEL[37];
         _loc1_ = Language.GROUPON_PANEL[27];
         _loc1_ = [GamePredef.FILTER_SHADOW_TEXT];
         _loc1_ = Language.GROUPON_PANEL[28];
         _loc1_ = [GamePredef.FILTER_SHADOW_TEXT];
         _loc1_ = [GamePredef.FILTER_SHADOW_TEXT];
         _loc1_ = Language.GROUPON_PANEL[25];
         _loc1_ = sendName.text;
         _loc1_ = [GamePredef.FILTER_TITLE];
         _loc1_ = Language.GROUPON_PANEL[26];
         _loc1_ = [GamePredef.FILTER_TITLE];
      }
   }
}

