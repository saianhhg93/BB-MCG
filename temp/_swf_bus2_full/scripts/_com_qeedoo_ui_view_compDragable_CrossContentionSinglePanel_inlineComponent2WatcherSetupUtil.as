package
{
   import com.qeedoo.ui.view.compDragable.CrossContentionSinglePanel_inlineComponent2;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_CrossContentionSinglePanel_inlineComponent2WatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_CrossContentionSinglePanel_inlineComponent2WatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         CrossContentionSinglePanel_inlineComponent2.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_CrossContentionSinglePanel_inlineComponent2WatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("data",{"dataChange":true},[param3[0]],param2);
         param4[1] = new PropertyWatcher("osid",null,[param3[0]],null);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[1]);
      }
   }
}

