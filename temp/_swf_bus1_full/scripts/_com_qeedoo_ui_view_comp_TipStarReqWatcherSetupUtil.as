package
{
   import com.qeedoo.ui.view.comp.TipStarReq;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipStarReqWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipStarReqWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipStarReq.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipStarReqWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[8] = new PropertyWatcher("reqMoney",{"propertyChange":true},[param3[6]],param2);
         param4[0] = new PropertyWatcher("starName",{"propertyChange":true},[param3[0]],param2);
         param4[1] = new PropertyWatcher("effDesc",{"propertyChange":true},[param3[1]],param2);
         param4[5] = new PropertyWatcher("nextEffDesc",{"propertyChange":true},[param3[3]],param2);
         param4[6] = new PropertyWatcher("reqStarLevel",{"propertyChange":true},[param3[4]],param2);
         param4[7] = new PropertyWatcher("reqLevel",{"propertyChange":true},[param3[5]],param2);
         param4[9] = new PropertyWatcher("reqTime",{"propertyChange":true},[param3[7]],param2);
         param4[8].updateParent(param1);
         param4[0].updateParent(param1);
         param4[1].updateParent(param1);
         param4[5].updateParent(param1);
         param4[6].updateParent(param1);
         param4[7].updateParent(param1);
         param4[9].updateParent(param1);
      }
   }
}

