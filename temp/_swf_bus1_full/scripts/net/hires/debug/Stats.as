package net.hires.debug
{
   import flash.display.BitmapData;
   import flash.display.Sprite;
   import flash.events.Event;
   import flash.events.MouseEvent;
   import flash.geom.Matrix;
   import flash.geom.Rectangle;
   import flash.system.System;
   import flash.text.StyleSheet;
   import flash.text.TextField;
   import flash.utils.getTimer;
   
   public class Stats extends Sprite
   {
      
      protected var timer:uint;
      
      protected var mem_max_graph:uint;
      
      protected var mem:Number;
      
      protected var xml:XML;
      
      protected var graph:BitmapData;
      
      protected var mem_graph:uint;
      
      protected const WIDTH:uint = 70;
      
      protected const HEIGHT:uint = 100;
      
      protected var fps:uint;
      
      protected var ms_prev:uint;
      
      protected var text:TextField;
      
      protected var rectangle:Rectangle;
      
      protected var style:StyleSheet;
      
      protected var ms:uint;
      
      protected var colors:Colors = new Colors();
      
      protected var fps_graph:uint;
      
      protected var mem_max:Number;
      
      public function Stats()
      {
         super();
         mem_max = 0;
         xml = <xml><fps>FPS:</fps><ms>MS:</ms><mem>MEM:</mem><memMax>MAX:</memMax></xml>;
         style = new StyleSheet();
         style.setStyle("xml",{
            "fontSize":"9px",
            "fontFamily":"_sans",
            "leading":"-2px"
         });
         style.setStyle("fps",{"color":hex2css(colors.fps)});
         style.setStyle("ms",{"color":hex2css(colors.ms)});
         style.setStyle("mem",{"color":hex2css(colors.mem)});
         style.setStyle("memMax",{"color":hex2css(colors.memmax)});
         text = new TextField();
         text.width = WIDTH;
         text.height = 50;
         text.styleSheet = style;
         text.condenseWhite = true;
         text.selectable = false;
         text.mouseEnabled = false;
         rectangle = new Rectangle(WIDTH - 1,0,1,HEIGHT - 50);
         addEventListener(Event.ADDED_TO_STAGE,init,false,0,true);
         addEventListener(Event.REMOVED_FROM_STAGE,destroy,false,0,true);
      }
      
      private function destroy(param1:Event) : void
      {
         graphics.clear();
         while(numChildren > 0)
         {
            removeChildAt(0);
         }
         graph.dispose();
         removeEventListener(MouseEvent.CLICK,onClick);
         removeEventListener(Event.ENTER_FRAME,update);
      }
      
      private function onClick(param1:MouseEvent) : void
      {
         if(mouseY / height > 0.5)
         {
            --stage.frameRate;
         }
         else
         {
            ++stage.frameRate;
         }
         xml.fps = "FPS: " + fps + " / " + stage.frameRate;
         text.htmlText = xml;
      }
      
      private function init(param1:Event) : void
      {
         graphics.beginFill(colors.bg);
         graphics.drawRect(0,0,WIDTH,HEIGHT);
         graphics.endFill();
         addChild(text);
         graph = new BitmapData(WIDTH,HEIGHT - 50,false,colors.bg);
         graphics.beginBitmapFill(graph,new Matrix(1,0,0,1,0,50));
         graphics.drawRect(0,50,WIDTH,HEIGHT - 50);
         addEventListener(MouseEvent.CLICK,onClick);
         addEventListener(Event.ENTER_FRAME,update);
      }
      
      private function update(param1:Event) : void
      {
         timer = getTimer();
         if(timer - 1000 > ms_prev)
         {
            ms_prev = timer;
            mem = Number((System.totalMemory * 9.54e-7).toFixed(3));
            mem_max = mem_max > mem ? mem_max : mem;
            fps_graph = Math.min(graph.height,fps / stage.frameRate * graph.height);
            mem_graph = Math.min(graph.height,Math.sqrt(Math.sqrt(mem * 5000))) - 2;
            mem_max_graph = Math.min(graph.height,Math.sqrt(Math.sqrt(mem_max * 5000))) - 2;
            graph.scroll(-1,0);
            graph.fillRect(rectangle,colors.bg);
            graph.setPixel(graph.width - 1,graph.height - fps_graph,colors.fps);
            graph.setPixel(graph.width - 1,graph.height - (timer - ms >> 1),colors.ms);
            graph.setPixel(graph.width - 1,graph.height - mem_graph,colors.mem);
            graph.setPixel(graph.width - 1,graph.height - mem_max_graph,colors.memmax);
            xml.fps = "FPS: " + fps + " / " + stage.frameRate;
            xml.mem = "MEM: " + mem;
            xml.memMax = "MAX: " + mem_max;
            fps = 0;
         }
         var _loc3_:Number = fps + 1;
         fps = _loc3_;
         xml.ms = "MS: " + (timer - ms);
         ms = timer;
         text.htmlText = xml;
      }
      
      private function hex2css(param1:int) : String
      {
         return "#" + param1.toString(16);
      }
   }
}

class Colors
{
   
   public var mem:uint = 65535;
   
   public var bg:uint = 51;
   
   public var ms:uint = 65280;
   
   public var fps:uint = 16776960;
   
   public var memmax:uint = 16711792;
   
   public function Colors()
   {
      super();
   }
}
