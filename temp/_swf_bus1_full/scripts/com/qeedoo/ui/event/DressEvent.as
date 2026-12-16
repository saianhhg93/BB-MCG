package com.qeedoo.ui.event
{
   import flash.events.Event;
   
   public class DressEvent extends Event
   {
      
      public static const DRESS_CLICK:String = "dress_click";
      
      public static const DRESS_DROP:String = "dress_drop";
      
      public static const TREE_SELECTED:String = "tree_selected";
      
      public static const DRESS_CHANGE:String = "dress_change";
      
      public static const TAB_CHANGED:String = "tabChanged";
      
      private var _equipId:String;
      
      public function DressEvent(param1:String, param2:Boolean = true, param3:Boolean = false)
      {
         super(param1,param2,param3);
      }
   }
}

