package
{
   import com.qeedoo.ui.view.comp.VipShopSlot;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_VipShopSlotWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_VipShopSlotWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         VipShopSlot.watcherSetupUtil = new _com_qeedoo_ui_view_comp_VipShopSlotWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("shopSlotVO",{"propertyChange":true},[param3[0],param3[2],param3[3],param3[5],param3[6],param3[8],param3[9]],param2);
         param4[6] = new PropertyWatcher("itemName",{"propertyChange":true},[param3[5]],null);
         param4[7] = new PropertyWatcher("itemColor",{"propertyChange":true},[param3[6]],null);
         param4[10] = new PropertyWatcher("itemCost",{"propertyChange":true},[param3[8]],null);
         param4[11] = new PropertyWatcher("moneyType",{"propertyChange":true},[param3[9]],null);
         param4[3] = new PropertyWatcher("type",{"propertyChange":true},[param3[2]],null);
         param4[1] = new PropertyWatcher("slotData",{"propertyChange":true},[param3[0]],null);
         param4[4] = new PropertyWatcher("giid",{"propertyChange":true},[param3[3]],null);
         param4[8] = new PropertyWatcher("cost",{"propertyChange":true},[param3[7]],param2);
         param4[9] = new PropertyWatcher("value",{"propertyChange":true},[param3[7]],null);
         param4[2] = new PropertyWatcher("soldOutFlag",{"propertyChange":true},[param3[1]],param2);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[6]);
         param4[0].addChild(param4[7]);
         param4[0].addChild(param4[10]);
         param4[0].addChild(param4[11]);
         param4[0].addChild(param4[3]);
         param4[0].addChild(param4[1]);
         param4[0].addChild(param4[4]);
         param4[8].updateParent(param1);
         param4[8].addChild(param4[9]);
         param4[2].updateParent(param1);
      }
   }
}

