package
{
   import com.qeedoo.ui.view.compDragable.VipShopPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_VipShopPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_VipShopPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         VipShopPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_VipShopPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[11] = new PropertyWatcher("btnReflashEnable",{"propertyChange":true},[param3[5]],param2);
         param4[11].updateParent(param1);
      }
   }
}

