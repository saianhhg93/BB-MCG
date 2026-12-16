package com.qeedoo.ui.view.compDragable
{
   import flash.accessibility.*;
   import flash.debugger.*;
   import flash.display.*;
   import flash.errors.*;
   import flash.events.*;
   import flash.external.*;
   import flash.filters.*;
   import flash.geom.*;
   import flash.media.*;
   import flash.net.*;
   import flash.printing.*;
   import flash.profiler.*;
   import flash.system.*;
   import flash.text.*;
   import flash.ui.*;
   import flash.utils.*;
   import flash.xml.*;
   import mx.binding.*;
   import mx.controls.Label;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   public class CrossTeamFightPanel_inlineComponent1 extends Label
   {
      
      private var _88844982outerDocument:CrossTeamFightPanel;
      
      public function CrossTeamFightPanel_inlineComponent1()
      {
         super();
      }
      
      override public function set data(param1:Object) : void
      {
         super.data = param1;
         this.htmlText = param1.result;
      }
      
      [Bindable(event="propertyChange")]
      public function get outerDocument() : CrossTeamFightPanel
      {
         return this._88844982outerDocument;
      }
      
      override public function initialize() : void
      {
         super.initialize();
      }
      
      public function set outerDocument(param1:CrossTeamFightPanel) : void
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

