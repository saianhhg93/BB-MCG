package
{
   import com.qeedoo.ui.view.comp.FairyItemCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_FairyItemCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_FairyItemCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         FairyItemCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_comp_FairyItemCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[6] = new PropertyWatcher("expNum",{"propertyChange":true},[param3[4]],param2);
         param4[4] = new PropertyWatcher("item2",{"propertyChange":true},[param3[2]],param2);
         param4[3] = new PropertyWatcher("item1",{"propertyChange":true},[param3[1]],param2);
         param4[5] = new PropertyWatcher("item3",{"propertyChange":true},[param3[3]],param2);
         param4[6].updateParent(param1);
         param4[4].updateParent(param1);
         param4[3].updateParent(param1);
         param4[5].updateParent(param1);
      }
   }
}

