package
{
   import com.qeedoo.ui.view.comp.AchievementDetail;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_AchievementDetailWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_AchievementDetailWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         AchievementDetail.watcherSetupUtil = new _com_qeedoo_ui_view_comp_AchievementDetailWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[7] = new PropertyWatcher("txtareaAchieveTitle",{"propertyChange":true},[param3[9],param3[10],param3[11]],param2);
         param4[4] = new PropertyWatcher("imageAch",{"propertyChange":true},[param3[4]],param2);
         param4[1] = new PropertyWatcher("progressList",{"propertyChange":true},[param3[1]],param2);
         param4[5] = new PropertyWatcher("txtAchieveAward",{"propertyChange":true},[param3[5]],param2);
         param4[3] = new PropertyWatcher("txtareaAchieveDetail",{"propertyChange":true},[param3[3]],param2);
         param4[0] = new PropertyWatcher("enumList",{"propertyChange":true},[param3[0]],param2);
         param4[2] = new PropertyWatcher("txtareaAchieveDesc",{"propertyChange":true},[param3[2]],param2);
         param4[6] = new PropertyWatcher("txtAchieveTime",{"propertyChange":true},[param3[6],param3[7],param3[8]],param2);
         param4[7].updateParent(param1);
         param4[4].updateParent(param1);
         param4[1].updateParent(param1);
         param4[5].updateParent(param1);
         param4[3].updateParent(param1);
         param4[0].updateParent(param1);
         param4[2].updateParent(param1);
         param4[6].updateParent(param1);
      }
   }
}

