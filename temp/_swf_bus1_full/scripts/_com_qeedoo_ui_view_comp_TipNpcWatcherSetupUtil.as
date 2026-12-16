package
{
   import com.qeedoo.ui.view.comp.TipNpc;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipNpcWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipNpcWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipNpc.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipNpcWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[1] = new PropertyWatcher("levelText",{"propertyChange":true},[param3[2]],param2);
         param4[2] = new PropertyWatcher("_vo",{"propertyChange":true},[param3[4],param3[6],param3[7],param3[8]],param2);
         param4[8] = new PropertyWatcher("amountTxt",{"propertyChange":true},[param3[7]],null);
         param4[3] = new PropertyWatcher("name",{"propertyChange":true},[param3[4]],null);
         param4[9] = new PropertyWatcher("timeTxt",{"propertyChange":true},[param3[8]],null);
         param4[7] = new PropertyWatcher("lvTxt",{"propertyChange":true},[param3[6]],null);
         param4[0] = new PropertyWatcher("time",{"propertyChange":true},[param3[0],param3[1],param3[3]],param2);
         param4[1].updateParent(param1);
         param4[2].updateParent(param1);
         param4[2].addChild(param4[8]);
         param4[2].addChild(param4[3]);
         param4[2].addChild(param4[9]);
         param4[2].addChild(param4[7]);
         param4[0].updateParent(param1);
      }
   }
}

