package com.qeedoo.ui.event
{
   import flash.events.Event;
   
   public class DecoEvent extends Event
   {
      
      public static const DECO_CHANGE:String = "deco_change";
      
      public static const DECO_CLICK:String = "deco_click";
      
      public function DecoEvent(param1:String, param2:Boolean = true, param3:Boolean = false)
      {
         super(param1,param2,param3);
      }
   }
}

