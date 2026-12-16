package
{
   import com.qeedoo.ui.view.compMain.GroupInfoCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compMain_GroupInfoCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compMain_GroupInfoCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         GroupInfoCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compMain_GroupInfoCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("_core",{"propertyChange":true},[param3[0]],param2);
         param4[1] = new PropertyWatcher("player",{"propertyChange":true},[param3[0]],null);
         param4[2] = new PropertyWatcher("groupAC",{"propertyChange":true},[param3[0]],null);
         param4[3] = new PropertyWatcher("rp",{"propertyChange":true},[param3[1]],param2);
         param4[4] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[1]],null);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[1]);
         param4[1].addChild(param4[2]);
         param4[3].updateParent(param1);
         param4[3].addChild(param4[4]);
      }
   }
}

