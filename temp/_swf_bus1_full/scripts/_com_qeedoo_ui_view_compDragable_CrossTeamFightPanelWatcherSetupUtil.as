package
{
   import com.qeedoo.ui.view.compDragable.CrossTeamFightPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_CrossTeamFightPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_CrossTeamFightPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         CrossTeamFightPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_CrossTeamFightPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[68] = new PropertyWatcher("totalGold",{"propertyChange":true},[param3[36]],param2);
         param4[129] = new PropertyWatcher("activeLines",{"propertyChange":true},[param3[88]],param2);
         param4[130] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[88]],null);
         param4[57] = new PropertyWatcher("awardData",{"propertyChange":true},[param3[30]],param2);
         param4[68].updateParent(param1);
         param4[129].updateParent(param1);
         param4[129].addChild(param4[130]);
         param4[57].updateParent(param1);
      }
   }
}

