package
{
   import com.qeedoo.ui.view.compDragable.MoneyItemPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_MoneyItemPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_MoneyItemPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         MoneyItemPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_MoneyItemPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("itemArr",{"propertyChange":true},[param3[0]],param2);
         param4[2] = new PropertyWatcher("rp",{"propertyChange":true},[param3[1],param3[2],param3[3]],param2);
         param4[3] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[1],param3[2],param3[3]],null);
         param4[0].updateParent(param1);
         param4[2].updateParent(param1);
         param4[2].addChild(param4[3]);
      }
   }
}

