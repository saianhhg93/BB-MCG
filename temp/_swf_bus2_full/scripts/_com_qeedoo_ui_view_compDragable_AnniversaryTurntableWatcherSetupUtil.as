package
{
   import com.qeedoo.ui.view.compDragable.AnniversaryTurntable;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_AnniversaryTurntableWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_AnniversaryTurntableWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         AnniversaryTurntable.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_AnniversaryTurntableWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[4] = new PropertyWatcher("angle",{"propertyChange":true},[param3[2],param3[3]],param2);
         param4[3] = new PropertyWatcher("uiC",{"propertyChange":true},[param3[1]],param2);
         param4[4].updateParent(param1);
         param4[3].updateParent(param1);
      }
   }
}

