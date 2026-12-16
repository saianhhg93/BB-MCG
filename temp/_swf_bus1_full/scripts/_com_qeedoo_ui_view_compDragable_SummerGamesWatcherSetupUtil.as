package
{
   import com.qeedoo.ui.view.compDragable.SummerGames;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_SummerGamesWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_SummerGamesWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         SummerGames.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_SummerGamesWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[4] = new PropertyWatcher("itemNum",{"propertyChange":true},[param3[2]],param2);
         param4[9] = new PropertyWatcher("player",{"propertyChange":true},[param3[6]],null);
         param4[10] = new PropertyWatcher("summerGameScore2015",{"propertyChange":true},[param3[6]],null);
         param4[13] = new PropertyWatcher("rankAwardOpen",{"propertyChange":true},[param3[9],param3[11],param3[13]],param2);
         param4[4].updateParent(param1);
         param4[9].updateParent(param2.apply(param1,["_core"]));
         param4[9].addChild(param4[10]);
         param4[13].updateParent(param1);
      }
   }
}

