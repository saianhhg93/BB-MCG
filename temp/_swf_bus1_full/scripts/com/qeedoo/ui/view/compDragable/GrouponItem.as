package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.ui.utils.LanguageUtil;
   import com.qeedoo.ui.view.comp.BasicGlowButton;
   import com.qeedoo.ui.view.comp.BasicLabel;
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
   import mx.controls.Image;
   import mx.controls.Label;
   import mx.controls.TextArea;
   import mx.core.Application;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.FlexEvent;
   import mx.events.PropertyChangeEvent;
   import mx.managers.PopUpManager;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class GrouponItem extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private var _1177331774itemName:Label;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      mx_internal var _watchers:Array = [];
      
      private var _1431735300champImg:Image;
      
      private var _1062455962needPoint:Label;
      
      private var _1434441996champText:TextArea;
      
      private var _577306056totalSold:BasicLabel;
      
      mx_internal var _bindings:Array = [];
      
      public var _GrouponItem_BasicGlowButton1:BasicGlowButton;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":215,
               "height":165,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":Image,
                  "propertiesFactory":function():Object
                  {
                     return {
                        "width":200,
                        "height":155,
                        "maintainAspectRatio":false,
                        "source":_embed_mxml__style_Common_Components_swf_CanvasBorder_850327948
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":VBox,
                  "stylesFactory":function():void
                  {
                     this.horizontalAlign = "center";
                     this.verticalGap = 5;
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "y":8,
                        "childDescriptors":[new UIComponentDescriptor({
                           "type":HBox,
                           "stylesFactory":function():void
                           {
                              this.verticalAlign = "middle";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {"childDescriptors":[new UIComponentDescriptor({
                                 "type":Label,
                                 "id":"itemName",
                                 "stylesFactory":function():void
                                 {
                                    this.color = 16777215;
                                 }
                              }),new UIComponentDescriptor({
                                 "type":Label,
                                 "id":"needPoint",
                                 "stylesFactory":function():void
                                 {
                                    this.color = 16777215;
                                 }
                              })]};
                           }
                        }),new UIComponentDescriptor({
                           "type":BasicLabel,
                           "id":"totalSold",
                           "stylesFactory":function():void
                           {
                              this.color = 16777215;
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "width":180,
                                 "height":25
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Label,
                           "id":"textNext",
                           "stylesFactory":function():void
                           {
                              this.color = 16777215;
                              this.textAlign = "center";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {"width":180};
                           }
                        }),new UIComponentDescriptor({
                           "type":BasicGlowButton,
                           "id":"_GrouponItem_BasicGlowButton1",
                           "events":{"click":"___GrouponItem_BasicGlowButton1_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"CrystalYellowButton",
                                 "width":90,
                                 "height":26
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Canvas,
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"txtArea",
                                 "width":200,
                                 "height":38,
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":TextArea,
                                    "id":"champText",
                                    "stylesFactory":function():void
                                    {
                                       this.borderStyle = "none";
                                       this.color = 16777215;
                                       this.backgroundAlpha = 0;
                                       this.textAlign = "left";
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "editable":false,
                                          "selectable":false,
                                          "y":2,
                                          "x":10,
                                          "width":180,
                                          "height":34
                                       };
                                    }
                                 })]
                              };
                           }
                        })]
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":Image,
                  "id":"champImg",
                  "stylesFactory":function():void
                  {
                     this.left = "-20";
                     this.bottom = "0";
                  }
               })]
            };
         }
      });
      
      private var _embed_mxml__style_Common_Components_swf_CanvasBorder_850327948:Class = GrouponItem__embed_mxml__style_Common_Components_swf_CanvasBorder_850327948;
      
      private var _1003821632textNext:Label;
      
      public function GrouponItem()
      {
         super();
         mx_internal::_document = this;
         this.width = 215;
         this.height = 165;
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         GrouponItem._watcherSetupUtil = param1;
      }
      
      private function _GrouponItem_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_SHADOW_TEXT];
         },function(param1:Array):void
         {
            itemName.filters = param1;
         },"itemName.filters");
         result[0] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_SHADOW_TEXT];
         },function(param1:Array):void
         {
            needPoint.filters = param1;
         },"needPoint.filters");
         result[1] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_SHADOW_TEXT];
         },function(param1:Array):void
         {
            textNext.filters = param1;
         },"textNext.filters");
         result[2] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.GROUPON_PANEL[6];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GrouponItem_BasicGlowButton1.label = param1;
         },"_GrouponItem_BasicGlowButton1.label");
         result[3] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_SHADOW_TEXT];
         },function(param1:Array):void
         {
            champText.filters = param1;
         },"champText.filters");
         result[4] = binding;
         return result;
      }
      
      public function set itemName(param1:Label) : void
      {
         var _loc2_:Object = this._1177331774itemName;
         if(_loc2_ !== param1)
         {
            this._1177331774itemName = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"itemName",_loc2_,param1));
         }
      }
      
      private function _GrouponItem_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = [GamePredef.FILTER_SHADOW_TEXT];
         _loc1_ = [GamePredef.FILTER_SHADOW_TEXT];
         _loc1_ = [GamePredef.FILTER_SHADOW_TEXT];
         _loc1_ = Language.GROUPON_PANEL[6];
         _loc1_ = [GamePredef.FILTER_SHADOW_TEXT];
      }
      
      [Bindable(event="propertyChange")]
      public function get champImg() : Image
      {
         return this._1431735300champImg;
      }
      
      [Bindable(event="propertyChange")]
      public function get itemName() : Label
      {
         return this._1177331774itemName;
      }
      
      private function updateView(param1:Event = null) : void
      {
         param1 && this.removeEventListener(FlexEvent.CREATION_COMPLETE,updateView);
         if(!data)
         {
            this.toolTip = "";
            return;
         }
         itemName.text = data.name;
         if(GrouponPanel.isRenRen)
         {
            needPoint.text = int(data.point) / 10 + Language.GROUPON_PANEL[39];
         }
         else
         {
            needPoint.text = data.point + Language.GROUPON_PANEL[19];
         }
         totalSold.text = LanguageUtil.replace(Language.GROUPON_PANEL[4],{
            "sold":data.sold,
            "gold":data.unitGold
         });
         var _loc2_:String = data.left < 0 ? LanguageUtil.replace(Language.GROUPON_PANEL[34],{"gold":data.nextUnit}) : LanguageUtil.replace(Language.GROUPON_PANEL[5],{
            "left":data.left,
            "gold":data.nextUnit
         });
         textNext.mx_internal::getTextField().wordWrap = true;
         textNext.text = _loc2_;
         var _loc3_:String = "";
         if(Boolean(data.champName) && Boolean(data.champBuy))
         {
            _loc3_ = LanguageUtil.replace(Language.GROUPON_PANEL[7],{
               "player":data.champName,
               "num":data.champBuy
            });
            _loc3_ += "\n" + Language.GROUPON_PANEL[40] + getServerName(data.serverId);
         }
         champText.htmlText = _loc3_;
         this.toolTip = data.desc ? data.desc : "";
      }
      
      public function set champImg(param1:Image) : void
      {
         var _loc2_:Object = this._1431735300champImg;
         if(_loc2_ !== param1)
         {
            this._1431735300champImg = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"champImg",_loc2_,param1));
         }
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:GrouponItem = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _GrouponItem_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_GrouponItemWatcherSetupUtil");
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
      
      [Bindable(event="propertyChange")]
      public function get champText() : TextArea
      {
         return this._1434441996champText;
      }
      
      public function ___GrouponItem_BasicGlowButton1_click(param1:MouseEvent) : void
      {
         sendHandler(param1);
      }
      
      override public function set data(param1:Object) : void
      {
         super.data = param1;
         if(!param1)
         {
            this.toolTip = "";
            return;
         }
         if(!this.initialized)
         {
            this.addEventListener(FlexEvent.CREATION_COMPLETE,updateView);
            return;
         }
         updateView();
      }
      
      private function sendHandler(param1:Event) : void
      {
         param1.stopImmediatePropagation();
         var _loc2_:GrouponSendPanel = GrouponSendPanel.instance;
         PopUpManager.removePopUp(_loc2_);
         PopUpManager.addPopUp(_loc2_,Application.application as DisplayObject);
         PopUpManager.centerPopUp(_loc2_);
         var _loc3_:String = data.itemId;
         _loc2_.updateView(_loc3_);
      }
      
      private function getServerName(param1:Number) : String
      {
         if(!param1)
         {
            return "";
         }
         if(param1 >= 500 && param1 <= 799)
         {
            return GamePredef.CROSS_CONTENTION_UNITED_SERVER_NAME[param1];
         }
         return param1.toString();
      }
      
      public function set champText(param1:TextArea) : void
      {
         var _loc2_:Object = this._1434441996champText;
         if(_loc2_ !== param1)
         {
            this._1434441996champText = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"champText",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get needPoint() : Label
      {
         return this._1062455962needPoint;
      }
      
      public function set needPoint(param1:Label) : void
      {
         var _loc2_:Object = this._1062455962needPoint;
         if(_loc2_ !== param1)
         {
            this._1062455962needPoint = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"needPoint",_loc2_,param1));
         }
      }
      
      public function set totalSold(param1:BasicLabel) : void
      {
         var _loc2_:Object = this._577306056totalSold;
         if(_loc2_ !== param1)
         {
            this._577306056totalSold = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"totalSold",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get totalSold() : BasicLabel
      {
         return this._577306056totalSold;
      }
      
      [Bindable(event="propertyChange")]
      public function get textNext() : Label
      {
         return this._1003821632textNext;
      }
      
      public function set textNext(param1:Label) : void
      {
         var _loc2_:Object = this._1003821632textNext;
         if(_loc2_ !== param1)
         {
            this._1003821632textNext = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"textNext",_loc2_,param1));
         }
      }
   }
}

