package
{
   import com.qeedoo.ui.view.compDragable.MagicArrayPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_MagicArrayPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_MagicArrayPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         MagicArrayPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_MagicArrayPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[148] = new PropertyWatcher("player",{"propertyChange":true},[param3[66],param3[102],param3[90],param3[78]],null);
         param4[149] = new PropertyWatcher("yijieElement",{"propertyChange":true},[param3[66],param3[102],param3[90],param3[78]],null);
         param4[148].updateParent(param2.apply(param1,["_core"]));
         param4[148].addChild(param4[149]);
      }
   }
}

