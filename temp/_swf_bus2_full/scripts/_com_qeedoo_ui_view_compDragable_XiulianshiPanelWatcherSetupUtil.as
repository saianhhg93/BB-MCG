package
{
   import com.qeedoo.ui.view.compDragable.XiulianshiPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_XiulianshiPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_XiulianshiPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         XiulianshiPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_XiulianshiPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[4] = new PropertyWatcher("roomLevel",{"propertyChange":true},[param3[2]],param2);
         param4[4].updateParent(param1);
      }
   }
}

