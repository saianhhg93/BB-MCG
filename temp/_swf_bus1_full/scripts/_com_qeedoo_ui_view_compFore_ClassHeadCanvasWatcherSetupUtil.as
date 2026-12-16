package
{
   import com.qeedoo.ui.view.compFore.ClassHeadCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compFore_ClassHeadCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compFore_ClassHeadCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ClassHeadCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compFore_ClassHeadCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[1] = new PropertyWatcher("classVO",{"propertyChange":true},[param3[0],param3[1]],param2);
         param4[4] = new PropertyWatcher("iconCodeFemale",{"propertyChange":true},[param3[1]],null);
         param4[2] = new PropertyWatcher("iconCodeMale",{"propertyChange":true},[param3[0]],null);
         param4[1].updateParent(param1);
         param4[1].addChild(param4[4]);
         param4[1].addChild(param4[2]);
      }
   }
}

