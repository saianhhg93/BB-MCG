package
{
   import com.qeedoo.ui.view.compDragable.MailManagerPanel_inlineComponent7;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_MailManagerPanel_inlineComponent7WatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_MailManagerPanel_inlineComponent7WatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         MailManagerPanel_inlineComponent7.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_MailManagerPanel_inlineComponent7WatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("data",{"dataChange":true},[param3[0],param3[1]],param2);
         param4[1] = new PropertyWatcher("sColor",null,[param3[0]],null);
         param4[2] = new PropertyWatcher("senderName",null,[param3[1]],null);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[1]);
         param4[0].addChild(param4[2]);
      }
   }
}

