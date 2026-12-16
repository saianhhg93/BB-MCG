package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.ui.view.comp.RendererImageLabel;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.PropertyChangeEvent;
   
   public class ChangeColorPanel_inlineComponent1 extends RendererImageLabel
   {
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({"type":RendererImageLabel});
      
      private var _88844982outerDocument:ChangeColorPanel;
      
      public function ChangeColorPanel_inlineComponent1()
      {
         super();
         mx_internal::_document = this;
      }
      
      override public function initialize() : void
      {
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         super.initialize();
      }
      
      public function set outerDocument(param1:ChangeColorPanel) : void
      {
         var _loc2_:Object = this._88844982outerDocument;
         if(_loc2_ !== param1)
         {
            this._88844982outerDocument = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"outerDocument",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get outerDocument() : ChangeColorPanel
      {
         return this._88844982outerDocument;
      }
   }
}

