package mx.effects
{
   import mx.core.mx_internal;
   import mx.effects.effectClasses.WipeUpInstance;
   
   use namespace mx_internal;
   
   public class WipeUp extends MaskEffect
   {
      
      mx_internal static const VERSION:String = "3.0.0.0";
      
      public function WipeUp(param1:Object = null)
      {
         super(param1);
         instanceClass = WipeUpInstance;
      }
   }
}

