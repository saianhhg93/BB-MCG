package
{
   import com.qeedoo.ui.view.comp.GroupMemberCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_GroupMemberCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_GroupMemberCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         GroupMemberCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_comp_GroupMemberCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("_url",{"propertyChange":true},[param3[0]],param2);
         param4[2] = new PropertyWatcher("_is_Afk",{"propertyChange":true},[param3[2]],param2);
         param4[0].updateParent(param1);
         param4[2].updateParent(param1);
      }
   }
}

