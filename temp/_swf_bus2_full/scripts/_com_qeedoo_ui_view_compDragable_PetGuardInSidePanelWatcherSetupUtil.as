package
{
   import com.qeedoo.ui.view.compDragable.PetGuardInSidePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PetGuardInSidePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PetGuardInSidePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetGuardInSidePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PetGuardInSidePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[13] = new PropertyWatcher("player",{"propertyChange":true},[param3[5]],null);
         param4[14] = new PropertyWatcher("petguardin",{"propertyChange":true},[param3[5]],null);
         param4[13].updateParent(param2.apply(param1,["_core"]));
         param4[13].addChild(param4[14]);
      }
   }
}

