package
{
   import com.qeedoo.ui.view.comp.SkillSlot;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_SkillSlotWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_SkillSlotWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         SkillSlot.watcherSetupUtil = new _com_qeedoo_ui_view_comp_SkillSlotWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[1] = new PropertyWatcher("skillVO",{"propertyChange":true},[param3[1],param3[2],param3[3],param3[4],param3[6]],param2);
         param4[8] = new PropertyWatcher("cost",{"propertyChange":true},[param3[4]],null);
         param4[7] = new PropertyWatcher("level",{"propertyChange":true},[param3[3]],null);
         param4[3] = new PropertyWatcher("name",{"propertyChange":true},[param3[2]],null);
         param4[2] = new PropertyWatcher("giid",{"propertyChange":true},[param3[1]],null);
         param4[10] = new PropertyWatcher("point",{"propertyChange":true},[param3[6]],null);
         param4[1].updateParent(param1);
         param4[1].addChild(param4[8]);
         param4[1].addChild(param4[7]);
         param4[1].addChild(param4[3]);
         param4[1].addChild(param4[2]);
         param4[1].addChild(param4[10]);
      }
   }
}

