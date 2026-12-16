package
{
   import com.qeedoo.ui.view.compDragable.PetHandbook;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PetHandbookWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PetHandbookWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetHandbook.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PetHandbookWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[83] = new PropertyWatcher("player",{"propertyChange":true},[param3[43],param3[45]],null);
         param4[84] = new PropertyWatcher("npPnt",{"propertyChange":true},[param3[43],param3[45]],null);
         param4[83].updateParent(param2.apply(param1,["_core"]));
         param4[83].addChild(param4[84]);
      }
   }
}

