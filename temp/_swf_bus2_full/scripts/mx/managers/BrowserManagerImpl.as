package mx.managers
{
   import flash.events.EventDispatcher;
   import flash.external.ExternalInterface;
   import mx.core.ApplicationGlobals;
   import mx.core.mx_internal;
   import mx.events.BrowserChangeEvent;
   
   use namespace mx_internal;
   
   public class BrowserManagerImpl extends EventDispatcher implements IBrowserManager
   {
      
      private static var instance:IBrowserManager;
      
      mx_internal static const VERSION:String = "3.0.0.0";
      
      private var _defaultFragment:String = "";
      
      private var _title:String;
      
      private var browserMode:Boolean = true;
      
      private var _fragment:String;
      
      private var _url:String;
      
      private var _base:String;
      
      public function BrowserManagerImpl()
      {
         super();
         try
         {
            ExternalInterface.addCallback("browserURLChange",browserURLChangeBrowser);
            ExternalInterface.addCallback("debugTrace",debugTrace);
         }
         catch(e:Error)
         {
            browserMode = false;
         }
      }
      
      public static function getInstance() : IBrowserManager
      {
         if(!instance)
         {
            instance = new BrowserManagerImpl();
         }
         return instance;
      }
      
      private function setup(param1:String, param2:String) : void
      {
         if(!browserMode)
         {
            return;
         }
         _defaultFragment = param1;
         _url = ExternalInterface.call("BrowserHistory.getURL");
         if(!_url)
         {
            browserMode = false;
            return;
         }
         var _loc3_:int = _url.indexOf("#");
         if(_loc3_ == -1 || _loc3_ == _url.length - 1)
         {
            _base = _url;
            _fragment = "";
            _title = param2;
            ExternalInterface.call("BrowserHistory.setDefaultURL",param1);
            setTitle(param2);
         }
         else
         {
            _base = _url.substring(0,_loc3_);
            _fragment = _url.substring(_loc3_ + 1);
            _title = ExternalInterface.call("BrowserHistory.getTitle");
            ExternalInterface.call("BrowserHistory.setDefaultURL",_fragment);
            if(_fragment != _defaultFragment)
            {
               browserURLChange(_fragment,true);
            }
         }
      }
      
      private function browserURLChange(param1:String, param2:Boolean = false) : void
      {
         var _loc3_:String = null;
         if(decodeURI(_fragment) != decodeURI(param1) || param2)
         {
            _fragment = param1;
            _loc3_ = url;
            _url = _base + "#" + param1;
            dispatchEvent(new BrowserChangeEvent(BrowserChangeEvent.BROWSER_URL_CHANGE,false,false,url,_loc3_));
            dispatchEvent(new BrowserChangeEvent(BrowserChangeEvent.URL_CHANGE,false,false,url,_loc3_));
         }
      }
      
      [Bindable("urlChange")]
      public function get base() : String
      {
         return _base;
      }
      
      public function setFragment(param1:String) : void
      {
         if(!browserMode)
         {
            return;
         }
         var _loc2_:String = _url;
         var _loc3_:String = _fragment;
         _url = base + "#" + param1;
         _fragment = param1;
         if(dispatchEvent(new BrowserChangeEvent(BrowserChangeEvent.APPLICATION_URL_CHANGE,false,true,_url,_loc2_)))
         {
            ExternalInterface.call("BrowserHistory.setBrowserURL",param1,ExternalInterface.objectID);
            dispatchEvent(new BrowserChangeEvent(BrowserChangeEvent.URL_CHANGE,false,false,_url,_loc2_));
         }
         else
         {
            _fragment = _loc3_;
            _url = _loc2_;
         }
      }
      
      private function debugTrace(param1:String) : void
      {
         trace(param1);
      }
      
      [Bindable("urlChange")]
      public function get fragment() : String
      {
         if(Boolean(_fragment) && Boolean(_fragment.length))
         {
            return _fragment;
         }
         return _defaultFragment;
      }
      
      [Bindable("urlChange")]
      public function get title() : String
      {
         return _title;
      }
      
      public function setTitle(param1:String) : void
      {
         if(!browserMode)
         {
            return;
         }
         ExternalInterface.call("BrowserHistory.setTitle",param1);
         _title = ExternalInterface.call("BrowserHistory.getTitle");
      }
      
      public function init(param1:String = "", param2:String = "") : void
      {
         ApplicationGlobals.application.historyManagementEnabled = false;
         setup(param1,param2);
      }
      
      private function browserURLChangeBrowser(param1:String) : void
      {
         browserURLChange(param1,false);
      }
      
      public function initForHistoryManager() : void
      {
         setup("","");
      }
      
      [Bindable("urlChange")]
      public function get url() : String
      {
         return _url;
      }
   }
}

