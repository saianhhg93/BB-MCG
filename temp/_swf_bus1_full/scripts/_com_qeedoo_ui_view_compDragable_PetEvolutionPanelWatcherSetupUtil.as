package
{
   import com.qeedoo.ui.view.compDragable.PetEvolutionPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PetEvolutionPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PetEvolutionPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetEvolutionPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PetEvolutionPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[39] = new PropertyWatcher("basicProData",{"propertyChange":true},[param3[37]],param2);
         param4[53] = new PropertyWatcher("_core",{"propertyChange":true},[param3[44]],param2);
         param4[54] = new PropertyWatcher("player",{"propertyChange":true},[param3[44]],null);
         param4[55] = new PropertyWatcher("npPnt",{"propertyChange":true},[param3[44]],null);
         param4[18] = new PropertyWatcher("petProData",{"propertyChange":true},[param3[12]],param2);
         param4[6] = new PropertyWatcher("pageTab",{"propertyChange":true},[param3[4]],param2);
         param4[7] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[4]],null);
         param4[39].updateParent(param1);
         param4[53].updateParent(param1);
         param4[53].addChild(param4[54]);
         param4[54].addChild(param4[55]);
         param4[18].updateParent(param1);
         param4[6].updateParent(param1);
         param4[6].addChild(param4[7]);
      }
   }
}

