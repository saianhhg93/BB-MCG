package
{
   import com.qeedoo.ui.view.comp.PRSExcCvs;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_PRSExcCvsWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_PRSExcCvsWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PRSExcCvs.watcherSetupUtil = new _com_qeedoo_ui_view_comp_PRSExcCvsWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[6] = new PropertyWatcher("player",{"propertyChange":true},[param3[0]],null);
         param4[7] = new PropertyWatcher("realSoulCrystal",{"propertyChange":true},[param3[0]],null);
         param4[6].updateParent(param2.apply(param1,["_core"]));
         param4[6].addChild(param4[7]);
      }
   }
}

