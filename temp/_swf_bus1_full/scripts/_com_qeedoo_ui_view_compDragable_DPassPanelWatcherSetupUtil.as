package
{
   import com.qeedoo.ui.view.compDragable.DPassPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_DPassPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_DPassPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         DPassPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_DPassPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[26] = new PropertyWatcher("txtNewSecondPass",{"propertyChange":true},[param3[7]],param2);
         param4[27] = new PropertyWatcher("text",{
            "change":false,
            "textChanged":true
         },[param3[7]],null);
         param4[24] = new PropertyWatcher("txtNewPass",{"propertyChange":true},[param3[7]],param2);
         param4[25] = new PropertyWatcher("text",{
            "change":false,
            "textChanged":true
         },[param3[7]],null);
         param4[22] = new PropertyWatcher("txtOldPass",{"propertyChange":true},[param3[7]],param2);
         param4[23] = new PropertyWatcher("text",{
            "change":false,
            "textChanged":true
         },[param3[7]],null);
         param4[26].updateParent(param1);
         param4[26].addChild(param4[27]);
         param4[24].updateParent(param1);
         param4[24].addChild(param4[25]);
         param4[22].updateParent(param1);
         param4[22].addChild(param4[23]);
      }
   }
}

