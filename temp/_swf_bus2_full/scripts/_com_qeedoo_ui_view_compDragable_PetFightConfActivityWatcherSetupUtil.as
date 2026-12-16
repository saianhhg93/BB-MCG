package
{
   import com.qeedoo.ui.view.compDragable.PetFightConfActivity;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PetFightConfActivityWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PetFightConfActivityWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetFightConfActivity.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PetFightConfActivityWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[14] = new PropertyWatcher("_petArenaHasTicket",{"propertyChange":true},[param3[11]],param2);
         param4[13] = new PropertyWatcher("_setForPetCross",{"propertyChange":true},[param3[11]],param2);
         param4[17] = new PropertyWatcher("_randNmae",{"propertyChange":true},[param3[13]],param2);
         param4[14].updateParent(param1);
         param4[13].updateParent(param1);
         param4[17].updateParent(param1);
      }
   }
}

