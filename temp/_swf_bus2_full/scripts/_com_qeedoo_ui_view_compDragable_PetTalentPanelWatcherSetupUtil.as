package
{
   import com.qeedoo.ui.view.compDragable.PetTalentPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PetTalentPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PetTalentPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetTalentPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PetTalentPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[17] = new PropertyWatcher("_point",{"propertyChange":true},[param3[14]],param2);
         param4[18] = new PropertyWatcher("_totalPowerL",{"propertyChange":true},[param3[15]],param2);
         param4[22] = new PropertyWatcher("_rate",{"propertyChange":true},[param3[31]],param2);
         param4[17].updateParent(param1);
         param4[18].updateParent(param1);
         param4[22].updateParent(param1);
      }
   }
}

