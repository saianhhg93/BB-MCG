package
{
   import com.qeedoo.ui.view.compDragable.PetArenaActivityPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PetArenaActivityPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PetArenaActivityPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetArenaActivityPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PetArenaActivityPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[7] = new PropertyWatcher("petType",{"propertyChange":true},[param3[5]],param2);
         param4[3] = new PropertyWatcher("maxCombo",{"propertyChange":true},[param3[1]],param2);
         param4[60] = new PropertyWatcher("enemiesList",{"propertyChange":true},[param3[25]],param2);
         param4[5] = new PropertyWatcher("fightNum",{"propertyChange":true},[param3[3]],param2);
         param4[6] = new PropertyWatcher("curRank",{"propertyChange":true},[param3[4]],param2);
         param4[23] = new PropertyWatcher("cdSec",{"propertyChange":true},[param3[11]],param2);
         param4[8] = new PropertyWatcher("leadPetId",{"propertyChange":true},[param3[6]],param2);
         param4[4] = new PropertyWatcher("cdTime",{"propertyChange":true},[param3[2]],param2);
         param4[44] = new PropertyWatcher("player",{"propertyChange":true},[param3[19]],null);
         param4[45] = new PropertyWatcher("petPK",{"propertyChange":true},[param3[19]],null);
         param4[50] = new PropertyWatcher("_haveTicket",{"propertyChange":true},[param3[22]],param2);
         param4[17] = new PropertyWatcher("max",null,[param3[8]],null);
         param4[15] = new PropertyWatcher("today",null,[param3[8]],null);
         param4[36] = new PropertyWatcher("rank",null,[param3[16]],null);
         param4[7].updateParent(param1);
         param4[3].updateParent(param1);
         param4[60].updateParent(param1);
         param4[5].updateParent(param1);
         param4[6].updateParent(param1);
         param4[23].updateParent(param1);
         param4[8].updateParent(param1);
         param4[4].updateParent(param1);
         param4[44].updateParent(param2.apply(param1,["_core"]));
         param4[44].addChild(param4[45]);
         param4[50].updateParent(param1);
         param4[17].updateParent(param2.apply(param1,["_selfData"]));
         param4[15].updateParent(param2.apply(param1,["_selfData"]));
         param4[36].updateParent(param2.apply(param1,["_selfData"]));
      }
   }
}

