package com.qeedoo.ui.view.compFore
{
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.game.view.ViewManager;
   import com.qeedoo.game.vo.ClassVO;
   import com.qeedoo.ui.resource.ResManager;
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
   import mx.controls.Image;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class ClassHeadCanvas extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      mx_internal var _watchers:Array = [];
      
      private var _CSelect:Object;
      
      private var _857278251maleIconImage:Image;
      
      private var _853620273classVO:ClassVO;
      
      mx_internal var _bindings:Array = [];
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {"childDescriptors":[new UIComponentDescriptor({
               "type":Image,
               "id":"maleIconImage",
               "events":{"click":"__maleIconImage_click"},
               "propertiesFactory":function():Object
               {
                  return {
                     "x":0,
                     "y":0,
                     "width":50,
                     "height":50,
                     "useHandCursor":true,
                     "scaleContent":false
                  };
               }
            }),new UIComponentDescriptor({
               "type":Image,
               "id":"femaleIconImage",
               "events":{"click":"__femaleIconImage_click"},
               "propertiesFactory":function():Object
               {
                  return {
                     "y":0,
                     "width":50,
                     "height":50,
                     "useHandCursor":true,
                     "x":58,
                     "scaleContent":false
                  };
               }
            })]};
         }
      });
      
      private var _1227629962femaleIconImage:Image;
      
      public function ClassHeadCanvas()
      {
         super();
         mx_internal::_document = this;
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         ClassHeadCanvas._watcherSetupUtil = param1;
      }
      
      public function set classData(param1:ClassVO) : void
      {
         var _loc2_:Array = null;
         classVO = param1;
         if(classVO.classDescription)
         {
            _loc2_ = classVO.classDescription.split("|");
            this.toolTip = _loc2_[0] + "\n" + _loc2_[1];
         }
      }
      
      private function _ClassHeadCanvas_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = ResManager.getIconUrl(classVO.iconCodeMale);
         _loc1_ = ResManager.getIconUrl(classVO.iconCodeFemale);
      }
      
      public function set femaleIconImage(param1:Image) : void
      {
         var _loc2_:Object = this._1227629962femaleIconImage;
         if(_loc2_ !== param1)
         {
            this._1227629962femaleIconImage = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"femaleIconImage",_loc2_,param1));
         }
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:ClassHeadCanvas = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _ClassHeadCanvas_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compFore_ClassHeadCanvasWatcherSetupUtil");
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
      public function get maleIconImage() : Image
      {
         return this._857278251maleIconImage;
      }
      
      public function __femaleIconImage_click(param1:MouseEvent) : void
      {
         chooseIcon(param1);
      }
      
      private function _ClassHeadCanvas_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(classVO.iconCodeMale);
         },function(param1:Object):void
         {
            maleIconImage.source = param1;
         },"maleIconImage.source");
         result[0] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(classVO.iconCodeFemale);
         },function(param1:Object):void
         {
            femaleIconImage.source = param1;
         },"femaleIconImage.source");
         result[1] = binding;
         return result;
      }
      
      private function set classVO(param1:ClassVO) : void
      {
         var _loc2_:Object = this._853620273classVO;
         if(_loc2_ !== param1)
         {
            this._853620273classVO = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"classVO",_loc2_,param1));
         }
      }
      
      public function set maleIconImage(param1:Image) : void
      {
         var _loc2_:Object = this._857278251maleIconImage;
         if(_loc2_ !== param1)
         {
            this._857278251maleIconImage = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"maleIconImage",_loc2_,param1));
         }
      }
      
      private function chooseIcon(param1:Event) : void
      {
         if(_CSelect == null)
         {
            _CSelect = Core.getInstance().view.getUI(ViewManager.FORE_C_C);
         }
         var _loc2_:uint = 1;
         while(_loc2_ <= 6)
         {
            _CSelect["chc" + _loc2_].maleIconImage.filters = [];
            _CSelect["chc" + _loc2_].femaleIconImage.filters = [];
            _loc2_++;
         }
         param1.currentTarget.filters = [GamePredef.FILTER_CHAR_SELECTED_2];
         var _loc3_:Object = {};
         _loc3_.gender = param1.currentTarget.id;
         _loc3_.classData = classVO;
         _CSelect.changeResAndDes(_loc3_);
      }
      
      [Bindable(event="propertyChange")]
      private function get classVO() : ClassVO
      {
         return this._853620273classVO;
      }
      
      [Bindable(event="propertyChange")]
      public function get femaleIconImage() : Image
      {
         return this._1227629962femaleIconImage;
      }
      
      public function __maleIconImage_click(param1:MouseEvent) : void
      {
         chooseIcon(param1);
      }
   }
}

