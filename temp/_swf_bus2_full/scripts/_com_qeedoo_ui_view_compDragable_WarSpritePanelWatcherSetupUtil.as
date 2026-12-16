package
{
   import com.qeedoo.ui.view.compDragable.WarSpritePanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_WarSpritePanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_WarSpritePanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         WarSpritePanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_WarSpritePanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[16] = new PropertyWatcher("player",{"propertyChange":true},[param3[21],param3[71]],null);
         param4[17] = new PropertyWatcher("warSprite",{"propertyChange":true},[param3[21]],null);
         param4[112] = new PropertyWatcher("battleSprite",{"propertyChange":true},[param3[71]],null);
         param4[6] = new PropertyWatcher("pageTab",{"propertyChange":true},[param3[3]],param2);
         param4[7] = new PropertyWatcher("selectedIndex",{"propertyChange":true},[param3[3]],null);
         param4[16].updateParent(param2.apply(param1,["_core"]));
         param4[16].addChild(param4[17]);
         param4[16].addChild(param4[112]);
         param4[6].updateParent(param1);
         param4[6].addChild(param4[7]);
      }
   }
}

