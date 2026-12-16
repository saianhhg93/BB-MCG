package
{
   import com.qeedoo.ui.view.comp.texunkechengRenderer;
   import flash.display.Sprite;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_comp_texunkechengRendererWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_comp_texunkechengRendererWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         texunkechengRenderer.watcherSetupUtil = new _com_qeedoo_ui_view_comp_texunkechengRendererWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         param4[1] = new PropertyWatcher("slotData2",{"propertyChange":true},[param3[1]],param2);
         param4[9] = new PropertyWatcher("slotData1",{"propertyChange":true},[param3[9]],param2);
         param4[10] = new PropertyWatcher("stackNum1",{"propertyChange":true},[param3[10]],param2);
         param4[12] = new PropertyWatcher("giid1",{"propertyChange":true},[param3[12]],param2);
         param4[3] = new PropertyWatcher("awd2",{"propertyChange":true},[param3[3]],param2);
         param4[4] = new PropertyWatcher("giid2",{"propertyChange":true},[param3[4]],param2);
         param4[8] = new PropertyWatcher("levLabelTxt",{"propertyChange":true},[param3[8]],param2);
         param4[11] = new PropertyWatcher("awd1",{"propertyChange":true},[param3[11]],param2);
         param4[2] = new PropertyWatcher("stackNum2",{"propertyChange":true},[param3[2]],param2);
         param4[7] = new PropertyWatcher("advlockerVis",{"propertyChange":true},[param3[7]],param2);
         param4[1].updateParent(param1);
         param4[9].updateParent(param1);
         param4[10].updateParent(param1);
         param4[12].updateParent(param1);
         param4[3].updateParent(param1);
         param4[4].updateParent(param1);
         param4[8].updateParent(param1);
         param4[11].updateParent(param1);
         param4[2].updateParent(param1);
         param4[7].updateParent(param1);
      }
   }
}

