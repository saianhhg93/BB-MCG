package com.qeedoo.ui.view.compDragable
{
   import flash.utils.ByteArray;
   import mx.core.MovieClipLoaderAsset;
   
   [Embed(source="/_assets/assets.swf", symbol="symbol4254")]
   public class Treasure_treasureSelectEff extends MovieClipLoaderAsset
   {
      
      private static var bytes:ByteArray = null;
      
      public var dataClass:Class = Treasure_treasureSelectEff_dataClass;
      
      public function Treasure_treasureSelectEff()
      {
         super();
         initialWidth = 640 / 20;
         initialHeight = 640 / 20;
      }
      
      override public function get movieClipData() : ByteArray
      {
         if(bytes == null)
         {
            bytes = ByteArray(new dataClass());
         }
         return bytes;
      }
   }
}

