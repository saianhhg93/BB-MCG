package
{
   import com.qeedoo.ui.view.compDragable.AchievementComparePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_AchievementComparePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_AchievementComparePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         AchievementComparePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_AchievementComparePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[4] = new PropertyWatcher("canvasOverView",{"propertyChange":true},[param3[2]],param2);
         param4[31] = new PropertyWatcher("detail0",{"propertyChange":true},[param3[17]],param2);
         param4[32] = new PropertyWatcher("visible",{
            "hide":true,
            "show":true
         },[param3[17]],null);
         param4[33] = new PropertyWatcher("detail1",{"propertyChange":true},[param3[18]],param2);
         param4[34] = new PropertyWatcher("visible",{
            "hide":true,
            "show":true
         },[param3[18]],null);
         param4[35] = new PropertyWatcher("detail2",{"propertyChange":true},[param3[19]],param2);
         param4[36] = new PropertyWatcher("visible",{
            "hide":true,
            "show":true
         },[param3[19]],null);
         param4[37] = new PropertyWatcher("detail3",{"propertyChange":true},[param3[20]],param2);
         param4[38] = new PropertyWatcher("visible",{
            "hide":true,
            "show":true
         },[param3[20]],null);
         param4[3] = new PropertyWatcher("canvasDetail",{"propertyChange":true},[param3[1]],param2);
         param4[39] = new PropertyWatcher("detail4",{"propertyChange":true},[param3[21]],param2);
         param4[40] = new PropertyWatcher("visible",{
            "hide":true,
            "show":true
         },[param3[21]],null);
         param4[4].updateParent(param1);
         param4[31].updateParent(param1);
         param4[31].addChild(param4[32]);
         param4[33].updateParent(param1);
         param4[33].addChild(param4[34]);
         param4[35].updateParent(param1);
         param4[35].addChild(param4[36]);
         param4[37].updateParent(param1);
         param4[37].addChild(param4[38]);
         param4[3].updateParent(param1);
         param4[39].updateParent(param1);
         param4[39].addChild(param4[40]);
      }
   }
}

