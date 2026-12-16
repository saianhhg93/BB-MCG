package
{
   import com.qeedoo.ui.view.compDragable.DecoratePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_DecoratePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_DecoratePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         DecoratePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_DecoratePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[75] = new PropertyWatcher("pageTabRuneUplvl",{"propertyChange":true},[param3[86]],param2);
         param4[76] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[86]],null);
         param4[85] = new PropertyWatcher("pageTabMysTre",{"propertyChange":true},[param3[96]],param2);
         param4[86] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[96]],null);
         param4[47] = new PropertyWatcher("player",{"propertyChange":true},[param3[80],param3[51],param3[165]],null);
         param4[70] = new PropertyWatcher("runeExp",{"propertyChange":true},[param3[80]],null);
         param4[48] = new PropertyWatcher("decoSilver",{"propertyChange":true},[param3[51],param3[165]],null);
         param4[6] = new PropertyWatcher("pageTabFirst",{"propertyChange":true},[param3[3]],param2);
         param4[7] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[3]],null);
         param4[251] = new PropertyWatcher("resolveMysSil",{"propertyChange":true},[param3[160]],param2);
         param4[81] = new PropertyWatcher("pageTabRuneResolve",{"propertyChange":true},[param3[91]],param2);
         param4[82] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[91]],null);
         param4[61] = new PropertyWatcher("pageTabRuneAct",{"propertyChange":true},[param3[76]],param2);
         param4[62] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[76]],null);
         param4[232] = new PropertyWatcher("limitMakeTimes",{"propertyChange":true},[param3[148]],param2);
         param4[30] = new PropertyWatcher("pageTabPos",{"propertyChange":true},[param3[24]],param2);
         param4[31] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[24]],null);
         param4[51] = new PropertyWatcher("pageTabRune",{"propertyChange":true},[param3[55]],param2);
         param4[52] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[55]],null);
         param4[75].updateParent(param1);
         param4[75].addChild(param4[76]);
         param4[85].updateParent(param1);
         param4[85].addChild(param4[86]);
         param4[47].updateParent(param2.apply(param1,["_core"]));
         param4[47].addChild(param4[70]);
         param4[47].addChild(param4[48]);
         param4[6].updateParent(param1);
         param4[6].addChild(param4[7]);
         param4[251].updateParent(param1);
         param4[81].updateParent(param1);
         param4[81].addChild(param4[82]);
         param4[61].updateParent(param1);
         param4[61].addChild(param4[62]);
         param4[232].updateParent(param1);
         param4[30].updateParent(param1);
         param4[30].addChild(param4[31]);
         param4[51].updateParent(param1);
         param4[51].addChild(param4[52]);
      }
   }
}

