package
{
   import com.qeedoo.ui.view.compMain.SystemBarCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compMain_SystemBarCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compMain_SystemBarCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         SystemBarCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compMain_SystemBarCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[9] = new PropertyWatcher("wipeDown",{"propertyChange":true},[param3[4]],param2);
         param4[8] = new PropertyWatcher("wipeUp",{"propertyChange":true},[param3[3]],param2);
         param4[9].updateParent(param1);
         param4[8].updateParent(param1);
      }
   }
}

