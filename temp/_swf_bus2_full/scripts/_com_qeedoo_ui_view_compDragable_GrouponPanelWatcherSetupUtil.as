package
{
   import com.qeedoo.ui.view.compDragable.GrouponPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_GrouponPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_GrouponPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         GrouponPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_GrouponPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[6] = new PropertyWatcher("buttonBar",{"propertyChange":true},[param3[3]],param2);
         param4[7] = new PropertyWatcher("selectedIndex",{
            "valueCommit":true,
            "click":true
         },[param3[3]],null);
         param4[23] = new PropertyWatcher("_getCollect",{"propertyChange":true},[param3[14]],param2);
         param4[8] = new PropertyWatcher("_confCollect",{"propertyChange":true},[param3[4]],param2);
         param4[20] = new PropertyWatcher("giftBar",{"propertyChange":true},[param3[16],param3[14]],param2);
         param4[21] = new PropertyWatcher("selectedIndex",{
            "valueCommit":true,
            "click":true
         },[param3[16],param3[14]],null);
         param4[19] = new PropertyWatcher("_buyCollect",{"propertyChange":true},[param3[12]],param2);
         param4[22] = new PropertyWatcher("_giveCollect",{"propertyChange":true},[param3[14]],param2);
         param4[9] = new PropertyWatcher("_rebateCollect",{"propertyChange":true},[param3[5]],param2);
         param4[6].updateParent(param1);
         param4[6].addChild(param4[7]);
         param4[23].updateParent(param1);
         param4[8].updateParent(param1);
         param4[20].updateParent(param1);
         param4[20].addChild(param4[21]);
         param4[19].updateParent(param1);
         param4[22].updateParent(param1);
         param4[9].updateParent(param1);
      }
   }
}

