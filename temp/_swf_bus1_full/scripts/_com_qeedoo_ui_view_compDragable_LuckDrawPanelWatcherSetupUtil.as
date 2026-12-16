package
{
   import com.qeedoo.ui.view.compDragable.LuckDrawPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_LuckDrawPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_LuckDrawPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         LuckDrawPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_LuckDrawPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[18] = new PropertyWatcher("chanceCount",{"propertyChange":true},[param3[8]],param2);
         param4[18].updateParent(param1);
      }
   }
}

