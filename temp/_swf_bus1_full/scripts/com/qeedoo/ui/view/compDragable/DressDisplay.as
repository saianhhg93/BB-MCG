package com.qeedoo.ui.view.compDragable
{
   import com.adobe.serialization.json.JSON;
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.ui.event.DressEvent;
   import com.qeedoo.ui.utils.LanguageUtil;
   import com.qeedoo.ui.view.comp.BasicDelayButton;
   import com.qeedoo.ui.view.comp.PageSelectorOnly;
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
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.FlexEvent;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class DressDisplay extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      public static const TYPE_DRESS:int = 1;
      
      public static const TYPE_FLYER:int = 2;
      
      private static const PAGE_NUM:int = 4;
      
      private var _dressArray:Array;
      
      public var activeCall:Function;
      
      private var _selectId:Number;
      
      mx_internal var _watchers:Array = [];
      
      private var _85641336dressItem2:DressItem;
      
      private var _607339634pageSelector:PageSelectorOnly;
      
      private var _85641338dressItem0:DressItem;
      
      public var dressCall:Function;
      
      private var _showType:int;
      
      private var _199059875gainBtn:BasicDelayButton;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _1870010120titleTxt:Label;
      
      private var _85641335dressItem3:DressItem;
      
      mx_internal var _bindings:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":345,
               "height":150,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":Canvas,
                  "stylesFactory":function():void
                  {
                     this.horizontalCenter = "0";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "styleName":"StandardTitle",
                        "mouseEnabled":false,
                        "y":4,
                        "width":160,
                        "height":15,
                        "mouseChildren":false,
                        "childDescriptors":[new UIComponentDescriptor({
                           "type":Label,
                           "id":"titleTxt",
                           "stylesFactory":function():void
                           {
                              this.color = 16776960;
                              this.textAlign = "center";
                              this.horizontalCenter = "0";
                           }
                        })]
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":DressItem,
                  "id":"dressItem0",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":10,
                        "y":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":DressItem,
                  "id":"dressItem1",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":175,
                        "y":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":DressItem,
                  "id":"dressItem2",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":10,
                        "y":70
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":DressItem,
                  "id":"dressItem3",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":175,
                        "y":70
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":PageSelectorOnly,
                  "id":"pageSelector",
                  "stylesFactory":function():void
                  {
                     this.bottom = "10";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":15,
                        "changeCall":updatePage
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicDelayButton,
                  "id":"activeBtn",
                  "events":{"click":"__activeBtn_click"},
                  "propertiesFactory":function():Object
                  {
                     return {
                        "clickDelay":30000,
                        "styleName":"BtnStdGreen",
                        "x":190,
                        "y":120,
                        "width":60,
                        "height":23
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicDelayButton,
                  "id":"gainBtn",
                  "events":{"click":"__gainBtn_click"},
                  "propertiesFactory":function():Object
                  {
                     return {
                        "clickDelay":30000,
                        "styleName":"BtnStdGreen",
                        "x":260,
                        "y":120,
                        "height":23
                     };
                  }
               })]
            };
         }
      });
      
      private var _204464502activeBtn:BasicDelayButton;
      
      private var _core:Core = Core.getInstance();
      
      private var _85641337dressItem1:DressItem;
      
      public function DressDisplay()
      {
         super();
         mx_internal::_document = this;
         this.styleName = "CanvasBorder";
         this.width = 345;
         this.height = 150;
         this.addEventListener("creationComplete",___DressDisplay_Canvas1_creationComplete);
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         DressDisplay._watcherSetupUtil = param1;
      }
      
      [Bindable(event="propertyChange")]
      public function get dressItem0() : DressItem
      {
         return this._85641338dressItem0;
      }
      
      [Bindable(event="propertyChange")]
      public function get dressItem1() : DressItem
      {
         return this._85641337dressItem1;
      }
      
      [Bindable(event="propertyChange")]
      public function get dressItem3() : DressItem
      {
         return this._85641335dressItem3;
      }
      
      public function set dressItem0(param1:DressItem) : void
      {
         var _loc2_:Object = this._85641338dressItem0;
         if(_loc2_ !== param1)
         {
            this._85641338dressItem0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"dressItem0",_loc2_,param1));
         }
      }
      
      private function cleanView() : void
      {
         var _loc2_:DressItem = null;
         _showType = 0;
         _selectId = null;
         _dressArray = null;
         var _loc1_:int = 0;
         while(_loc1_ < PAGE_NUM)
         {
            _loc2_ = this["dressItem" + _loc1_];
            _loc2_.cleanView();
            _loc1_++;
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get dressItem2() : DressItem
      {
         return this._85641336dressItem2;
      }
      
      private function dressHandler(param1:DressEvent) : void
      {
         var _loc4_:DressItem = null;
         if(!(param1.target is DressItem))
         {
            return;
         }
         var _loc2_:DressItem = param1.target as DressItem;
         if(!_loc2_.dressId)
         {
            return;
         }
         _selectId = _loc2_.dressId;
         var _loc3_:int = 0;
         while(_loc3_ < PAGE_NUM)
         {
            _loc4_ = this["dressItem" + _loc3_];
            _loc4_.selected = _loc4_.dressId == _selectId;
            _loc3_++;
         }
         updateButtonText();
         dressCall && dressCall();
      }
      
      public function updateView(param1:int) : void
      {
         var _loc3_:Object = null;
         var _loc4_:Object = null;
         var _loc5_:int = 0;
         var _loc7_:Object = null;
         var _loc8_:* = undefined;
         if(!this.initialized)
         {
            this.callLater(updateView,[param1]);
            return;
         }
         _showType = param1;
         var _loc2_:int = param1 == TYPE_DRESS ? 6 : 7;
         gainBtn.label = Language.DRESS_PANEL[_loc2_];
         activeBtn.label = Language.DRESS_PANEL[5];
         _dressArray = [];
         _loc3_ = GameData.d[GamePredef.TBL_DRESS];
         for each(_loc4_ in _loc3_)
         {
            _loc4_.type == _showType && _loc4_.isOpen == 1 && _dressArray.push(_loc4_);
         }
         _dressArray.sortOn("position",Array.NUMERIC);
         pageSelector.totalPage = Math.ceil(_dressArray.length / PAGE_NUM);
         this.updatePage();
         _loc5_ = 0;
         if(_core.player.dressInfo)
         {
            _loc3_ = com.adobe.serialization.json.JSON.decode(_core.player.dressInfo);
            if(Boolean(_loc3_) && Boolean(_loc3_.book))
            {
               _loc7_ = _loc3_.book;
               for(_loc8_ in _loc7_)
               {
                  _loc4_ = GameData.d[GamePredef.TBL_DRESS][_loc8_];
                  if((Boolean(_loc4_)) && Boolean(_loc4_.type == _showType) && _loc4_.isOpen == 1)
                  {
                     _loc5_++;
                  }
               }
            }
         }
         var _loc6_:int = param1 == TYPE_DRESS ? 3 : 4;
         titleTxt.text = LanguageUtil.replace(Language.DRESS_PANEL[_loc6_],{
            "activeNum":_loc5_,
            "totalNum":_dressArray.length
         });
         updateButtonText();
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:DressDisplay = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _DressDisplay_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_DressDisplayWatcherSetupUtil");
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
      
      public function set activeBtn(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = this._204464502activeBtn;
         if(_loc2_ !== param1)
         {
            this._204464502activeBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"activeBtn",_loc2_,param1));
         }
      }
      
      private function _DressDisplay_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            titleTxt.filters = param1;
         },"titleTxt.filters");
         result[0] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            activeBtn.filters = param1;
         },"activeBtn.filters");
         result[1] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            gainBtn.filters = param1;
         },"gainBtn.filters");
         result[2] = binding;
         return result;
      }
      
      public function set pageSelector(param1:PageSelectorOnly) : void
      {
         var _loc2_:Object = this._607339634pageSelector;
         if(_loc2_ !== param1)
         {
            this._607339634pageSelector = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageSelector",_loc2_,param1));
         }
      }
      
      public function __activeBtn_click(param1:MouseEvent) : void
      {
         activeHandler(param1);
      }
      
      public function set dressItem3(param1:DressItem) : void
      {
         var _loc2_:Object = this._85641335dressItem3;
         if(_loc2_ !== param1)
         {
            this._85641335dressItem3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"dressItem3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get titleTxt() : Label
      {
         return this._1870010120titleTxt;
      }
      
      public function set dressItem1(param1:DressItem) : void
      {
         var _loc2_:Object = this._85641337dressItem1;
         if(_loc2_ !== param1)
         {
            this._85641337dressItem1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"dressItem1",_loc2_,param1));
         }
      }
      
      public function updateButtonText() : void
      {
         var _loc1_:Object = null;
         var _loc2_:Object = null;
         if(_core.player.dressInfo)
         {
            _loc1_ = com.adobe.serialization.json.JSON.decode(_core.player.dressInfo);
            if(Boolean(_loc1_) && Boolean(_loc1_.book))
            {
               _loc2_ = _loc1_.book;
               if(!_selectId)
               {
                  _selectId = _dressArray[0].id;
               }
               if(_loc2_[_selectId])
               {
                  activeBtn.label = "Hình ảnh ảo hoá";
               }
               else
               {
                  activeBtn.label = Language.DRESS_PANEL[5];
               }
               if(_loc1_.fakeDressId == _selectId || _loc1_.fakeFlyDressId == _selectId)
               {
                  activeBtn.label = "Bỏ ảo hoa";
               }
            }
         }
      }
      
      private function _DressDisplay_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
      }
      
      [Bindable(event="propertyChange")]
      public function get pageSelector() : PageSelectorOnly
      {
         return this._607339634pageSelector;
      }
      
      public function set dressItem2(param1:DressItem) : void
      {
         var _loc2_:Object = this._85641336dressItem2;
         if(_loc2_ !== param1)
         {
            this._85641336dressItem2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"dressItem2",_loc2_,param1));
         }
      }
      
      public function get selectId() : Number
      {
         return _selectId;
      }
      
      private function onComplete(param1:Event) : void
      {
         this.addEventListener(DressEvent.DRESS_CLICK,dressHandler);
      }
      
      public function set gainBtn(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = this._199059875gainBtn;
         if(_loc2_ !== param1)
         {
            this._199059875gainBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"gainBtn",_loc2_,param1));
         }
      }
      
      public function __gainBtn_click(param1:MouseEvent) : void
      {
         receiveHandler(param1);
      }
      
      private function activeHandler(param1:Event) : void
      {
         var dressDict:Object = null;
         var dressBook:Object = null;
         var dressId:Number = NaN;
         var dressMeta:Object = null;
         var cb:Function = null;
         var suitMeta:Object = null;
         var resCode:Number = NaN;
         var flyerMeta:Object = null;
         var event:Event = param1;
         event.stopImmediatePropagation();
         if(!_selectId)
         {
            return;
         }
         if(_core.player.dressInfo)
         {
            dressDict = com.adobe.serialization.json.JSON.decode(_core.player.dressInfo);
            if(Boolean(dressDict) && Boolean(dressDict.book))
            {
               dressBook = dressDict.book;
               if(dressBook[_selectId])
               {
                  dressId = _selectId;
                  dressMeta = GameData.d[GamePredef.TBL_DRESS][dressId];
                  if(!dressMeta)
                  {
                     return;
                  }
                  cb = function(param1:String = null):void
                  {
                     if(param1 == null)
                     {
                        return;
                     }
                     DressLogic.updateDressInfo(param1);
                     updateButtonText();
                  };
                  if(dressMeta.type == TYPE_DRESS)
                  {
                     suitMeta = GameData.d[GamePredef.TBL_EQUIPT_TEMPLATE][dressMeta.equiptId];
                     if(!suitMeta)
                     {
                        return;
                     }
                     resCode = _core.player.gender == 0 ? Number(suitMeta.resCodeMale) : Number(suitMeta.resCodeFemale);
                     if(activeBtn.label == "Bỏ ảo hoa" && dressDict.fakeDressId == dressId)
                     {
                        _core.remote.call("unsetFakeDress",new Responder(cb),dressId,resCode);
                     }
                     else
                     {
                        _core.remote.call("setFakeDress",new Responder(cb),dressId,resCode);
                     }
                  }
                  else
                  {
                     flyerMeta = GameData.d[GamePredef.TBL_EQUIPT_TEMPLATE][dressMeta.equiptId];
                     if(!flyerMeta)
                     {
                        return;
                     }
                     if(activeBtn.label == "Bỏ ảo hoa" && dressDict.fakeFlyDressId == dressId)
                     {
                        _core.remote.call("unsetFakeFlyerDress",new Responder(cb),dressId,flyerMeta.resCode,flyerMeta.wavCode);
                     }
                     else
                     {
                        _core.remote.call("setFakeFlyerDress",new Responder(cb),dressId,flyerMeta.resCode,flyerMeta.wavCode);
                     }
                  }
                  return;
               }
            }
         }
         activeCall && activeCall(_selectId);
      }
      
      private function receiveHandler(param1:Event) : void
      {
         var _loc2_:Object = null;
         var _loc3_:Object = null;
         param1.stopImmediatePropagation();
         if(!_selectId)
         {
            return;
         }
         if(_core.player.dressInfo)
         {
            _loc2_ = com.adobe.serialization.json.JSON.decode(_core.player.dressInfo);
            if(Boolean(_loc2_) && Boolean(_loc2_.book))
            {
               _loc3_ = _loc2_.book;
               if(_loc3_[_selectId])
               {
                  _core.remote.call("recieveGoods",null,_selectId);
                  return;
               }
            }
         }
         _core.sysMidNote(Language.DRESS_PANEL[35]);
      }
      
      public function set titleTxt(param1:Label) : void
      {
         var _loc2_:Object = this._1870010120titleTxt;
         if(_loc2_ !== param1)
         {
            this._1870010120titleTxt = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"titleTxt",_loc2_,param1));
         }
      }
      
      public function ___DressDisplay_Canvas1_creationComplete(param1:FlexEvent) : void
      {
         onComplete(param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get gainBtn() : BasicDelayButton
      {
         return this._199059875gainBtn;
      }
      
      private function updatePage() : void
      {
         var _loc4_:int = 0;
         var _loc5_:DressItem = null;
         var _loc6_:Object = null;
         var _loc7_:Number = NaN;
         if(_dressArray.length <= 0)
         {
            this.cleanView();
            return;
         }
         if(!_selectId)
         {
            _selectId = _dressArray[0].id;
            dressCall && dressCall();
         }
         var _loc1_:int = (pageSelector.curPage - 1) * PAGE_NUM;
         var _loc2_:int = _loc1_ + PAGE_NUM;
         var _loc3_:int = _loc1_;
         while(_loc3_ < _loc2_)
         {
            _loc4_ = _loc3_ - _loc1_;
            _loc5_ = this["dressItem" + _loc4_];
            _loc6_ = _dressArray[_loc3_];
            _loc7_ = _loc6_ ? Number(_loc6_.id) : Number(null);
            _loc5_.updateView(_loc7_);
            _loc5_.selected = _loc7_ == _selectId;
            _loc3_++;
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get activeBtn() : BasicDelayButton
      {
         return this._204464502activeBtn;
      }
   }
}

