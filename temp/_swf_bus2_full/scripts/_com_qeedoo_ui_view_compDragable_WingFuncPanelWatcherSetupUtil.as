package
{
   import com.qeedoo.ui.resource.ResManager;
   import com.qeedoo.ui.view.compDragable.WingFuncPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.binding.StaticPropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_WingFuncPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_WingFuncPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         WingFuncPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_WingFuncPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[26] = new PropertyWatcher("advanceJoinEnable",{"propertyChange":true},[param3[23]],param2);
         param4[5] = new StaticPropertyWatcher("TOTEM_MAGIC_WEAPON",{"propertyChange":true},[param3[2]],null);
         param4[26].updateParent(param1);
         param4[5].updateParent(ResManager);
      }
   }
}

