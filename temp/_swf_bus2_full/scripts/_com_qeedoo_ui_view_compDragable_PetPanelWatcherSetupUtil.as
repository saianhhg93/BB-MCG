package
{
   import com.qeedoo.ui.view.compDragable.PetPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_PetPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_PetPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_PetPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("pettitle",{"propertyChange":true},[param3[0],param3[32],param3[2],param3[3],param3[4]],param2);
         param4[8] = new PropertyWatcher("canvas2",{"propertyChange":true},[param3[8],param3[9],param3[10]],param2);
         param4[13] = new PropertyWatcher("canvas3",{"propertyChange":true},[param3[15]],param2);
         param4[15] = new PropertyWatcher("vbox2",{"propertyChange":true},[param3[17]],param2);
         param4[22] = new PropertyWatcher("skill3",{"propertyChange":true},[param3[24],param3[29]],param2);
         param4[14] = new PropertyWatcher("vbox1",{"propertyChange":true},[param3[16]],param2);
         param4[23] = new PropertyWatcher("skill4",{"propertyChange":true},[param3[25],param3[30]],param2);
         param4[17] = new PropertyWatcher("vbox4",{"propertyChange":true},[param3[19]],param2);
         param4[20] = new PropertyWatcher("skill1",{"propertyChange":true},[param3[22],param3[27]],param2);
         param4[16] = new PropertyWatcher("vbox3",{"propertyChange":true},[param3[18]],param2);
         param4[21] = new PropertyWatcher("skill2",{"propertyChange":true},[param3[23],param3[28]],param2);
         param4[24] = new PropertyWatcher("skill5",{"propertyChange":true},[param3[26],param3[31]],param2);
         param4[7] = new PropertyWatcher("simplecanvas1",{"propertyChange":true},[param3[7]],param2);
         param4[10] = new PropertyWatcher("petFuncBtn2",{"propertyChange":true},[param3[12]],param2);
         param4[40] = new PropertyWatcher("star",{"propertyChange":true},[param3[45]],param2);
         param4[41] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[45]],null);
         param4[9] = new PropertyWatcher("petFuncBtn1",{"propertyChange":true},[param3[11]],param2);
         param4[12] = new PropertyWatcher("petFuncBtn4",{"propertyChange":true},[param3[14]],param2);
         param4[11] = new PropertyWatcher("petFuncBtn3",{"propertyChange":true},[param3[13]],param2);
         param4[6] = new PropertyWatcher("simplecanvas2",{"propertyChange":true},[param3[6]],param2);
         param4[18] = new PropertyWatcher("vbox5",{"propertyChange":true},[param3[20]],param2);
         param4[19] = new PropertyWatcher("simplecanvas3",{"propertyChange":true},[param3[21]],param2);
         param4[69] = new PropertyWatcher("aptIntelligence",null,[param3[51]],null);
         param4[63] = new PropertyWatcher("aptStamina",null,[param3[50]],null);
         param4[84] = new PropertyWatcher("aptAgilityEx",null,[param3[54]],null);
         param4[53] = new PropertyWatcher("property",null,[param3[48],param3[49],param3[50],param3[51],param3[52],param3[58],param3[59],param3[60],param3[61],param3[62]],null);
         param4[110] = new PropertyWatcher("aptIntelligence",null,[param3[61]],null);
         param4[78] = new PropertyWatcher("aptEnergyEvolution",null,[param3[52],param3[62]],null);
         param4[106] = new PropertyWatcher("aptStamina",null,[param3[60]],null);
         param4[72] = new PropertyWatcher("aptIntelligenceEvolution",null,[param3[51],param3[61]],null);
         param4[99] = new PropertyWatcher("growRateAdd",null,[param3[58],param3[59],param3[60],param3[61],param3[62]],null);
         param4[60] = new PropertyWatcher("aptAgilityEvolution",null,[param3[49],param3[59]],null);
         param4[66] = new PropertyWatcher("aptStaminaEvolution",null,[param3[50],param3[60]],null);
         param4[54] = new PropertyWatcher("aptStrengthEvolution",null,[param3[48],param3[58]],null);
         param4[96] = new PropertyWatcher("aptStrength",null,[param3[58]],null);
         param4[114] = new PropertyWatcher("aptEnergy",null,[param3[62]],null);
         param4[98] = new PropertyWatcher("growRate",null,[param3[58],param3[59],param3[60],param3[61],param3[62]],null);
         param4[102] = new PropertyWatcher("aptAgility",null,[param3[59]],null);
         param4[87] = new PropertyWatcher("aptStaminaEx",null,[param3[55]],null);
         param4[93] = new PropertyWatcher("aptEnergyEx",null,[param3[57]],null);
         param4[81] = new PropertyWatcher("aptStrengthEx",null,[param3[53]],null);
         param4[90] = new PropertyWatcher("aptIntelligenceEx",null,[param3[56]],null);
         param4[50] = new PropertyWatcher("aptStrength",null,[param3[48]],null);
         param4[75] = new PropertyWatcher("aptEnergy",null,[param3[52]],null);
         param4[57] = new PropertyWatcher("aptAgility",null,[param3[49]],null);
         param4[0].updateParent(param1);
         param4[8].updateParent(param1);
         param4[13].updateParent(param1);
         param4[15].updateParent(param1);
         param4[22].updateParent(param1);
         param4[14].updateParent(param1);
         param4[23].updateParent(param1);
         param4[17].updateParent(param1);
         param4[20].updateParent(param1);
         param4[16].updateParent(param1);
         param4[21].updateParent(param1);
         param4[24].updateParent(param1);
         param4[7].updateParent(param1);
         param4[10].updateParent(param1);
         param4[40].updateParent(param1);
         param4[40].addChild(param4[41]);
         param4[9].updateParent(param1);
         param4[12].updateParent(param1);
         param4[11].updateParent(param1);
         param4[6].updateParent(param1);
         param4[18].updateParent(param1);
         param4[19].updateParent(param1);
         param4[69].updateParent(param2.apply(param1,["petData"]));
         param4[63].updateParent(param2.apply(param1,["petData"]));
         param4[84].updateParent(param2.apply(param1,["petData"]));
         param4[53].updateParent(param2.apply(param1,["petData"]));
         param4[53].addChild(param4[110]);
         param4[53].addChild(param4[78]);
         param4[53].addChild(param4[106]);
         param4[53].addChild(param4[72]);
         param4[53].addChild(param4[99]);
         param4[53].addChild(param4[60]);
         param4[53].addChild(param4[66]);
         param4[53].addChild(param4[54]);
         param4[53].addChild(param4[96]);
         param4[53].addChild(param4[114]);
         param4[53].addChild(param4[98]);
         param4[53].addChild(param4[102]);
         param4[87].updateParent(param2.apply(param1,["petData"]));
         param4[93].updateParent(param2.apply(param1,["petData"]));
         param4[81].updateParent(param2.apply(param1,["petData"]));
         param4[90].updateParent(param2.apply(param1,["petData"]));
         param4[50].updateParent(param2.apply(param1,["petData"]));
         param4[75].updateParent(param2.apply(param1,["petData"]));
         param4[57].updateParent(param2.apply(param1,["petData"]));
      }
   }
}

