package
{
   import com.qeedoo.ui.view.comp.MagicCrystalCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_MagicCrystalCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_MagicCrystalCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         MagicCrystalCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_comp_MagicCrystalCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[7] = new PropertyWatcher("_smc",{"propertyChange":true},[param3[4]],param2);
         param4[10] = new PropertyWatcher("_max",{"propertyChange":true},[param3[6]],param2);
         param4[5] = new PropertyWatcher("_active",{"propertyChange":true},[param3[2],param3[9]],param2);
         param4[6] = new PropertyWatcher("_lmc",{"propertyChange":true},[param3[3]],param2);
         param4[7].updateParent(param1);
         param4[10].updateParent(param1);
         param4[5].updateParent(param1);
         param4[6].updateParent(param1);
      }
   }
}

