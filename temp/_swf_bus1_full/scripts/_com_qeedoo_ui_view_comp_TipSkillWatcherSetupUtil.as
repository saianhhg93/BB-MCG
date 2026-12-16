package
{
   import com.qeedoo.ui.view.comp.TipSkill;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipSkillWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipSkillWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipSkill.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipSkillWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("vo",{"propertyChange":true},[param3[0],param3[16],param3[2],param3[3],param3[4],param3[6],param3[8],param3[10],param3[12],param3[13],param3[14]],param2);
         param4[10] = new PropertyWatcher("level",{"propertyChange":true},[param3[6]],null);
         param4[18] = new PropertyWatcher("targetNum",{"propertyChange":true},[param3[10],param3[12],param3[13]],null);
         param4[1] = new PropertyWatcher("name",{"propertyChange":true},[param3[0]],null);
         param4[21] = new PropertyWatcher("description",{"propertyChange":true},[param3[14]],null);
         param4[24] = new PropertyWatcher("maker",{"propertyChange":true},[param3[16]],null);
         param4[7] = new PropertyWatcher("consume",{"propertyChange":true},[param3[4]],null);
         param4[15] = new PropertyWatcher("type",{"propertyChange":true},[param3[8]],null);
         param4[6] = new PropertyWatcher("btnVisible",{"propertyChange":true},[param3[3]],null);
         param4[5] = new PropertyWatcher("urlIcon",{"propertyChange":true},[param3[2]],null);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[10]);
         param4[0].addChild(param4[18]);
         param4[0].addChild(param4[1]);
         param4[0].addChild(param4[21]);
         param4[0].addChild(param4[24]);
         param4[0].addChild(param4[7]);
         param4[0].addChild(param4[15]);
         param4[0].addChild(param4[6]);
         param4[0].addChild(param4[5]);
      }
   }
}

