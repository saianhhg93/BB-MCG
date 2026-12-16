package
{
   import com.qeedoo.ui.view.compDragable.ChangeColorPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_ChangeColorPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_ChangeColorPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ChangeColorPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_ChangeColorPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[14] = new PropertyWatcher("colorCode",{"propertyChange":true},[param3[6]],param2);
         param4[14].updateParent(param1);
      }
   }
}

