package
{
   import com.qeedoo.ui.view.compDragable.GroupRecruitUpdatePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_GroupRecruitUpdatePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_GroupRecruitUpdatePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         GroupRecruitUpdatePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_GroupRecruitUpdatePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[12] = new PropertyWatcher("ns_minute",{"propertyChange":true},[param3[6]],param2);
         param4[13] = new PropertyWatcher("rl_h",{"propertyChange":true},[param3[7]],param2);
         param4[11] = new PropertyWatcher("ns_hour",{"propertyChange":true},[param3[5]],param2);
         param4[8] = new PropertyWatcher("title",{"propertyChange":true},[param3[3],param3[9]],param2);
         param4[18] = new PropertyWatcher("list",{"propertyChange":true},[param3[12]],param2);
         param4[14] = new PropertyWatcher("rl_m",{"propertyChange":true},[param3[8]],param2);
         param4[17] = new PropertyWatcher("cb_fb",{"propertyChange":true},[param3[11]],param2);
         param4[12].updateParent(param1);
         param4[13].updateParent(param1);
         param4[11].updateParent(param1);
         param4[8].updateParent(param1);
         param4[18].updateParent(param1);
         param4[14].updateParent(param1);
         param4[17].updateParent(param1);
      }
   }
}

