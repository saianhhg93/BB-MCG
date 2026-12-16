package
{
   import com.qeedoo.ui.view.comp.AutoTaskBox;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_AutoTaskBoxWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_AutoTaskBoxWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         AutoTaskBox.watcherSetupUtil = new _com_qeedoo_ui_view_comp_AutoTaskBoxWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[6] = new PropertyWatcher("_left",{"propertyChange":true},[param3[5]],param2);
         param4[6].updateParent(param1);
      }
   }
}

