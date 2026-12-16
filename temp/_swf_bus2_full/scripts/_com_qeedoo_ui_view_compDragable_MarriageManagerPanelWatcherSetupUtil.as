package
{
   import com.qeedoo.ui.view.compDragable.MarriageManagerPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_MarriageManagerPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_MarriageManagerPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         MarriageManagerPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_MarriageManagerPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[31] = new PropertyWatcher("charMarirageReqListA",{"propertyChange":true},[param3[15]],param2);
         param4[8] = new PropertyWatcher("marriageList",{"propertyChange":true},[param3[3]],param2);
         param4[31].updateParent(param1);
         param4[8].updateParent(param1);
      }
   }
}

