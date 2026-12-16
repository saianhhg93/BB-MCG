package
{
   import com.qeedoo.ui.view.compDragable.FlopPassPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_FlopPassPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_FlopPassPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         FlopPassPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_FlopPassPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[144] = new PropertyWatcher("_pro",{"propertyChange":true},[param3[53]],param2);
         param4[112] = new PropertyWatcher("_check",{"propertyChange":true},[param3[37]],param2);
         param4[145] = new PropertyWatcher("_nowpro",{"propertyChange":true},[param3[54]],param2);
         param4[144].updateParent(param1);
         param4[112].updateParent(param1);
         param4[145].updateParent(param1);
      }
   }
}

