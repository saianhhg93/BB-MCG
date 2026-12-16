package
{
   import com.qeedoo.ui.view.compDragable.ChatConfigPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_ChatConfigPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_ChatConfigPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ChatConfigPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_ChatConfigPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[9] = new PropertyWatcher("pListArr",{"propertyChange":true},[param3[4]],param2);
         param4[9].updateParent(param1);
      }
   }
}

