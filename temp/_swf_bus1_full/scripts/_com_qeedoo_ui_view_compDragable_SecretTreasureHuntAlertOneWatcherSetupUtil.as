package
{
   import com.qeedoo.ui.view.compDragable.SecretTreasureHuntAlertOne;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_SecretTreasureHuntAlertOneWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_SecretTreasureHuntAlertOneWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         SecretTreasureHuntAlertOne.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_SecretTreasureHuntAlertOneWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
      }
   }
}

