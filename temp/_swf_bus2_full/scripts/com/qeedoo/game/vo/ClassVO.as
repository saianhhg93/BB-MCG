package com.qeedoo.game.vo
{
   import flash.events.Event;
   import flash.events.EventDispatcher;
   import flash.events.IEventDispatcher;
   import mx.events.PropertyChangeEvent;
   
   public class ClassVO implements IEventDispatcher
   {
      
      private var _1259379801resCodeFemale:Number;
      
      private var _3355id:int;
      
      private var _1543550368aptAgility:int;
      
      private var _1270522743attEnergy:int;
      
      private var _1484072972largeImgFemale:Number;
      
      private var _1319279616attIntelligence:int;
      
      private var _348170509aptEnergy:int;
      
      private var _1507058930iconCodeFemale:Number;
      
      private var _985636905descriptionMale:String;
      
      private var _1918674506colorCodeMale3:int;
      
      private var _183433628attAgility:int;
      
      private var _646890503brightCode:int;
      
      private var _3373707name:String;
      
      private var _349942603largeImgMale:Number;
      
      private var _1911434378aptStamina:int;
      
      private var _2107580008descriptionFemale:String;
      
      private var _726281148imgCodeFemale:Number;
      
      private var _430564954resCodeMale:Number;
      
      private var _1023416178attStamina:int;
      
      private var _1330341732classDescription:String;
      
      private var _1918674507colorCodeMale2:int;
      
      private var _1905926168schoolDescription:String;
      
      private var _bindingEventDispatcher:EventDispatcher = new EventDispatcher(IEventDispatcher(this));
      
      private var _1187557461colorCodeFemale1:int;
      
      private var _766017843iconCodeMale:Number;
      
      private var _1187557462colorCodeFemale2:int;
      
      private var _1187557463colorCodeFemale3:int;
      
      private var _395626106aptStrength:int;
      
      private var _1181680126attStrength:int;
      
      private var _1918674508colorCodeMale1:int;
      
      private var _702954884aptIntelligence:int;
      
      private var _1934232963imgCodeMale:Number;
      
      public function ClassVO()
      {
         super();
      }
      
      [Bindable(event="propertyChange")]
      public function get attIntelligence() : int
      {
         return this._1319279616attIntelligence;
      }
      
      [Bindable(event="propertyChange")]
      public function get attStrength() : int
      {
         return this._1181680126attStrength;
      }
      
      public function set attStrength(param1:int) : void
      {
         var _loc2_:Object = this._1181680126attStrength;
         if(_loc2_ !== param1)
         {
            this._1181680126attStrength = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"attStrength",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get brightCode() : int
      {
         return this._646890503brightCode;
      }
      
      public function set aptIntelligence(param1:int) : void
      {
         var _loc2_:Object = this._702954884aptIntelligence;
         if(_loc2_ !== param1)
         {
            this._702954884aptIntelligence = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"aptIntelligence",_loc2_,param1));
         }
      }
      
      public function set aptStrength(param1:int) : void
      {
         var _loc2_:Object = this._395626106aptStrength;
         if(_loc2_ !== param1)
         {
            this._395626106aptStrength = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"aptStrength",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get aptEnergy() : int
      {
         return this._348170509aptEnergy;
      }
      
      public function set brightCode(param1:int) : void
      {
         var _loc2_:Object = this._646890503brightCode;
         if(_loc2_ !== param1)
         {
            this._646890503brightCode = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"brightCode",_loc2_,param1));
         }
      }
      
      public function set attIntelligence(param1:int) : void
      {
         var _loc2_:Object = this._1319279616attIntelligence;
         if(_loc2_ !== param1)
         {
            this._1319279616attIntelligence = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"attIntelligence",_loc2_,param1));
         }
      }
      
      public function set aptStamina(param1:int) : void
      {
         var _loc2_:Object = this._1911434378aptStamina;
         if(_loc2_ !== param1)
         {
            this._1911434378aptStamina = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"aptStamina",_loc2_,param1));
         }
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
      
      public function set attEnergy(param1:int) : void
      {
         var _loc2_:Object = this._1270522743attEnergy;
         if(_loc2_ !== param1)
         {
            this._1270522743attEnergy = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"attEnergy",_loc2_,param1));
         }
      }
      
      public function set aptEnergy(param1:int) : void
      {
         var _loc2_:Object = this._348170509aptEnergy;
         if(_loc2_ !== param1)
         {
            this._348170509aptEnergy = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"aptEnergy",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get id() : int
      {
         return this._3355id;
      }
      
      public function set attStamina(param1:int) : void
      {
         var _loc2_:Object = this._1023416178attStamina;
         if(_loc2_ !== param1)
         {
            this._1023416178attStamina = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"attStamina",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get descriptionMale() : String
      {
         return this._985636905descriptionMale;
      }
      
      [Bindable(event="propertyChange")]
      public function get iconCodeMale() : Number
      {
         return this._766017843iconCodeMale;
      }
      
      public function set id(param1:int) : void
      {
         var _loc2_:Object = this._3355id;
         if(_loc2_ !== param1)
         {
            this._3355id = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"id",_loc2_,param1));
         }
      }
      
      public function dispatchEvent(param1:Event) : Boolean
      {
         return _bindingEventDispatcher.dispatchEvent(param1);
      }
      
      public function removeEventListener(param1:String, param2:Function, param3:Boolean = false) : void
      {
         _bindingEventDispatcher.removeEventListener(param1,param2,param3);
      }
      
      public function addEventListener(param1:String, param2:Function, param3:Boolean = false, param4:int = 0, param5:Boolean = false) : void
      {
         _bindingEventDispatcher.addEventListener(param1,param2,param3,param4,param5);
      }
      
      public function set descriptionMale(param1:String) : void
      {
         var _loc2_:Object = this._985636905descriptionMale;
         if(_loc2_ !== param1)
         {
            this._985636905descriptionMale = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"descriptionMale",_loc2_,param1));
         }
      }
      
      public function set data(param1:Object) : void
      {
         var _loc2_:Object = null;
         for(_loc2_ in param1)
         {
            if(hasOwnProperty(_loc2_))
            {
               this[_loc2_] = param1[_loc2_];
            }
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get colorCodeFemale1() : int
      {
         return this._1187557461colorCodeFemale1;
      }
      
      [Bindable(event="propertyChange")]
      public function get colorCodeFemale2() : int
      {
         return this._1187557462colorCodeFemale2;
      }
      
      [Bindable(event="propertyChange")]
      public function get colorCodeFemale3() : int
      {
         return this._1187557463colorCodeFemale3;
      }
      
      [Bindable(event="propertyChange")]
      public function get resCodeFemale() : Number
      {
         return this._1259379801resCodeFemale;
      }
      
      [Bindable(event="propertyChange")]
      public function get resCodeMale() : Number
      {
         return this._430564954resCodeMale;
      }
      
      [Bindable(event="propertyChange")]
      public function get aptAgility() : int
      {
         return this._1543550368aptAgility;
      }
      
      [Bindable(event="propertyChange")]
      public function get classDescription() : String
      {
         return this._1330341732classDescription;
      }
      
      public function set colorCodeMale1(param1:int) : void
      {
         var _loc2_:Object = this._1918674508colorCodeMale1;
         if(_loc2_ !== param1)
         {
            this._1918674508colorCodeMale1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"colorCodeMale1",_loc2_,param1));
         }
      }
      
      public function set largeImgMale(param1:Number) : void
      {
         var _loc2_:Object = this._349942603largeImgMale;
         if(_loc2_ !== param1)
         {
            this._349942603largeImgMale = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"largeImgMale",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get attAgility() : int
      {
         return this._183433628attAgility;
      }
      
      public function set colorCodeMale3(param1:int) : void
      {
         var _loc2_:Object = this._1918674506colorCodeMale3;
         if(_loc2_ !== param1)
         {
            this._1918674506colorCodeMale3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"colorCodeMale3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get descriptionFemale() : String
      {
         return this._2107580008descriptionFemale;
      }
      
      public function set colorCodeMale2(param1:int) : void
      {
         var _loc2_:Object = this._1918674507colorCodeMale2;
         if(_loc2_ !== param1)
         {
            this._1918674507colorCodeMale2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"colorCodeMale2",_loc2_,param1));
         }
      }
      
      public function set iconCodeMale(param1:Number) : void
      {
         var _loc2_:Object = this._766017843iconCodeMale;
         if(_loc2_ !== param1)
         {
            this._766017843iconCodeMale = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"iconCodeMale",_loc2_,param1));
         }
      }
      
      public function set imgCodeFemale(param1:Number) : void
      {
         var _loc2_:Object = this._726281148imgCodeFemale;
         if(_loc2_ !== param1)
         {
            this._726281148imgCodeFemale = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"imgCodeFemale",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get imgCodeMale() : Number
      {
         return this._1934232963imgCodeMale;
      }
      
      [Bindable(event="propertyChange")]
      public function get aptIntelligence() : int
      {
         return this._702954884aptIntelligence;
      }
      
      [Bindable(event="propertyChange")]
      public function get aptStrength() : int
      {
         return this._395626106aptStrength;
      }
      
      [Bindable(event="propertyChange")]
      public function get aptStamina() : int
      {
         return this._1911434378aptStamina;
      }
      
      [Bindable(event="propertyChange")]
      public function get name() : String
      {
         return this._3373707name;
      }
      
      public function willTrigger(param1:String) : Boolean
      {
         return _bindingEventDispatcher.willTrigger(param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get attEnergy() : int
      {
         return this._1270522743attEnergy;
      }
      
      public function set colorCodeFemale1(param1:int) : void
      {
         var _loc2_:Object = this._1187557461colorCodeFemale1;
         if(_loc2_ !== param1)
         {
            this._1187557461colorCodeFemale1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"colorCodeFemale1",_loc2_,param1));
         }
      }
      
      public function set colorCodeFemale3(param1:int) : void
      {
         var _loc2_:Object = this._1187557463colorCodeFemale3;
         if(_loc2_ !== param1)
         {
            this._1187557463colorCodeFemale3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"colorCodeFemale3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get attStamina() : int
      {
         return this._1023416178attStamina;
      }
      
      public function set colorCodeFemale2(param1:int) : void
      {
         var _loc2_:Object = this._1187557462colorCodeFemale2;
         if(_loc2_ !== param1)
         {
            this._1187557462colorCodeFemale2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"colorCodeFemale2",_loc2_,param1));
         }
      }
      
      public function set resCodeMale(param1:Number) : void
      {
         var _loc2_:Object = this._430564954resCodeMale;
         if(_loc2_ !== param1)
         {
            this._430564954resCodeMale = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"resCodeMale",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get largeImgMale() : Number
      {
         return this._349942603largeImgMale;
      }
      
      public function set resCodeFemale(param1:Number) : void
      {
         var _loc2_:Object = this._1259379801resCodeFemale;
         if(_loc2_ !== param1)
         {
            this._1259379801resCodeFemale = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"resCodeFemale",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get colorCodeMale1() : int
      {
         return this._1918674508colorCodeMale1;
      }
      
      [Bindable(event="propertyChange")]
      public function get imgCodeFemale() : Number
      {
         return this._726281148imgCodeFemale;
      }
      
      [Bindable(event="propertyChange")]
      public function get colorCodeMale3() : int
      {
         return this._1918674506colorCodeMale3;
      }
      
      public function set aptAgility(param1:int) : void
      {
         var _loc2_:Object = this._1543550368aptAgility;
         if(_loc2_ !== param1)
         {
            this._1543550368aptAgility = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"aptAgility",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get colorCodeMale2() : int
      {
         return this._1918674507colorCodeMale2;
      }
      
      public function set classDescription(param1:String) : void
      {
         var _loc2_:Object = this._1330341732classDescription;
         if(_loc2_ !== param1)
         {
            this._1330341732classDescription = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"classDescription",_loc2_,param1));
         }
      }
      
      public function set descriptionFemale(param1:String) : void
      {
         var _loc2_:Object = this._2107580008descriptionFemale;
         if(_loc2_ !== param1)
         {
            this._2107580008descriptionFemale = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"descriptionFemale",_loc2_,param1));
         }
      }
      
      public function set schoolDescription(param1:String) : void
      {
         var _loc2_:Object = this._1905926168schoolDescription;
         if(_loc2_ !== param1)
         {
            this._1905926168schoolDescription = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"schoolDescription",_loc2_,param1));
         }
      }
      
      public function set iconCodeFemale(param1:Number) : void
      {
         var _loc2_:Object = this._1507058930iconCodeFemale;
         if(_loc2_ !== param1)
         {
            this._1507058930iconCodeFemale = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"iconCodeFemale",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get schoolDescription() : String
      {
         return this._1905926168schoolDescription;
      }
      
      public function set attAgility(param1:int) : void
      {
         var _loc2_:Object = this._183433628attAgility;
         if(_loc2_ !== param1)
         {
            this._183433628attAgility = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"attAgility",_loc2_,param1));
         }
      }
      
      public function set largeImgFemale(param1:Number) : void
      {
         var _loc2_:Object = this._1484072972largeImgFemale;
         if(_loc2_ !== param1)
         {
            this._1484072972largeImgFemale = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"largeImgFemale",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get iconCodeFemale() : Number
      {
         return this._1507058930iconCodeFemale;
      }
      
      [Bindable(event="propertyChange")]
      public function get largeImgFemale() : Number
      {
         return this._1484072972largeImgFemale;
      }
      
      public function set imgCodeMale(param1:Number) : void
      {
         var _loc2_:Object = this._1934232963imgCodeMale;
         if(_loc2_ !== param1)
         {
            this._1934232963imgCodeMale = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"imgCodeMale",_loc2_,param1));
         }
      }
      
      public function hasEventListener(param1:String) : Boolean
      {
         return _bindingEventDispatcher.hasEventListener(param1);
      }
   }
}

