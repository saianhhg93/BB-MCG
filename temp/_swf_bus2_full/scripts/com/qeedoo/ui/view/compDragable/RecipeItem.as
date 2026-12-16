package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.ui.utils.LanguageUtil;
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
   import mx.controls.Alert;
   import mx.controls.Label;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.CloseEvent;
   import mx.events.PropertyChangeEvent;
   import mx.managers.PopUpManager;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class RecipeItem extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private var _351679175recipeName:Label;
      
      public var _RecipeItem_FilterButton1:FilterButton;
      
      private var _351993221recipeCost:Label;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      mx_internal var _watchers:Array = [];
      
      private var _352003056recipeCell:RecipeCell;
      
      mx_internal var _bindings:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":250,
               "height":45,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":RecipeCell,
                  "id":"recipeCell",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":5,
                        "y":5
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"recipeName",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "-8";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":45,
                        "mouseEnabled":false,
                        "mouseChildren":false
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Label,
                  "id":"recipeCost",
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "8";
                     this.color = 16777215;
                  },
                  "propertiesFactory":function():Object
                  {
                     return {"x":45};
                  }
               }),new UIComponentDescriptor({
                  "type":FilterButton,
                  "id":"_RecipeItem_FilterButton1",
                  "events":{"click":"___RecipeItem_FilterButton1_click"},
                  "stylesFactory":function():void
                  {
                     this.verticalCenter = "0";
                     this.right = "10";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "styleName":"BtnStdGreen",
                        "width":60,
                        "height":23
                     };
                  }
               })]
            };
         }
      });
      
      private var _exchangeAlert:Alert;
      
      public function RecipeItem()
      {
         super();
         mx_internal::_document = this;
         this.width = 250;
         this.height = 45;
         this.styleName = "InputContent";
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         RecipeItem._watcherSetupUtil = param1;
      }
      
      public function set recipeName(param1:Label) : void
      {
         var _loc2_:Object = this._351679175recipeName;
         if(_loc2_ !== param1)
         {
            this._351679175recipeName = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeName",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCost() : Label
      {
         return this._351993221recipeCost;
      }
      
      public function set recipeCost(param1:Label) : void
      {
         var _loc2_:Object = this._351993221recipeCost;
         if(_loc2_ !== param1)
         {
            this._351993221recipeCost = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCost",_loc2_,param1));
         }
      }
      
      public function updateView(param1:Number) : void
      {
         if(!param1)
         {
            this.clean();
            return;
         }
         recipeCell.stackNum = -1;
         recipeCell.recipeId = param1;
         var _loc2_:Object = GameData.d[GamePredef.TBL_RECIPE][param1];
         if(!_loc2_)
         {
            this.clean();
            return;
         }
         var _loc3_:int = int(_loc2_.color);
         if(!_loc3_ || _loc3_ < 0)
         {
            _loc3_ = 0;
         }
         recipeName.htmlText = "<font color=\'" + GamePredef.MSG_ITEM_COLOR[_loc3_] + "\'>" + _loc2_.name + "</font>";
         recipeCost.text = LanguageUtil.replace(Language.DRESS_PANEL[42],{"score":_loc2_.money});
      }
      
      private function _RecipeItem_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            recipeName.filters = param1;
         },"recipeName.filters");
         result[0] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            recipeCost.filters = param1;
         },"recipeCost.filters");
         result[1] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DRESS_PANEL[43];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _RecipeItem_FilterButton1.label = param1;
         },"_RecipeItem_FilterButton1.label");
         result[2] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _RecipeItem_FilterButton1.filters = param1;
         },"_RecipeItem_FilterButton1.filters");
         result[3] = binding;
         return result;
      }
      
      private function exchangeHanlder(param1:Event) : void
      {
         var popStr:String;
         var closeHandler:Function;
         var recipeMeta:Object;
         var event:Event = param1;
         event.stopImmediatePropagation();
         if(!recipeCell.recipeId)
         {
            return;
         }
         if(_exchangeAlert)
         {
            PopUpManager.removePopUp(_exchangeAlert);
            _exchangeAlert = null;
         }
         closeHandler = function(param1:CloseEvent):void
         {
            param1.detail == Alert.YES && Core.getInstance().remote.call("exchangeRecipe",new Responder(DressLogic.updateDressInfo),recipeCell.recipeId);
         };
         recipeMeta = GameData.d[GamePredef.TBL_RECIPE][recipeCell.recipeId];
         popStr = LanguageUtil.replace(Language.DRESS_PANEL[47],{"score":recipeMeta.money});
         _exchangeAlert = Alert.show(LanguageUtil.html2PlainText(popStr),"",Alert.YES | Alert.NO,null,closeHandler);
         _exchangeAlert.mx_internal::alertForm.mx_internal::textField.htmlText = popStr;
      }
      
      public function clean() : void
      {
         recipeCell.clean();
         this.visible = false;
         recipeCost.text = "";
         recipeName.htmlText = "";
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
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:RecipeItem = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _RecipeItem_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_RecipeItemWatcherSetupUtil");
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
      
      public function ___RecipeItem_FilterButton1_click(param1:MouseEvent) : void
      {
         exchangeHanlder(param1);
      }
      
      private function _RecipeItem_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DRESS_PANEL[43];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeName() : Label
      {
         return this._351679175recipeName;
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell() : RecipeCell
      {
         return this._352003056recipeCell;
      }
   }
}

