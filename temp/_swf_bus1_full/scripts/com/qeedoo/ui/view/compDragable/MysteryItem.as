package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.ui.utils.LanguageUtil;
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
   import mx.controls.TextInput;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class MysteryItem extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      mx_internal var _watchers:Array = [];
      
      private var _2128961247scoreText:Label;
      
      private var _scoreIdx:int = -1;
      
      mx_internal var _bindings:Array = [];
      
      public var changeCall:Function;
      
      private var _1706957847inputText:TextInput;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":270,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":Label,
                  "id":"scoreText",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "0";
                     this.color = 16777215;
                     this.textAlign = "center";
                  }
               }),new UIComponentDescriptor({
                  "type":TextInput,
                  "id":"inputText",
                  "events":{"change":"__inputText_change"},
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "0";
                     this.right = "0";
                     this.textAlign = "right";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "restrict":"0-9",
                        "width":80,
                        "height":20
                     };
                  }
               })]
            };
         }
      });
      
      private var _core:Core = Core.getInstance();
      
      public function MysteryItem()
      {
         super();
         mx_internal::_document = this;
         this.horizontalScrollPolicy = "off";
         this.verticalScrollPolicy = "off";
         this.clipContent = false;
         this.width = 270;
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         MysteryItem._watcherSetupUtil = param1;
      }
      
      private function changeInput(param1:Number) : void
      {
         inputText.text = String(param1);
         changeCall && changeCall(this);
      }
      
      private function _MysteryItem_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
      }
      
      public function updateView(param1:int, param2:Number) : void
      {
         _scoreIdx = param1;
         if(_scoreIdx < 0 || !Language.MYSTERY_FURNACE_PANEL[8][_scoreIdx])
         {
            this.cleanView();
            return;
         }
         this.visible = true;
         var _loc3_:Object = Language.MYSTERY_FURNACE_PANEL[8][_scoreIdx];
         var _loc4_:Number = Number(Number(_core.player[_loc3_.score]) || 0);
         if(param2 < 0 || param2 > _loc4_)
         {
            param2 = _loc4_;
         }
         scoreText.htmlText = _loc3_.name + LanguageUtil.replace(Language.MYSTERY_FURNACE_PANEL[9],{"num":_loc4_});
         inputText.text = String(param2);
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:MysteryItem = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _MysteryItem_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_MysteryItemWatcherSetupUtil");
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
      
      public function cleanView() : void
      {
         _scoreIdx = -1;
         this.visible = false;
         this.changeInput(0);
         scoreText.htmlText = Language.MYSTERY_FURNACE_PANEL[10];
      }
      
      public function getInput() : Number
      {
         if(_scoreIdx < 0)
         {
            return 0;
         }
         return Number(inputText.text) ? Number(inputText.text) : 0;
      }
      
      [Bindable(event="propertyChange")]
      public function get inputText() : TextInput
      {
         return this._1706957847inputText;
      }
      
      public function set scoreText(param1:Label) : void
      {
         var _loc2_:Object = this._2128961247scoreText;
         if(_loc2_ !== param1)
         {
            this._2128961247scoreText = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"scoreText",_loc2_,param1));
         }
      }
      
      private function _MysteryItem_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            scoreText.filters = param1;
         },"scoreText.filters");
         result[0] = binding;
         return result;
      }
      
      [Bindable(event="propertyChange")]
      public function get scoreText() : Label
      {
         return this._2128961247scoreText;
      }
      
      public function get scoreType() : int
      {
         if(_scoreIdx < 0 || !Language.MYSTERY_FURNACE_PANEL[8][_scoreIdx])
         {
            return 0;
         }
         var _loc1_:Object = Language.MYSTERY_FURNACE_PANEL[8][_scoreIdx];
         return _loc1_.type;
      }
      
      public function set inputText(param1:TextInput) : void
      {
         var _loc2_:Object = this._1706957847inputText;
         if(_loc2_ !== param1)
         {
            this._1706957847inputText = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"inputText",_loc2_,param1));
         }
      }
      
      public function __inputText_change(param1:Event) : void
      {
         changeHandler(param1);
      }
      
      private function changeHandler(param1:Event) : void
      {
         if(_scoreIdx < 0 || !Language.MYSTERY_FURNACE_PANEL[8][_scoreIdx])
         {
            this.cleanView();
            return;
         }
         var _loc2_:Object = Language.MYSTERY_FURNACE_PANEL[8][_scoreIdx];
         var _loc3_:Number = Number(Number(_core.player[_loc2_.score]) || 0);
         var _loc4_:Number = Number(Number(inputText.text) || 0);
         if(_loc4_ > _loc3_)
         {
            this.changeInput(_loc3_);
         }
         else
         {
            changeCall && changeCall(this);
         }
      }
   }
}

