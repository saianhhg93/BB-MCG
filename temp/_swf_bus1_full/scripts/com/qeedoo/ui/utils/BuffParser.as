package com.qeedoo.ui.utils
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   
   public class BuffParser
   {
      
      public function BuffParser()
      {
         super();
      }
      
      public static function parseBuff2(param1:uint) : String
      {
         var _loc4_:Boolean = false;
         var _loc5_:uint = 0;
         var _loc6_:String = null;
         var _loc7_:int = 0;
         var _loc2_:Core = Core.getInstance();
         var _loc3_:Object = _loc2_.data.getGameData(GamePredef.TBL_BUFF,param1);
         if(_loc3_)
         {
            _loc4_ = false;
            _loc5_ = 1;
            while(_loc5_ < 7)
            {
               _loc7_ = parseInt(_loc3_["prop" + _loc5_]);
               if(_loc7_ > 0)
               {
                  _loc4_ = true;
                  break;
               }
               _loc5_++;
            }
            _loc4_ = true;
            if(_loc4_)
            {
               _loc6_ = _loc3_.description;
            }
            else
            {
               _loc6_ = Language.BUFF_PARSER_S[0];
            }
            return _loc6_;
         }
         return null;
      }
      
      public static function parseBuff(param1:uint) : String
      {
         var percentFlag:Boolean = false;
         var str:String = null;
         var i:uint = 0;
         var propIdx:int = 0;
         var propName:String = null;
         var buffId:uint = param1;
         var _core:Core = Core.getInstance();
         var buffData:Object = _core.data.getGameData(GamePredef.TBL_BUFF,buffId);
         if(buffData)
         {
            percentFlag = ToolKit.isEqual(buffData.percentFlag,1);
            str = "";
            i = 1;
            while(i < 7)
            {
               propIdx = parseInt(buffData["prop" + i]);
               try
               {
                  propName = Language.BUFF_PROP_NAME_ARR[propIdx];
                  if(propName != null)
                  {
                     str += propName + "+" + buffData["propNum" + i];
                     if(percentFlag)
                     {
                        str += "%";
                     }
                     str += " ";
                  }
               }
               catch(error:Error)
               {
               }
               i++;
            }
            return str;
         }
         return null;
      }
   }
}

