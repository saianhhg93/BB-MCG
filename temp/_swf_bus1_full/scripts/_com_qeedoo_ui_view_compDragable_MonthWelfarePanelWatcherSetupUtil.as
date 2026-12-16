package
{
   import com.qeedoo.ui.view.compDragable.MonthWelfarePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_MonthWelfarePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_MonthWelfarePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         MonthWelfarePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_MonthWelfarePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[10] = new PropertyWatcher("angle",{"propertyChange":true},[param3[5],param3[6]],param2);
         param4[9] = new PropertyWatcher("uiC",{"propertyChange":true},[param3[4]],param2);
         param4[10].updateParent(param1);
         param4[9].updateParent(param1);
      }
   }
}

