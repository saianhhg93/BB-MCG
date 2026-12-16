package
{
   import com.qeedoo.ui.view.compDragable.WingAdvancedPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_WingAdvancedPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_WingAdvancedPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         WingAdvancedPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_WingAdvancedPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[16] = new PropertyWatcher("pageSelector",{"propertyChange":true},[param3[8]],param2);
         param4[16].updateParent(param1);
      }
   }
}

