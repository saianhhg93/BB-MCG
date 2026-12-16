package
{
   import com.qeedoo.ui.view.compDragable.AnniversaryPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_AnniversaryPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_AnniversaryPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         AnniversaryPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_AnniversaryPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[7] = new PropertyWatcher("pageTab",{"propertyChange":true},[param3[4]],param2);
         param4[8] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[4]],null);
         param4[7].updateParent(param1);
         param4[7].addChild(param4[8]);
      }
   }
}

