package
{
   import com.qeedoo.ui.view.compDragable.WeddingBookPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_WeddingBookPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_WeddingBookPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         WeddingBookPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_WeddingBookPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[11] = new PropertyWatcher("_cbIdx",{"propertyChange":true},[param3[5]],param2);
         param4[22] = new PropertyWatcher("isBooked",{"propertyChange":true},[param3[11],param3[13]],param2);
         param4[11].updateParent(param1);
         param4[22].updateParent(param1);
      }
   }
}

