package
{
   import com.qeedoo.ui.view.compDragable.ConsumeNoticePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_ConsumeNoticePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_ConsumeNoticePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ConsumeNoticePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_ConsumeNoticePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[6] = new PropertyWatcher("bind",{"propertyChange":true},[param3[3]],param2);
         param4[7] = new PropertyWatcher("award",{"propertyChange":true},[param3[4]],param2);
         param4[4] = new PropertyWatcher("start",{"propertyChange":true},[param3[2]],param2);
         param4[5] = new PropertyWatcher("end",{"propertyChange":true},[param3[2]],param2);
         param4[3] = new PropertyWatcher("type",{"propertyChange":true},[param3[1],param3[3]],param2);
         param4[6].updateParent(param1);
         param4[7].updateParent(param1);
         param4[4].updateParent(param1);
         param4[5].updateParent(param1);
         param4[3].updateParent(param1);
      }
   }
}

