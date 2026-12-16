package
{
   import com.qeedoo.ui.view.compDragable.SecretTreasureHuntPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_SecretTreasureHuntPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_SecretTreasureHuntPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         SecretTreasureHuntPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_SecretTreasureHuntPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[20] = new PropertyWatcher("XYSZNum",{"propertyChange":true},[param3[14]],param2);
         param4[18] = new PropertyWatcher("PTSZNum",{"propertyChange":true},[param3[12]],param2);
         param4[20].updateParent(param1);
         param4[18].updateParent(param1);
      }
   }
}

