package
{
   import com.qeedoo.ui.view.comp.TipEquip;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.binding.RepeaterItemWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_TipEquipWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_TipEquipWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         TipEquip.watcherSetupUtil = new _com_qeedoo_ui_view_comp_TipEquipWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[37] = new PropertyWatcher("magicWeaponSkill1",{"propertyChange":true},[param3[35]],param2);
         param4[38] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[35]],null);
         param4[39] = new RepeaterItemWatcher(param4[38]);
         param4[40] = new PropertyWatcher("tip",null,[param3[35]],null);
         param4[0] = new PropertyWatcher("currencyPrice",{"propertyChange":true},[param3[0]],param2);
         param4[1] = new PropertyWatcher("tipContainer",{"propertyChange":true},[param3[1]],param2);
         param4[2] = new PropertyWatcher("vo",{"propertyChange":true},[param3[2],param3[3],param3[4],param3[5],param3[6],param3[7],param3[8],param3[9],param3[10],param3[11],param3[12],param3[13],param3[14],param3[15],param3[16],param3[17],param3[18],param3[19],param3[20],param3[21],param3[22],param3[23],param3[24],param3[25],param3[26],param3[27],param3[28],param3[29],param3[30],param3[36],param3[37],param3[44],param3[45],param3[46],param3[47],param3[48],param3[49],param3[50],param3[51],param3[52],param3[53],param3[54],param3[55],param3[56],param3[57],param3[58],param3[59],param3[60],param3[61],param3[62],param3[63]],param2);
         param4[56] = new PropertyWatcher("currencyType",{"propertyChange":true},[param3[59]],null);
         param4[18] = new PropertyWatcher("description",{"propertyChange":true},[param3[17]],null);
         param4[21] = new PropertyWatcher("reqLevel",{"propertyChange":true},[param3[20]],null);
         param4[43] = new PropertyWatcher("propJewel",{"propertyChange":true},[param3[44],param3[45]],null);
         param4[20] = new PropertyWatcher("useType",{"propertyChange":true},[param3[19]],null);
         param4[52] = new PropertyWatcher("clsJewel9",{"propertyChange":true},[param3[54]],null);
         param4[4] = new PropertyWatcher("bind",{"propertyChange":true},[param3[3]],null);
         param4[41] = new PropertyWatcher("propSuit",{"propertyChange":true},[param3[36],param3[37]],null);
         param4[53] = new PropertyWatcher("clsJewel10",{"propertyChange":true},[param3[55]],null);
         param4[55] = new PropertyWatcher("currency",{"propertyChange":true},[param3[58]],null);
         param4[17] = new PropertyWatcher("btnVisible",{"propertyChange":true},[param3[16]],null);
         param4[6] = new PropertyWatcher("urlIcon",{"propertyChange":true},[param3[5]],null);
         param4[54] = new PropertyWatcher("info",{"propertyChange":true},[param3[56],param3[57]],null);
         param4[12] = new PropertyWatcher("clsStar6",{"propertyChange":true},[param3[11]],null);
         param4[13] = new PropertyWatcher("clsStar7",{"propertyChange":true},[param3[12]],null);
         param4[10] = new PropertyWatcher("clsStar4",{"propertyChange":true},[param3[9]],null);
         param4[11] = new PropertyWatcher("clsStar5",{"propertyChange":true},[param3[10]],null);
         param4[22] = new PropertyWatcher("level",{"propertyChange":true},[param3[21],param3[22]],null);
         param4[14] = new PropertyWatcher("clsStar8",{"propertyChange":true},[param3[13]],null);
         param4[15] = new PropertyWatcher("clsStar9",{"propertyChange":true},[param3[14]],null);
         param4[5] = new PropertyWatcher("maker",{"propertyChange":true},[param3[4]],null);
         param4[8] = new PropertyWatcher("clsStar2",{"propertyChange":true},[param3[7]],null);
         param4[9] = new PropertyWatcher("clsStar3",{"propertyChange":true},[param3[8]],null);
         param4[16] = new PropertyWatcher("clsStar10",{"propertyChange":true},[param3[15]],null);
         param4[7] = new PropertyWatcher("clsStar1",{"propertyChange":true},[param3[6]],null);
         param4[51] = new PropertyWatcher("clsJewel8",{"propertyChange":true},[param3[53]],null);
         param4[50] = new PropertyWatcher("clsJewel7",{"propertyChange":true},[param3[52]],null);
         param4[49] = new PropertyWatcher("clsJewel6",{"propertyChange":true},[param3[51]],null);
         param4[23] = new PropertyWatcher("propBasic",{"propertyChange":true},[param3[23],param3[24]],null);
         param4[26] = new PropertyWatcher("propSoul",{"propertyChange":true},[param3[29],param3[30]],null);
         param4[48] = new PropertyWatcher("clsJewel5",{"propertyChange":true},[param3[50]],null);
         param4[47] = new PropertyWatcher("clsJewel4",{"propertyChange":true},[param3[49]],null);
         param4[46] = new PropertyWatcher("clsJewel3",{"propertyChange":true},[param3[48]],null);
         param4[45] = new PropertyWatcher("clsJewel2",{"propertyChange":true},[param3[47]],null);
         param4[44] = new PropertyWatcher("clsJewel1",{"propertyChange":true},[param3[46]],null);
         param4[3] = new PropertyWatcher("name",{"propertyChange":true},[param3[2]],null);
         param4[19] = new PropertyWatcher("position",{"propertyChange":true},[param3[18]],null);
         param4[24] = new PropertyWatcher("endure",{"propertyChange":true},[param3[25],param3[26]],null);
         param4[57] = new PropertyWatcher("costVisible",{"propertyChange":true},[param3[60],param3[61],param3[62],param3[63]],null);
         param4[25] = new PropertyWatcher("propBind",{"propertyChange":true},[param3[27],param3[28]],null);
         param4[37].updateParent(param1);
         param4[37].addChild(param4[38]);
         param4[38].addChild(param4[39]);
         param4[39].addChild(param4[40]);
         param4[0].updateParent(param1);
         param4[1].updateParent(param1);
         param4[2].updateParent(param1);
         param4[2].addChild(param4[56]);
         param4[2].addChild(param4[18]);
         param4[2].addChild(param4[21]);
         param4[2].addChild(param4[43]);
         param4[2].addChild(param4[20]);
         param4[2].addChild(param4[52]);
         param4[2].addChild(param4[4]);
         param4[2].addChild(param4[41]);
         param4[2].addChild(param4[53]);
         param4[2].addChild(param4[55]);
         param4[2].addChild(param4[17]);
         param4[2].addChild(param4[6]);
         param4[2].addChild(param4[54]);
         param4[2].addChild(param4[12]);
         param4[2].addChild(param4[13]);
         param4[2].addChild(param4[10]);
         param4[2].addChild(param4[11]);
         param4[2].addChild(param4[22]);
         param4[2].addChild(param4[14]);
         param4[2].addChild(param4[15]);
         param4[2].addChild(param4[5]);
         param4[2].addChild(param4[8]);
         param4[2].addChild(param4[9]);
         param4[2].addChild(param4[16]);
         param4[2].addChild(param4[7]);
         param4[2].addChild(param4[51]);
         param4[2].addChild(param4[50]);
         param4[2].addChild(param4[49]);
         param4[2].addChild(param4[23]);
         param4[2].addChild(param4[26]);
         param4[2].addChild(param4[48]);
         param4[2].addChild(param4[47]);
         param4[2].addChild(param4[46]);
         param4[2].addChild(param4[45]);
         param4[2].addChild(param4[44]);
         param4[2].addChild(param4[3]);
         param4[2].addChild(param4[19]);
         param4[2].addChild(param4[24]);
         param4[2].addChild(param4[57]);
         param4[2].addChild(param4[25]);
      }
   }
}

