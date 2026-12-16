package
{
   import com.qeedoo.ui.resource.ResManager;
   import com.qeedoo.ui.view.compDragable.CharactorPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.binding.StaticPropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_CharactorPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_CharactorPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         CharactorPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_CharactorPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[72] = new PropertyWatcher("infoName",{"propertyChange":true},[param3[66],param3[68]],param2);
         param4[73] = new PropertyWatcher("text",{
            "change":false,
            "textChanged":true
         },[param3[66],param3[68]],null);
         param4[232] = new PropertyWatcher("styleAddName",{"propertyChange":true},[param3[176],param3[178],param3[170],param3[172],param3[174]],param2);
         param4[171] = new PropertyWatcher("starLvUping",{"propertyChange":true},[param3[144],param3[131],param3[136],param3[138],param3[143]],param2);
         param4[5] = new StaticPropertyWatcher("TOTEM_CHARACTER",{"propertyChange":true},[param3[2]],null);
         param4[76] = new PropertyWatcher("_core",{"propertyChange":true},[param3[66],param3[84],param3[85],param3[86],param3[87],param3[88],param3[89],param3[90],param3[91],param3[92],param3[93],param3[94],param3[95]],param2);
         param4[77] = new PropertyWatcher("player",{"propertyChange":true},[param3[66],param3[84],param3[85],param3[86],param3[87],param3[88],param3[89],param3[90],param3[91],param3[92],param3[93],param3[94],param3[95]],null);
         param4[120] = new PropertyWatcher("stoneSealPoint",{"propertyChange":true},[param3[90]],null);
         param4[125] = new PropertyWatcher("mysteryCrystal",{"propertyChange":true},[param3[95]],null);
         param4[122] = new PropertyWatcher("pvePoint",{"propertyChange":true},[param3[92]],null);
         param4[121] = new PropertyWatcher("elementPnt",{"propertyChange":true},[param3[91]],null);
         param4[116] = new PropertyWatcher("cbM",{"propertyChange":true},[param3[86]],null);
         param4[117] = new PropertyWatcher("paPnt",{"propertyChange":true},[param3[87]],null);
         param4[123] = new PropertyWatcher("wisdonCrystal",{"propertyChange":true},[param3[93]],null);
         param4[124] = new PropertyWatcher("npPnt",{"propertyChange":true},[param3[94]],null);
         param4[119] = new PropertyWatcher("threePvpPnt",{"propertyChange":true},[param3[89]],null);
         param4[118] = new PropertyWatcher("soulPnt",{"propertyChange":true},[param3[88]],null);
         param4[114] = new PropertyWatcher("btPnt",{"propertyChange":true},[param3[84]],null);
         param4[115] = new PropertyWatcher("dogM",{"propertyChange":true},[param3[85]],null);
         param4[152] = new StaticPropertyWatcher("TOTEM_MAGIC_WEAPON",{"propertyChange":true},[param3[109]],null);
         param4[72].updateParent(param1);
         param4[72].addChild(param4[73]);
         param4[232].updateParent(param1);
         param4[171].updateParent(param1);
         param4[5].updateParent(ResManager);
         param4[76].updateParent(param1);
         param4[76].addChild(param4[77]);
         param4[77].addChild(param4[120]);
         param4[77].addChild(param4[125]);
         param4[77].addChild(param4[122]);
         param4[77].addChild(param4[121]);
         param4[77].addChild(param4[116]);
         param4[77].addChild(param4[117]);
         param4[77].addChild(param4[123]);
         param4[77].addChild(param4[124]);
         param4[77].addChild(param4[119]);
         param4[77].addChild(param4[118]);
         param4[77].addChild(param4[114]);
         param4[77].addChild(param4[115]);
         param4[152].updateParent(ResManager);
      }
   }
}

