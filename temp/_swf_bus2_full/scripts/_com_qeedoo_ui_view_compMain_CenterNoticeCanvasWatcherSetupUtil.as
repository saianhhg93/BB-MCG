package
{
   import com.qeedoo.ui.view.compMain.CenterNoticeCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compMain_CenterNoticeCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compMain_CenterNoticeCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         CenterNoticeCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compMain_CenterNoticeCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[1] = new PropertyWatcher("height",{"heightChanged":true},[param3[1]],param2);
         param4[1].updateParent(param1);
      }
   }
}

