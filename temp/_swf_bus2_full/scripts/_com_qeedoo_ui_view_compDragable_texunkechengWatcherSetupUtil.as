package
{
   import com.qeedoo.ui.view.compDragable.texunkecheng;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.binding.RepeaterItemWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_texunkechengWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_texunkechengWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         texunkecheng.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_texunkechengWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[24] = new PropertyWatcher("TXKCDailyListDP",{"propertyChange":true},[param3[19]],param2);
         param4[26] = new PropertyWatcher("rpd",{"propertyChange":true},[param3[21],param3[23],param3[25],param3[26],param3[27]],param2);
         param4[27] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[21],param3[23],param3[25],param3[26],param3[27]],null);
         param4[28] = new RepeaterItemWatcher(param4[27]);
         param4[33] = new PropertyWatcher("bnab",null,[param3[27]],null);
         param4[30] = new PropertyWatcher("t",null,[param3[23]],null);
         param4[32] = new PropertyWatcher("id",null,[param3[26]],null);
         param4[29] = new PropertyWatcher("sp",null,[param3[21]],null);
         param4[31] = new PropertyWatcher("et",null,[param3[25]],null);
         param4[14] = new PropertyWatcher("TXKCMainListDP",{"propertyChange":true},[param3[11]],param2);
         param4[22] = new PropertyWatcher("pageTab2",{"propertyChange":true},[param3[18]],param2);
         param4[23] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[18]],null);
         param4[41] = new PropertyWatcher("rpw",{"propertyChange":true},[param3[33],param3[35],param3[36],param3[37]],param2);
         param4[42] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[33],param3[35],param3[36],param3[37]],null);
         param4[43] = new RepeaterItemWatcher(param4[42]);
         param4[47] = new PropertyWatcher("bnab",null,[param3[37]],null);
         param4[44] = new PropertyWatcher("t",null,[param3[33]],null);
         param4[46] = new PropertyWatcher("id",null,[param3[36]],null);
         param4[45] = new PropertyWatcher("et",null,[param3[35]],null);
         param4[11] = new PropertyWatcher("pageTab",{"propertyChange":true},[param3[9]],param2);
         param4[12] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[9]],null);
         param4[40] = new PropertyWatcher("TXKCWeeklyListDP",{"propertyChange":true},[param3[31]],param2);
         param4[24].updateParent(param1);
         param4[26].updateParent(param1);
         param4[26].addChild(param4[27]);
         param4[27].addChild(param4[28]);
         param4[28].addChild(param4[33]);
         param4[28].addChild(param4[30]);
         param4[28].addChild(param4[32]);
         param4[28].addChild(param4[29]);
         param4[28].addChild(param4[31]);
         param4[14].updateParent(param1);
         param4[22].updateParent(param1);
         param4[22].addChild(param4[23]);
         param4[41].updateParent(param1);
         param4[41].addChild(param4[42]);
         param4[42].addChild(param4[43]);
         param4[43].addChild(param4[47]);
         param4[43].addChild(param4[44]);
         param4[43].addChild(param4[46]);
         param4[43].addChild(param4[45]);
         param4[11].updateParent(param1);
         param4[11].addChild(param4[12]);
         param4[40].updateParent(param1);
      }
   }
}

