package com.qeedoo.ui.utils
{
   import flash.utils.ByteArray;
   
   public class StringBuffer
   {
      
      private var _content:ByteArray = new ByteArray();
      
      public function StringBuffer(param1:String = null)
      {
         super();
         if(param1)
         {
            append(param1);
         }
      }
      
      public function append(param1:String) : StringBuffer
      {
         if(param1)
         {
            _content.position = _content.length;
            _content.writeUTFBytes(param1);
            _content.position = 0;
         }
         return this;
      }
      
      public function toString() : String
      {
         var _loc1_:uint = _content.position;
         _content.position = 0;
         var _loc2_:String = _content.readUTFBytes(_content.length);
         _content.position = _loc1_;
         return _loc2_;
      }
   }
}

