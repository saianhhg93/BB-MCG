package
{
   import com.qeedoo.ui.view.compDragable.QuestioningPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_QuestioningPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_QuestioningPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         QuestioningPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_QuestioningPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[14] = new PropertyWatcher("questionerArr",{"propertyChange":true},[param3[14]],param2);
         param4[14].updateParent(param1);
      }
   }
}

