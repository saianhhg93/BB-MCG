package
{
   import com.qeedoo.ui.view.comp.TipReqSkill;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipReqSkillWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipReqSkillWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipReqSkill.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipReqSkillWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[2] = new PropertyWatcher("txtMagicWeaponLevel",{"propertyChange":true},[param3[2],param3[5],param3[11],param3[15]],param2);
         param4[0] = new PropertyWatcher("txtGuild",{"propertyChange":true},[param3[0],param3[7],param3[10],param3[13]],param2);
         param4[4] = new PropertyWatcher("txtProGrade",{"propertyChange":true},[param3[4],param3[6],param3[9],param3[12]],param2);
         param4[1] = new PropertyWatcher("txtGuildContrib",{"propertyChange":true},[param3[1],param3[8],param3[14]],param2);
         param4[3] = new PropertyWatcher("txtSkillBook",{"propertyChange":true},[param3[3]],param2);
         param4[5] = new PropertyWatcher("vo",{"propertyChange":true},[param3[16],param3[17],param3[18],param3[19],param3[20],param3[21],param3[22],param3[23],param3[24],param3[25],param3[26],param3[27],param3[28],param3[29]],param2);
         param4[9] = new PropertyWatcher("expSkill",{"propertyChange":true},[param3[23]],null);
         param4[11] = new PropertyWatcher("reqCL",{"propertyChange":true},[param3[25]],null);
         param4[12] = new PropertyWatcher("guildLevel",{"propertyChange":true},[param3[26]],null);
         param4[13] = new PropertyWatcher("guildContrib",{"propertyChange":true},[param3[27]],null);
         param4[10] = new PropertyWatcher("price",{"propertyChange":true},[param3[24]],null);
         param4[15] = new PropertyWatcher("dexProgress",{"propertyChange":true},[param3[29]],null);
         param4[6] = new PropertyWatcher("name",{"propertyChange":true},[param3[16],param3[17],param3[18]],null);
         param4[7] = new PropertyWatcher("preSkill",{"propertyChange":true},[param3[19],param3[20],param3[21]],null);
         param4[8] = new PropertyWatcher("reqLevel",{"propertyChange":true},[param3[22]],null);
         param4[14] = new PropertyWatcher("magicWeaponLevel",{"propertyChange":true},[param3[28]],null);
         param4[2].updateParent(param1);
         param4[0].updateParent(param1);
         param4[4].updateParent(param1);
         param4[1].updateParent(param1);
         param4[3].updateParent(param1);
         param4[5].updateParent(param1);
         param4[5].addChild(param4[9]);
         param4[5].addChild(param4[11]);
         param4[5].addChild(param4[12]);
         param4[5].addChild(param4[13]);
         param4[5].addChild(param4[10]);
         param4[5].addChild(param4[15]);
         param4[5].addChild(param4[6]);
         param4[5].addChild(param4[7]);
         param4[5].addChild(param4[8]);
         param4[5].addChild(param4[14]);
      }
   }
}

