package mx.controls
{
   import mx.controls.listClasses.TileBase;
   import mx.controls.listClasses.TileListItemRenderer;
   import mx.core.ClassFactory;
   import mx.core.mx_internal;
   
   use namespace mx_internal;
   
   public class TileList extends TileBase
   {
      
      mx_internal static const VERSION:String = "3.0.0.0";
      
      public function TileList()
      {
         super();
         itemRenderer = new ClassFactory(TileListItemRenderer);
      }
   }
}

