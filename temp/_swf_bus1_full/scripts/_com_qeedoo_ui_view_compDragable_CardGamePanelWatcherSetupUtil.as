package
{
   import com.qeedoo.ui.view.compDragable.CardGamePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_CardGamePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_CardGamePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         CardGamePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_CardGamePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[18] = new PropertyWatcher("player",{"propertyChange":true},[param3[8]],null);
         param4[19] = new PropertyWatcher("soulPnt",{"propertyChange":true},[param3[8]],null);
         param4[18].updateParent(param2.apply(param1,["_core"]));
         param4[18].addChild(param4[19]);
      }
   }
}

