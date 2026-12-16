package com.qeedoo.game.vo
{
   import flash.events.Event;
   import flash.events.EventDispatcher;
   import flash.events.IEventDispatcher;
   import mx.events.PropertyChangeEvent;
   
   public class SkillSlotVO implements IEventDispatcher
   {
      
      private var _3373707name:String;
      
      private var _3575610type:int = 52;
      
      private var _3059661cost:int;
      
      private var _747804969position:String;
      
      private var _102865796level:String;
      
      private var _bindingEventDispatcher:EventDispatcher = new EventDispatcher(IEventDispatcher(this));
      
      private var _3172733giid:Number;
      
      private var _106845584point:int;
      
      private var _1087037752slotData:Object;
      
      private var _100346066index:Number;
      
      private var _3292052kind:int;
      
      public function SkillSlotVO()
      {
         super();
      }
      
      public function set type(param1:int) : void
      {
         var _loc2_:Object = this._3575610type;
         if(_loc2_ !== param1)
         {
            this._3575610type = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"type",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get level() : String
      {
         return this._102865796level;
      }
      
      public function willTrigger(param1:String) : Boolean
      {
         return _bindingEventDispatcher.willTrigger(param1);
      }
      
      public function set level(param1:String) : void
      {
         var _loc2_:Object = this._102865796level;
         if(_loc2_ !== param1)
         {
            this._102865796level = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"level",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get name() : String
      {
         return this._3373707name;
      }
      
      [Bindable(event="propertyChange")]
      public function get kind() : int
      {
         return this._3292052kind;
      }
      
      public function set name(param1:String) : void
      {
         var _loc2_:Object = this._3373707name;
         if(_loc2_ !== param1)
         {
            this._3373707name = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"name",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get point() : int
      {
         return this._106845584point;
      }
      
      public function set cost(param1:int) : void
      {
         var _loc2_:Object = this._3059661cost;
         if(_loc2_ !== param1)
         {
            this._3059661cost = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"cost",_loc2_,param1));
         }
      }
      
      public function set slotData(param1:Object) : void
      {
         var _loc2_:Object = this._1087037752slotData;
         if(_loc2_ !== param1)
         {
            this._1087037752slotData = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"slotData",_loc2_,param1));
         }
      }
      
      public function set point(param1:int) : void
      {
         var _loc2_:Object = this._106845584point;
         if(_loc2_ !== param1)
         {
            this._106845584point = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"point",_loc2_,param1));
         }
      }
      
      public function set kind(param1:int) : void
      {
         var _loc2_:Object = this._3292052kind;
         if(_loc2_ !== param1)
         {
            this._3292052kind = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"kind",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get position() : String
      {
         return this._747804969position;
      }
      
      public function set index(param1:Number) : void
      {
         var _loc2_:Object = this._100346066index;
         if(_loc2_ !== param1)
         {
            this._100346066index = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"index",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get type() : int
      {
         return this._3575610type;
      }
      
      public function dispatchEvent(param1:Event) : Boolean
      {
         return _bindingEventDispatcher.dispatchEvent(param1);
      }
      
      public function removeEventListener(param1:String, param2:Function, param3:Boolean = false) : void
      {
         _bindingEventDispatcher.removeEventListener(param1,param2,param3);
      }
      
      [Bindable(event="propertyChange")]
      public function get index() : Number
      {
         return this._100346066index;
      }
      
      [Bindable(event="propertyChange")]
      public function get cost() : int
      {
         return this._3059661cost;
      }
      
      [Bindable(event="propertyChange")]
      public function get slotData() : Object
      {
         return this._1087037752slotData;
      }
      
      public function set position(param1:String) : void
      {
         var _loc2_:Object = this._747804969position;
         if(_loc2_ !== param1)
         {
            this._747804969position = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"position",_loc2_,param1));
         }
      }
      
      public function addEventListener(param1:String, param2:Function, param3:Boolean = false, param4:int = 0, param5:Boolean = false) : void
      {
         _bindingEventDispatcher.addEventListener(param1,param2,param3,param4,param5);
      }
      
      public function hasEventListener(param1:String) : Boolean
      {
         return _bindingEventDispatcher.hasEventListener(param1);
      }
      
      public function set giid(param1:Number) : void
      {
         var _loc2_:Object = this._3172733giid;
         if(_loc2_ !== param1)
         {
            this._3172733giid = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"giid",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get giid() : Number
      {
         return this._3172733giid;
      }
   }
}

