package
{
   import com.qeedoo.ui.view.compDragable.XiaochudasaiPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_XiaochudasaiPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_XiaochudasaiPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         XiaochudasaiPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_XiaochudasaiPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[13] = new PropertyWatcher("canMove",{"propertyChange":true},[param3[22],param3[24],param3[26],param3[28]],param2);
         param4[4] = new PropertyWatcher("xcdsRank",{"propertyChange":true},[param3[9]],param2);
         param4[13].updateParent(param1);
         param4[4].updateParent(param1);
      }
   }
}

