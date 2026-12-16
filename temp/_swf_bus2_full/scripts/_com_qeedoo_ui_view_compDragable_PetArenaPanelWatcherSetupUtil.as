package
{
   import com.qeedoo.ui.view.compDragable.PetArenaPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PetArenaPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PetArenaPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetArenaPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PetArenaPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[3] = new PropertyWatcher("maxCombo",{"propertyChange":true},[param3[1]],param2);
         param4[60] = new PropertyWatcher("enemiesList",{"propertyChange":true},[param3[24]],param2);
         param4[5] = new PropertyWatcher("fightNum",{"propertyChange":true},[param3[3]],param2);
         param4[6] = new PropertyWatcher("curRank",{"propertyChange":true},[param3[4]],param2);
         param4[21] = new PropertyWatcher("cdSec",{"propertyChange":true},[param3[9]],param2);
         param4[4] = new PropertyWatcher("cdTime",{"propertyChange":true},[param3[2]],param2);
         param4[44] = new PropertyWatcher("player",{"propertyChange":true},[param3[18]],null);
         param4[45] = new PropertyWatcher("paPnt",{"propertyChange":true},[param3[18]],null);
         param4[50] = new PropertyWatcher("_haveTicket",{"propertyChange":true},[param3[21]],param2);
         param4[15] = new PropertyWatcher("max",null,[param3[6]],null);
         param4[13] = new PropertyWatcher("today",null,[param3[6]],null);
         param4[36] = new PropertyWatcher("rank",null,[param3[15]],null);
         param4[3].updateParent(param1);
         param4[60].updateParent(param1);
         param4[5].updateParent(param1);
         param4[6].updateParent(param1);
         param4[21].updateParent(param1);
         param4[4].updateParent(param1);
         param4[44].updateParent(param2.apply(param1,["_core"]));
         param4[44].addChild(param4[45]);
         param4[50].updateParent(param1);
         param4[15].updateParent(param2.apply(param1,["_selfData"]));
         param4[13].updateParent(param2.apply(param1,["_selfData"]));
         param4[36].updateParent(param2.apply(param1,["_selfData"]));
      }
   }
}

