package
{
   import com.qeedoo.ui.view.comp.FairySkillComp;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_FairySkillCompWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_FairySkillCompWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         FairySkillComp.watcherSetupUtil = new _com_qeedoo_ui_view_comp_FairySkillCompWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[2] = new PropertyWatcher("type",{"propertyChange":true},[param3[1]],null);
         param4[1] = new PropertyWatcher("slotData",{"propertyChange":true},[param3[0]],null);
         param4[3] = new PropertyWatcher("giid",{"propertyChange":true},[param3[2]],null);
         param4[2].updateParent(param2.apply(param1,["skillVO"]));
         param4[1].updateParent(param2.apply(param1,["skillVO"]));
         param4[3].updateParent(param2.apply(param1,["skillVO"]));
      }
   }
}

