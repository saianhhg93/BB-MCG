package
{
   import com.qeedoo.ui.view.compDragable.MapPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_MapPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_MapPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         MapPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_MapPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[6] = new PropertyWatcher("_btnEnabled",{"propertyChange":true},[param3[3]],param2);
         param4[0] = new PropertyWatcher("mc",{"propertyChange":true},[param3[0],param3[1]],param2);
         param4[1] = new PropertyWatcher("x",{"xChanged":true},[param3[0]],null);
         param4[2] = new PropertyWatcher("y",{"yChanged":true},[param3[1]],null);
         param4[6].updateParent(param1);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[1]);
         param4[0].addChild(param4[2]);
      }
   }
}

