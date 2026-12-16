package com.qeedoo.ui.resource
{
   import com.qeedoo.game.config.Debug;
   import flash.display.Loader;
   import flash.events.Event;
   import flash.events.IOErrorEvent;
   import flash.events.ProgressEvent;
   import flash.net.URLRequest;
   import flash.system.LoaderContext;
   
   public class ResLoader extends Loader
   {
      
      private static var _lock:Boolean = false;
      
      public function ResLoader()
      {
         super();
         Debug.refLoader(this);
      }
      
      public function destroy() : void
      {
         contentLoaderInfo.removeEventListener(ProgressEvent.PROGRESS,pHandler);
         contentLoaderInfo.removeEventListener(Event.COMPLETE,cHandler);
         contentLoaderInfo.removeEventListener(IOErrorEvent.IO_ERROR,errorHandler);
         contentLoaderInfo.removeEventListener(IOErrorEvent.NETWORK_ERROR,errorHandler);
         unload();
      }
      
      private function errorHandler(param1:IOErrorEvent) : void
      {
      }
      
      private function pHandler(param1:ProgressEvent) : void
      {
      }
      
      override public function load(param1:URLRequest, param2:LoaderContext = null) : void
      {
         contentLoaderInfo.addEventListener(ProgressEvent.PROGRESS,pHandler);
         contentLoaderInfo.addEventListener(Event.COMPLETE,cHandler);
         contentLoaderInfo.addEventListener(IOErrorEvent.IO_ERROR,errorHandler);
         contentLoaderInfo.addEventListener(IOErrorEvent.NETWORK_ERROR,errorHandler);
         super.load(param1,param2);
         _lock = true;
      }
      
      private function cHandler(param1:Event) : void
      {
         contentLoaderInfo.removeEventListener(ProgressEvent.PROGRESS,pHandler);
         contentLoaderInfo.removeEventListener(Event.COMPLETE,cHandler);
         contentLoaderInfo.removeEventListener(IOErrorEvent.IO_ERROR,errorHandler);
         contentLoaderInfo.removeEventListener(IOErrorEvent.NETWORK_ERROR,errorHandler);
         _lock = false;
         dispatchEvent(new Event(Event.COMPLETE));
      }
   }
}

