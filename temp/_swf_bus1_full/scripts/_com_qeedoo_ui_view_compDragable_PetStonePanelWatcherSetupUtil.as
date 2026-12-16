package
{
   import com.qeedoo.ui.view.compDragable.PetStonePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PetStonePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PetStonePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetStonePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PetStonePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[72] = new PropertyWatcher("player",{"propertyChange":true},[param3[69]],null);
         param4[73] = new PropertyWatcher("energyStone",{"propertyChange":true},[param3[69]],null);
         param4[6] = new PropertyWatcher("pageTab",{"propertyChange":true},[param3[3]],param2);
         param4[7] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[3]],null);
         param4[72].updateParent(param2.apply(param1,["_core"]));
         param4[72].addChild(param4[73]);
         param4[6].updateParent(param1);
         param4[6].addChild(param4[7]);
      }
   }
}

