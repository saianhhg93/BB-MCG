package
{
   import com.qeedoo.ui.view.compDragable.CrossContentionRank;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_CrossContentionRankWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_CrossContentionRankWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         CrossContentionRank.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_CrossContentionRankWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[13] = new PropertyWatcher("ac",{"propertyChange":true},[param3[6]],param2);
         param4[14] = new PropertyWatcher("lines",{"propertyChange":true},[param3[7]],param2);
         param4[15] = new PropertyWatcher("dataProvider",{"collectionChange":true},[param3[7]],null);
         param4[13].updateParent(param1);
         param4[14].updateParent(param1);
         param4[14].addChild(param4[15]);
      }
   }
}

