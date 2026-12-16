package
{
   import com.qeedoo.ui.view.compDragable.ManJiuJianPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_ManJiuJianPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_ManJiuJianPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ManJiuJianPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_ManJiuJianPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[12] = new PropertyWatcher("angle",{"propertyChange":true},[param3[6],param3[7]],param2);
         param4[11] = new PropertyWatcher("uiC",{"propertyChange":true},[param3[5]],param2);
         param4[12].updateParent(param1);
         param4[11].updateParent(param1);
      }
   }
}

