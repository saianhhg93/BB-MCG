package
{
   import com.qeedoo.ui.view.compMain.DogFightCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compMain_DogFightCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compMain_DogFightCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         DogFightCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compMain_DogFightCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("btnRank",{"propertyChange":true},[param3[0],param3[5]],param2);
         param4[2] = new PropertyWatcher("blueScoreLabel",{"propertyChange":true},[param3[2],param3[4]],param2);
         param4[1] = new PropertyWatcher("redScoreLabel",{"propertyChange":true},[param3[1],param3[3]],param2);
         param4[0].updateParent(param1);
         param4[2].updateParent(param1);
         param4[1].updateParent(param1);
      }
   }
}

