package
{
   import com.qeedoo.ui.view.comp.TipEvent;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipEventWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipEventWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipEvent.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipEventWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("vo",{"propertyChange":true},[param3[0],param3[1],param3[3],param3[5],param3[7],param3[9]],param2);
         param4[6] = new PropertyWatcher("activeTime",{"propertyChange":true},[param3[3]],null);
         param4[1] = new PropertyWatcher("name",{"propertyChange":true},[param3[0]],null);
         param4[15] = new PropertyWatcher("description",{"propertyChange":true},[param3[9]],null);
         param4[9] = new PropertyWatcher("activeLine",{"propertyChange":true},[param3[5]],null);
         param4[2] = new PropertyWatcher("activeNPC",{"propertyChange":true},[param3[1]],null);
         param4[12] = new PropertyWatcher("reqLevel",{"propertyChange":true},[param3[7]],null);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[6]);
         param4[0].addChild(param4[1]);
         param4[0].addChild(param4[15]);
         param4[0].addChild(param4[9]);
         param4[0].addChild(param4[2]);
         param4[0].addChild(param4[12]);
      }
   }
}

