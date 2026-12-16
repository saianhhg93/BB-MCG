package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.ui.view.comp.FilterButton;
   import com.qeedoo.ui.view.comp.RecipeCell;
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
   import mx.core.Application;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   import mx.managers.PopUpManager;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class RecipeAlertFree extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      public static var _instance:RecipeAlertFree;
      
      public var _RecipeAlertFree_Label1:Label;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      mx_internal var _watchers:Array = [];
      
      private var _352003056recipeCell:RecipeCell;
      
      public var _RecipeAlertFree_FilterButton1:FilterButton;
      
      mx_internal var _bindings:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":230,
               "height":100,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":Label,
                  "id":"_RecipeAlertFree_Label1",
                  "stylesFactory":function():void
                  {
                     this.textAlign = "center";
                     this.color = 16777215;
                     this.horizontalCenter = "0";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {"y":10};
                  }
               }),new UIComponentDescriptor({
                  "type":RecipeCell,
                  "id":"recipeCell",
                  "stylesFactory":function():void
                  {
                     this.horizontalCenter = "0";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "y":30,
                        "inPopUp":true
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":FilterButton,
                  "id":"_RecipeAlertFree_FilterButton1",
                  "events":{"click":"___RecipeAlertFree_FilterButton1_click"},
                  "stylesFactory":function():void
                  {
                     this.horizontalCenter = "0";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "y":66,
                        "styleName":"BtnStdGreen",
                        "width":60,
                        "height":23
                     };
                  }
               })]
            };
         }
      });
      
      public function RecipeAlertFree()
      {
         super();
         mx_internal::_document = this;
         this.width = 230;
         this.height = 100;
         this.styleName = "CanvasPopup";
         this.clipContent = false;
         this.verticalScrollPolicy = "off";
         this.horizontalScrollPolicy = "off";
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         RecipeAlertFree._watcherSetupUtil = param1;
      }
      
      public static function show(param1:Number, param2:Number) : void
      {
         _instance = _instance || new RecipeAlertFree();
         PopUpManager.removePopUp(_instance);
         PopUpManager.addPopUp(_instance,Application.application as DisplayObject,true);
         PopUpManager.centerPopUp(_instance);
         _instance.updateView(param1,param2);
      }
      
      private function updateView(param1:Number, param2:Number) : void
      {
         recipeCell.stackNum = param2;
         recipeCell.recipeId = param1;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:RecipeAlertFree = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _RecipeAlertFree_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_RecipeAlertFreeWatcherSetupUtil");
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
      
      public function ___RecipeAlertFree_FilterButton1_click(param1:MouseEvent) : void
      {
         closeHandler(param1);
      }
      
      override protected function createChildren() : void
      {
         super.createChildren();
         this.setStyle("modalTransparency",0);
         this.setStyle("modalTransparencyBlur",0);
      }
      
      public function set recipeCell(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._352003056recipeCell;
         if(_loc2_ !== param1)
         {
            this._352003056recipeCell = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell() : RecipeCell
      {
         return this._352003056recipeCell;
      }
      
      private function _RecipeAlertFree_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DRESS_PANEL[37];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _RecipeAlertFree_Label1.text = param1;
         },"_RecipeAlertFree_Label1.text");
         result[0] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _RecipeAlertFree_Label1.filters = param1;
         },"_RecipeAlertFree_Label1.filters");
         result[1] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DRESS_PANEL[38];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _RecipeAlertFree_FilterButton1.label = param1;
         },"_RecipeAlertFree_FilterButton1.label");
         result[2] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _RecipeAlertFree_FilterButton1.filters = param1;
         },"_RecipeAlertFree_FilterButton1.filters");
         result[3] = binding;
         return result;
      }
      
      private function closeHandler(param1:Event) : void
      {
         param1.stopImmediatePropagation();
         PopUpManager.removePopUp(this);
      }
      
      private function _RecipeAlertFree_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = Language.DRESS_PANEL[37];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DRESS_PANEL[38];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
      }
   }
}

