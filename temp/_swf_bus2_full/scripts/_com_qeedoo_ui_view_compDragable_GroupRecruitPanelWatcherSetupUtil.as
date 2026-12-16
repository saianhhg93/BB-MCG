package
{
   import com.qeedoo.ui.view.compDragable.GroupRecruitPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_GroupRecruitPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_GroupRecruitPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         GroupRecruitPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_GroupRecruitPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[23] = new PropertyWatcher("pageRoomList",{"propertyChange":true},[param3[10]],param2);
         param4[23].updateParent(param1);
      }
   }
}

