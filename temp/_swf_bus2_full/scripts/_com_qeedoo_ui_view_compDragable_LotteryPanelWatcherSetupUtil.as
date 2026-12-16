package
{
   import com.qeedoo.ui.view.compDragable.LotteryPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_LotteryPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_LotteryPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         LotteryPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_LotteryPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[13] = new PropertyWatcher("chanceCount",{"propertyChange":true},[param3[5],param3[11]],param2);
         param4[13].updateParent(param1);
      }
   }
}

