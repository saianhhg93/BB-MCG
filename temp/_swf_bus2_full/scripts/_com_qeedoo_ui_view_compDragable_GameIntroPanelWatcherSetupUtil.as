package
{
   import com.qeedoo.ui.view.compDragable.GameIntroPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_GameIntroPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_GameIntroPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         GameIntroPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_GameIntroPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[41] = new PropertyWatcher("petItemList",{"propertyChange":true},[param3[20]],param2);
         param4[245] = new PropertyWatcher("consumeAcMsg5",{"propertyChange":true},[param3[126]],param2);
         param4[240] = new PropertyWatcher("consumeAcMsg4",{"propertyChange":true},[param3[123]],param2);
         param4[233] = new PropertyWatcher("consumeAcMsg3",{"propertyChange":true},[param3[119]],param2);
         param4[123] = new PropertyWatcher("nextConti",{"propertyChange":true},[param3[63]],param2);
         param4[266] = new PropertyWatcher("_haveDiaryAwarded",{"propertyChange":true},[param3[146],param3[149],param3[137],param3[140],param3[143]],param2);
         param4[118] = new PropertyWatcher("continueDay",{"propertyChange":true},[param3[62]],param2);
         param4[193] = new PropertyWatcher("consumeAcMsg",{"propertyChange":true},[param3[97]],param2);
         param4[226] = new PropertyWatcher("consumeAcMsg2",{"propertyChange":true},[param3[115]],param2);
         param4[219] = new PropertyWatcher("consumeAcMsg1",{"propertyChange":true},[param3[111]],param2);
         param4[212] = new PropertyWatcher("consumeAcMsg0",{"propertyChange":true},[param3[107]],param2);
         param4[248] = new PropertyWatcher("diaryList",{"propertyChange":true},[param3[128]],param2);
         param4[267] = new PropertyWatcher("totalAct",{"propertyChange":true},[param3[146],param3[149],param3[137],param3[140],param3[143]],param2);
         param4[268] = new PropertyWatcher("text",{"valueCommit":true},[param3[146],param3[149],param3[137],param3[140],param3[143]],null);
         param4[40] = new PropertyWatcher("activityDescription",{"propertyChange":true},[param3[19]],param2);
         param4[41].updateParent(param1);
         param4[245].updateParent(param1);
         param4[240].updateParent(param1);
         param4[233].updateParent(param1);
         param4[123].updateParent(param1);
         param4[266].updateParent(param1);
         param4[118].updateParent(param1);
         param4[193].updateParent(param1);
         param4[226].updateParent(param1);
         param4[219].updateParent(param1);
         param4[212].updateParent(param1);
         param4[248].updateParent(param1);
         param4[267].updateParent(param1);
         param4[267].addChild(param4[268]);
         param4[40].updateParent(param1);
      }
   }
}

