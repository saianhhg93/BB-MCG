package
{
   import com.qeedoo.ui.view.comp.TipItem;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipItemWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipItemWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipItem.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipItemWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("currencyPrice",{"propertyChange":true},[param3[0]],param2);
         param4[1] = new PropertyWatcher("vo",{"propertyChange":true},[param3[1],param3[2],param3[3],param3[4],param3[5],param3[6],param3[7],param3[8],param3[9],param3[10],param3[11],param3[12],param3[13],param3[14],param3[15],param3[16],param3[17],param3[18],param3[20]],param2);
         param4[14] = new PropertyWatcher("currencyType",{"propertyChange":true},[param3[13]],null);
         param4[16] = new PropertyWatcher("priceType",{"propertyChange":true},[param3[16]],null);
         param4[5] = new PropertyWatcher("description",{"propertyChange":true},[param3[4]],null);
         param4[8] = new PropertyWatcher("reqLevel",{"propertyChange":true},[param3[7]],null);
         param4[9] = new PropertyWatcher("reqClass",{"propertyChange":true},[param3[8]],null);
         param4[10] = new PropertyWatcher("propJewel",{"propertyChange":true},[param3[9]],null);
         param4[6] = new PropertyWatcher("type",{"propertyChange":true},[param3[5]],null);
         param4[7] = new PropertyWatcher("useType",{"propertyChange":true},[param3[6]],null);
         param4[12] = new PropertyWatcher("customize",{"propertyChange":true},[param3[11]],null);
         param4[3] = new PropertyWatcher("bind",{"propertyChange":true},[param3[2]],null);
         param4[2] = new PropertyWatcher("name",{"propertyChange":true},[param3[1]],null);
         param4[13] = new PropertyWatcher("currency",{"propertyChange":true},[param3[12]],null);
         param4[15] = new PropertyWatcher("costVisible",{"propertyChange":true},[param3[17],param3[18],param3[14],param3[15]],null);
         param4[20] = new PropertyWatcher("btnVisible",{"propertyChange":true},[param3[20]],null);
         param4[4] = new PropertyWatcher("urlIcon",{"propertyChange":true},[param3[3]],null);
         param4[11] = new PropertyWatcher("info",{"propertyChange":true},[param3[10]],null);
         param4[0].updateParent(param1);
         param4[1].updateParent(param1);
         param4[1].addChild(param4[14]);
         param4[1].addChild(param4[16]);
         param4[1].addChild(param4[5]);
         param4[1].addChild(param4[8]);
         param4[1].addChild(param4[9]);
         param4[1].addChild(param4[10]);
         param4[1].addChild(param4[6]);
         param4[1].addChild(param4[7]);
         param4[1].addChild(param4[12]);
         param4[1].addChild(param4[3]);
         param4[1].addChild(param4[2]);
         param4[1].addChild(param4[13]);
         param4[1].addChild(param4[15]);
         param4[1].addChild(param4[20]);
         param4[1].addChild(param4[4]);
         param4[1].addChild(param4[11]);
      }
   }
}

