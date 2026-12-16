package
{
   import com.qeedoo.ui.view.comp.ActivityDetail;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_ActivityDetailWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_ActivityDetailWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         ActivityDetail.watcherSetupUtil = new _com_qeedoo_ui_view_comp_ActivityDetailWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[5] = new PropertyWatcher("expStar",{"propertyChange":true},[param3[2]],param2);
         param4[6] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[2]],null);
         param4[3] = new PropertyWatcher("hardStar",{"propertyChange":true},[param3[1]],param2);
         param4[4] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[1]],null);
         param4[7] = new PropertyWatcher("moneyStar",{"propertyChange":true},[param3[3]],param2);
         param4[8] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[3]],null);
         param4[5].updateParent(param1);
         param4[5].addChild(param4[6]);
         param4[3].updateParent(param1);
         param4[3].addChild(param4[4]);
         param4[7].updateParent(param1);
         param4[7].addChild(param4[8]);
      }
   }
}

