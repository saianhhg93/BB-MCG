package
{
   import com.qeedoo.ui.view.compMain.PortraitCanvas;
   import flash.display.Sprite;
   import mx.binding.ArrayElementWatcher;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compMain_PortraitCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compMain_PortraitCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PortraitCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compMain_PortraitCanvasWatcherSetupUtil();
      }
      
      public function setup(param1:Object, param2:Function, param3:Array, param4:Array) : void
      {
         var target:Object = param1;
         var propertyGetter:Function = param2;
         var bindings:Array = param3;
         var watchers:Array = param4;
         watchers[3] = new PropertyWatcher("mpBar",{"propertyChange":true},[bindings[1]],propertyGetter);
         watchers[5] = new PropertyWatcher("maximum",{"maximumChanged":true},[bindings[1]],null);
         watchers[4] = new PropertyWatcher("value",{"change":true},[bindings[1]],null);
         watchers[0] = new PropertyWatcher("hpBar",{"propertyChange":true},[bindings[0]],propertyGetter);
         watchers[2] = new PropertyWatcher("maximum",{"maximumChanged":true},[bindings[0]],null);
         watchers[1] = new PropertyWatcher("value",{"change":true},[bindings[0]],null);
         watchers[10] = new PropertyWatcher("bloodBag",{"propertyChange":true},[bindings[3],bindings[4]],null);
         watchers[18] = new ArrayElementWatcher(target,function():*
         {
            return 2;
         },[bindings[4]]);
         watchers[20] = new ArrayElementWatcher(target,function():*
         {
            return 2;
         },[bindings[4]]);
         watchers[11] = new ArrayElementWatcher(target,function():*
         {
            return 1;
         },[bindings[3]]);
         watchers[13] = new ArrayElementWatcher(target,function():*
         {
            return 1;
         },[bindings[3]]);
         watchers[24] = new PropertyWatcher("infoVO",{"propertyChange":true},[bindings[5],bindings[7],bindings[8]],propertyGetter);
         watchers[25] = new PropertyWatcher("resUrl",{"propertyChange":true},[bindings[5]],null);
         watchers[30] = new PropertyWatcher("level",{"propertyChange":true},[bindings[8]],null);
         watchers[29] = new PropertyWatcher("charName",{"propertyChange":true},[bindings[7]],null);
         watchers[6] = new PropertyWatcher("spBar",{"propertyChange":true},[bindings[2]],propertyGetter);
         watchers[8] = new PropertyWatcher("maximum",{"maximumChanged":true},[bindings[2]],null);
         watchers[7] = new PropertyWatcher("value",{"change":true},[bindings[2]],null);
         watchers[3].updateParent(target);
         watchers[3].addChild(watchers[5]);
         watchers[3].addChild(watchers[4]);
         watchers[0].updateParent(target);
         watchers[0].addChild(watchers[2]);
         watchers[0].addChild(watchers[1]);
         watchers[10].updateParent(propertyGetter.apply(target,["_core"]));
         watchers[18].arrayWatcher = watchers[10];
         watchers[10].addChild(watchers[18]);
         watchers[20].arrayWatcher = watchers[10];
         watchers[10].addChild(watchers[20]);
         watchers[11].arrayWatcher = watchers[10];
         watchers[10].addChild(watchers[11]);
         watchers[13].arrayWatcher = watchers[10];
         watchers[10].addChild(watchers[13]);
         watchers[24].updateParent(target);
         watchers[24].addChild(watchers[25]);
         watchers[24].addChild(watchers[30]);
         watchers[24].addChild(watchers[29]);
         watchers[6].updateParent(target);
         watchers[6].addChild(watchers[8]);
         watchers[6].addChild(watchers[7]);
      }
   }
}

