package
{
   import com.qeedoo.ui.view.compDragable.WorldCupPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_WorldCupPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_WorldCupPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         WorldCupPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_WorldCupPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[84] = new PropertyWatcher("_myOutSc",{"propertyChange":true},[param3[42]],param2);
         param4[79] = new PropertyWatcher("_myTeamSc",{"propertyChange":true},[param3[39]],param2);
         param4[88] = new PropertyWatcher("player",{"propertyChange":true},[param3[65],param3[70],param3[58],param3[43]],null);
         param4[120] = new PropertyWatcher("worldCupGoldPoint",{"propertyChange":true},[param3[65],param3[58]],null);
         param4[89] = new PropertyWatcher("worldCupPoint",{"propertyChange":true},[param3[70],param3[43]],null);
         param4[84].updateParent(param1);
         param4[79].updateParent(param1);
         param4[88].updateParent(param2.apply(param1,["_core"]));
         param4[88].addChild(param4[120]);
         param4[88].addChild(param4[89]);
      }
   }
}

