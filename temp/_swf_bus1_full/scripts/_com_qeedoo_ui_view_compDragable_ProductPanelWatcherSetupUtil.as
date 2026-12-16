package
{
   import com.qeedoo.ui.view.compDragable.ProductPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_ProductPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_ProductPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ProductPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_ProductPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[19] = new PropertyWatcher("left",{"propertyChange":true},[param3[12]],param2);
         param4[16] = new PropertyWatcher("num",{"propertyChange":true},[param3[11]],param2);
         param4[19].updateParent(param1);
         param4[16].updateParent(param1);
      }
   }
}

