package
{
   import com.qeedoo.ui.view.compDragable.StoneSealPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.StaticPropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_StoneSealPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_StoneSealPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         StoneSealPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_StoneSealPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[4] = new StaticPropertyWatcher("isWatch",{"propertyChange":true},[param3[2],param3[3],param3[4],param3[5],param3[6],param3[7],param3[8],param3[9],param3[10],param3[11],param3[12],param3[13],param3[14],param3[15],param3[16],param3[17],param3[18],param3[19],param3[20],param3[21]],null);
         param4[4].updateParent(StoneSealPanel);
      }
   }
}

