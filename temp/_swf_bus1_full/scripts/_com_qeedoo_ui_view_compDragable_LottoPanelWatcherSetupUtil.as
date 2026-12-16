package
{
   import com.qeedoo.ui.resource.ResManager;
   import com.qeedoo.ui.view.compDragable.LottoPanel;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.binding.StaticPropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compDragable_LottoPanelWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compDragable_LottoPanelWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         LottoPanel.watcherSetupUtil = new _com_qeedoo_ui_view_compDragable_LottoPanelWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[31] = new StaticPropertyWatcher("paperCraneWishPicture",{"propertyChange":true},[param3[62]],null);
         param4[15] = new StaticPropertyWatcher("sincereWishPicture",{"propertyChange":true},[param3[16]],null);
         param4[41] = new StaticPropertyWatcher("meteorWishPicture",{"propertyChange":true},[param3[86]],null);
         param4[21] = new StaticPropertyWatcher("candleWishPicture",{"propertyChange":true},[param3[38]],null);
         param4[18] = new StaticPropertyWatcher("candleBG",{"propertyChange":true},[param3[27]],null);
         param4[38] = new StaticPropertyWatcher("meteorBG",{"propertyChange":true},[param3[75]],null);
         param4[28] = new StaticPropertyWatcher("paperCraneBG",{"propertyChange":true},[param3[51]],null);
         param4[51] = new PropertyWatcher("player",{"propertyChange":true},[param3[100],param3[102]],null);
         param4[52] = new PropertyWatcher("gold",{"propertyChange":true},[param3[100]],null);
         param4[55] = new PropertyWatcher("lottoBagLength",{"propertyChange":true},[param3[102]],null);
         param4[11] = new StaticPropertyWatcher("sincereBG",{"propertyChange":true},[param3[5]],null);
         param4[31].updateParent(ResManager);
         param4[15].updateParent(ResManager);
         param4[41].updateParent(ResManager);
         param4[21].updateParent(ResManager);
         param4[18].updateParent(ResManager);
         param4[38].updateParent(ResManager);
         param4[28].updateParent(ResManager);
         param4[51].updateParent(param2.apply(param1,["_core"]));
         param4[51].addChild(param4[52]);
         param4[51].addChild(param4[55]);
         param4[11].updateParent(ResManager);
      }
   }
}

