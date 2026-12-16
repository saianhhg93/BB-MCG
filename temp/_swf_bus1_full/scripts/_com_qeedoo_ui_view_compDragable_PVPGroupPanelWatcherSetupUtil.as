package
{
   import com.qeedoo.ui.view.compDragable.PVPGroupPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PVPGroupPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PVPGroupPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PVPGroupPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PVPGroupPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[55] = new PropertyWatcher("_resultStr",{"propertyChange":true},[param3[32]],param2);
         param4[23] = new PropertyWatcher("_left",{"propertyChange":true},[param3[10]],param2);
         param4[35] = new PropertyWatcher("_rank",{"propertyChange":true},[param3[17]],param2);
         param4[38] = new PropertyWatcher("_point",{"propertyChange":true},[param3[19]],param2);
         param4[45] = new PropertyWatcher("_roomId",{"propertyChange":true},[param3[23]],param2);
         param4[55].updateParent(param1);
         param4[23].updateParent(param1);
         param4[35].updateParent(param1);
         param4[38].updateParent(param1);
         param4[45].updateParent(param1);
      }
   }
}

