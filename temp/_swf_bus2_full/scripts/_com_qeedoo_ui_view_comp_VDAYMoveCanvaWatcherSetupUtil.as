package
{
   import com.qeedoo.ui.view.comp.VDAYMoveCanva;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_VDAYMoveCanvaWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_VDAYMoveCanvaWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         VDAYMoveCanva.watcherSetupUtil = new _com_qeedoo_ui_view_comp_VDAYMoveCanvaWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[2] = new PropertyWatcher("TA",{"propertyChange":true},[param3[1]],param2);
         param4[3] = new PropertyWatcher("text",{
            "change":false,
            "textChanged":true
         },[param3[1]],null);
         param4[2].updateParent(param1);
         param4[2].addChild(param4[3]);
      }
   }
}

