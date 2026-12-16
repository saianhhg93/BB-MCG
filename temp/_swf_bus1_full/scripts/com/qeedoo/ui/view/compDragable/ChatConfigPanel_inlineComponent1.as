package com.qeedoo.ui.view.compDragable
{
   import flash.events.MouseEvent;
   import mx.controls.RadioButton;
   import mx.events.PropertyChangeEvent;
   
   public class ChatConfigPanel_inlineComponent1 extends RadioButton
   {
      
      private var _88844982outerDocument:ChatConfigPanel;
      
      public function ChatConfigPanel_inlineComponent1()
      {
         super();
         this.selectedField = "name";
         this.addEventListener("click",___ChatConfigPanel_inlineComponent1_RadioButton1_click);
      }
      
      public function set outerDocument(param1:ChatConfigPanel) : void
      {
         var _loc2_:Object = this._88844982outerDocument;
         if(_loc2_ !== param1)
         {
            this._88844982outerDocument = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"outerDocument",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get outerDocument() : ChatConfigPanel
      {
         return this._88844982outerDocument;
      }
      
      override public function initialize() : void
      {
         super.initialize();
      }
      
      private function onClick() : void
      {
         outerDocument.onItemClick();
      }
      
      public function ___ChatConfigPanel_inlineComponent1_RadioButton1_click(param1:MouseEvent) : void
      {
         onClick();
      }
   }
}

