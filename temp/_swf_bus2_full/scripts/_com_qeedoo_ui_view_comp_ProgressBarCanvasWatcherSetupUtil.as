package
{
   import com.qeedoo.ui.view.comp.ProgressBarCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_ProgressBarCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_ProgressBarCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ProgressBarCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_comp_ProgressBarCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[2] = new PropertyWatcher("cancelToolTip",{"propertyChange":true},[param3[2]],param2);
         param4[0] = new PropertyWatcher("progressName",{"propertyChange":true},[param3[0]],param2);
         param4[1] = new PropertyWatcher("showCancelButton",{"propertyChange":true},[param3[1]],param2);
         param4[2].updateParent(param1);
         param4[0].updateParent(param1);
         param4[1].updateParent(param1);
      }
   }
}

