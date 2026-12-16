package
{
   import com.qeedoo.ui.view.compMain.MiniMapCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compMain_MiniMapCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compMain_MiniMapCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         MiniMapCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compMain_MiniMapCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[6] = new PropertyWatcher("_core",{"propertyChange":true},[param3[2]],param2);
         param4[1] = new PropertyWatcher("_player",{"propertyChange":true},[param3[0]],param2);
         param4[2] = new PropertyWatcher("posX",{"propertyChange":true},[param3[0]],null);
         param4[3] = new PropertyWatcher("posY",{"propertyChange":true},[param3[0]],null);
         param4[6].updateParent(param1);
         param4[1].updateParent(param1);
         param4[1].addChild(param4[2]);
         param4[1].addChild(param4[3]);
      }
   }
}

