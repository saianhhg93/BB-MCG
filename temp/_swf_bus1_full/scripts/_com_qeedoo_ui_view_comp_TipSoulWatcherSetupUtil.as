package
{
   import com.qeedoo.ui.view.comp.TipSoul;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipSoulWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipSoulWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipSoul.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipSoulWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[8] = new PropertyWatcher("nextEff",{"propertyChange":true},[param3[5]],param2);
         param4[0] = new PropertyWatcher("soulName",{"propertyChange":true},[param3[0]],param2);
         param4[5] = new PropertyWatcher("effDesc",{"propertyChange":true},[param3[3]],param2);
         param4[1] = new PropertyWatcher("curExp",{"propertyChange":true},[param3[1]],param2);
         param4[8].updateParent(param1);
         param4[0].updateParent(param1);
         param4[5].updateParent(param1);
         param4[1].updateParent(param1);
      }
   }
}

