package
{
   import com.qeedoo.ui.view.compDragable.ConstructionManager;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.binding.RepeaterItemWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_ConstructionManagerWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_ConstructionManagerWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ConstructionManager.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_ConstructionManagerWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[3] = new PropertyWatcher("buildList",{"propertyChange":true},[param3[1],param3[3]],param2);
         param4[4] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[1],param3[3]],null);
         param4[6] = new RepeaterItemWatcher(param4[4]);
         param4[7] = new PropertyWatcher("id",null,[param3[3]],null);
         param4[3].updateParent(param1);
         param4[3].addChild(param4[4]);
         param4[4].addChild(param4[6]);
         param4[6].addChild(param4[7]);
      }
   }
}

