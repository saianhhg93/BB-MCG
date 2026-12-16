package
{
   import com.qeedoo.ui.view.comp.TipDevSkill;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipDevSkillWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipDevSkillWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipDevSkill.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipDevSkillWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[13] = new PropertyWatcher("guildDevMoney",null,[param3[7]],null);
         param4[9] = new PropertyWatcher("guildDevExp",null,[param3[4]],null);
         param4[0] = new PropertyWatcher("vo",{"propertyChange":true},[param3[0],param3[2],param3[5]],param2);
         param4[1] = new PropertyWatcher("guildLevel",{"propertyChange":true},[param3[0]],null);
         param4[5] = new PropertyWatcher("guildExp",{"propertyChange":true},[param3[2]],null);
         param4[10] = new PropertyWatcher("guildMoney",{"propertyChange":true},[param3[5]],null);
         param4[13].updateParent(param2.apply(param1,["skill"]));
         param4[9].updateParent(param2.apply(param1,["skill"]));
         param4[0].updateParent(param1);
         param4[0].addChild(param4[1]);
         param4[0].addChild(param4[5]);
         param4[0].addChild(param4[10]);
      }
   }
}

