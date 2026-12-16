package
{
   import com.qeedoo.ui.view.compDragable.ContactGMCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_ContactGMCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_ContactGMCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ContactGMCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_ContactGMCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[20] = new PropertyWatcher("questionProcessingCollection",{"propertyChange":true},[param3[10]],param2);
         param4[13] = new PropertyWatcher("questionProcessedCollection",{"propertyChange":true},[param3[6]],param2);
         param4[20].updateParent(param1);
         param4[13].updateParent(param1);
      }
   }
}

