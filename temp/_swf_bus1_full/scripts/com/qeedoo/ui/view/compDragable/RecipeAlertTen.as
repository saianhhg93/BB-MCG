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
   import mx.containers.HBox;
   import mx.containers.Tile;
   import mx.controls.Button;
   import mx.controls.Label;
   import mx.core.Application;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   import mx.managers.PopUpManager;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class RecipeAlertTen extends Canvas implements IBindingClient
   {
      
      public static var _instance:RecipeAlertTen;
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private static const PAGE_NUM:int = 10;
      
      private var _1972807204recipeCell4:RecipeCell;
      
      private var _1972807208recipeCell8:RecipeCell;
      
      private var _1972807200recipeCell0:RecipeCell;
      
      public var _RecipeAlertTen_FilterButton1:FilterButton;
      
      private var _1972807207recipeCell7:RecipeCell;
      
      private var _curPage:int = 1;
      
      public var _RecipeAlertTen_Label1:Label;
      
      private var _548260570nextPageBtn:Button;
      
      private var _1972807203recipeCell3:RecipeCell;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      private var _1972807202recipeCell2:RecipeCell;
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _1972807206recipeCell6:RecipeCell;
      
      private var _365206826prePageBtn:Button;
      
      mx_internal var _watchers:Array = [];
      
      private var _1972807209recipeCell9:RecipeCell;
      
      mx_internal var _bindings:Array = [];
      
      private var _1972807201recipeCell1:RecipeCell;
      
      private var _recipeArr:Array;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":240,
               "height":140,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":Label,
                  "id":"_RecipeAlertTen_Label1",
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
                  "type":HBox,
                  "stylesFactory":function():void
                  {
                     this.horizontalGap = 3;
                     this.verticalAlign = "middle";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "y":30,
                        "x":8,
                        "childDescriptors":[new UIComponentDescriptor({
                           "type":Button,
                           "id":"prePageBtn",
                           "events":{"click":"__prePageBtn_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"EquLastPage",
                                 "enabled":false,
                                 "visible":false
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Tile,
                           "stylesFactory":function():void
                           {
                              this.horizontalGap = 6;
                              this.verticalGap = 6;
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "width":194,
                                 "height":74,
                                 "verticalScrollPolicy":"off",
                                 "horizontalScrollPolicy":"off",
                                 "clipContent":false,
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":RecipeCell,
                                    "id":"recipeCell0",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "inPopUp":true,
                                          "visible":false
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":RecipeCell,
                                    "id":"recipeCell1",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "inPopUp":true,
                                          "visible":false
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":RecipeCell,
                                    "id":"recipeCell2",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "inPopUp":true,
                                          "visible":false
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":RecipeCell,
                                    "id":"recipeCell3",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "inPopUp":true,
                                          "visible":false
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":RecipeCell,
                                    "id":"recipeCell4",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "inPopUp":true,
                                          "visible":false
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":RecipeCell,
                                    "id":"recipeCell5",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "inPopUp":true,
                                          "visible":false
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":RecipeCell,
                                    "id":"recipeCell6",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "inPopUp":true,
                                          "visible":false
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":RecipeCell,
                                    "id":"recipeCell7",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "inPopUp":true,
                                          "visible":false
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":RecipeCell,
                                    "id":"recipeCell8",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "inPopUp":true,
                                          "visible":false
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":RecipeCell,
                                    "id":"recipeCell9",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "inPopUp":true,
                                          "visible":false
                                       };
                                    }
                                 })]
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Button,
                           "id":"nextPageBtn",
                           "events":{"click":"__nextPageBtn_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"EquNextPage",
                                 "enabled":false,
                                 "visible":false
                              };
                           }
                        })]
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":FilterButton,
                  "id":"_RecipeAlertTen_FilterButton1",
                  "events":{"click":"___RecipeAlertTen_FilterButton1_click"},
                  "stylesFactory":function():void
                  {
                     this.horizontalCenter = "0";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "y":110,
                        "styleName":"BtnStdGreen",
                        "width":60,
                        "height":23
                     };
                  }
               })]
            };
         }
      });
      
      private var _1972807205recipeCell5:RecipeCell;
      
      private var _totalPage:int = 1;
      
      public function RecipeAlertTen()
      {
         super();
         mx_internal::_document = this;
         this.width = 240;
         this.height = 140;
         this.styleName = "CanvasPopup";
         this.verticalScrollPolicy = "off";
         this.horizontalScrollPolicy = "off";
         this.clipContent = false;
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         RecipeAlertTen._watcherSetupUtil = param1;
      }
      
      public static function show(param1:Array) : void
      {
         _instance = _instance || new RecipeAlertTen();
         PopUpManager.removePopUp(_instance);
         PopUpManager.addPopUp(_instance,Application.application as DisplayObject,true);
         PopUpManager.centerPopUp(_instance);
         _instance.updateView(param1);
      }
      
      public function __nextPageBtn_click(param1:MouseEvent) : void
      {
         pageHanlder(true);
      }
      
      private function updateView(param1:Array) : void
      {
         var _loc2_:Boolean = false;
         _recipeArr = param1;
         _loc2_ = param1.length > PAGE_NUM;
         prePageBtn.visible = _loc2_;
         nextPageBtn.visible = _loc2_;
         _totalPage = Math.ceil(param1.length / PAGE_NUM);
         if(_curPage > _totalPage)
         {
            _curPage = _totalPage;
         }
         this.checkBtnEnable();
         this.updatePage();
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:RecipeAlertTen = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _RecipeAlertTen_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_RecipeAlertTenWatcherSetupUtil");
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
      
      public function __prePageBtn_click(param1:MouseEvent) : void
      {
         pageHanlder(false);
      }
      
      private function cleanView() : void
      {
         var _loc2_:RecipeCell = null;
         _curPage = 1;
         _totalPage = 1;
         _recipeArr = null;
         this.checkBtnEnable();
         prePageBtn.visible = false;
         nextPageBtn.visible = false;
         prePageBtn.enabled = false;
         nextPageBtn.enabled = false;
         var _loc1_:int = 0;
         while(_loc1_ < PAGE_NUM)
         {
            _loc2_ = this["recipeCell" + _loc1_];
            _loc2_.visible = false;
            _loc2_.clean();
            _loc1_++;
         }
      }
      
      override protected function createChildren() : void
      {
         super.createChildren();
         this.setStyle("modalTransparency",0);
         this.setStyle("modalTransparencyBlur",0);
      }
      
      private function _RecipeAlertTen_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DRESS_PANEL[37];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _RecipeAlertTen_Label1.text = param1;
         },"_RecipeAlertTen_Label1.text");
         result[0] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _RecipeAlertTen_Label1.filters = param1;
         },"_RecipeAlertTen_Label1.filters");
         result[1] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DRESS_PANEL[38];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _RecipeAlertTen_FilterButton1.label = param1;
         },"_RecipeAlertTen_FilterButton1.label");
         result[2] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _RecipeAlertTen_FilterButton1.filters = param1;
         },"_RecipeAlertTen_FilterButton1.filters");
         result[3] = binding;
         return result;
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell0() : RecipeCell
      {
         return this._1972807200recipeCell0;
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell1() : RecipeCell
      {
         return this._1972807201recipeCell1;
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell2() : RecipeCell
      {
         return this._1972807202recipeCell2;
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell3() : RecipeCell
      {
         return this._1972807203recipeCell3;
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell4() : RecipeCell
      {
         return this._1972807204recipeCell4;
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell6() : RecipeCell
      {
         return this._1972807206recipeCell6;
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell7() : RecipeCell
      {
         return this._1972807207recipeCell7;
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell8() : RecipeCell
      {
         return this._1972807208recipeCell8;
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell9() : RecipeCell
      {
         return this._1972807209recipeCell9;
      }
      
      private function _RecipeAlertTen_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = Language.DRESS_PANEL[37];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DRESS_PANEL[38];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
      }
      
      [Bindable(event="propertyChange")]
      public function get prePageBtn() : Button
      {
         return this._365206826prePageBtn;
      }
      
      private function closeHandler(param1:Event) : void
      {
         param1.stopImmediatePropagation();
         PopUpManager.removePopUp(this);
      }
      
      public function set nextPageBtn(param1:Button) : void
      {
         var _loc2_:Object = this._548260570nextPageBtn;
         if(_loc2_ !== param1)
         {
            this._548260570nextPageBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nextPageBtn",_loc2_,param1));
         }
      }
      
      private function pageHanlder(param1:Boolean) : void
      {
         if(param1)
         {
            var _loc3_:int = int(_curPage + 1);
            _curPage = _loc3_;
            if(_curPage > _totalPage)
            {
               _curPage = _totalPage;
               return;
            }
         }
         else
         {
            _loc3_ = int(_curPage - 1);
            _curPage = _loc3_;
            if(_curPage < 0)
            {
               _curPage = 0;
               return;
            }
         }
         this.checkBtnEnable();
         this.updatePage();
      }
      
      [Bindable(event="propertyChange")]
      public function get recipeCell5() : RecipeCell
      {
         return this._1972807205recipeCell5;
      }
      
      public function ___RecipeAlertTen_FilterButton1_click(param1:MouseEvent) : void
      {
         closeHandler(param1);
      }
      
      public function set recipeCell0(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._1972807200recipeCell0;
         if(_loc2_ !== param1)
         {
            this._1972807200recipeCell0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell0",_loc2_,param1));
         }
      }
      
      public function set recipeCell2(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._1972807202recipeCell2;
         if(_loc2_ !== param1)
         {
            this._1972807202recipeCell2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell2",_loc2_,param1));
         }
      }
      
      public function set recipeCell3(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._1972807203recipeCell3;
         if(_loc2_ !== param1)
         {
            this._1972807203recipeCell3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell3",_loc2_,param1));
         }
      }
      
      public function set recipeCell4(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._1972807204recipeCell4;
         if(_loc2_ !== param1)
         {
            this._1972807204recipeCell4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell4",_loc2_,param1));
         }
      }
      
      public function set recipeCell1(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._1972807201recipeCell1;
         if(_loc2_ !== param1)
         {
            this._1972807201recipeCell1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell1",_loc2_,param1));
         }
      }
      
      public function set recipeCell7(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._1972807207recipeCell7;
         if(_loc2_ !== param1)
         {
            this._1972807207recipeCell7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell7",_loc2_,param1));
         }
      }
      
      public function set recipeCell8(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._1972807208recipeCell8;
         if(_loc2_ !== param1)
         {
            this._1972807208recipeCell8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell8",_loc2_,param1));
         }
      }
      
      public function set recipeCell5(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._1972807205recipeCell5;
         if(_loc2_ !== param1)
         {
            this._1972807205recipeCell5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell5",_loc2_,param1));
         }
      }
      
      public function set recipeCell6(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._1972807206recipeCell6;
         if(_loc2_ !== param1)
         {
            this._1972807206recipeCell6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell6",_loc2_,param1));
         }
      }
      
      public function set prePageBtn(param1:Button) : void
      {
         var _loc2_:Object = this._365206826prePageBtn;
         if(_loc2_ !== param1)
         {
            this._365206826prePageBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"prePageBtn",_loc2_,param1));
         }
      }
      
      private function checkBtnEnable() : void
      {
         prePageBtn.enabled = _curPage > 1;
         nextPageBtn.enabled = _curPage < _totalPage;
      }
      
      public function set recipeCell9(param1:RecipeCell) : void
      {
         var _loc2_:Object = this._1972807209recipeCell9;
         if(_loc2_ !== param1)
         {
            this._1972807209recipeCell9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"recipeCell9",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get nextPageBtn() : Button
      {
         return this._548260570nextPageBtn;
      }
      
      private function updatePage() : void
      {
         var _loc4_:int = 0;
         var _loc5_:RecipeCell = null;
         var _loc6_:Object = null;
         if(!_recipeArr || _recipeArr.length <= 0)
         {
            this.cleanView();
            return;
         }
         var _loc1_:int = (_curPage - 1) * PAGE_NUM;
         var _loc2_:int = _loc1_ + PAGE_NUM;
         var _loc3_:int = _loc1_;
         while(_loc3_ < _loc2_)
         {
            _loc4_ = _loc3_ - _loc1_;
            _loc5_ = this["recipeCell" + _loc4_];
            _loc6_ = _recipeArr[_loc3_];
            _loc5_.visible = _loc6_ != null;
            if(!_loc6_)
            {
               _loc5_.clean();
            }
            else
            {
               _loc5_.stackNum = _loc6_.recipeNum;
               _loc5_.recipeId = _loc6_.recipeId;
            }
            _loc3_++;
         }
      }
   }
}

