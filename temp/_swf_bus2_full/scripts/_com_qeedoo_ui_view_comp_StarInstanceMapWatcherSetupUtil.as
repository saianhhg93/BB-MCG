package
{
   import com.qeedoo.ui.view.comp.StarInstanceMap;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_StarInstanceMapWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_StarInstanceMapWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         StarInstanceMap.watcherSetupUtil = new _com_qeedoo_ui_view_comp_StarInstanceMapWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[2] = new PropertyWatcher("_warMapMax",{"propertyChange":true},[param3[12]],param2);
         param4[1] = new PropertyWatcher("_warMapNum",{"propertyChange":true},[param3[12]],param2);
         param4[2].updateParent(param1);
         param4[1].updateParent(param1);
      }
   }
}

