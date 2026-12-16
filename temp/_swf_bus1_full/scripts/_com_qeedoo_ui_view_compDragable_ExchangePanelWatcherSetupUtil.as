package
{
   import com.qeedoo.ui.view.compDragable.ExchangePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_ExchangePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_ExchangePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ExchangePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_ExchangePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[14] = new PropertyWatcher("awardPoint",{"propertyChange":true},[param3[8],param3[9],param3[10]],param2);
         param4[9] = new PropertyWatcher("point",{"propertyChange":true},[param3[2],param3[5],param3[6]],param2);
         param4[14].updateParent(param1);
         param4[9].updateParent(param1);
      }
   }
}

