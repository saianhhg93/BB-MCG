package
{
   import com.qeedoo.ui.view.comp.FuncBag;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_FuncBagWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_FuncBagWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         FuncBag.watcherSetupUtil = new _com_qeedoo_ui_view_comp_FuncBagWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[7] = new PropertyWatcher("_heightDown",{"propertyChange":true},[param3[5]],param2);
         param4[0] = new PropertyWatcher("_width",{"propertyChange":true},[param3[0],param3[4]],param2);
         param4[1] = new PropertyWatcher("_heightUp",{"propertyChange":true},[param3[1]],param2);
         param4[7].updateParent(param1);
         param4[0].updateParent(param1);
         param4[1].updateParent(param1);
      }
   }
}

