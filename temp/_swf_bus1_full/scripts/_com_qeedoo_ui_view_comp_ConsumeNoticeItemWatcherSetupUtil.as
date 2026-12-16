package
{
   import com.qeedoo.ui.view.comp.ConsumeNoticeItem;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_ConsumeNoticeItemWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_ConsumeNoticeItemWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ConsumeNoticeItem.watcherSetupUtil = new _com_qeedoo_ui_view_comp_ConsumeNoticeItemWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[1] = new PropertyWatcher("ps",{"propertyChange":true},[param3[0]],param2);
         param4[2] = new PropertyWatcher("pe",{"propertyChange":true},[param3[0]],param2);
         param4[0] = new PropertyWatcher("type",{"propertyChange":true},[param3[0]],param2);
         param4[1].updateParent(param1);
         param4[2].updateParent(param1);
         param4[0].updateParent(param1);
      }
   }
}

