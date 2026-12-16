package
{
   import flash.display.MovieClip;
   import flash.display.Sprite;
   import flash.events.Event;
   import flash.events.ProgressEvent;
   import flash.events.TimerEvent;
   import flash.external.ExternalInterface;
   import flash.net.URLRequest;
   import flash.text.TextField;
   import flash.text.TextFieldAutoSize;
   import flash.utils.Timer;
   import flash.utils.setTimeout;
   
   [SWF(width="1050",height="665",backgroundColor="#000000",frameRate="30")]
   public class GameLoader extends Sprite
   {
      
      private static const APP_WIDTH:int = 1050;
      
      private static const APP_HEIGHT:int = 665;
      
      private static const PROMPT_DURATION:int = 3000;
      
      private var LoaderClass:Class = GameLoader_LoaderClass;
      
      private var hint2:String = "Đã tải xong, đang khởi động game, vui lòng đợi trong giây lát!";
      
      private var hint3:String = "Khởi động hoàn tất, đang kết nối server...";
      
      private const LOAD_NUM:int = 3;
      
      private var count:int;
      
      private var pass:String;
      
      private var loader:MovieClip;
      
      private var hint1:String = "Lần đầu tải sẽ mất nhiều thời gian, vui lòng đợi trong giây lát!";
      
      private var app:Object;
      
      private var gameLoader:DisplayLoader;
      
      private var profile:String;
      
      private var sdo:String;
      
      private var promptTimer:Timer;
      
      private var server:String;
      
      private var user:String;
      
      private var client:String;
      
      private var promptTF:TextField = new TextField();
      
      private var version:String = "";
      
      private var isExpand:String = "false";
      
      private var game:Object;
      
      private var tf:TextField = new TextField();
      
      public function GameLoader()
      {
         super();
         init();
         load();
         loader.x = (APP_WIDTH - loader.width) / 2;
         loader.y = (APP_HEIGHT - loader.height) / 2;
         addChild(loader);
         tf.y = 480 + (APP_HEIGHT - 570) / 2;
         tf.textColor = 16777215;
         tf.text = hint1;
         tf.width = 350;
         tf.x = APP_WIDTH / 2 - tf.textWidth / 2;
         addChild(tf);
         promptTF.x = (APP_WIDTH - 900) / 2;
         promptTF.y = 435 + (APP_HEIGHT - 570) / 2;
         promptTF.textColor = 16777215;
         promptTF.text = "";
         promptTF.width = 900;
         promptTF.autoSize = TextFieldAutoSize.CENTER;
         addChild(promptTF);
      }
      
      private function onShowPrompt(param1:TimerEvent) : void
      {
         if(Boolean(promptTF) && Boolean(game) && Boolean(game.application))
         {
            promptTF.text = game.application.getGamePrompt();
         }
      }
      
      private function byteLoaderProgress(param1:ProgressEvent) : void
      {
         loader.gotoAndStop(int(param1.bytesLoaded / param1.bytesTotal * 99));
      }
      
      private function init() : void
      {
         var param:Object;
         var i:Object = null;
         loader = new (LoaderClass as Class)();
         count = 0;
         stage.showDefaultContextMenu = false;
         param = loaderInfo.parameters;
         if(param)
         {
            for(i in param)
            {
               try
               {
                  this[i] = param[i];
               }
               catch(e:*)
               {
               }
            }
         }
         if(ExternalInterface.available)
         {
            ExternalInterface.addCallback("rightClick",rightClick);
         }
      }
      
      private function byteLoaderComplete(param1:Event) : void
      {
         loader.gotoAndStop(99);
         tf.text = hint2;
         tf.x = APP_WIDTH / 2 - tf.textWidth / 2;
      }
      
      private function gameInit(param1:Event) : void
      {
         var event:Event = param1;
         var _loc4_:int = int(count + 1);
         count = _loc4_;
         try
         {
            if(tf)
            {
               tf.text = event["data"] + "(" + count + "/" + (100 - LOAD_NUM) + ")";
               tf.x = APP_WIDTH / 2 - tf.textWidth / 2;
            }
         }
         catch(e:Error)
         {
            trace("[gameInit Err]" + e);
         }
         if(count >= 100 - LOAD_NUM)
         {
            initComplete();
            game.removeEventListener("GAME_INIT",gameInit);
         }
      }
      
      private function onHideLoader(param1:Event) : void
      {
         if(game)
         {
            game.removeEventListener("ON_CHAR_SELECT_PAGE",onHideLoader);
         }
         setTimeout(hideLoader,100);
      }
      
      private function hidePrompt() : void
      {
         promptTimer.stop();
         promptTimer.removeEventListener(TimerEvent.TIMER,onShowPrompt);
         promptTimer = null;
         if(promptTF)
         {
            removeChild(promptTF);
            promptTF = null;
         }
      }
      
      private function displayLoaderProgress(param1:ProgressEvent) : void
      {
      }
      
      private function rightClick() : void
      {
         if(Boolean(app) && app.hasOwnProperty("rightClick"))
         {
            app.rightClick();
         }
      }
      
      private function displayLoaderComplete(param1:Event) : void
      {
         gameLoader.displayLoader.contentLoaderInfo.removeEventListener(Event.COMPLETE,displayLoaderComplete);
         game = gameLoader.content;
         game.addEventListener("GAME_INIT",gameInit);
         showPrompt();
      }
      
      private function showPrompt() : void
      {
         promptTimer = new Timer(PROMPT_DURATION);
         promptTimer.addEventListener(TimerEvent.TIMER,onShowPrompt);
         promptTimer.start();
         onShowPrompt(null);
      }
      
      private function loaderProgress(param1:ProgressEvent) : void
      {
      }
      
      private function load() : void
      {
         gameLoader = new DisplayLoader();
         gameLoader.displayLoader.contentLoaderInfo.addEventListener(ProgressEvent.PROGRESS,displayLoaderProgress);
         gameLoader.displayLoader.contentLoaderInfo.addEventListener(Event.COMPLETE,displayLoaderComplete);
         gameLoader.byteLoader.addEventListener(ProgressEvent.PROGRESS,byteLoaderProgress);
         gameLoader.byteLoader.addEventListener(Event.COMPLETE,byteLoaderComplete);
         var _loc1_:String = "./6a41a5ba5c0006ab4e0c1321a2b05027?v=";
         if(client)
         {
            _loc1_ = client + "/6a41a5ba5c0006ab4e0c1321a2b05027?v=";
         }
         gameLoader.load(new URLRequest(_loc1_ + version));
         addChild(gameLoader);
      }
      
      private function initComplete() : void
      {
         var hideLater:Boolean = false;
         app = game.application;
         if(!app)
         {
            load();
            return;
         }
         if(Boolean(sdo) && Boolean(user) && app.hasOwnProperty("setTicket"))
         {
            alpha = 1;
            app.setTicket(user);
         }
         else if(Boolean(user) && Boolean(pass) && app.hasOwnProperty("setUser"))
         {
            alpha = 1;
            app.setUser(user,pass);
         }
         if(Boolean(profile) && app.hasOwnProperty("setPro"))
         {
            app.setPro(profile);
         }
         if(app.hasOwnProperty("setExpand"))
         {
            app.setExpand(isExpand);
         }
         try
         {
            hideLater = false;
            if(app.hasOwnProperty("hideLoaderLater") && Boolean(app["hideLoaderLater"]))
            {
               hideLater = true;
            }
            if(hideLater)
            {
               tf.text = hint3;
               tf.x = APP_WIDTH / 2 - tf.textWidth / 2;
               game.addEventListener("ON_CHAR_SELECT_PAGE",onHideLoader);
               setTimeout(hideLoader,15000);
            }
            else
            {
               setTimeout(hideLoader,500);
            }
         }
         catch(e:Error)
         {
            setTimeout(hideLoader,500);
         }
         hidePrompt();
      }
      
      private function loaderComplete(param1:Event) : void
      {
      }
      
      private function hideLoader() : void
      {
         if(loader)
         {
            removeChild(loader);
            loader = null;
            removeChild(tf);
         }
      }
   }
}

