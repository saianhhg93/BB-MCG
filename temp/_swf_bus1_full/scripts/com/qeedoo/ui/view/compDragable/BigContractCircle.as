package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.resource.ResCacher;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.ui.resource.ResManager;
   import flash.display.LoaderInfo;
   import flash.display.MovieClip;
   import flash.events.Event;
   import flash.text.TextField;
   import flash.text.TextFormat;
   import flash.text.TextFormatAlign;
   import mx.core.UIComponent;
   
   public class BigContractCircle extends UIComponent
   {
      
      private static const RADIUS:int = 70;
      
      private static const SWF_BASE:Number = 2080130102009;
      
      private var _circleDict:Object = {};
      
      private var _textField:TextField;
      
      private var _core:Core = Core.getInstance();
      
      public function BigContractCircle()
      {
         super();
         this.width = this.height = 2 * RADIUS;
         this.mouseEnabled = this.mouseChildren = false;
         _textField = new TextField();
         _textField.y = 60;
         _textField.width = 2 * RADIUS;
         _textField.selectable = false;
         _textField.mouseEnabled = false;
         _textField.mouseWheelEnabled = false;
         var _loc1_:TextFormat = new TextFormat("宋体",14,16777215);
         _loc1_.align = TextFormatAlign.CENTER;
         _textField.defaultTextFormat = _loc1_;
         _textField.filters = [GamePredef.FILTER_GLOW_LOWBLACK];
         this.addChild(_textField);
      }
      
      private function changeCircle(param1:int, param2:MovieClip) : void
      {
         var _loc3_:* = undefined;
         var _loc4_:MovieClip = null;
         for(_loc3_ in _circleDict)
         {
            _loc4_ = _circleDict[_loc3_];
            if((Boolean(_loc4_)) && _loc4_ != param2)
            {
               _loc4_.visible = false;
            }
         }
         param2.visible = true;
         _circleDict[param1] = param2;
         if(param2.parent != this)
         {
            param2.x = 2 * RADIUS - param2.width >> 1;
            this.addChildAt(param2,0);
         }
      }
      
      public function updateView(param1:int) : void
      {
         var stepIndex:int = 0;
         var circleUrl:String = null;
         var circleSwf:MovieClip = null;
         var needExp:Number = NaN;
         var expStr:String = null;
         var propExp:Number = NaN;
         var maxExp:Number = NaN;
         var onLoadSwf:Function = null;
         var selectType:int = param1;
         var contractPet:Object = _core.player.contractPet;
         var propStr:String = GamePredef.CONTRACT_DICT[selectType];
         var propLvl:int = Boolean(contractPet) && Boolean(contractPet[propStr]) ? int(contractPet[propStr]) : 0;
         var nextLvl:int = propLvl + 1;
         var contractMeta:Object = GameData.d[GamePredef.TBL_PET_CONTRACT][nextLvl];
         if(contractMeta)
         {
            needExp = Number(contractMeta.reqExp);
            expStr = propStr + GamePredef.CONTRACT_EXP;
            propExp = Boolean(contractPet) && Boolean(contractPet[expStr]) ? Number(contractPet[expStr]) : 0;
            stepIndex = int(100 * propExp / needExp);
            _textField.htmlText = propExp + "/" + needExp;
         }
         else
         {
            stepIndex = 100;
            contractMeta = GameData.d[GamePredef.TBL_PET_CONTRACT][GamePredef.MAX_CONTRACT_LEVEL];
            maxExp = Number(contractMeta.reqExp);
            _textField.htmlText = maxExp + "/" + maxExp;
         }
         circleUrl = ResManager.getResUrl(SWF_BASE + selectType);
         circleSwf = ResCacher.getInstance().getRes(circleUrl) as MovieClip;
         if(!circleSwf)
         {
            onLoadSwf = function(param1:Event):void
            {
               var _loc2_:LoaderInfo = ResCacher.getInstance().current_complete_loader;
               if(_loc2_.url.indexOf(circleUrl) == -1)
               {
                  return;
               }
               ResCacher.getInstance().removeEventListener("complete",onLoadSwf);
               circleSwf = param1.target.current_complete_loader.content as MovieClip;
               circleSwf.gotoAndStop(stepIndex);
               changeCircle(selectType,circleSwf);
            };
            ResCacher.getInstance().addEventListener("complete",onLoadSwf);
            return;
         }
         circleSwf.gotoAndStop(stepIndex);
         this.changeCircle(selectType,circleSwf);
      }
   }
}

