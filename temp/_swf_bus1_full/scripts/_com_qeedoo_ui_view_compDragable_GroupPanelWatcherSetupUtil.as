package
{
   import com.qeedoo.ui.view.compDragable.GroupPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_GroupPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_GroupPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         GroupPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_GroupPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[6] = new PropertyWatcher("_core",{"propertyChange":true},[param3[16],param3[2],param3[18],param3[20],param3[7],param3[23],param3[25],param3[27],param3[12],param3[13],param3[15]],param2);
         param4[7] = new PropertyWatcher("player",{"propertyChange":true},[param3[16],param3[2],param3[18],param3[20],param3[7],param3[23],param3[25],param3[27],param3[12],param3[13],param3[15]],null);
         param4[17] = new PropertyWatcher("groupRequestAC",{"propertyChange":true},[param3[7]],null);
         param4[27] = new PropertyWatcher("isLeader",{"propertyChange":true},[param3[16],param3[20],param3[23],param3[25],param3[27],param3[13]],null);
         param4[26] = new PropertyWatcher("inGroup",{"propertyChange":true},[param3[18],param3[23],param3[25],param3[27],param3[12],param3[15]],null);
         param4[8] = new PropertyWatcher("groupAC",{"propertyChange":true},[param3[2]],null);
         param4[6].updateParent(param1);
         param4[6].addChild(param4[7]);
         param4[7].addChild(param4[17]);
         param4[7].addChild(param4[27]);
         param4[7].addChild(param4[26]);
         param4[7].addChild(param4[8]);
      }
   }
}

