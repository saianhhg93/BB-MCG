package
{
   import com.qeedoo.ui.view.compDragable.ActivePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_ActivePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_ActivePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ActivePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_ActivePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[64] = new PropertyWatcher("pageCoupleArr",{"propertyChange":true},[param3[31]],param2);
         param4[64].updateParent(param1);
      }
   }
}

