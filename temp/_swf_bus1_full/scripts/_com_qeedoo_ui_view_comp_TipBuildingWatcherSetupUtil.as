package
{
   import com.qeedoo.ui.view.comp.TipBuilding;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipBuildingWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipBuildingWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipBuilding.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipBuildingWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[34] = new PropertyWatcher("preList",{"propertyChange":true},[param3[22]],param2);
         param4[35] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[22]],null);
         param4[0] = new PropertyWatcher("vo",{"propertyChange":true},[param3[0],param3[2],param3[3],param3[5],param3[7],param3[9],param3[11],param3[13],param3[15],param3[17],param3[19],param3[21],param3[23]],param2);
         param4[33] = new PropertyWatcher("preBuilds",{"propertyChange":true},[param3[21]],null);
         param4[12] = new PropertyWatcher("genMCost",{"propertyChange":true},[param3[7]],null);
         param4[18] = new PropertyWatcher("maintainCost",{"propertyChange":true},[param3[11]],null);
         param4[6] = new PropertyWatcher("expCost",{"propertyChange":true},[param3[3]],null);
         param4[15] = new PropertyWatcher("rareMCost",{"propertyChange":true},[param3[9]],null);
         param4[1] = new PropertyWatcher("name",{"propertyChange":true},[param3[0]],null);
         param4[9] = new PropertyWatcher("moneyCost",{"propertyChange":true},[param3[5]],null);
         param4[30] = new PropertyWatcher("bProp4",{"propertyChange":true},[param3[19]],null);
         param4[27] = new PropertyWatcher("bProp3",{"propertyChange":true},[param3[17]],null);
         param4[24] = new PropertyWatcher("bProp2",{"propertyChange":true},[param3[15]],null);
         param4[21] = new PropertyWatcher("bProp1",{"propertyChange":true},[param3[13]],null);
         param4[36] = new PropertyWatcher("btnVisible",{"propertyChange":true},[param3[23]],null);
         param4[5] = new PropertyWatcher("urlIcon",{"propertyChange":true},[param3[2]],null);
         param4[34].updateParent(param1);
         param4[34].addChild(param4[35]);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[33]);
         param4[0].addChild(param4[12]);
         param4[0].addChild(param4[18]);
         param4[0].addChild(param4[6]);
         param4[0].addChild(param4[15]);
         param4[0].addChild(param4[1]);
         param4[0].addChild(param4[9]);
         param4[0].addChild(param4[30]);
         param4[0].addChild(param4[27]);
         param4[0].addChild(param4[24]);
         param4[0].addChild(param4[21]);
         param4[0].addChild(param4[36]);
         param4[0].addChild(param4[5]);
      }
   }
}

