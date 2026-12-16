package
{
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.ui.view.compDragable.UserSystemSetPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_UserSystemSetPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_UserSystemSetPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         UserSystemSetPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_UserSystemSetPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[52] = new PropertyWatcher("maxView",null,[param3[30]],null);
         param4[52].updateParent(GamePredef.GLOBAL_SETTING);
      }
   }
}

