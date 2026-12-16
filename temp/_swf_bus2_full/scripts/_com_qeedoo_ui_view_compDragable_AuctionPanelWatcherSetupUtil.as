package
{
   import com.qeedoo.ui.view.compDragable.AuctionPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_AuctionPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_AuctionPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         AuctionPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_AuctionPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[80] = new PropertyWatcher("player",{"propertyChange":true},[param3[43]],null);
         param4[6] = new PropertyWatcher("pageCtrl",{"propertyChange":true},[param3[2]],param2);
         param4[80].updateParent(param2.apply(param1,["_core"]));
         param4[6].updateParent(param1);
      }
   }
}

