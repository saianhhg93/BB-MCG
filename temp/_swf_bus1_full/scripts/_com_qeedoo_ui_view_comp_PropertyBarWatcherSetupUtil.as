package
{
   import com.qeedoo.ui.view.comp.PropertyBar;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_PropertyBarWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_PropertyBarWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PropertyBar.watcherSetupUtil = new _com_qeedoo_ui_view_comp_PropertyBarWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[0] = new PropertyWatcher("backColor",{"propertyChange":true},[param3[0]],param2);
         param4[2] = new PropertyWatcher("_valueMax",{"propertyChange":true},[param3[1],param3[4]],param2);
         param4[9] = new PropertyWatcher("showTip",{"propertyChange":true},[param3[5]],param2);
         param4[3] = new PropertyWatcher("width",{"widthChanged":true},[param3[1]],param2);
         param4[4] = new PropertyWatcher("frontColor",{"propertyChange":true},[param3[2]],param2);
         param4[1] = new PropertyWatcher("value",{"propertyChange":true},[param3[1],param3[4]],param2);
         param4[6] = new PropertyWatcher("propName",{"propertyChange":true},[param3[4]],param2);
         param4[10] = new PropertyWatcher("fontColor",{"propertyChange":true},[param3[6]],param2);
         param4[5] = new PropertyWatcher("barCornerRadius",{"propertyChange":true},[param3[3]],param2);
         param4[0].updateParent(param1);
         param4[2].updateParent(param1);
         param4[9].updateParent(param1);
         param4[3].updateParent(param1);
         param4[4].updateParent(param1);
         param4[1].updateParent(param1);
         param4[6].updateParent(param1);
         param4[10].updateParent(param1);
         param4[5].updateParent(param1);
      }
   }
}

