package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.system.Core;
   import com.qeedoo.game.utils.JSONUtil;
   import com.qeedoo.ui.event.DressEvent;
   import flash.events.EventDispatcher;
   
   public class DressLogic
   {
      
      public static var dressProxy:EventDispatcher = new EventDispatcher();
      
      public function DressLogic()
      {
         super();
      }
      
      public static function updateDressInfo(param1:String = null) : void
      {
         if(!param1 || Core.getInstance().player.dressInfo == param1)
         {
            return;
         }
         Core.getInstance().player.dressInfo = JSONUtil.JSONfy(param1);
         dressProxy.dispatchEvent(new DressEvent(DressEvent.DRESS_CHANGE,false));
      }
   }
}

