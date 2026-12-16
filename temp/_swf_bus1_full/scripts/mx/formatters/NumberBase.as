package mx.formatters
{
   import mx.core.mx_internal;
   
   use namespace mx_internal;
   
   public class NumberBase
   {
      
      mx_internal static const VERSION:String = "3.0.0.0";
      
      public var thousandsSeparatorTo:String;
      
      public var decimalSeparatorTo:String;
      
      public var isValid:Boolean = false;
      
      public var thousandsSeparatorFrom:String;
      
      public var decimalSeparatorFrom:String;
      
      public function NumberBase(param1:String = ".", param2:String = ",", param3:String = ".", param4:String = ",")
      {
         super();
         this.decimalSeparatorFrom = param1;
         this.thousandsSeparatorFrom = param2;
         this.decimalSeparatorTo = param3;
         this.thousandsSeparatorTo = param4;
         isValid = true;
      }
      
      public function formatThousands(param1:String) : String
      {
         var _loc7_:* = 0;
         var _loc8_:int = 0;
         var _loc9_:int = 0;
         var _loc10_:Array = null;
         var _loc11_:int = 0;
         var _loc2_:Number = Number(param1);
         var _loc3_:Boolean = _loc2_ < 0;
         var _loc4_:String = Math.abs(_loc2_).toString();
         var _loc5_:Array = _loc4_.split(_loc4_.indexOf(decimalSeparatorTo) != -1 ? decimalSeparatorTo : ".");
         var _loc6_:int = String(_loc5_[0]).length;
         if(_loc6_ > 3)
         {
            _loc7_ = int(Math.floor(_loc6_ / 3));
            if(_loc6_ % 3 == 0)
            {
               _loc7_--;
            }
            _loc8_ = _loc6_;
            _loc9_ = _loc8_ - 3;
            _loc10_ = [];
            _loc11_ = 0;
            while(_loc11_ <= _loc7_)
            {
               _loc10_[_loc11_] = _loc5_[0].slice(_loc9_,_loc8_);
               _loc9_ = int(Math.max(_loc9_ - 3,0));
               _loc8_ = int(Math.max(_loc8_ - 3,1));
               _loc11_++;
            }
            _loc10_.reverse();
            _loc5_[0] = _loc10_.join(thousandsSeparatorTo);
         }
         _loc4_ = _loc5_.join(decimalSeparatorTo);
         if(_loc3_)
         {
            _loc4_ = "-" + _loc4_;
         }
         return _loc4_.toString();
      }
      
      public function formatDecimal(param1:String) : String
      {
         var _loc2_:Array = param1.split(".");
         return _loc2_.join(decimalSeparatorTo);
      }
      
      public function parseNumberString(param1:String) : String
      {
         var _loc5_:String = null;
         var _loc6_:String = null;
         var _loc8_:String = null;
         var _loc9_:int = 0;
         var _loc2_:Array = param1.split(decimalSeparatorFrom);
         if(_loc2_.length > 2)
         {
            return null;
         }
         var _loc3_:int = param1.length;
         var _loc4_:int = 0;
         var _loc7_:Boolean = false;
         while(_loc4_ < _loc3_)
         {
            _loc5_ = param1.charAt(_loc4_);
            _loc4_++;
            if("0" <= _loc5_ && _loc5_ <= "9" || _loc5_ == decimalSeparatorFrom)
            {
               _loc8_ = param1.charAt(_loc4_ - 2);
               if(_loc8_ == "-")
               {
                  _loc7_ = true;
               }
               _loc6_ = "";
               _loc9_ = --_loc4_;
               while(_loc9_ < _loc3_)
               {
                  _loc5_ = param1.charAt(_loc4_);
                  _loc4_++;
                  if("0" <= _loc5_ && _loc5_ <= "9")
                  {
                     _loc6_ += _loc5_;
                  }
                  else if(_loc5_ == decimalSeparatorFrom)
                  {
                     _loc6_ += ".";
                  }
                  else if(_loc5_ != thousandsSeparatorFrom || _loc4_ >= _loc3_)
                  {
                     break;
                  }
                  _loc9_++;
               }
            }
         }
         return _loc7_ ? "-" + _loc6_ : _loc6_;
      }
      
      public function formatPrecision(param1:String, param2:int) : String
      {
         var _loc4_:String = null;
         var _loc5_:String = null;
         if(param2 == -1)
         {
            return param1;
         }
         var _loc3_:Array = param1.split(decimalSeparatorTo);
         _loc3_[0] = _loc3_[0].length == 0 ? "0" : _loc3_[0];
         if(param2 > 0)
         {
            _loc4_ = _loc3_[1] ? String(_loc3_[1]) : "";
            _loc5_ = _loc4_ + "000000000000000000000000000000000";
            param1 = _loc3_[0] + decimalSeparatorTo + _loc5_.substr(0,param2);
         }
         else
         {
            param1 = String(_loc3_[0]);
         }
         return param1.toString();
      }
      
      public function formatRounding(param1:String, param2:String) : String
      {
         var _loc3_:Number = Number(param1);
         if(param2 != NumberBaseRoundType.NONE)
         {
            if(param2 == NumberBaseRoundType.UP)
            {
               _loc3_ = Math.ceil(_loc3_);
            }
            else if(param2 == NumberBaseRoundType.DOWN)
            {
               _loc3_ = Math.floor(_loc3_);
            }
            else
            {
               if(param2 != NumberBaseRoundType.NEAREST)
               {
                  isValid = false;
                  return "";
               }
               _loc3_ = Math.round(_loc3_);
            }
         }
         return _loc3_.toString();
      }
      
      public function formatNegative(param1:String, param2:Boolean) : String
      {
         if(param2)
         {
            if(param1.charAt(0) != "-")
            {
               param1 = "-" + param1;
            }
         }
         else
         {
            if(param2)
            {
               isValid = false;
               return "";
            }
            if(param1.charAt(0) == "-")
            {
               param1 = param1.substr(1,param1.length - 1);
            }
            param1 = "(" + param1 + ")";
         }
         return param1;
      }
      
      public function formatRoundingWithPrecision(param1:String, param2:String, param3:int) : String
      {
         var _loc4_:Number = Number(param1);
         if(param2 == NumberBaseRoundType.NONE)
         {
            if(param3 == -1)
            {
               return _loc4_.toString();
            }
         }
         else
         {
            if(param3 < 0)
            {
               param3 = 0;
            }
            _loc4_ *= Math.pow(10,param3);
            _loc4_ = Number(_loc4_.toString());
            if(param2 == NumberBaseRoundType.UP)
            {
               _loc4_ = Math.ceil(_loc4_);
            }
            else if(param2 == NumberBaseRoundType.DOWN)
            {
               _loc4_ = Math.floor(_loc4_);
            }
            else
            {
               if(param2 != NumberBaseRoundType.NEAREST)
               {
                  isValid = false;
                  return "";
               }
               _loc4_ = Math.round(_loc4_);
            }
            _loc4_ /= Math.pow(10,param3);
         }
         return _loc4_.toString();
      }
   }
}

