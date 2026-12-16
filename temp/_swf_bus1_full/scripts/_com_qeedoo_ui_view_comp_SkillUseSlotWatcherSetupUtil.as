package
{
   import com.qeedoo.ui.view.comp.SkillUseSlot;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_SkillUseSlotWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_SkillUseSlotWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         SkillUseSlot.watcherSetupUtil = new _com_qeedoo_ui_view_comp_SkillUseSlotWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[2] = new PropertyWatcher("skillSlot",{"propertyChange":true},[param3[2]],param2);
         param4[1] = new PropertyWatcher("levelBtnCanvas",{"propertyChange":true},[param3[1],param3[3]],param2);
         param4[0] = new PropertyWatcher("btnReqSkill",{"propertyChange":true},[param3[0],param3[5]],param2);
         param4[4] = new PropertyWatcher("skillVO",{"propertyChange":true},[param3[6],param3[7],param3[8],param3[9]],param2);
         param4[8] = new PropertyWatcher("name",{"propertyChange":true},[param3[9]],null);
         param4[6] = new PropertyWatcher("type",{"propertyChange":true},[param3[7]],null);
         param4[5] = new PropertyWatcher("slotData",{"propertyChange":true},[param3[6]],null);
         param4[7] = new PropertyWatcher("giid",{"propertyChange":true},[param3[8]],null);
         param4[11] = new PropertyWatcher("btnReqSkillLabel",{"propertyChange":true},[param3[12]],param2);
         param4[9] = new PropertyWatcher("btnReqSkillStyleName",{"propertyChange":true},[param3[10]],param2);
         param4[3] = new PropertyWatcher("label1",{"propertyChange":true},[param3[4]],param2);
         param4[2].updateParent(param1);
         param4[1].updateParent(param1);
         param4[0].updateParent(param1);
         param4[4].updateParent(param1);
         param4[4].addChild(param4[8]);
         param4[4].addChild(param4[6]);
         param4[4].addChild(param4[5]);
         param4[4].addChild(param4[7]);
         param4[11].updateParent(param1);
         param4[9].updateParent(param1);
         param4[3].updateParent(param1);
      }
   }
}

