package
{
   import com.qeedoo.ui.resource.ResManager;
   import com.qeedoo.ui.view.compDragable.DressPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.binding.StaticPropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_DressPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_DressPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         DressPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_DressPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[12] = new StaticPropertyWatcher("TOTEM_PET_FUNC1",{"propertyChange":true},[param3[56],param3[9]],null);
         param4[52] = new PropertyWatcher("bagTab",{"propertyChange":true},[param3[51]],param2);
         param4[53] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[51]],null);
         param4[46] = new PropertyWatcher("player",{"propertyChange":true},[param3[47]],null);
         param4[47] = new PropertyWatcher("shishangdian",{"propertyChange":true},[param3[47]],null);
         param4[6] = new PropertyWatcher("pageTab",{"propertyChange":true},[param3[3]],param2);
         param4[7] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[3]],null);
         param4[12].updateParent(ResManager);
         param4[52].updateParent(param1);
         param4[52].addChild(param4[53]);
         param4[46].updateParent(param2.apply(param1,["_core"]));
         param4[46].addChild(param4[47]);
         param4[6].updateParent(param1);
         param4[6].addChild(param4[7]);
      }
   }
}

