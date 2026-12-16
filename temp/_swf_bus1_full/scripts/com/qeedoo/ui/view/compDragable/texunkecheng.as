package com.qeedoo.ui.view.compDragable
{
   import com.adobe.crypto.MD5;
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.game.view.ViewManager;
   import com.qeedoo.ui.resource.ResManager;
   import com.qeedoo.ui.view.comp.BasicDelayButton;
   import com.qeedoo.ui.view.comp.BasicGlowButton;
   import com.qeedoo.ui.view.comp.BasicTitleCanvas;
   import com.qeedoo.ui.view.comp.DragableCanvas;
   import com.qeedoo.ui.view.comp.HButtonTab;
   import com.qeedoo.ui.view.comp.IntroText;
   import com.qeedoo.ui.view.comp.ItemSlot;
   import com.qeedoo.ui.view.comp.Property;
   import com.qeedoo.ui.view.comp.Slot;
   import com.qeedoo.ui.view.comp.texunkechengRenderer;
   import flash.accessibility.*;
   import flash.debugger.*;
   import flash.display.*;
   import flash.errors.*;
   import flash.events.*;
   import flash.external.*;
   import flash.filters.*;
   import flash.geom.*;
   import flash.media.*;
   import flash.net.*;
   import flash.printing.*;
   import flash.profiler.*;
   import flash.system.*;
   import flash.text.*;
   import flash.ui.*;
   import flash.utils.*;
   import flash.xml.*;
   import mx.binding.*;
   import mx.collections.ArrayCollection;
   import mx.containers.Canvas;
   import mx.containers.Tile;
   import mx.containers.ViewStack;
   import mx.controls.Alert;
   import mx.controls.HorizontalList;
   import mx.controls.Image;
   import mx.controls.Label;
   import mx.core.ClassFactory;
   import mx.core.Repeater;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.CloseEvent;
   import mx.events.FlexEvent;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class texunkecheng extends DragableCanvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private var _604200637awdbtn1:BasicDelayButton;
      
      mx_internal var _bindings:Array = [];
      
      private var TXKC_Weekly_Lang:Object = {
         "1":"Tích lũy hoàn thành 5 lần phụ bản bất kỳ",
         "2":"Tích lũy hoàn thành 30 lần nhiệm vụ trị an",
         "3":"Tích lũy hoàn thành 30 lần nhiệm vụ thần tu",
         "4":"Tích lũy hoàn thành 30 lần nhiệm vụ trừ ma",
         "5":"Tích lũy hoàn thành 50 lần nhiệm vụ luyện pet",
         "6":"Tích lũy nhận 1000 điểm năng nổ"
      };
      
      private var _659388225TXKCMainListDP:ArrayCollection;
      
      private var TXKC_DAILY_EXP:String = "120";
      
      private var _2129980119txkcProgress:Property;
      
      public var _texunkecheng_Label4:Array;
      
      public var _texunkecheng_Label5:Array;
      
      public var _texunkecheng_Label6:Array;
      
      public var _texunkecheng_Label7:Array;
      
      private var _859449964pageTab2:HButtonTab;
      
      private var _604200636awdbtn2:BasicDelayButton;
      
      private var TXKC_OPEN_SPECICAL_COURSE_POINT:String = "680";
      
      private var _1235462880nextslot1:ItemSlot;
      
      private var TXKC_GET_COURSE_EXP:String = "500";
      
      private var _1010580374openDd:BasicDelayButton;
      
      private var _2067054470shopBtn:BasicDelayButton;
      
      private var _1875198329TXKCWeeklyListDP:ArrayCollection;
      
      private var _8673801mainList:HorizontalList;
      
      private var TXKC_ADVAN_AWARD_MAP:Object = {
         "1":{
            "i":6734,
            "n":1
         },
         "2":{
            "i":2336,
            "n":1
         },
         "3":{
            "i":6525,
            "n":3
         },
         "4":{
            "i":5215,
            "n":1
         },
         "5":{
            "i":1335,
            "n":1
         },
         "6":{
            "i":6524,
            "n":3
         },
         "7":{
            "i":1405,
            "n":10
         },
         "8":{
            "i":6525,
            "n":1
         },
         "9":{
            "i":1142,
            "n":1
         },
         "10":{
            "i":4595,
            "n":1
         },
         "11":{
            "i":5246,
            "n":1
         },
         "12":{
            "i":6525,
            "n":1
         },
         "13":{
            "i":5246,
            "n":1
         },
         "14":{
            "i":4841,
            "n":20
         },
         "15":{
            "i":2335,
            "n":1
         },
         "16":{
            "i":5,
            "n":99
         },
         "17":{
            "i":6524,
            "n":5
         },
         "18":{
            "i":6524,
            "n":5
         },
         "19":{
            "i":1142,
            "n":1
         },
         "20":{
            "i":4595,
            "n":1
         },
         "21":{
            "i":6525,
            "n":1
         },
         "22":{
            "i":2335,
            "n":1
         },
         "23":{
            "i":6524,
            "n":10
         },
         "24":{
            "i":6733,
            "n":10
         },
         "25":{
            "i":6800,
            "n":1
         },
         "26":{
            "i":1405,
            "n":10
         },
         "27":{
            "i":2335,
            "n":1
         },
         "28":{
            "i":3837,
            "n":1
         },
         "29":{
            "i":4841,
            "n":30
         },
         "30":{
            "i":4596,
            "n":1
         },
         "31":{
            "i":6733,
            "n":10
         },
         "32":{
            "i":6516,
            "n":1
         },
         "33":{
            "i":2335,
            "n":1
         },
         "34":{
            "i":6733,
            "n":10
         },
         "35":{
            "i":3837,
            "n":1
         },
         "36":{
            "i":6733,
            "n":5
         },
         "37":{
            "i":6733,
            "n":5
         },
         "38":{
            "i":6733,
            "n":5
         },
         "39":{
            "i":6525,
            "n":3
         },
         "40":{
            "i":6733,
            "n":50
         },
         "41":{
            "i":6733,
            "n":5
         },
         "42":{
            "i":6733,
            "n":5
         },
         "43":{
            "i":6733,
            "n":5
         },
         "44":{
            "i":6733,
            "n":5
         },
         "45":{
            "i":6733,
            "n":5
         },
         "46":{
            "i":6733,
            "n":5
         },
         "47":{
            "i":6733,
            "n":5
         },
         "48":{
            "i":6733,
            "n":5
         },
         "49":{
            "i":6733,
            "n":5
         },
         "50":{
            "i":6733,
            "n":5
         },
         "51":{
            "i":6733,
            "n":5
         },
         "52":{
            "i":6733,
            "n":5
         },
         "53":{
            "i":6733,
            "n":5
         },
         "54":{
            "i":6733,
            "n":5
         },
         "55":{
            "i":6733,
            "n":5
         },
         "56":{
            "i":6733,
            "n":5
         },
         "57":{
            "i":6733,
            "n":5
         },
         "58":{
            "i":6733,
            "n":5
         },
         "59":{
            "i":6733,
            "n":5
         },
         "60":{
            "i":6733,
            "n":5
         },
         "61":{
            "i":6733,
            "n":5
         },
         "62":{
            "i":6733,
            "n":5
         },
         "63":{
            "i":6733,
            "n":5
         },
         "64":{
            "i":6733,
            "n":5
         },
         "65":{
            "i":6733,
            "n":5
         },
         "66":{
            "i":6733,
            "n":5
         },
         "67":{
            "i":6733,
            "n":5
         },
         "68":{
            "i":6733,
            "n":5
         },
         "69":{
            "i":6733,
            "n":5
         },
         "70":{
            "i":6733,
            "n":5
         }
      };
      
      private var TXKC_BUY_COURSE_EXP_GOLD:String = "300";
      
      private var _1235462881nextslot2:ItemSlot;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      private var _803559802pageTab:HButtonTab;
      
      private var _core:Core = Core.getInstance();
      
      private var _1279336615TXKCDailyListDP:ArrayCollection;
      
      private var TXKC_WEEKLY_EXP:String = "280";
      
      public var _texunkecheng_BasicDelayButton3:Array;
      
      public var _texunkecheng_BasicDelayButton5:Array;
      
      public var _texunkecheng_ViewStack1:ViewStack;
      
      public var _texunkecheng_ViewStack2:ViewStack;
      
      private var _1337235734ddOpen:Canvas;
      
      mx_internal var _watchers:Array = [];
      
      public var _texunkecheng_Image1:Image;
      
      public var _texunkecheng_Image2:Image;
      
      public var _texunkecheng_Image3:Image;
      
      public var _texunkecheng_Image4:Array;
      
      public var _texunkecheng_Image5:Image;
      
      private var TXKC_AWARD_MAP:Object = {
         "1":{
            "i":2333,
            "n":2
         },
         "2":{
            "i":5216,
            "n":1
         },
         "3":{
            "i":6733,
            "n":10
         },
         "4":{
            "i":4841,
            "n":10
         },
         "5":{
            "i":1333,
            "n":1
         },
         "6":{
            "i":6733,
            "n":10
         },
         "7":{
            "i":1405,
            "n":10
         },
         "8":{
            "i":2336,
            "n":1
         },
         "9":{
            "i":6733,
            "n":10
         },
         "10":{
            "i":6524,
            "n":1
         },
         "11":{
            "i":1365,
            "n":1
         },
         "12":{
            "i":6733,
            "n":10
         },
         "13":{
            "i":2037,
            "n":10
         },
         "14":{
            "i":6733,
            "n":35
         },
         "15":{
            "i":6524,
            "n":1
         },
         "16":{
            "i":5,
            "n":50
         },
         "17":{
            "i":2002,
            "n":2
         },
         "18":{
            "i":6733,
            "n":10
         },
         "19":{
            "i":2037,
            "n":5
         },
         "20":{
            "i":2336,
            "n":1
         },
         "21":{
            "i":6733,
            "n":10
         },
         "22":{
            "i":1315,
            "n":5
         },
         "23":{
            "i":274,
            "n":1
         },
         "24":{
            "i":2333,
            "n":1
         },
         "25":{
            "i":6733,
            "n":10
         },
         "26":{
            "i":2334,
            "n":2
         },
         "27":{
            "i":6733,
            "n":10
         },
         "28":{
            "i":2334,
            "n":1
         },
         "29":{
            "i":2002,
            "n":2
         },
         "30":{
            "i":6733,
            "n":35
         },
         "31":{
            "i":2334,
            "n":1
         },
         "32":{
            "i":5238,
            "n":1
         },
         "33":{
            "i":2334,
            "n":1
         },
         "34":{
            "i":5238,
            "n":1
         },
         "35":{
            "i":2334,
            "n":5
         },
         "36":{
            "i":274,
            "n":3
         },
         "37":{
            "i":2002,
            "n":2
         },
         "38":{
            "i":5216,
            "n":2
         },
         "39":{
            "i":329,
            "n":1
         },
         "40":{
            "i":6516,
            "n":1
         },
         "41":{
            "i":6526,
            "n":1
         },
         "42":{
            "i":6526,
            "n":1
         },
         "43":{
            "i":6526,
            "n":1
         },
         "44":{
            "i":6526,
            "n":1
         },
         "45":{
            "i":6526,
            "n":1
         },
         "46":{
            "i":6526,
            "n":1
         },
         "47":{
            "i":6526,
            "n":1
         },
         "48":{
            "i":6526,
            "n":1
         },
         "49":{
            "i":6526,
            "n":1
         },
         "50":{
            "i":6526,
            "n":1
         },
         "51":{
            "i":6526,
            "n":1
         },
         "52":{
            "i":6526,
            "n":1
         },
         "53":{
            "i":6526,
            "n":1
         },
         "54":{
            "i":6526,
            "n":1
         },
         "55":{
            "i":6526,
            "n":1
         },
         "56":{
            "i":6526,
            "n":1
         },
         "57":{
            "i":6526,
            "n":1
         },
         "58":{
            "i":6526,
            "n":1
         },
         "59":{
            "i":6526,
            "n":1
         },
         "60":{
            "i":6526,
            "n":1
         },
         "61":{
            "i":6526,
            "n":1
         },
         "62":{
            "i":6526,
            "n":1
         },
         "63":{
            "i":6526,
            "n":1
         },
         "64":{
            "i":6526,
            "n":1
         },
         "65":{
            "i":6526,
            "n":1
         },
         "66":{
            "i":6526,
            "n":1
         },
         "67":{
            "i":6526,
            "n":1
         },
         "68":{
            "i":6526,
            "n":1
         },
         "69":{
            "i":6526,
            "n":1
         },
         "70":{
            "i":6526,
            "n":1
         }
      };
      
      private var _113145rpw:Repeater;
      
      private var TXKC_DAILY_SP_EXP:String = "150";
      
      public var _texunkecheng_BasicTitleCanvas1:BasicTitleCanvas;
      
      private var _769790454txkcProgressText:Label;
      
      public var _texunkecheng_Tile1:Tile;
      
      public var _texunkecheng_Tile2:Tile;
      
      private var _2090394679LevLable:Label;
      
      private var _697734307remainDaysLable:Label;
      
      private var _582333572introtxt:IntroText;
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var TXKC_Daily_Lang:Object = {
         "37":"Hoàn thành 3 lần sổ tay ma thú",
         "40":"Hoàn thành 1 lần Ước nguyện",
         "27":"Hoàn thành 1 lần thu hoạch trang viên",
         "7":"Hoàn thành 1 lần nhiệm vụ hái thuốc",
         "6":"Hoàn thành 1 lần nhiệm vụ câu cá",
         "8":"Hoàn thành 1 lần nhiệm vụ trồng tr",
         "4":"Hoàn thành 3 lần nhiệm vụ thần tu",
         "2":"Hoàn thành 3 lần nhiệm vụ treo thưởng",
         "1":"Hoàn thành 3 lần nhiệm vụ gia tộc",
         "26":"Tham gia1 lần đấu pet"
      };
      
      private var _113126rpd:Repeater;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":DragableCanvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":839,
               "height":585,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":BasicTitleCanvas,
                  "id":"_texunkecheng_BasicTitleCanvas1"
               }),new UIComponentDescriptor({
                  "type":Canvas,
                  "propertiesFactory":function():Object
                  {
                     return {
                        "styleName":"CanvasBorder",
                        "mouseEnabled":false,
                        "height":553,
                        "width":836,
                        "x":1,
                        "y":32,
                        "childDescriptors":[new UIComponentDescriptor({
                           "type":Image,
                           "id":"_texunkecheng_Image1",
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "percentWidth":100,
                                 "percentHeight":100,
                                 "x":0,
                                 "y":0
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":IntroText,
                           "id":"introtxt",
                           "stylesFactory":function():void
                           {
                              this.left = "15";
                              this.top = "16";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "mouseEnabled":false,
                                 "width":588,
                                 "height":119
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Label,
                           "id":"LevLable",
                           "stylesFactory":function():void
                           {
                              this.top = "147";
                              this.left = "15";
                              this.color = 16777215;
                              this.fontWeight = "bold";
                              this.fontSize = 14;
                           },
                           "propertiesFactory":function():Object
                           {
                              return {"text":"Lv 20"};
                           }
                        }),new UIComponentDescriptor({
                           "type":Label,
                           "id":"remainDaysLable",
                           "stylesFactory":function():void
                           {
                              this.top = "170";
                              this.left = "15";
                              this.color = 16777215;
                              this.fontWeight = "bold";
                              this.fontSize = 14;
                           },
                           "propertiesFactory":function():Object
                           {
                              return {"text":"Số ngày còn lại:"};
                           }
                        }),new UIComponentDescriptor({
                           "type":Property,
                           "id":"txkcProgress",
                           "stylesFactory":function():void
                           {
                              this.left = "100";
                              this.top = "151";
                              this.right = "365";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "height":13,
                                 "styleName":"ProgressExp",
                                 "color":16777215,
                                 "m":500,
                                 "v":0
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Label,
                           "id":"txkcProgressText",
                           "stylesFactory":function():void
                           {
                              this.top = "146";
                              this.left = "245";
                              this.color = 16777215;
                              this.fontWeight = "bold";
                              this.fontSize = 14;
                           },
                           "propertiesFactory":function():Object
                           {
                              return {"text":"na/na"};
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"_texunkecheng_Image2",
                           "stylesFactory":function():void
                           {
                              this.right = "37";
                              this.top = "16";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "width":167,
                                 "height":183
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":BasicGlowButton,
                           "id":"buyAdvCourseOrEXP",
                           "events":{"click":"__buyAdvCourseOrEXP_click"},
                           "stylesFactory":function():void
                           {
                              this.top = "143";
                              this.right = "233";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"BtnStdRed",
                                 "width":110,
                                 "height":32
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":HButtonTab,
                           "id":"pageTab",
                           "stylesFactory":function():void
                           {
                              this.left = "28";
                              this.top = "203";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "selectedIndex":0,
                                 "tabWidth":150,
                                 "tabHeight":26,
                                 "width":473,
                                 "height":27
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Canvas,
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"CanvasBorder",
                                 "mouseEnabled":false,
                                 "horizontalScrollPolicy":"off",
                                 "verticalScrollPolicy":"off",
                                 "width":806,
                                 "height":315,
                                 "y":228,
                                 "x":15,
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":ViewStack,
                                    "id":"_texunkecheng_ViewStack1",
                                    "stylesFactory":function():void
                                    {
                                       this.left = "0";
                                       this.top = "0";
                                       this.right = "0";
                                       this.bottom = "0";
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "creationPolicy":"all",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Canvas,
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "y":0,
                                                   "percentWidth":100,
                                                   "percentHeight":100,
                                                   "x":0,
                                                   "horizontalScrollPolicy":"off",
                                                   "verticalScrollPolicy":"off",
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":Image,
                                                      "id":"_texunkecheng_Image3",
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "y":0,
                                                            "percentWidth":100,
                                                            "percentHeight":100,
                                                            "x":0
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":HorizontalList,
                                                      "id":"mainList",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.backgroundAlpha = 0;
                                                         this.top = "66";
                                                         this.left = "107";
                                                         this.borderStyle = "none";
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "selectable":false,
                                                            "width":560,
                                                            "height":180,
                                                            "itemRenderer":_texunkecheng_ClassFactory1_c()
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":BasicDelayButton,
                                                      "id":"awdbtn1",
                                                      "events":{"click":"__awdbtn1_click"},
                                                      "stylesFactory":function():void
                                                      {
                                                         this.bottom = "10";
                                                         this.left = "187";
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "clickDelay":2000,
                                                            "styleName":"BtnNormalBlue",
                                                            "width":140,
                                                            "height":30
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":BasicDelayButton,
                                                      "id":"awdbtn2",
                                                      "events":{"click":"__awdbtn2_click"},
                                                      "stylesFactory":function():void
                                                      {
                                                         this.left = "10";
                                                         this.bottom = "10";
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "clickDelay":2000,
                                                            "styleName":"BtnNormalBlue",
                                                            "width":160,
                                                            "height":30
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":ItemSlot,
                                                      "id":"nextslot2",
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":717,
                                                            "y":89,
                                                            "width":32,
                                                            "height":32,
                                                            "acceptable":false,
                                                            "type":29,
                                                            "movable":false,
                                                            "showStackNum":true
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":ItemSlot,
                                                      "id":"nextslot1",
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":717,
                                                            "y":192,
                                                            "width":32,
                                                            "height":32,
                                                            "acceptable":false,
                                                            "type":29,
                                                            "movable":false,
                                                            "showStackNum":true
                                                         };
                                                      }
                                                   })]
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Canvas,
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "y":0,
                                                   "percentWidth":100,
                                                   "percentHeight":100,
                                                   "x":0,
                                                   "horizontalScrollPolicy":"off",
                                                   "verticalScrollPolicy":"off",
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":HButtonTab,
                                                      "id":"pageTab2",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.left = "23";
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "selectedIndex":0,
                                                            "tabWidth":120,
                                                            "tabHeight":26,
                                                            "width":300,
                                                            "height":27,
                                                            "y":5
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Canvas,
                                                      "stylesFactory":function():void
                                                      {
                                                         this.left = "10";
                                                         this.top = "32";
                                                         this.right = "10";
                                                         this.bottom = "10";
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "styleName":"CanvasBorder",
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":ViewStack,
                                                               "id":"_texunkecheng_ViewStack2",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.left = "5";
                                                                  this.top = "5";
                                                                  this.right = "5";
                                                                  this.bottom = "5";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "percentWidth":100,
                                                                     "percentHeight":100,
                                                                     "creationPolicy":"all",
                                                                     "childDescriptors":[new UIComponentDescriptor({
                                                                        "type":Canvas,
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "0";
                                                                           this.top = "0";
                                                                           this.right = "0";
                                                                           this.bottom = "0";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "horizontalScrollPolicy":"off",
                                                                              "verticalScrollPolicy":"off",
                                                                              "childDescriptors":[new UIComponentDescriptor({
                                                                                 "type":Tile,
                                                                                 "id":"_texunkecheng_Tile1",
                                                                                 "propertiesFactory":function():Object
                                                                                 {
                                                                                    return {
                                                                                       "y":0,
                                                                                       "percentWidth":100,
                                                                                       "percentHeight":100,
                                                                                       "x":0,
                                                                                       "childDescriptors":[new UIComponentDescriptor({
                                                                                          "type":Repeater,
                                                                                          "id":"rpd",
                                                                                          "propertiesFactory":function():Object
                                                                                          {
                                                                                             return {"childDescriptors":[new UIComponentDescriptor({
                                                                                                "type":Canvas,
                                                                                                "stylesFactory":function():void
                                                                                                {
                                                                                                   this.left = "10";
                                                                                                   this.top = "10";
                                                                                                },
                                                                                                "propertiesFactory":function():Object
                                                                                                {
                                                                                                   return {
                                                                                                      "styleName":"CanvasBorder",
                                                                                                      "mouseEnabled":false,
                                                                                                      "height":94,
                                                                                                      "width":365,
                                                                                                      "horizontalScrollPolicy":"off",
                                                                                                      "verticalScrollPolicy":"off",
                                                                                                      "childDescriptors":[new UIComponentDescriptor({
                                                                                                         "type":Image,
                                                                                                         "id":"_texunkecheng_Image4",
                                                                                                         "propertiesFactory":function():Object
                                                                                                         {
                                                                                                            return {
                                                                                                               "x":0,
                                                                                                               "y":0
                                                                                                            };
                                                                                                         }
                                                                                                      }),new UIComponentDescriptor({
                                                                                                         "type":Label,
                                                                                                         "id":"_texunkecheng_Label4",
                                                                                                         "stylesFactory":function():void
                                                                                                         {
                                                                                                            this.color = 16777215;
                                                                                                            this.fontWeight = "bold";
                                                                                                            this.fontSize = 16;
                                                                                                         },
                                                                                                         "propertiesFactory":function():Object
                                                                                                         {
                                                                                                            return {
                                                                                                               "x":10,
                                                                                                               "y":22
                                                                                                            };
                                                                                                         }
                                                                                                      }),new UIComponentDescriptor({
                                                                                                         "type":Label,
                                                                                                         "id":"_texunkecheng_Label5",
                                                                                                         "stylesFactory":function():void
                                                                                                         {
                                                                                                            this.color = 16777215;
                                                                                                            this.fontWeight = "bold";
                                                                                                         },
                                                                                                         "propertiesFactory":function():Object
                                                                                                         {
                                                                                                            return {
                                                                                                               "x":10,
                                                                                                               "y":54
                                                                                                            };
                                                                                                         }
                                                                                                      }),new UIComponentDescriptor({
                                                                                                         "type":BasicDelayButton,
                                                                                                         "id":"_texunkecheng_BasicDelayButton3",
                                                                                                         "events":{"click":"___texunkecheng_BasicDelayButton3_click"},
                                                                                                         "stylesFactory":function():void
                                                                                                         {
                                                                                                            this.right = "10";
                                                                                                         },
                                                                                                         "propertiesFactory":function():Object
                                                                                                         {
                                                                                                            return {
                                                                                                               "styleName":"BtnNormalBlue",
                                                                                                               "width":73.2,
                                                                                                               "height":25,
                                                                                                               "y":26,
                                                                                                               "clickDelay":2000
                                                                                                            };
                                                                                                         }
                                                                                                      })]
                                                                                                   };
                                                                                                }
                                                                                             })]};
                                                                                          }
                                                                                       })]
                                                                                    };
                                                                                 }
                                                                              }),new UIComponentDescriptor({
                                                                                 "type":Canvas,
                                                                                 "id":"ddOpen",
                                                                                 "propertiesFactory":function():Object
                                                                                 {
                                                                                    return {
                                                                                       "y":0,
                                                                                       "percentWidth":100,
                                                                                       "percentHeight":100,
                                                                                       "x":0,
                                                                                       "horizontalScrollPolicy":"off",
                                                                                       "verticalScrollPolicy":"off",
                                                                                       "visible":true,
                                                                                       "childDescriptors":[new UIComponentDescriptor({
                                                                                          "type":Image,
                                                                                          "id":"_texunkecheng_Image5",
                                                                                          "propertiesFactory":function():Object
                                                                                          {
                                                                                             return {
                                                                                                "percentWidth":100,
                                                                                                "percentHeight":100,
                                                                                                "x":0,
                                                                                                "y":0
                                                                                             };
                                                                                          }
                                                                                       }),new UIComponentDescriptor({
                                                                                          "type":BasicDelayButton,
                                                                                          "id":"openDd",
                                                                                          "events":{"click":"__openDd_click"},
                                                                                          "stylesFactory":function():void
                                                                                          {
                                                                                             this.horizontalCenter = "0";
                                                                                             this.verticalCenter = "0";
                                                                                          },
                                                                                          "propertiesFactory":function():Object
                                                                                          {
                                                                                             return {
                                                                                                "clickDelay":2000,
                                                                                                "styleName":"BtnNormalBlue",
                                                                                                "width":180,
                                                                                                "height":28
                                                                                             };
                                                                                          }
                                                                                       })]
                                                                                    };
                                                                                 }
                                                                              })]
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Tile,
                                                                        "id":"_texunkecheng_Tile2",
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":0,
                                                                              "percentWidth":100,
                                                                              "percentHeight":100,
                                                                              "x":0,
                                                                              "childDescriptors":[new UIComponentDescriptor({
                                                                                 "type":Repeater,
                                                                                 "id":"rpw",
                                                                                 "propertiesFactory":function():Object
                                                                                 {
                                                                                    return {"childDescriptors":[new UIComponentDescriptor({
                                                                                       "type":Canvas,
                                                                                       "stylesFactory":function():void
                                                                                       {
                                                                                          this.left = "10";
                                                                                          this.top = "10";
                                                                                       },
                                                                                       "propertiesFactory":function():Object
                                                                                       {
                                                                                          return {
                                                                                             "styleName":"CanvasBorder",
                                                                                             "mouseEnabled":false,
                                                                                             "height":94,
                                                                                             "width":360,
                                                                                             "childDescriptors":[new UIComponentDescriptor({
                                                                                                "type":Label,
                                                                                                "id":"_texunkecheng_Label6",
                                                                                                "stylesFactory":function():void
                                                                                                {
                                                                                                   this.color = 16777215;
                                                                                                   this.fontWeight = "bold";
                                                                                                   this.fontSize = 16;
                                                                                                },
                                                                                                "propertiesFactory":function():Object
                                                                                                {
                                                                                                   return {
                                                                                                      "x":10,
                                                                                                      "y":22
                                                                                                   };
                                                                                                }
                                                                                             }),new UIComponentDescriptor({
                                                                                                "type":Label,
                                                                                                "id":"_texunkecheng_Label7",
                                                                                                "stylesFactory":function():void
                                                                                                {
                                                                                                   this.color = 16777215;
                                                                                                   this.fontWeight = "bold";
                                                                                                },
                                                                                                "propertiesFactory":function():Object
                                                                                                {
                                                                                                   return {
                                                                                                      "x":10,
                                                                                                      "y":54
                                                                                                   };
                                                                                                }
                                                                                             }),new UIComponentDescriptor({
                                                                                                "type":BasicDelayButton,
                                                                                                "id":"_texunkecheng_BasicDelayButton5",
                                                                                                "events":{"click":"___texunkecheng_BasicDelayButton5_click"},
                                                                                                "stylesFactory":function():void
                                                                                                {
                                                                                                   this.right = "10";
                                                                                                },
                                                                                                "propertiesFactory":function():Object
                                                                                                {
                                                                                                   return {
                                                                                                      "styleName":"BtnNormalBlue",
                                                                                                      "width":73.2,
                                                                                                      "height":25,
                                                                                                      "y":26,
                                                                                                      "clickDelay":2000
                                                                                                   };
                                                                                                }
                                                                                             })]
                                                                                          };
                                                                                       }
                                                                                    })]};
                                                                                 }
                                                                              })]
                                                                           };
                                                                        }
                                                                     })]
                                                                  };
                                                               }
                                                            })]
                                                         };
                                                      }
                                                   })]
                                                };
                                             }
                                          })]
                                       };
                                    }
                                 })]
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":BasicDelayButton,
                           "id":"shopBtn",
                           "events":{"click":"__shopBtn_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "clickDelay":3000,
                                 "styleName":"BtnStdRed",
                                 "width":110,
                                 "height":32,
                                 "x":493,
                                 "y":185
                              };
                           }
                        })]
                     };
                  }
               })]
            };
         }
      });
      
      private var _547663022buyAdvCourseOrEXP:BasicGlowButton;
      
      public function texunkecheng()
      {
         super();
         mx_internal::_document = this;
         this.width = 839;
         this.height = 585;
         this.styleName = "StandardContent";
         this.horizontalScrollPolicy = "off";
         this.verticalScrollPolicy = "off";
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         texunkecheng._watcherSetupUtil = param1;
      }
      
      public function set introtxt(param1:IntroText) : void
      {
         var _loc2_:Object = this._582333572introtxt;
         if(_loc2_ !== param1)
         {
            this._582333572introtxt = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"introtxt",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get TXKCDailyListDP() : ArrayCollection
      {
         return this._1279336615TXKCDailyListDP;
      }
      
      public function set pageTab(param1:HButtonTab) : void
      {
         var _loc2_:Object = this._803559802pageTab;
         if(_loc2_ !== param1)
         {
            this._803559802pageTab = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageTab",_loc2_,param1));
         }
      }
      
      public function showPanel() : void
      {
         initView();
         visible = true;
      }
      
      [Bindable(event="propertyChange")]
      public function get rpw() : Repeater
      {
         return this._113145rpw;
      }
      
      public function set shopBtn(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = this._2067054470shopBtn;
         if(_loc2_ !== param1)
         {
            this._2067054470shopBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"shopBtn",_loc2_,param1));
         }
      }
      
      public function set TXKCWeeklyListDP(param1:ArrayCollection) : void
      {
         var _loc2_:Object = this._1875198329TXKCWeeklyListDP;
         if(_loc2_ !== param1)
         {
            this._1875198329TXKCWeeklyListDP = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"TXKCWeeklyListDP",_loc2_,param1));
         }
      }
      
      public function setGoldLock(param1:Boolean) : void
      {
         var _loc2_:BagPanel = BagPanel(_core.view.getUI(ViewManager.PANEL_BAG));
         var _loc3_:Boolean = _loc2_.goldLockFlag;
         if(_loc3_ != param1 && Boolean(_loc2_))
         {
            _loc2_.goldLockFlag = param1;
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get txkcProgress() : Property
      {
         return this._2129980119txkcProgress;
      }
      
      private function openDailyQuest() : void
      {
         _core.remote.call("takeTXKCDailyQuest",null);
      }
      
      private function openTXKCShop() : void
      {
         _core.remote.call("openTXKCShop",null);
      }
      
      [Bindable(event="propertyChange")]
      public function get awdbtn1() : BasicDelayButton
      {
         return this._604200637awdbtn1;
      }
      
      private function _texunkecheng_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = Language.TXKC_PANEL[0];
         _loc1_ = ResManager.getIconUrl(4130220003338);
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT2];
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT2];
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT2];
         _loc1_ = ResManager.getIconUrl(4130220003333);
         _loc1_ = Language.TXKC_PANEL[2];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.TXKC_PANEL[4];
         _loc1_ = pageTab.selectedIndex;
         _loc1_ = ResManager.getIconUrl(4130220003334);
         _loc1_ = TXKCMainListDP;
         _loc1_ = Language.TXKC_PANEL[12];
         _loc1_ = Language.TXKC_PANEL[13];
         _loc1_ = Slot.SLOT_EQUFUNC_ITEM;
         _loc1_ = Slot.SLOT_EQUFUNC_ITEM;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.TXKC_PANEL[5];
         _loc1_ = pageTab2.selectedIndex;
         _loc1_ = TXKCDailyListDP;
         _loc1_ = ResManager.getIconUrl(4130220003336);
         _loc1_ = rpd.currentItem.sp;
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT2];
         _loc1_ = rpd.currentItem.t;
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT2];
         _loc1_ = rpd.currentItem.et;
         _loc1_ = rpd.currentItem.id;
         _loc1_ = rpd.currentItem.bnab;
         _loc1_ = Language.SYSTEMSHOPPANEL_U[18];
         _loc1_ = ResManager.getIconUrl(4130220003339);
         _loc1_ = Language.TXKC_PANEL[19];
         _loc1_ = TXKCWeeklyListDP;
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT2];
         _loc1_ = rpw.currentItem.t;
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT2];
         _loc1_ = rpw.currentItem.et;
         _loc1_ = rpw.currentItem.id;
         _loc1_ = rpw.currentItem.bnab;
         _loc1_ = Language.SYSTEMSHOPPANEL_U[18];
         _loc1_ = Language.TXKC_PANEL[3];
      }
      
      public function set remainDaysLable(param1:Label) : void
      {
         var _loc2_:Object = this._697734307remainDaysLable;
         if(_loc2_ !== param1)
         {
            this._697734307remainDaysLable = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"remainDaysLable",_loc2_,param1));
         }
      }
      
      private function _texunkecheng_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.TXKC_PANEL[0];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _texunkecheng_BasicTitleCanvas1.text = param1;
         },"_texunkecheng_BasicTitleCanvas1.text");
         result[0] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(4130220003338);
         },function(param1:Object):void
         {
            _texunkecheng_Image1.source = param1;
         },"_texunkecheng_Image1.source");
         result[1] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT2];
         },function(param1:Array):void
         {
            LevLable.filters = param1;
         },"LevLable.filters");
         result[2] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT2];
         },function(param1:Array):void
         {
            remainDaysLable.filters = param1;
         },"remainDaysLable.filters");
         result[3] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT2];
         },function(param1:Array):void
         {
            txkcProgressText.filters = param1;
         },"txkcProgressText.filters");
         result[4] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(4130220003333);
         },function(param1:Object):void
         {
            _texunkecheng_Image2.source = param1;
         },"_texunkecheng_Image2.source");
         result[5] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.TXKC_PANEL[2];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            buyAdvCourseOrEXP.label = param1;
         },"buyAdvCourseOrEXP.label");
         result[6] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            pageTab.filters = param1;
         },"pageTab.filters");
         result[7] = binding;
         binding = new Binding(this,function():Array
         {
            return Language.TXKC_PANEL[4];
         },function(param1:Array):void
         {
            pageTab.dataArray = param1;
         },"pageTab.dataArray");
         result[8] = binding;
         binding = new Binding(this,function():int
         {
            return pageTab.selectedIndex;
         },function(param1:int):void
         {
            _texunkecheng_ViewStack1.selectedIndex = param1;
         },"_texunkecheng_ViewStack1.selectedIndex");
         result[9] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(4130220003334);
         },function(param1:Object):void
         {
            _texunkecheng_Image3.source = param1;
         },"_texunkecheng_Image3.source");
         result[10] = binding;
         binding = new Binding(this,function():Object
         {
            return TXKCMainListDP;
         },function(param1:Object):void
         {
            mainList.dataProvider = param1;
         },"mainList.dataProvider");
         result[11] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.TXKC_PANEL[12];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            awdbtn1.label = param1;
         },"awdbtn1.label");
         result[12] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.TXKC_PANEL[13];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            awdbtn2.label = param1;
         },"awdbtn2.label");
         result[13] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_EQUFUNC_ITEM;
         },function(param1:int):void
         {
            nextslot2.slotType = param1;
         },"nextslot2.slotType");
         result[14] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_EQUFUNC_ITEM;
         },function(param1:int):void
         {
            nextslot1.slotType = param1;
         },"nextslot1.slotType");
         result[15] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            pageTab2.filters = param1;
         },"pageTab2.filters");
         result[16] = binding;
         binding = new Binding(this,function():Array
         {
            return Language.TXKC_PANEL[5];
         },function(param1:Array):void
         {
            pageTab2.dataArray = param1;
         },"pageTab2.dataArray");
         result[17] = binding;
         binding = new Binding(this,function():int
         {
            return pageTab2.selectedIndex;
         },function(param1:int):void
         {
            _texunkecheng_ViewStack2.selectedIndex = param1;
         },"_texunkecheng_ViewStack2.selectedIndex");
         result[18] = binding;
         binding = new Binding(this,function():Object
         {
            return TXKCDailyListDP;
         },function(param1:Object):void
         {
            rpd.dataProvider = param1;
         },"rpd.dataProvider");
         result[19] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):Object
         {
            return ResManager.getIconUrl(4130220003336);
         },function(param1:Object, param2:Array):void
         {
            _texunkecheng_Image4[param2[0]].source = param1;
         },"_texunkecheng_Image4.source");
         result[20] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):Boolean
         {
            return rpd.mx_internal::getItemAt(param2[0]).sp;
         },function(param1:Boolean, param2:Array):void
         {
            _texunkecheng_Image4[param2[0]].visible = param1;
         },"_texunkecheng_Image4.visible");
         result[21] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT2];
         },function(param1:Array, param2:Array):void
         {
            _texunkecheng_Label4[param2[0]].filters = param1;
         },"_texunkecheng_Label4.filters");
         result[22] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):String
         {
            var _loc3_:* = rpd.mx_internal::getItemAt(param2[0]).t;
            return _loc3_ == undefined ? null : String(_loc3_);
         },function(param1:String, param2:Array):void
         {
            _texunkecheng_Label4[param2[0]].text = param1;
         },"_texunkecheng_Label4.text");
         result[23] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT2];
         },function(param1:Array, param2:Array):void
         {
            _texunkecheng_Label5[param2[0]].filters = param1;
         },"_texunkecheng_Label5.filters");
         result[24] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):String
         {
            var _loc3_:* = rpd.mx_internal::getItemAt(param2[0]).et;
            return _loc3_ == undefined ? null : String(_loc3_);
         },function(param1:String, param2:Array):void
         {
            _texunkecheng_Label5[param2[0]].text = param1;
         },"_texunkecheng_Label5.text");
         result[25] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):Object
         {
            return rpd.mx_internal::getItemAt(param2[0]).id;
         },function(param1:Object, param2:Array):void
         {
            _texunkecheng_BasicDelayButton3[param2[0]].data = param1;
         },"_texunkecheng_BasicDelayButton3.data");
         result[26] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):Boolean
         {
            return rpd.mx_internal::getItemAt(param2[0]).bnab;
         },function(param1:Boolean, param2:Array):void
         {
            _texunkecheng_BasicDelayButton3[param2[0]].enabled = param1;
         },"_texunkecheng_BasicDelayButton3.enabled");
         result[27] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):String
         {
            var _loc3_:* = Language.SYSTEMSHOPPANEL_U[18];
            return _loc3_ == undefined ? null : String(_loc3_);
         },function(param1:String, param2:Array):void
         {
            _texunkecheng_BasicDelayButton3[param2[0]].label = param1;
         },"_texunkecheng_BasicDelayButton3.label");
         result[28] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(4130220003339);
         },function(param1:Object):void
         {
            _texunkecheng_Image5.source = param1;
         },"_texunkecheng_Image5.source");
         result[29] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.TXKC_PANEL[19];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            openDd.label = param1;
         },"openDd.label");
         result[30] = binding;
         binding = new Binding(this,function():Object
         {
            return TXKCWeeklyListDP;
         },function(param1:Object):void
         {
            rpw.dataProvider = param1;
         },"rpw.dataProvider");
         result[31] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT2];
         },function(param1:Array, param2:Array):void
         {
            _texunkecheng_Label6[param2[0]].filters = param1;
         },"_texunkecheng_Label6.filters");
         result[32] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):String
         {
            var _loc3_:* = rpw.mx_internal::getItemAt(param2[0]).t;
            return _loc3_ == undefined ? null : String(_loc3_);
         },function(param1:String, param2:Array):void
         {
            _texunkecheng_Label6[param2[0]].text = param1;
         },"_texunkecheng_Label6.text");
         result[33] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT2];
         },function(param1:Array, param2:Array):void
         {
            _texunkecheng_Label7[param2[0]].filters = param1;
         },"_texunkecheng_Label7.filters");
         result[34] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):String
         {
            var _loc3_:* = rpw.mx_internal::getItemAt(param2[0]).et;
            return _loc3_ == undefined ? null : String(_loc3_);
         },function(param1:String, param2:Array):void
         {
            _texunkecheng_Label7[param2[0]].text = param1;
         },"_texunkecheng_Label7.text");
         result[35] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):Object
         {
            return rpw.mx_internal::getItemAt(param2[0]).id;
         },function(param1:Object, param2:Array):void
         {
            _texunkecheng_BasicDelayButton5[param2[0]].data = param1;
         },"_texunkecheng_BasicDelayButton5.data");
         result[36] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):Boolean
         {
            return rpw.mx_internal::getItemAt(param2[0]).bnab;
         },function(param1:Boolean, param2:Array):void
         {
            _texunkecheng_BasicDelayButton5[param2[0]].enabled = param1;
         },"_texunkecheng_BasicDelayButton5.enabled");
         result[37] = binding;
         binding = new RepeatableBinding(this,function(param1:Array, param2:Array):String
         {
            var _loc3_:* = Language.SYSTEMSHOPPANEL_U[18];
            return _loc3_ == undefined ? null : String(_loc3_);
         },function(param1:String, param2:Array):void
         {
            _texunkecheng_BasicDelayButton5[param2[0]].label = param1;
         },"_texunkecheng_BasicDelayButton5.label");
         result[38] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.TXKC_PANEL[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            shopBtn.label = param1;
         },"shopBtn.label");
         result[39] = binding;
         return result;
      }
      
      [Bindable(event="propertyChange")]
      public function get buyAdvCourseOrEXP() : BasicGlowButton
      {
         return this._547663022buyAdvCourseOrEXP;
      }
      
      public function __openDd_click(param1:MouseEvent) : void
      {
         openDailyQuest();
      }
      
      public function set TXKCDailyListDP(param1:ArrayCollection) : void
      {
         var _loc2_:Object = this._1279336615TXKCDailyListDP;
         if(_loc2_ !== param1)
         {
            this._1279336615TXKCDailyListDP = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"TXKCDailyListDP",_loc2_,param1));
         }
      }
      
      private function doUnlockMoneyGold(param1:Boolean) : void
      {
         if(param1)
         {
            setGoldLock(false);
         }
      }
      
      public function set txkcProgress(param1:Property) : void
      {
         var _loc2_:Object = this._2129980119txkcProgress;
         if(_loc2_ !== param1)
         {
            this._2129980119txkcProgress = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"txkcProgress",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get awdbtn2() : BasicDelayButton
      {
         return this._604200636awdbtn2;
      }
      
      [Bindable(event="propertyChange")]
      public function get openDd() : BasicDelayButton
      {
         return this._1010580374openDd;
      }
      
      [Bindable(event="propertyChange")]
      public function get pageTab2() : HButtonTab
      {
         return this._859449964pageTab2;
      }
      
      public function ___texunkecheng_BasicDelayButton5_click(param1:MouseEvent) : void
      {
         WDAwardhandler(param1);
      }
      
      public function __buyAdvCourseOrEXP_click(param1:MouseEvent) : void
      {
         buyAdvCourseOrEXPHandler();
      }
      
      public function onTXKCData(param1:*) : void
      {
         var _loc2_:* = undefined;
         var _loc3_:* = undefined;
         var _loc4_:* = undefined;
         var _loc5_:int = 0;
         var _loc6_:* = undefined;
         var _loc7_:* = undefined;
         var _loc8_:* = undefined;
         var _loc9_:* = undefined;
         var _loc10_:Object = null;
         var _loc11_:Object = null;
         var _loc12_:* = undefined;
         var _loc13_:* = undefined;
         var _loc14_:* = undefined;
         var _loc15_:* = undefined;
         if(Boolean(param1.start) && Boolean(param1.end))
         {
            introtxt.text = Language.TXKC_PANEL[7].replace("{start}",param1.start).replace("{end}",param1.end);
         }
         if(param1.days)
         {
            remainDaysLable.text = Language.TXKC_PANEL[6].replace("{days}",param1.days);
         }
         if(param1.flag)
         {
            _loc2_ = param1.flag;
            if(_loc2_.hasOwnProperty("lev"))
            {
               LevLable.text = Language.TXKC_PANEL[8].replace("{level}",_loc2_.lev);
            }
            if(Boolean(_loc2_.hasOwnProperty("exp")) && Boolean(_loc2_.exp >= 0) && _loc2_.exp < 500)
            {
               txkcProgress.v = int(_loc2_.exp);
               txkcProgressText.text = Language.TXKC_PANEL[9].replace("{v}",int(_loc2_.exp));
            }
            if(Boolean(_loc2_.hasOwnProperty("p")) && _loc2_.p == 0)
            {
               buyAdvCourseOrEXP.label = Language.TXKC_PANEL[10];
            }
            if(Boolean(_loc2_.hasOwnProperty("p")) && _loc2_.p == 1)
            {
               buyAdvCourseOrEXP.label = Language.TXKC_PANEL[11];
            }
            if(Boolean(_loc2_.hasOwnProperty("awd1") && _loc2_.hasOwnProperty("awd2") && _loc2_.hasOwnProperty("lev") && _loc2_.awd1 >= 0) && Boolean(_loc2_.awd2 >= 0) && _loc2_.lev >= 0)
            {
               _loc3_ = new ArrayCollection();
               _loc4_ = 1;
               while(_loc4_ <= 70)
               {
                  _loc6_ = new Object();
                  _loc6_.a1 = TXKC_AWARD_MAP[_loc4_];
                  _loc6_.a2 = TXKC_ADVAN_AWARD_MAP[_loc4_];
                  _loc6_.p = _loc2_.p;
                  if(_loc4_ <= _loc2_.awd1)
                  {
                     _loc6_.awd1 = true;
                  }
                  else
                  {
                     _loc6_.awd1 = false;
                  }
                  if(_loc4_ <= _loc2_.awd2)
                  {
                     _loc6_.awd2 = true;
                  }
                  else
                  {
                     _loc6_.awd2 = false;
                  }
                  _loc6_.lev = _loc4_;
                  _loc3_.addItem(_loc6_);
                  _loc4_++;
               }
               TXKCMainListDP = _loc3_;
               _loc5_ = -1;
               if(_loc2_.lev == 0)
               {
                  _loc5_ = 0;
               }
               else if(_loc2_.lev <= 70)
               {
                  _loc5_ = _loc2_.lev - 1;
               }
               if(_loc5_ >= 0)
               {
                  mainList.scrollToIndex(_loc5_);
               }
            }
            if(Boolean(_loc2_.hasOwnProperty("awd1")) && Boolean(_loc2_.hasOwnProperty("lev")) && _loc2_.lev > _loc2_.awd1)
            {
               awdbtn1.enabled = true;
            }
            else
            {
               awdbtn1.enabled = false;
            }
            if(Boolean(_loc2_.hasOwnProperty("awd2")) && Boolean(_loc2_.hasOwnProperty("lev")) && _loc2_.lev > _loc2_.awd2)
            {
               awdbtn2.enabled = true;
            }
            else
            {
               awdbtn2.enabled = false;
            }
            if(_loc2_.hasOwnProperty("lev"))
            {
               _loc7_ = (Math.floor(_loc2_.lev / 5) + 1) * 5;
               if(_loc7_ <= 0 || _loc7_ > 70)
               {
                  nextslot2.slotData = null;
                  nextslot2.giid = -1;
                  nextslot2.stackNum = 1;
                  nextslot1.slotData = null;
                  nextslot1.giid = -1;
                  nextslot1.stackNum = 1;
               }
               else
               {
                  _loc8_ = TXKC_AWARD_MAP[_loc7_].i;
                  _loc9_ = TXKC_ADVAN_AWARD_MAP[_loc7_].i;
                  _loc10_ = GameData.d[GamePredef.TBL_ITEM_TEMPLATE][_loc8_];
                  _loc11_ = GameData.d[GamePredef.TBL_ITEM_TEMPLATE][_loc9_];
                  nextslot2.slotData = _loc11_;
                  nextslot2.stackNum = TXKC_ADVAN_AWARD_MAP[_loc7_].n;
                  nextslot2.giid = _loc9_;
                  nextslot1.slotData = _loc10_;
                  nextslot1.stackNum = TXKC_AWARD_MAP[_loc7_].n;
                  nextslot1.giid = _loc8_;
               }
            }
            if(Boolean(_loc2_.hasOwnProperty("dd")) && Boolean(_loc2_.dd != false) && Boolean(_loc2_.hasOwnProperty("spIndex")))
            {
               _loc12_ = new ArrayCollection();
               _loc13_ = _loc2_.dd;
               for(_loc4_ in _loc13_)
               {
                  if(_loc13_[_loc4_])
                  {
                     _loc6_ = {};
                     _loc6_.bnab = false;
                     if(_loc13_[_loc4_] == "exped")
                     {
                        _loc6_.t = TXKC_Daily_Lang[_loc4_] + " : Đã hoàn thành";
                        _loc6_.bnab = false;
                     }
                     else if(_loc13_[_loc4_] == "true")
                     {
                        _loc6_.t = TXKC_Daily_Lang[_loc4_] + " : Đã hoàn thành";
                        _loc6_.bnab = true;
                     }
                     else
                     {
                        _loc6_.t = TXKC_Daily_Lang[_loc4_] + " : " + _loc13_[_loc4_];
                        _loc6_.bnab = false;
                     }
                     _loc6_.sp = false;
                     _loc6_.et = Language.TXKC_PANEL[14] + TXKC_DAILY_EXP;
                     if(_loc4_ == _loc2_.spIndex)
                     {
                        _loc6_.sp = true;
                        _loc6_.et = Language.TXKC_PANEL[14] + TXKC_DAILY_SP_EXP;
                     }
                     _loc6_.id = int(_loc4_);
                     _loc12_.addItem(_loc6_);
                  }
               }
               TXKCDailyListDP = _loc12_;
               ddOpen.visible = false;
            }
            else
            {
               ddOpen.visible = true;
            }
            if(_loc2_.hasOwnProperty("wd"))
            {
               _loc14_ = new ArrayCollection();
               _loc15_ = _loc2_.wd;
               for(_loc4_ in _loc15_)
               {
                  if(_loc15_[_loc4_])
                  {
                     _loc6_ = {};
                     _loc6_.bnab = false;
                     if(_loc15_[_loc4_] == "exped")
                     {
                        _loc6_.t = TXKC_Weekly_Lang[_loc4_] + " : Đã hoàn thành";
                        _loc6_.bnab = false;
                     }
                     else if(_loc15_[_loc4_] == "true")
                     {
                        _loc6_.t = TXKC_Weekly_Lang[_loc4_] + " : Đã hoàn thành";
                        _loc6_.bnab = true;
                     }
                     else
                     {
                        _loc6_.t = TXKC_Weekly_Lang[_loc4_] + " : " + _loc15_[_loc4_];
                        _loc6_.bnab = false;
                     }
                     _loc6_.et = Language.TXKC_PANEL[14] + TXKC_WEEKLY_EXP;
                     _loc6_.id = int(_loc4_);
                     _loc14_.addItem(_loc6_);
                  }
               }
               TXKCWeeklyListDP = _loc14_;
            }
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get TXKCWeeklyListDP() : ArrayCollection
      {
         return this._1875198329TXKCWeeklyListDP;
      }
      
      public function set awdbtn2(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = this._604200636awdbtn2;
         if(_loc2_ !== param1)
         {
            this._604200636awdbtn2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"awdbtn2",_loc2_,param1));
         }
      }
      
      private function _openAdvCourse(param1:CloseEvent) : void
      {
         if(param1.detail == Alert.YES)
         {
            _core.remote.call("openTXKCAdvanceCourse",null);
         }
      }
      
      public function set LevLable(param1:Label) : void
      {
         var _loc2_:Object = this._2090394679LevLable;
         if(_loc2_ !== param1)
         {
            this._2090394679LevLable = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"LevLable",_loc2_,param1));
         }
      }
      
      public function set awdbtn1(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = this._604200637awdbtn1;
         if(_loc2_ !== param1)
         {
            this._604200637awdbtn1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"awdbtn1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get introtxt() : IntroText
      {
         return this._582333572introtxt;
      }
      
      public function set TXKCMainListDP(param1:ArrayCollection) : void
      {
         var _loc2_:Object = this._659388225TXKCMainListDP;
         if(_loc2_ !== param1)
         {
            this._659388225TXKCMainListDP = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"TXKCMainListDP",_loc2_,param1));
         }
      }
      
      private function buyAdvCourseOrEXPHandler() : void
      {
         var str:String = null;
         var bagPanel:BagPanel = null;
         var goldLockFlag:Boolean = false;
         var func:Function = null;
         var expPanel:TXKCEXPPanel = null;
         var gfunc:Function = null;
         if(buyAdvCourseOrEXP.label == Language.TXKC_PANEL[10])
         {
            str = Language.TXKC_PANEL[1].replace("{gold}",TXKC_OPEN_SPECICAL_COURSE_POINT);
            Alert.show(str,Language.TXKC_PANEL[2],Alert.YES | Alert.NO,null,_openAdvCourse);
            return;
         }
         if(buyAdvCourseOrEXP.label == Language.TXKC_PANEL[11])
         {
            bagPanel = BagPanel(_core.view.getUI(ViewManager.PANEL_BAG));
            goldLockFlag = bagPanel.goldLockFlag;
            if(goldLockFlag || !bagPanel)
            {
               gfunc = function(param1:String):void
               {
                  _core.remote.call("unlockMoney",new Responder(doUnlockMoneyGold),MD5.hash(param1));
               };
               _core.view.getUI(ViewManager.PANEL_INPUT).showInput(Language.DELETE_BY_PASS[0],Language.ACTIVEPANEL_S[38],gfunc);
               return;
            }
            func = function(param1:int):void
            {
               _core.remote.call("buyTXKCEXP",null,param1);
            };
            expPanel = TXKCEXPPanel(_core.view.getUI(ViewManager.PANEL_TEXUNKECHENG_EXP_PANEL));
            expPanel.exeFunc = func;
            expPanel.show();
            return;
         }
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:texunkecheng = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _texunkecheng_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_texunkechengWatcherSetupUtil");
            watcherSetupUtilClass["init"](null);
         }
         _watcherSetupUtil.setup(this,function(param1:String):*
         {
            return target[param1];
         },bindings,watchers);
         i = 0;
         while(i < bindings.length)
         {
            Binding(bindings[i]).execute();
            i++;
         }
         mx_internal::_bindings = mx_internal::_bindings.concat(bindings);
         mx_internal::_watchers = mx_internal::_watchers.concat(watchers);
         super.initialize();
      }
      
      public function set buyAdvCourseOrEXP(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._547663022buyAdvCourseOrEXP;
         if(_loc2_ !== param1)
         {
            this._547663022buyAdvCourseOrEXP = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buyAdvCourseOrEXP",_loc2_,param1));
         }
      }
      
      public function __shopBtn_click(param1:MouseEvent) : void
      {
         openTXKCShop();
      }
      
      public function __awdbtn1_click(param1:MouseEvent) : void
      {
         getAllAward();
      }
      
      private function getAllAward() : void
      {
         _core.remote.call("takeTXKCFreeAward",null);
      }
      
      private function WDAwardhandler(param1:Event) : void
      {
         _core.remote.call("TXKCGetProgressEXP",null,2,param1.currentTarget.data);
      }
      
      [Bindable(event="propertyChange")]
      public function get remainDaysLable() : Label
      {
         return this._697734307remainDaysLable;
      }
      
      [Bindable(event="propertyChange")]
      public function get pageTab() : HButtonTab
      {
         return this._803559802pageTab;
      }
      
      public function set nextslot1(param1:ItemSlot) : void
      {
         var _loc2_:Object = this._1235462880nextslot1;
         if(_loc2_ !== param1)
         {
            this._1235462880nextslot1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nextslot1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get TXKCMainListDP() : ArrayCollection
      {
         return this._659388225TXKCMainListDP;
      }
      
      [Bindable(event="propertyChange")]
      public function get LevLable() : Label
      {
         return this._2090394679LevLable;
      }
      
      public function set ddOpen(param1:Canvas) : void
      {
         var _loc2_:Object = this._1337235734ddOpen;
         if(_loc2_ !== param1)
         {
            this._1337235734ddOpen = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ddOpen",_loc2_,param1));
         }
      }
      
      override public function initView() : void
      {
         if(!initialized)
         {
            addEventListener(FlexEvent.CREATION_COMPLETE,completeHandler);
            return;
         }
         _core.remote.call("getTXKCData",null);
      }
      
      public function set pageTab2(param1:HButtonTab) : void
      {
         var _loc2_:Object = this._859449964pageTab2;
         if(_loc2_ !== param1)
         {
            this._859449964pageTab2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageTab2",_loc2_,param1));
         }
      }
      
      public function set openDd(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = this._1010580374openDd;
         if(_loc2_ !== param1)
         {
            this._1010580374openDd = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"openDd",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get nextslot1() : ItemSlot
      {
         return this._1235462880nextslot1;
      }
      
      [Bindable(event="propertyChange")]
      public function get nextslot2() : ItemSlot
      {
         return this._1235462881nextslot2;
      }
      
      private function _texunkecheng_ClassFactory1_c() : ClassFactory
      {
         var _loc1_:ClassFactory = new ClassFactory();
         _loc1_.generator = texunkechengRenderer;
         return _loc1_;
      }
      
      public function set nextslot2(param1:ItemSlot) : void
      {
         var _loc2_:Object = this._1235462881nextslot2;
         if(_loc2_ !== param1)
         {
            this._1235462881nextslot2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nextslot2",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get rpd() : Repeater
      {
         return this._113126rpd;
      }
      
      [Bindable(event="propertyChange")]
      public function get shopBtn() : BasicDelayButton
      {
         return this._2067054470shopBtn;
      }
      
      [Bindable(event="propertyChange")]
      public function get ddOpen() : Canvas
      {
         return this._1337235734ddOpen;
      }
      
      private function DDAwardhandler(param1:Event) : void
      {
         _core.remote.call("TXKCGetProgressEXP",null,1,param1.currentTarget.data);
      }
      
      public function set mainList(param1:HorizontalList) : void
      {
         var _loc2_:Object = this._8673801mainList;
         if(_loc2_ !== param1)
         {
            this._8673801mainList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mainList",_loc2_,param1));
         }
      }
      
      public function set rpw(param1:Repeater) : void
      {
         var _loc2_:Object = this._113145rpw;
         if(_loc2_ !== param1)
         {
            this._113145rpw = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"rpw",_loc2_,param1));
         }
      }
      
      public function set txkcProgressText(param1:Label) : void
      {
         var _loc2_:Object = this._769790454txkcProgressText;
         if(_loc2_ !== param1)
         {
            this._769790454txkcProgressText = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"txkcProgressText",_loc2_,param1));
         }
      }
      
      public function __awdbtn2_click(param1:MouseEvent) : void
      {
         getAllAdvAward();
      }
      
      private function getAllAdvAward() : void
      {
         _core.remote.call("takeTXKCAdvanAward",null);
      }
      
      [Bindable(event="propertyChange")]
      public function get mainList() : HorizontalList
      {
         return this._8673801mainList;
      }
      
      public function set rpd(param1:Repeater) : void
      {
         var _loc2_:Object = this._113126rpd;
         if(_loc2_ !== param1)
         {
            this._113126rpd = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"rpd",_loc2_,param1));
         }
      }
      
      public function ___texunkecheng_BasicDelayButton3_click(param1:MouseEvent) : void
      {
         DDAwardhandler(param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get txkcProgressText() : Label
      {
         return this._769790454txkcProgressText;
      }
   }
}

