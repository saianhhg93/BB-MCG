package
{
   import com.qeedoo.ui.view.compDragable.StarSpeedUpPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_StarSpeedUpPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_StarSpeedUpPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         StarSpeedUpPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_StarSpeedUpPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[8] = new PropertyWatcher("checkBox",{"propertyChange":true},[param3[4]],param2);
         param4[9] = new PropertyWatcher("selected",{
            "valueCommit":true,
            "click":true
         },[param3[4]],null);
         param4[8].updateParent(param1);
         param4[8].addChild(param4[9]);
      }
   }
}

