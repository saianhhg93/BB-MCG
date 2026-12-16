package com.qeedoo.game.vo
{
   import flash.events.Event;
   import flash.events.EventDispatcher;
   import flash.events.IEventDispatcher;
   import mx.events.PropertyChangeEvent;
   
   public class PersonInfoVO implements IEventDispatcher
   {
      
      private var _1435363073charName:String;
      
      private var _103671180maxHp:int;
      
      private var _1088997916currentExp:Number;
      
      private var _432720173isLeader:Boolean;
      
      private var _657608118currentSp:int;
      
      private var _657607932currentMp:int;
      
      private var _103671335maxMp:int;
      
      private var _102865796level:int;
      
      private var _bindingEventDispatcher:EventDispatcher = new EventDispatcher(IEventDispatcher(this));
      
      private var _2067266016showExp:Boolean;
      
      private var _1536740290charClass:String;
      
      private var _103671521maxSp:int;
      
      private var _657607777currentHp:int;
      
      private var _934457169resUrl:String;
      
      private var _1081163239maxExp:Number;
      
      public function PersonInfoVO()
      {
         super();
      }
      
      public function set charClass(param1:String) : void
      {
         var _loc2_:Object = this._1536740290charClass;
         if(_loc2_ !== param1)
         {
            this._1536740290charClass = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"charClass",_loc2_,param1));
         }
      }
      
      public function willTrigger(param1:String) : Boolean
      {
         return _bindingEventDispatcher.willTrigger(param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get charName() : String
      {
         return this._1435363073charName;
      }
      
      [Bindable(event="propertyChange")]
      public function get level() : int
      {
         return this._102865796level;
      }
      
      [Bindable(event="propertyChange")]
      public function get maxHp() : int
      {
         return this._103671180maxHp;
      }
      
      public function set level(param1:int) : void
      {
         var _loc2_:Object = this._102865796level;
         if(_loc2_ !== param1)
         {
            this._102865796level = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"level",_loc2_,param1));
         }
      }
      
      public function set charName(param1:String) : void
      {
         var _loc2_:Object = this._1435363073charName;
         if(_loc2_ !== param1)
         {
            this._1435363073charName = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"charName",_loc2_,param1));
         }
      }
      
      public function set maxHp(param1:int) : void
      {
         var _loc2_:Object = this._103671180maxHp;
         if(_loc2_ !== param1)
         {
            this._103671180maxHp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"maxHp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get maxExp() : Number
      {
         return this._1081163239maxExp;
      }
      
      public function set isLeader(param1:Boolean) : void
      {
         var _loc2_:Object = this._432720173isLeader;
         if(_loc2_ !== param1)
         {
            this._432720173isLeader = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"isLeader",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get maxMp() : int
      {
         return this._103671335maxMp;
      }
      
      [Bindable(event="propertyChange")]
      public function get resUrl() : String
      {
         return this._934457169resUrl;
      }
      
      public function set maxExp(param1:Number) : void
      {
         var _loc2_:Object = this._1081163239maxExp;
         if(_loc2_ !== param1)
         {
            this._1081163239maxExp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"maxExp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get currentSp() : int
      {
         return this._657608118currentSp;
      }
      
      public function set showExp(param1:Boolean) : void
      {
         var _loc2_:Object = this._2067266016showExp;
         if(_loc2_ !== param1)
         {
            this._2067266016showExp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"showExp",_loc2_,param1));
         }
      }
      
      public function set maxSp(param1:int) : void
      {
         var _loc2_:Object = this._103671521maxSp;
         if(_loc2_ !== param1)
         {
            this._103671521maxSp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"maxSp",_loc2_,param1));
         }
      }
      
      public function dispatchEvent(param1:Event) : Boolean
      {
         return _bindingEventDispatcher.dispatchEvent(param1);
      }
      
      public function set currentExp(param1:Number) : void
      {
         var _loc2_:Object = this._1088997916currentExp;
         if(_loc2_ !== param1)
         {
            this._1088997916currentExp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"currentExp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get charClass() : String
      {
         return this._1536740290charClass;
      }
      
      public function removeEventListener(param1:String, param2:Function, param3:Boolean = false) : void
      {
         _bindingEventDispatcher.removeEventListener(param1,param2,param3);
      }
      
      public function addEventListener(param1:String, param2:Function, param3:Boolean = false, param4:int = 0, param5:Boolean = false) : void
      {
         _bindingEventDispatcher.addEventListener(param1,param2,param3,param4,param5);
      }
      
      public function set maxMp(param1:int) : void
      {
         var _loc2_:Object = this._103671335maxMp;
         if(_loc2_ !== param1)
         {
            this._103671335maxMp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"maxMp",_loc2_,param1));
         }
      }
      
      public function set currentHp(param1:int) : void
      {
         var _loc2_:Object = this._657607777currentHp;
         if(_loc2_ !== param1)
         {
            this._657607777currentHp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"currentHp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get isLeader() : Boolean
      {
         return this._432720173isLeader;
      }
      
      public function set resUrl(param1:String) : void
      {
         var _loc2_:Object = this._934457169resUrl;
         if(_loc2_ !== param1)
         {
            this._934457169resUrl = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"resUrl",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get showExp() : Boolean
      {
         return this._2067266016showExp;
      }
      
      [Bindable(event="propertyChange")]
      public function get currentHp() : int
      {
         return this._657607777currentHp;
      }
      
      [Bindable(event="propertyChange")]
      public function get currentExp() : Number
      {
         return this._1088997916currentExp;
      }
      
      public function set currentSp(param1:int) : void
      {
         var _loc2_:Object = this._657608118currentSp;
         if(_loc2_ !== param1)
         {
            this._657608118currentSp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"currentSp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get maxSp() : int
      {
         return this._103671521maxSp;
      }
      
      public function set currentMp(param1:int) : void
      {
         var _loc2_:Object = this._657607932currentMp;
         if(_loc2_ !== param1)
         {
            this._657607932currentMp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"currentMp",_loc2_,param1));
         }
      }
      
      public function hasEventListener(param1:String) : Boolean
      {
         return _bindingEventDispatcher.hasEventListener(param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get currentMp() : int
      {
         return this._657607932currentMp;
      }
   }
}

