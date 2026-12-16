package
{
   import com.qeedoo.ui.view.compDragable.SysInfoPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_SysInfoPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_SysInfoPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         SysInfoPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_SysInfoPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("realFps",{"propertyChange":true},[param3[0]],param2);
         param4[2] = new PropertyWatcher("mem",{"propertyChange":true},[param3[1]],param2);
         param4[0].updateParent(param1);
         param4[2].updateParent(param1);
      }
   }
}

