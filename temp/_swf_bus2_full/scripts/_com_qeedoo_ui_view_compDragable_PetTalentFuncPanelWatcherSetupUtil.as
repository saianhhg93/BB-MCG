package
{
   import com.qeedoo.ui.view.compDragable.PetTalentFuncPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PetTalentFuncPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PetTalentFuncPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetTalentFuncPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PetTalentFuncPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[31] = new PropertyWatcher("_point",{"propertyChange":true},[param3[50]],param2);
         param4[31].updateParent(param1);
      }
   }
}

