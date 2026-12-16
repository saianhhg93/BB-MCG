package com.qeedoo.ui.view.compDragable
{
   import mx.controls.Label;
   import mx.events.PropertyChangeEvent;
   
   public class ActivePanel_inlineComponent1 extends Label
   {
      
      private var _88844982outerDocument:ActivePanel;
      
      public function ActivePanel_inlineComponent1()
      {
         super();
         this.toolTip = "Số lần xem hôn lễ quý giá";
      }
      
      [Bindable(event="propertyChange")]
      public function get outerDocument() : ActivePanel
      {
         return this._88844982outerDocument;
      }
      
      override public function initialize() : void
      {
         super.initialize();
      }
      
      public function set outerDocument(param1:ActivePanel) : void
      {
         var _loc2_:Object = this._88844982outerDocument;
         if(_loc2_ !== param1)
         {
            this._88844982outerDocument = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"outerDocument",_loc2_,param1));
         }
      }
   }
}

