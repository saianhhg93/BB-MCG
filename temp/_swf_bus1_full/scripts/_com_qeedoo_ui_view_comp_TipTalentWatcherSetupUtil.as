package
{
   import com.qeedoo.ui.view.comp.TipTalent;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipTalentWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipTalentWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipTalent.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipTalentWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("vo",{"propertyChange":true},[param3[0],param3[1],param3[3],param3[5],param3[7],param3[8],param3[9]],param2);
         param4[2] = new PropertyWatcher("level",{"propertyChange":true},[param3[1]],null);
         param4[1] = new PropertyWatcher("name",{"propertyChange":true},[param3[0]],null);
         param4[14] = new PropertyWatcher("priceType",{"propertyChange":true},[param3[9]],null);
         param4[13] = new PropertyWatcher("description",{"propertyChange":true},[param3[8]],null);
         param4[9] = new PropertyWatcher("bProp2",{"propertyChange":true},[param3[5]],null);
         param4[6] = new PropertyWatcher("bProp1",{"propertyChange":true},[param3[3]],null);
         param4[12] = new PropertyWatcher("reqLevel",{"propertyChange":true},[param3[7]],null);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[2]);
         param4[0].addChild(param4[1]);
         param4[0].addChild(param4[14]);
         param4[0].addChild(param4[13]);
         param4[0].addChild(param4[9]);
         param4[0].addChild(param4[6]);
         param4[0].addChild(param4[12]);
      }
   }
}

