package com.qeedoo.game.rpc
{
   import com.qeedoo.game.config.RPCConfig;
   import flash.events.NetStatusEvent;
   import flash.external.ExternalInterface;
   import flash.net.NetConnection;
   import flash.net.ObjectEncoding;
   import flash.net.Responder;
   import flash.utils.Proxy;
   import flash.utils.flash_proxy;
   
   use namespace flash_proxy;
   
   public dynamic class RemoteObj extends Proxy
   {
      
      public static var CHECK_DELAY:Number = 1000;
      
      public static var MAX_CALL:Number = 100;
      
      public static var MIN_DELAY:Number = 100;
      
      private var _lastCode:String;
      
      private var _lastStatus:String;
      
      private var _callNum:Object;
      
      private var _nc:NetConnection;
      
      private var _callTotal:Object;
      
      public var kickCode:String;
      
      public var showAlert:Boolean;
      
      private var _cInfo:Array;
      
      private var _lastCall:Object;
      
      public function RemoteObj(param1:Object)
      {
         super();
         _nc = new NetConnection();
         _nc.addEventListener(NetStatusEvent.NET_STATUS,nsHandler);
         _nc.objectEncoding = ObjectEncoding.AMF0;
         _nc.client = param1;
         showAlert = true;
         _callNum = {};
         _lastCall = {};
         _callTotal = {};
      }
      
      private function nsHandler(param1:NetStatusEvent) : void
      {
         _lastStatus = param1.info.code;
         _lastCode = param1.info.application;
         if(ExternalInterface.available)
         {
            ExternalInterface.call("console.log","nsHandler",param1);
            ExternalInterface.call("console.log","_lastStatus",_lastStatus);
            ExternalInterface.call("console.log","_lastCode",_lastCode);
         }
         switch(_lastStatus)
         {
            case "NetConnection.Connect.Closed":
               _nc.client.close();
               break;
            case "NetConnection.Connect.Rejected":
               if(Boolean(param1.info) && param1.info.application == "ERR_CLASSIFY")
               {
                  _nc.client.classifyAlert();
               }
               if(Boolean(param1.info) && param1.info.application == "ERR_CLASSIFY2")
               {
                  _nc.client.classifyAlert2();
               }
               if(Boolean(param1.info) && param1.info.application == "ERR_CLASSIFY3")
               {
                  _nc.client.classifyAlert3();
               }
               if(Boolean(param1.info) && param1.info.application == "ERR_CLASSIFY4")
               {
                  _nc.client.classifyAlert4();
               }
               if(Boolean(param1.info) && param1.info.application == "ERR_CLASSIFY5")
               {
                  _nc.client.classifyAlert5();
               }
               if(Boolean(param1.info) && param1.info.application == "ERR_CLASSIFY6")
               {
                  _nc.client.classifyAlert6();
               }
               if(Boolean(param1.info) && param1.info.application == "ERR_CLASSIFY7")
               {
                  _nc.client.classifyAlert7();
               }
         }
      }
      
      override flash_proxy function callProperty(param1:*, ... rest) : *
      {
         var _loc3_:Number = Number(new Date().getTime());
         if(RPCConfig.RPC_DELAY[param1])
         {
            if(!(!(_lastCall[param1] is Number) || _loc3_ - _lastCall[param1] > RPCConfig.RPC_DELAY[param1] || RPCConfig.RPC_DENY_MAX[param1] && _callNum[param1] >= RPCConfig.RPC_DENY_MAX[param1]))
            {
               _callNum[param1] = Number(_callNum[param1]) + 1;
               return;
            }
            _lastCall[param1] = _loc3_;
            _callNum[param1] = 0;
         }
         if(rest.length > 0)
         {
            rest.unshift(param1.toString(),null);
            _nc.call.apply(_nc,rest);
         }
         else
         {
            _nc.call(param1.toString(),null);
         }
         if(ExternalInterface.available)
         {
            ExternalInterface.call("console.log","callProperty",param1,rest);
         }
         return null;
      }
      
      public function call(param1:String, param2:Responder, ... rest) : Boolean
      {
         var _loc4_:Number = Number(new Date().getTime());
         if(RPCConfig.RPC_DELAY[param1])
         {
            if(!(!(_lastCall[param1] is Number) || _loc4_ - _lastCall[param1] > RPCConfig.RPC_DELAY[param1] || RPCConfig.RPC_DENY_MAX[param1] && _callNum[param1] >= RPCConfig.RPC_DENY_MAX[param1]))
            {
               _callNum[param1] = Number(_callNum[param1]) + 1;
               return false;
            }
            _lastCall[param1] = _loc4_;
            _callNum[param1] = 0;
         }
         rest.unshift(param2);
         rest.unshift(param1);
         _nc.call.apply(_nc,rest);
         if(ExternalInterface.available)
         {
            ExternalInterface.call("console.log","call",param1,param2,rest);
         }
         return true;
      }
      
      public function connect(... rest) : void
      {
         _nc.connect.apply(_nc,rest);
      }
      
      public function get info() : String
      {
         return _lastStatus;
      }
      
      public function set nc(param1:NetConnection) : void
      {
         _nc.removeEventListener(NetStatusEvent.NET_STATUS,nsHandler);
         this._nc = param1;
         _nc.addEventListener(NetStatusEvent.NET_STATUS,nsHandler);
      }
      
      public function get nc() : NetConnection
      {
         return _nc;
      }
      
      private function reConnect() : void
      {
         close();
         _nc.connect.apply(_nc,_cInfo);
      }
      
      public function close() : void
      {
         var _loc1_:Boolean = showAlert;
         showAlert = false;
         _nc.close();
         showAlert = _loc1_;
      }
      
      public function get appCode() : String
      {
         return _lastCode;
      }
   }
}

