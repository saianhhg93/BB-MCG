package
{
   import com.qeedoo.ui.resource.ResManager;
   import com.qeedoo.ui.view.comp.EquipFunc;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.binding.StaticPropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_EquipFuncWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_EquipFuncWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         EquipFunc.watcherSetupUtil = new _com_qeedoo_ui_view_comp_EquipFuncWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[25] = new PropertyWatcher("descriptionlabel1",{"propertyChange":true},[param3[36]],param2);
         param4[135] = new PropertyWatcher("hintTxt",{"propertyChange":true},[param3[199],param3[202],param3[205]],param2);
         param4[136] = new PropertyWatcher("visible",{
            "hide":true,
            "show":true
         },[param3[199],param3[202],param3[205]],null);
         param4[0] = new StaticPropertyWatcher("TOTEM_CHARACTER",{"propertyChange":true},[param3[0]],null);
         param4[148] = new PropertyWatcher("restrainHint",{"propertyChange":true},[param3[228],param3[232],param3[235],param3[223]],param2);
         param4[149] = new PropertyWatcher("visible",{
            "hide":true,
            "show":true
         },[param3[228],param3[232],param3[235],param3[223]],null);
         param4[1] = new PropertyWatcher("equView",{"propertyChange":true},[param3[1],param3[2],param3[3],param3[5],param3[6],param3[8],param3[10],param3[11],param3[13],param3[14],param3[15],param3[16],param3[17],param3[18],param3[19],param3[20],param3[21],param3[22],param3[24],param3[26],param3[28],param3[30],param3[32],param3[34],param3[37],param3[38],param3[39],param3[40],param3[42],param3[43],param3[45],param3[47],param3[49],param3[51],param3[53],param3[54],param3[55],param3[56],param3[58],param3[59],param3[61],param3[63],param3[65],param3[67],param3[69],param3[70],param3[71],param3[73],param3[75],param3[76],param3[77],param3[79],param3[81],param3[83],param3[85],param3[87],param3[89],param3[91],param3[92],param3[93],param3[94],param3[96],param3[97],param3[98],param3[100],param3[102],param3[104],param3[106],param3[108],param3[109],param3[110],param3[111],param3[112],param3[114],param3[116],param3[118],param3[119],param3[121],param3[122],param3[123],param3[124],param3[125],param3[126],param3[127]
         ,param3[128],param3[129],param3[131],param3[133],param3[135],param3[137],param3[139],param3[141],param3[142],param3[143],param3[145],param3[146],param3[147],param3[149],param3[150],param3[151],param3[152],param3[154],param3[156],param3[158],param3[160],param3[162],param3[164],param3[166],param3[167],param3[168],param3[169],param3[170],param3[171],param3[172],param3[173],param3[174],param3[175],param3[176],param3[177],param3[179],param3[181],param3[183],param3[185],param3[187],param3[190],param3[193],param3[194],param3[196],param3[198],param3[201],param3[204],param3[208],param3[210],param3[213],param3[216],param3[217],param3[219],param3[222],param3[226],param3[230],param3[234],param3[238]],param2);
         param4[25].updateParent(param1);
         param4[135].updateParent(param1);
         param4[135].addChild(param4[136]);
         param4[0].updateParent(ResManager);
         param4[148].updateParent(param1);
         param4[148].addChild(param4[149]);
         param4[1].updateParent(param1);
      }
   }
}

