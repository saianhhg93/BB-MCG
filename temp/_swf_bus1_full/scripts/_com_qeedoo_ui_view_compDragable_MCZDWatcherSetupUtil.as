package
{
   import com.qeedoo.ui.view.compDragable.MCZD;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_MCZDWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_MCZDWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         MCZD.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_MCZDWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[9] = new PropertyWatcher("mczdTodayRank",{"propertyChange":true},[param3[4]],param2);
         param4[12] = new PropertyWatcher("mczdAllRank",{"propertyChange":true},[param3[6]],param2);
         param4[9].updateParent(param1);
         param4[12].updateParent(param1);
      }
   }
}

