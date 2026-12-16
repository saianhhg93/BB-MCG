package
{
   import com.qeedoo.ui.view.comp.RedEnvelopeSingle;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_RedEnvelopeSingleWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_RedEnvelopeSingleWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         RedEnvelopeSingle.watcherSetupUtil = new _com_qeedoo_ui_view_comp_RedEnvelopeSingleWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("infoText",{"propertyChange":true},[param3[0],param3[2]],param2);
         param4[2] = new PropertyWatcher("infoText2",{"propertyChange":true},[param3[3]],param2);
         param4[3] = new PropertyWatcher("goldText",{"propertyChange":true},[param3[4]],param2);
         param4[4] = new PropertyWatcher("dp",{"propertyChange":true},[param3[5]],param2);
         param4[1] = new PropertyWatcher("infoText3",{"propertyChange":true},[param3[1]],param2);
         param4[0].updateParent(param1);
         param4[2].updateParent(param1);
         param4[3].updateParent(param1);
         param4[4].updateParent(param1);
         param4[1].updateParent(param1);
      }
   }
}

