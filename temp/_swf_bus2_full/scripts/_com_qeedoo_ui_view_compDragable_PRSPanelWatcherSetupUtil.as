package
{
   import com.qeedoo.ui.view.compDragable.PRSPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PRSPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PRSPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PRSPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PRSPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[13] = new PropertyWatcher("player",{"propertyChange":true},[param3[17],param3[6],param3[14]],null);
         param4[26] = new PropertyWatcher("realSoulStone",{"propertyChange":true},[param3[17],param3[14]],null);
         param4[14] = new PropertyWatcher("realSoulWater",{"propertyChange":true},[param3[6]],null);
         param4[6] = new PropertyWatcher("pageTab",{"propertyChange":true},[param3[3]],param2);
         param4[7] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[3]],null);
         param4[13].updateParent(param2.apply(param1,["_core"]));
         param4[13].addChild(param4[26]);
         param4[13].addChild(param4[14]);
         param4[6].updateParent(param1);
         param4[6].addChild(param4[7]);
      }
   }
}

