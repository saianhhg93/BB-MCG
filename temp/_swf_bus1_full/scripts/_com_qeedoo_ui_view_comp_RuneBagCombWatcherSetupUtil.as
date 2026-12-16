package
{
   import com.qeedoo.ui.view.comp.RuneBagComb;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_RuneBagCombWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_RuneBagCombWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         RuneBagComb.watcherSetupUtil = new _com_qeedoo_ui_view_comp_RuneBagCombWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[4] = new PropertyWatcher("pageTab",{"propertyChange":true},[param3[2]],param2);
         param4[5] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[2]],null);
         param4[4].updateParent(param1);
         param4[4].addChild(param4[5]);
      }
   }
}

