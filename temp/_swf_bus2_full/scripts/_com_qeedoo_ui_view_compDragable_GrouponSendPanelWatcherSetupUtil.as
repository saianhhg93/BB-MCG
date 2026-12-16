package
{
   import com.qeedoo.ui.view.compDragable.GrouponSendPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_GrouponSendPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_GrouponSendPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         GrouponSendPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_GrouponSendPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[10] = new PropertyWatcher("sendName",{"propertyChange":true},[param3[7]],param2);
         param4[11] = new PropertyWatcher("text",{
            "change":false,
            "textChanged":true
         },[param3[7]],null);
         param4[10].updateParent(param1);
         param4[10].addChild(param4[11]);
      }
   }
}

