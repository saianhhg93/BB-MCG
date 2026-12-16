package
{
   import com.qeedoo.ui.view.comp.GroupMemberMapInfoCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_GroupMemberMapInfoCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_GroupMemberMapInfoCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         GroupMemberMapInfoCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_comp_GroupMemberMapInfoCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[3] = new PropertyWatcher("_map",{"propertyChange":true},[param3[3]],param2);
         param4[4] = new PropertyWatcher("_xy",{"propertyChange":true},[param3[4]],param2);
         param4[0] = new PropertyWatcher("_name",{"propertyChange":true},[param3[0]],param2);
         param4[2] = new PropertyWatcher("_level",{"propertyChange":true},[param3[2]],param2);
         param4[1] = new PropertyWatcher("_class",{"propertyChange":true},[param3[1]],param2);
         param4[3].updateParent(param1);
         param4[4].updateParent(param1);
         param4[0].updateParent(param1);
         param4[2].updateParent(param1);
         param4[1].updateParent(param1);
      }
   }
}

