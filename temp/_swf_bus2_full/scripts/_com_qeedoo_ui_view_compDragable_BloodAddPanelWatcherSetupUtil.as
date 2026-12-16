package
{
   import com.qeedoo.ui.view.compDragable.BloodAddPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_BloodAddPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_BloodAddPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         BloodAddPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_BloodAddPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[10] = new PropertyWatcher("ns",{"propertyChange":true},[param3[4],param3[5]],param2);
         param4[11] = new PropertyWatcher("value",{
            "change":true,
            "valueCommit":true
         },[param3[4],param3[5]],null);
         param4[14] = new PropertyWatcher("player",{"propertyChange":true},[param3[5]],null);
         param4[16] = new PropertyWatcher("type",{"propertyChange":true},[param3[5]],param2);
         param4[10].updateParent(param1);
         param4[10].addChild(param4[11]);
         param4[14].updateParent(param2.apply(param1,["_core"]));
         param4[16].updateParent(param1);
      }
   }
}

