package
{
   import com.qeedoo.ui.view.compBattle.AutoBattleCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compBattle_AutoBattleCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compBattle_AutoBattleCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         AutoBattleCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compBattle_AutoBattleCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[8] = new PropertyWatcher("_num",{"propertyChange":true},[param3[3]],param2);
         param4[8].updateParent(param1);
      }
   }
}

