package
{
   import com.qeedoo.ui.view.compMain.PetCanvas;
   import flash.display.Sprite;
   import mx.binding.ArrayElementWatcher;
   import mx.binding.IWatcherSetupUtil;
   import mx.binding.PropertyWatcher;
   import mx.core.IFlexModuleFactory;
   
   public class _com_qeedoo_ui_view_compMain_PetCanvasWatcherSetupUtil extends Sprite implements IWatcherSetupUtil
   {
      
      public function _com_qeedoo_ui_view_compMain_PetCanvasWatcherSetupUtil()
      {
         super();
      }
      
      public static function init(param1:IFlexModuleFactory) : void
      {
         PetCanvas.watcherSetupUtil = new _com_qeedoo_ui_view_compMain_PetCanvasWatcherSetupUtil();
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
         watchers[26] = new PropertyWatcher("_name",{"propertyChange":true},[bindings[7]],propertyGetter);
         watchers[0] = new PropertyWatcher("hpBar",{"propertyChange":true},[bindings[0]],propertyGetter);
         watchers[2] = new PropertyWatcher("maximum",{"maximumChanged":true},[bindings[0]],null);
         watchers[1] = new PropertyWatcher("value",{"change":true},[bindings[0]],null);
         watchers[7] = new PropertyWatcher("bloodBag",{"propertyChange":true},[bindings[2],bindings[3]],null);
         watchers[17] = new ArrayElementWatcher(target,function():*
         {
            return 4;
         },[bindings[3]]);
         watchers[8] = new ArrayElementWatcher(target,function():*
         {
            return 3;
         },[bindings[2]]);
         watchers[10] = new ArrayElementWatcher(target,function():*
         {
            return 3;
         },[bindings[2]]);
         watchers[15] = new ArrayElementWatcher(target,function():*
         {
            return 4;
         },[bindings[3]]);
         watchers[25] = new PropertyWatcher("_level",{"propertyChange":true},[bindings[6]],propertyGetter);
         watchers[21] = new PropertyWatcher("_url",{"propertyChange":true},[bindings[4]],propertyGetter);
         watchers[3].updateParent(target);
         watchers[3].addChild(watchers[5]);
         watchers[3].addChild(watchers[4]);
         watchers[26].updateParent(target);
         watchers[0].updateParent(target);
         watchers[0].addChild(watchers[2]);
         watchers[0].addChild(watchers[1]);
         watchers[7].updateParent(propertyGetter.apply(target,["_core"]));
         watchers[17].arrayWatcher = watchers[7];
         watchers[7].addChild(watchers[17]);
         watchers[8].arrayWatcher = watchers[7];
         watchers[7].addChild(watchers[8]);
         watchers[10].arrayWatcher = watchers[7];
         watchers[7].addChild(watchers[10]);
         watchers[15].arrayWatcher = watchers[7];
         watchers[7].addChild(watchers[15]);
         watchers[25].updateParent(target);
         watchers[21].updateParent(target);
      }
   }
}

