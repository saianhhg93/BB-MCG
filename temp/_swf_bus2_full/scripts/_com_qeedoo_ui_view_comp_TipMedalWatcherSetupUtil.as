package
{
   import com.qeedoo.ui.view.comp.TipMedal;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipMedalWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipMedalWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipMedal.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipMedalWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[6] = new PropertyWatcher("uplevel",{"propertyChange":true},[param3[6]],param2);
         param4[13] = new PropertyWatcher("totalJoinDesc",{"propertyChange":true},[param3[10]],param2);
         param4[15] = new PropertyWatcher("nextPropBasic",{"propertyChange":true},[param3[12]],param2);
         param4[10] = new PropertyWatcher("propBasic",{"propertyChange":true},[param3[8]],param2);
         param4[14] = new PropertyWatcher("needExp",{"propertyChange":true},[param3[11]],param2);
         param4[0] = new PropertyWatcher("medalName",{"propertyChange":true},[param3[0]],param2);
         param4[1] = new PropertyWatcher("level",{"propertyChange":true},[param3[1]],param2);
         param4[2] = new PropertyWatcher("description",{"propertyChange":true},[param3[2]],param2);
         param4[3] = new PropertyWatcher("position",{"propertyChange":true},[param3[3]],param2);
         param4[5] = new PropertyWatcher("reqLevel",{"propertyChange":true},[param3[5]],param2);
         param4[4] = new PropertyWatcher("useType",{"propertyChange":true},[param3[4]],param2);
         param4[6].updateParent(param1);
         param4[13].updateParent(param1);
         param4[15].updateParent(param1);
         param4[10].updateParent(param1);
         param4[14].updateParent(param1);
         param4[0].updateParent(param1);
         param4[1].updateParent(param1);
         param4[2].updateParent(param1);
         param4[3].updateParent(param1);
         param4[5].updateParent(param1);
         param4[4].updateParent(param1);
      }
   }
}

