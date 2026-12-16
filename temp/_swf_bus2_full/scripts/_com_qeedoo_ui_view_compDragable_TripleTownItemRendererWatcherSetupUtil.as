package
{
   import com.qeedoo.ui.view.compDragable.TripleTownItemRenderer;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_TripleTownItemRendererWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_TripleTownItemRendererWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TripleTownItemRenderer.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_TripleTownItemRendererWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[1] = new PropertyWatcher("_color",{"propertyChange":true},[param3[1],param3[3],param3[5],param3[7]],param2);
         param4[1].updateParent(param1);
      }
   }
}

