package
{
   import com.qeedoo.ui.view.compDragable.BuildInfoPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_BuildInfoPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_BuildInfoPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         BuildInfoPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_BuildInfoPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("infoVo",{"propertyChange":true},[param3[0],param3[2],param3[3],param3[5],param3[7],param3[9],param3[11],param3[13]],param2);
         param4[1] = new PropertyWatcher("name",null,[param3[0]],null);
         param4[18] = new PropertyWatcher("bProp4",null,[param3[11]],null);
         param4[15] = new PropertyWatcher("bProp3",null,[param3[9]],null);
         param4[6] = new PropertyWatcher("maintainCost",null,[param3[3]],null);
         param4[12] = new PropertyWatcher("bProp2",null,[param3[7]],null);
         param4[9] = new PropertyWatcher("bProp1",null,[param3[5]],null);
         param4[5] = new PropertyWatcher("urlIcon",null,[param3[2]],null);
         param4[21] = new PropertyWatcher("tips",null,[param3[13]],null);
         param4[0].updateParent(param1);
         param4[0].addChild(param4[1]);
         param4[0].addChild(param4[18]);
         param4[0].addChild(param4[15]);
         param4[0].addChild(param4[6]);
         param4[0].addChild(param4[12]);
         param4[0].addChild(param4[9]);
         param4[0].addChild(param4[5]);
         param4[0].addChild(param4[21]);
      }
   }
}

