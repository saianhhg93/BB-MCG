package
{
   import com.qeedoo.ui.view.compDragable.HeiYaoShiPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_HeiYaoShiPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_HeiYaoShiPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         HeiYaoShiPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_HeiYaoShiPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[5] = new PropertyWatcher("player",{"propertyChange":true},[param3[2],param3[3]],null);
         param4[7] = new PropertyWatcher("heiyaoshiPoint2",{"propertyChange":true},[param3[3]],null);
         param4[6] = new PropertyWatcher("heiyaoshiPoint",{"propertyChange":true},[param3[2]],null);
         param4[5].updateParent(param2.apply(param1,["_core"]));
         param4[5].addChild(param4[7]);
         param4[5].addChild(param4[6]);
      }
   }
}

