package
{
   import com.qeedoo.ui.view.comp.ReplayListDetail;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_ReplayListDetailWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_ReplayListDetailWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ReplayListDetail.watcherSetupUtil = new _com_qeedoo_ui_view_comp_ReplayListDetailWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[3] = new PropertyWatcher("_bid",{"propertyChange":true},[param3[1],param3[3]],param2);
         param4[3].updateParent(param1);
      }
   }
}

