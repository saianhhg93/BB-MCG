package
{
   import com.qeedoo.ui.view.comp.TreasureSlot;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TreasureSlotWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TreasureSlotWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TreasureSlot.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TreasureSlotWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("shopSlotVO",{"propertyChange":true},[param3[0],param3[1],param3[2],param3[4],param3[5]],param2);
         param4[5] = new PropertyWatcher("itemName",{"propertyChange":true},[param3[4]],null);
         param4[6] = new PropertyWatcher("itemColor",{"propertyChange":true},[param3[5]],null);
         param4[2] = new PropertyWatcher("type",{"propertyChange":true},[param3[1]],null);
         param4[1] = new PropertyWatcher("slotData",{"propertyChange":true},[param3[0]],null);
         param4[3] = new PropertyWatcher("giid",{"propertyChange":true},[param3[2]],null);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[5]);
         param4[0].addChild(param4[6]);
         param4[0].addChild(param4[2]);
         param4[0].addChild(param4[1]);
         param4[0].addChild(param4[3]);
      }
   }
}

