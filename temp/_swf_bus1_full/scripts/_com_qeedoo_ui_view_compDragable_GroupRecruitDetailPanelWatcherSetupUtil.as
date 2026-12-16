package
{
   import com.qeedoo.ui.view.compDragable.GroupRecruitDetailPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_GroupRecruitDetailPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_GroupRecruitDetailPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         GroupRecruitDetailPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_GroupRecruitDetailPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[7] = new PropertyWatcher("isLeader",{"propertyChange":true},[param3[16],param3[3],param3[6],param3[14]],param2);
         param4[7].updateParent(param1);
      }
   }
}

