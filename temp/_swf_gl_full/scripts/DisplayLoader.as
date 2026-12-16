package
{
   import flash.display.Loader;
   import flash.display.Sprite;
   import flash.events.Event;
   import flash.events.IOErrorEvent;
   import flash.events.ProgressEvent;
   import flash.events.SecurityErrorEvent;
   import flash.net.URLRequest;
   import flash.system.ApplicationDomain;
   import flash.system.LoaderContext;
   import flash.utils.ByteArray;
   
   public class DisplayLoader extends Sprite
   {
      
      private var _loader:Loader;
      
      private var _byteLoader:ByteLoader;
      
      public function DisplayLoader()
      {
         super();
         _loader = new Loader();
         _byteLoader = new ByteLoader();
         _loader.contentLoaderInfo.addEventListener(Event.INIT,dispatch);
         _loader.contentLoaderInfo.addEventListener(Event.COMPLETE,dispatch);
         _loader.contentLoaderInfo.addEventListener(ProgressEvent.PROGRESS,dispatch);
         _loader.contentLoaderInfo.addEventListener(IOErrorEvent.IO_ERROR,dispatch);
         _loader.contentLoaderInfo.addEventListener(SecurityErrorEvent.SECURITY_ERROR,dispatch);
         _byteLoader.addEventListener(ProgressEvent.PROGRESS,dispatch);
         _byteLoader.addEventListener(Event.COMPLETE,completeHandler);
         addChild(_loader);
      }
      
      public function get content() : Object
      {
         return _loader.content;
      }
      
      private function completeHandler(param1:Event) : void
      {
         var _loc2_:ByteArray = _byteLoader.data;
         _loc2_.position = 0;
         var _loc3_:int = 0;
         var _loc4_:Number = new Date().getTime();
         var _loc5_:ByteArray = new ByteArray();
         var _loc6_:int = int(_loc2_.length);
         var _loc7_:* = 0;
         while(_loc7_++ < _loc6_)
         {
            _loc3_ = _loc2_.readByte();
            _loc5_.writeByte(_loc3_ ^ _loc7_ % 3);
         }
         _loc5_.position = 0;
         trace("Time:(ms)",new Date().getTime() - _loc4_);
         var _loc8_:LoaderContext = new LoaderContext(false,ApplicationDomain.currentDomain);
         _loc8_.allowCodeImport = true;
         _loader.loadBytes(_loc5_,_loc8_);
         _byteLoader.close();
      }
      
      public function get displayLoader() : Loader
      {
         return _loader;
      }
      
      public function load(param1:URLRequest) : void
      {
         _byteLoader.load(param1.url);
      }
      
      private function dispatch(param1:Event) : void
      {
         dispatchEvent(param1);
      }
      
      public function get byteLoader() : ByteLoader
      {
         return _byteLoader;
      }
   }
}

