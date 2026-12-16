package
{
   import com.qeedoo.ui.view.compFore.CharSelectCanvas;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compFore_CharSelectCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compFore_CharSelectCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         CharSelectCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compFore_CharSelectCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[1] = new PropertyWatcher("textinput1",{"propertyChange":true},[param3[2]],param2);
         param4[24] = new PropertyWatcher("cls6",{"propertyChange":true},[param3[21]],param2);
         param4[23] = new PropertyWatcher("cls4",{"propertyChange":true},[param3[20]],param2);
         param4[21] = new PropertyWatcher("cls5",{"propertyChange":true},[param3[18]],param2);
         param4[22] = new PropertyWatcher("cls2",{"propertyChange":true},[param3[19]],param2);
         param4[20] = new PropertyWatcher("cls3",{"propertyChange":true},[param3[17]],param2);
         param4[58] = new PropertyWatcher("aLevel",{"propertyChange":true},[param3[43]],param2);
         param4[19] = new PropertyWatcher("cls1",{"propertyChange":true},[param3[16]],param2);
         param4[2] = new PropertyWatcher("choose",{"propertyChange":true},[param3[4]],param2);
         param4[3] = new PropertyWatcher("bgImg",{"propertyChange":true},[param3[5],param3[7]],param2);
         param4[0] = new PropertyWatcher("canvas7",{"propertyChange":true},[param3[0],param3[1],param3[3]],param2);
         param4[1].updateParent(param1);
         param4[24].updateParent(param1);
         param4[23].updateParent(param1);
         param4[21].updateParent(param1);
         param4[22].updateParent(param1);
         param4[20].updateParent(param1);
         param4[58].updateParent(param1);
         param4[19].updateParent(param1);
         param4[2].updateParent(param1);
         param4[3].updateParent(param1);
         param4[0].updateParent(param1);
      }
   }
}

