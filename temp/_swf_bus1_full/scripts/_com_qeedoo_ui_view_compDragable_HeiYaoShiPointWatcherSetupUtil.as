package
{
   import com.qeedoo.ui.view.compDragable.HeiYaoShiPoint;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_HeiYaoShiPointWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_HeiYaoShiPointWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         HeiYaoShiPoint.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_HeiYaoShiPointWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("_activated",{"propertyChange":true},[param3[0],param3[1],param3[2]],param2);
         param4[0].updateParent(param1);
      }
   }
}

