package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.system.Core;
   import com.qeedoo.ui.event.DecoEvent;
   import flash.events.EventDispatcher;
   
   public class DecorateLogic
   {
      
      public static var decoProxy:EventDispatcher = new EventDispatcher();
      
      public function DecorateLogic()
      {
         super();
      }
      
      public static function updateDecoInfo(param1:Object = null) : void
      {
         if(!param1 || Core.getInstance().player.decoInfo == param1)
         {
            return;
         }
         Core.getInstance().player.decoInfo = param1;
         decoProxy.dispatchEvent(new DecoEvent(DecoEvent.DECO_CHANGE,false));
      }
   }
}

