package com.qeedoo.ui.view.compDragable
{
   import com.adobe.crypto.MD5;
   import com.adobe.serialization.json.JSON;
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.game.utils.TimeUtil;
   import com.qeedoo.game.view.ViewManager;
   import com.qeedoo.ui.resource.ResManager;
   import com.qeedoo.ui.utils.ToolKit;
   import com.qeedoo.ui.view.comp.ActivityDetail;
   import com.qeedoo.ui.view.comp.BasicDelayButton;
   import com.qeedoo.ui.view.comp.BasicGlowButton;
   import com.qeedoo.ui.view.comp.BasicTitleCanvas;
   import com.qeedoo.ui.view.comp.BasicTxtButton;
   import com.qeedoo.ui.view.comp.CharactorShowCanvas;
   import com.qeedoo.ui.view.comp.DescriptionLabel;
   import com.qeedoo.ui.view.comp.DragableCanvas;
   import com.qeedoo.ui.view.comp.IntroText;
   import com.qeedoo.ui.view.comp.ItemSlot;
   import com.qeedoo.ui.view.comp.LinkTextArea;
   import com.qeedoo.ui.view.comp.PentagonCanvas;
   import com.qeedoo.ui.view.comp.RendererItemArray;
   import com.qeedoo.ui.view.comp.RendererItemSlot;
   import com.qeedoo.ui.view.comp.RoundedButton;
   import com.qeedoo.ui.view.comp.RoundedLabel;
   import com.qeedoo.ui.view.comp.SimpleCanvas;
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
   import mx.collections.Sort;
   import mx.collections.SortField;
   import mx.containers.Canvas;
   import mx.containers.VBox;
   import mx.containers.ViewStack;
   import mx.controls.Alert;
   import mx.controls.DataGrid;
   import mx.controls.Image;
   import mx.controls.LinkButton;
   import mx.controls.List;
   import mx.controls.RadioButton;
   import mx.controls.RadioButtonGroup;
   import mx.controls.TextArea;
   import mx.controls.TextInput;
   import mx.controls.VRule;
   import mx.controls.dataGridClasses.DataGridColumn;
   import mx.controls.dataGridClasses.DataGridItemRenderer;
   import mx.core.ClassFactory;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.CloseEvent;
   import mx.events.FlexEvent;
   import mx.events.ItemClickEvent;
   import mx.events.ListEvent;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   import mx.utils.ObjectUtil;
   
   use namespace mx_internal;
   
   public class GameIntroPanel extends DragableCanvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private static var onlineTimer:Timer;
      
      private static const DateArr:Array = [Language.ACTIVEPANEL_U[33],Language.ACTIVEPANEL_U[34],Language.ACTIVEPANEL_U[35],Language.ACTIVEPANEL_U[36],Language.ACTIVEPANEL_U[37],Language.ACTIVEPANEL_U[38],Language.ACTIVEPANEL_U[39]];
      
      private static var initDate:Number = 0;
      
      private static var timerDate:Number = 0;
      
      private static const PRE_1:String = "N";
      
      private static const PRE_2:String = "G";
      
      private static const PRE_3:String = "D";
      
      private static const PRE_A:String = "A";
      
      private static const PRE_O:String = "O";
      
      private var _692413227classImg:Image;
      
      private var _1091882814factor1:RoundedLabel;
      
      private var _3773vs:ViewStack;
      
      private var _1554141552tabBtn7:BasicGlowButton;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      private var _110351504ti_tz:TextInput;
      
      private var _464115109petLevel:RoundedLabel;
      
      private var _804284629consumeActivity:DataGrid;
      
      private var _839070479consumeActDate5:IntroText;
      
      private var noticeDataArr:Array = [null,null];
      
      private var _836980328consumeActivity3:DataGrid;
      
      private var _112496008vs_fl:ViewStack;
      
      private var _1656558897selectACar:RoundedButton;
      
      private var _1742477111currentFestTxt:DescriptionLabel;
      
      private var _core:Core = Core.getInstance();
      
      private var _1632084556StageConsumeBtn2:BasicDelayButton;
      
      private var _529071784trolleyDG:DataGrid;
      
      private var noticeLoader0:URLLoader;
      
      private var _1596220963skillSlot2:ItemSlot;
      
      private var noticeLoader1:URLLoader;
      
      private var _1978100422selectB:RoundedButton;
      
      private var _1554141557tabBtn2:BasicGlowButton;
      
      private var _296859264activityItemList:ArrayCollection;
      
      private var _805962357propertyPentagon:PentagonCanvas;
      
      private var _1198028873dailySlot:ItemSlot;
      
      private var _939851608actAward3:ItemSlot;
      
      private var _411634733getConsumeAwardBtn2:BasicDelayButton;
      
      private var _1269814196noticeBtn0:BasicGlowButton;
      
      private var _1197257913getAwardsFromNet:BasicDelayButton;
      
      private var _1686904016consumeAcMsg3:String = "";
      
      public var _GameIntroPanel_DataGridColumn10:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn11:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn12:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn13:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn14:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn15:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn16:DataGridColumn;
      
      private var _344383225DG_diary:DataGrid;
      
      public var _GameIntroPanel_DataGridColumn18:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn19:DataGridColumn;
      
      private var selectedID:Number;
      
      private var _839070484consumeActDate0:IntroText;
      
      private var _425076048getAwardsByCode:BasicDelayButton;
      
      private var _1858597720sportActiveList:ArrayCollection;
      
      public var _GameIntroPanel_DataGridColumn20:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn21:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn22:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn23:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn24:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn25:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn26:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn27:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn29:DataGridColumn;
      
      public var _GameIntroPanel_BasicTxtButton10:BasicTxtButton;
      
      public var _GameIntroPanel_BasicTxtButton11:BasicTxtButton;
      
      public var _GameIntroPanel_BasicTxtButton12:BasicTxtButton;
      
      public var _GameIntroPanel_BasicTxtButton13:BasicTxtButton;
      
      public var _GameIntroPanel_BasicTxtButton14:BasicTxtButton;
      
      public var _GameIntroPanel_BasicTxtButton15:BasicTxtButton;
      
      public var _GameIntroPanel_DataGridColumn28:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn30:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn31:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn17:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn33:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn34:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn35:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn36:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn37:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn38:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn32:DataGridColumn;
      
      private var _1846619111List_fl:List;
      
      private var _885700253consumeAcMsg:String = "";
      
      private const PET_CAN_USE_COLOR:uint = 16777215;
      
      private var _1162960632actBtn2:BasicGlowButton;
      
      private var _1091882811factor4:RoundedLabel;
      
      private var _839070480consumeActDate4:IntroText;
      
      public var _GameIntroPanel_RoundedLabel2:RoundedLabel;
      
      public var _GameIntroPanel_RoundedLabel3:RoundedLabel;
      
      public var _GameIntroPanel_RoundedLabel4:RoundedLabel;
      
      public var _GameIntroPanel_RoundedLabel5:RoundedLabel;
      
      public var _GameIntroPanel_RoundedLabel6:RoundedLabel;
      
      private var _3701ti:TextInput;
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      public var _GameIntroPanel_DataGridColumn1:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn3:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn4:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn5:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn6:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn7:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn2:DataGridColumn;
      
      public var _GameIntroPanel_DataGridColumn8:DataGridColumn;
      
      private var dailyActOnlineObj:Object = {
         "time":0,
         "times":0
      };
      
      public var _GameIntroPanel_DataGridColumn9:DataGridColumn;
      
      private var _1950825047DG_boss:DataGrid;
      
      private var _404225515contiSlot:ItemSlot;
      
      private var _939851609actAward2:ItemSlot;
      
      private var _1554141554tabBtn5:BasicGlowButton;
      
      private var _sortForDiary:Sort = new Sort();
      
      public var _GameIntroPanel_LinkTextArea1:LinkTextArea;
      
      private var sportVbInitFlag:Boolean = false;
      
      private var _1281920134fbList:ArrayCollection;
      
      public var carStyle:int = 0;
      
      private var _1554912757vb_earnMoney:VBox;
      
      private var _1554141559tabBtn0:BasicGlowButton;
      
      private var _836980327consumeActivity2:DataGrid;
      
      private var _411634732getConsumeAwardBtn1:BasicDelayButton;
      
      private var _1632084555StageConsumeBtn3:BasicDelayButton;
      
      private var _836980330consumeActivity5:DataGrid;
      
      private var _1686904017consumeAcMsg2:String = "";
      
      private var _1002706919simplecanvas1:SimpleCanvas;
      
      private var _939851610actAward1:ItemSlot;
      
      private var _1510655195getContiBtn:BasicGlowButton;
      
      private var _808640669levelUpActiveList:ArrayCollection;
      
      private var _1176746971getDiscountBtn:BasicGlowButton;
      
      private var _267684296rgActives:RadioButtonGroup;
      
      private var _3310i7:ItemSlot;
      
      private var eqtVbInitFlag:Boolean = false;
      
      private var _1185079624img_fb:Image;
      
      private var _634901781airBossList:ArrayCollection;
      
      public var itemShowStyle:int = 0;
      
      private var _438810531ta_festDesc:IntroText;
      
      private var _570251182groundBossList:ArrayCollection;
      
      private var activeVbInitFlag:Boolean = false;
      
      private var pets_load:Boolean = false;
      
      private var _1162960634actBtn0:BasicGlowButton;
      
      private var _839070483consumeActDate1:IntroText;
      
      private var _1191222340nextConti:int = 0;
      
      private var _1091882813factor2:RoundedLabel;
      
      private var _1596220964skillSlot3:ItemSlot;
      
      public var _GameIntroPanel_BasicDelayButton3:BasicDelayButton;
      
      private var _436537771_selectedDesc:TextArea;
      
      private var _1554141551tabBtn8:BasicGlowButton;
      
      private var _536153440vs_stageConsume:ViewStack;
      
      private var _itemIcon:Image;
      
      private var _1733959322lb_festdesc:DescriptionLabel;
      
      private var _934044862rgBoss:RadioButtonGroup;
      
      private var _1978100421selectA:RoundedButton;
      
      private var _1554141556tabBtn3:BasicGlowButton;
      
      private var _939851611actAward0:ItemSlot;
      
      private var selectedName:String;
      
      private var _2118150722DG_active:DataGrid;
      
      private var CONTI_GIFT_DAY:Array = [8,18,28,48,68,88,108,128,158,188,218,258,308,358,408];
      
      private const INIT_SYS_AWARD_INTERVAL:int = 300000;
      
      public var _GameIntroPanel_BasicTxtButton3:BasicTxtButton;
      
      public var _GameIntroPanel_BasicTxtButton4:BasicTxtButton;
      
      public var _GameIntroPanel_BasicTxtButton5:BasicTxtButton;
      
      public var _GameIntroPanel_BasicTxtButton6:BasicTxtButton;
      
      mx_internal var _bindings:Array = [];
      
      public var _GameIntroPanel_BasicTxtButton1:BasicTxtButton;
      
      public var _GameIntroPanel_BasicTxtButton2:BasicTxtButton;
      
      private var pointsCar:ArrayCollection;
      
      public var _GameIntroPanel_BasicTxtButton8:BasicTxtButton;
      
      private var _1233647451getConsumeAwardBtn:BasicDelayButton;
      
      private var _74227366getFestBtn:BasicGlowButton;
      
      private var _411634736getConsumeAwardBtn5:BasicDelayButton;
      
      private var seletedItem:Object;
      
      public var _GameIntroPanel_RoundedButton3:RoundedButton;
      
      private var _1686904018consumeAcMsg1:String = "";
      
      private var _2088576552equiptActiveList:ArrayCollection;
      
      private var _836980326consumeActivity1:DataGrid;
      
      private var _1132705419continueDay:int = 0;
      
      private var _110351242ti_ll:TextInput;
      
      private var _713858815DiscountSlot:ItemSlot;
      
      private var _1632084558StageConsumeBtn0:BasicDelayButton;
      
      private var _1142482604earnMoneyActiveList:ArrayCollection;
      
      private var _1632084554StageConsumeBtn4:BasicDelayButton;
      
      private var _1162960631actBtn3:BasicGlowButton;
      
      public var _GameIntroPanel_Image4:Image;
      
      private var _79606734TA_fb:LinkTextArea;
      
      public var _GameIntroPanel_RadioButton1:RadioButton;
      
      public var _GameIntroPanel_RadioButton2:RadioButton;
      
      public var _GameIntroPanel_RadioButton3:RadioButton;
      
      public var _GameIntroPanel_RadioButton4:RadioButton;
      
      private var lastInitTime:Number = 0;
      
      public var _GameIntroPanel_BasicGlowButton12:BasicGlowButton;
      
      public var _GameIntroPanel_BasicGlowButton13:BasicGlowButton;
      
      private var _58843066xmlActivity:XML;
      
      private var spec_skill:Object = {
         1672:6365,
         2145:6712,
         2221:6839,
         2246:6891,
         2249:6920,
         2273:6950
      };
      
      private var _719803452consumeActDate:IntroText;
      
      private var _1809115815enableActiveList:ArrayCollection;
      
      private var _933747994tabBtn10:BasicGlowButton;
      
      private var _534379936_haveDiaryAwarded:Boolean = false;
      
      private var _1064241878getGiftBtn:BasicGlowButton;
      
      private var _1803236098img_active:Image;
      
      private var points:ArrayCollection;
      
      public var _GameIntroPanel_IntroText1:IntroText;
      
      public var _GameIntroPanel_IntroText2:IntroText;
      
      public var _GameIntroPanel_IntroText4:IntroText;
      
      public var _GameIntroPanel_IntroText5:IntroText;
      
      public var _GameIntroPanel_IntroText6:IntroText;
      
      public var _GameIntroPanel_IntroText7:IntroText;
      
      private var obj:Object;
      
      public var _GameIntroPanel_RoundedLabel12:RoundedLabel;
      
      private var _1091882815factor0:RoundedLabel;
      
      private var _2096601730Btn_AllFest:LinkButton;
      
      private var _1554141553tabBtn6:BasicGlowButton;
      
      private var _32480112petItemList:ArrayCollection;
      
      private var _575917863elementImg:Image;
      
      private var _65009144DG_fb:DataGrid;
      
      public var _GameIntroPanel_LinkButton2:LinkButton;
      
      public var _GameIntroPanel_LinkButton3:LinkButton;
      
      private var earnMoneyVbInitFlag:Boolean = false;
      
      private var _839070482consumeActDate2:IntroText;
      
      private var _110502745toCar:RoundedButton;
      
      private var _975828627activityDescription:String = Language.ACTIVEPANEL_S[8];
      
      private var _1554141558tabBtn1:BasicGlowButton;
      
      private var _411634735getConsumeAwardBtn4:BasicDelayButton;
      
      private var _110351271ti_mj:TextInput;
      
      private var _1686904014consumeAcMsg5:String = "";
      
      private var giftCount:int = 0;
      
      private var _1596220962skillSlot1:ItemSlot;
      
      private var _1686904019consumeAcMsg0:String = "";
      
      private var _579057063petDataList:List;
      
      private var _1083063779getStageConsumeAwardBtn0:BasicDelayButton;
      
      private var _110351676ti_zl:TextInput;
      
      private var _1596220965skillSlot4:ItemSlot;
      
      private var _1269814195noticeBtn1:BasicGlowButton;
      
      private var _1162960633actBtn1:BasicGlowButton;
      
      private const PET_CAN_NOT_USE_COLOR:uint = 16711680;
      
      private var _836980325consumeActivity0:DataGrid;
      
      private var _1091882812factor3:RoundedLabel;
      
      private var _836980329consumeActivity4:DataGrid;
      
      private var _1632084557StageConsumeBtn1:BasicDelayButton;
      
      private var _1632084553StageConsumeBtn5:BasicDelayButton;
      
      private var _3311i8:ItemSlot;
      
      private var _1554141550tabBtn9:BasicGlowButton;
      
      private var _1521020673diaryList:ArrayCollection;
      
      public var _GameIntroPanel_DescriptionLabel3:DescriptionLabel;
      
      public var _GameIntroPanel_DescriptionLabel4:DescriptionLabel;
      
      public var _GameIntroPanel_DescriptionLabel5:DescriptionLabel;
      
      public var _GameIntroPanel_DescriptionLabel6:DescriptionLabel;
      
      private var _642554749systemInfo:LinkTextArea;
      
      private var _1554141555tabBtn4:BasicGlowButton;
      
      private var _732738989sysInfoCanvas:Canvas;
      
      private var _1656529106selectBCar:RoundedButton;
      
      private var panelConfig_load:Boolean = false;
      
      private var flListItemArr:Array = [Language.GAMEINTROPANEL_U[19],Language.GAMEINTROPANEL_U[20],Language.GAMEINTROPANEL_U[21],Language.GAMEINTROPANEL_U[22],Language.GAMEINTROPANEL_U[49],Language.GAMEINTROPANEL_U[51]];
      
      private var _411634734getConsumeAwardBtn3:BasicDelayButton;
      
      private var _896341983vb_sport:VBox;
      
      private var _1686904015consumeAcMsg4:String = "";
      
      private var _839070481consumeActDate3:IntroText;
      
      private var flag:Object = {};
      
      private var _110351187ti_js:TextInput;
      
      private var _1287834292panelTitle:BasicTitleCanvas;
      
      mx_internal var _watchers:Array = [];
      
      private var _322625876vb_levelUp:VBox;
      
      private var _849924434totalAct:BasicTxtButton;
      
      private var _1162960630actBtn4:BasicGlowButton;
      
      private var _1637688324SC_boss:CharactorShowCanvas;
      
      private var _823291595vb_eqt:VBox;
      
      private var _755507832xmlPet:XML;
      
      private var _939851607actAward4:ItemSlot;
      
      private var _1367571722cashDG:DataGrid;
      
      private var _223647102festSlot:ItemSlot;
      
      private var _401544427_selectedURL:CharactorShowCanvas;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":DragableCanvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":650,
               "height":450,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":BasicTitleCanvas,
                  "id":"panelTitle"
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn0",
                  "events":{"click":"__tabBtn0_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":14,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn1",
                  "events":{"click":"__tabBtn1_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":66,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn2",
                  "events":{"click":"__tabBtn2_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":118,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn3",
                  "events":{"click":"__tabBtn3_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":170,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn4",
                  "events":{"click":"__tabBtn4_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":222,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn5",
                  "events":{"click":"__tabBtn5_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":274,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn6",
                  "events":{"click":"__tabBtn6_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":326,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn7",
                  "events":{"click":"__tabBtn7_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":378,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn8",
                  "events":{"click":"__tabBtn8_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":430,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn9",
                  "events":{"click":"__tabBtn9_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":534,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":BasicGlowButton,
                  "id":"tabBtn10",
                  "events":{"click":"__tabBtn10_click"},
                  "stylesFactory":function():void
                  {
                     this.top = "46";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":482,
                        "width":51,
                        "selected":true,
                        "styleName":"HorizontalTab",
                        "height":20
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":ViewStack,
                  "id":"vs",
                  "stylesFactory":function():void
                  {
                     this.bottom = "20";
                     this.left = "10";
                     this.right = "10";
                     this.top = "65";
                  },
                  "propertiesFactory":function():Object
                  {
                     return {"childDescriptors":[new UIComponentDescriptor({
                        "type":Canvas,
                        "propertiesFactory":function():Object
                        {
                           return {
                              "percentWidth":100,
                              "percentHeight":100,
                              "styleName":"CanvasBorder",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.right = "198";
                                    this.left = "10";
                                    this.bottom = "10";
                                    this.top = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "styleName":"CanvasBorder",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":RadioButton,
                                          "id":"_GameIntroPanel_RadioButton1",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":10,
                                                "y":1,
                                                "width":75,
                                                "groupName":"rgActives",
                                                "selected":true
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":RadioButton,
                                          "id":"_GameIntroPanel_RadioButton2",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":86,
                                                "y":1,
                                                "width":100,
                                                "groupName":"rgActives",
                                                "selected":false
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":DataGrid,
                                          "id":"DG_active",
                                          "events":{"itemClick":"__DG_active_itemClick"},
                                          "stylesFactory":function():void
                                          {
                                             this.bottom = "10";
                                             this.left = "10";
                                             this.right = "10";
                                             this.top = "20";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "resizableColumns":false,
                                                "draggableColumns":false,
                                                "columns":[_GameIntroPanel_DataGridColumn1_i(),_GameIntroPanel_DataGridColumn2_i(),_GameIntroPanel_DataGridColumn3_i(),_GameIntroPanel_DataGridColumn4_i(),_GameIntroPanel_DataGridColumn5_i()]
                                             };
                                          }
                                       })]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.right = "10";
                                    this.bottom = "10";
                                    this.top = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "width":180,
                                       "styleName":"CanvasBorder",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":LinkTextArea,
                                          "id":"_GameIntroPanel_LinkTextArea1",
                                          "stylesFactory":function():void
                                          {
                                             this.backgroundAlpha = 0;
                                             this.fontSize = 12;
                                             this.left = "10";
                                             this.right = "10";
                                             this.color = 16777215;
                                             this.bottom = "10";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {"height":197};
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":Image,
                                          "id":"img_active",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":10,
                                                "y":10,
                                                "width":160,
                                                "height":120
                                             };
                                          }
                                       })]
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
                              "percentWidth":100,
                              "percentHeight":100,
                              "styleName":"CanvasBorder",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":VRule,
                                 "stylesFactory":function():void
                                 {
                                    this.top = "5";
                                    this.bottom = "5";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {"x":136};
                                 }
                              }),new UIComponentDescriptor({
                                 "type":List,
                                 "id":"petDataList",
                                 "events":{
                                    "itemClick":"__petDataList_itemClick",
                                    "mouseDown":"__petDataList_mouseDown"
                                 },
                                 "stylesFactory":function():void
                                 {
                                    this.backgroundAlpha = 0;
                                    this.top = "10";
                                    this.bottom = "10";
                                    this.left = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "styleName":"CSSBorder",
                                       "horizontalScrollPolicy":"off",
                                       "width":120,
                                       "itemRenderer":_GameIntroPanel_ClassFactory1_c()
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":SimpleCanvas,
                                 "stylesFactory":function():void
                                 {
                                    this.top = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":400,
                                       "width":220,
                                       "height":145,
                                       "styleName":"CanvasBorder",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":TextArea,
                                          "id":"_selectedDesc",
                                          "stylesFactory":function():void
                                          {
                                             this.color = 16777215;
                                             this.borderStyle = "none";
                                             this.left = "10";
                                             this.right = "10";
                                             this.top = "10";
                                             this.bottom = "10";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "styleName":"CSSBorder",
                                                "editable":false
                                             };
                                          }
                                       })]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":SimpleCanvas,
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":145,
                                       "y":10,
                                       "height":145,
                                       "width":241,
                                       "styleName":"CanvasBorder",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":CharactorShowCanvas,
                                          "id":"_selectedURL",
                                          "stylesFactory":function():void
                                          {
                                             this.borderStyle = "none";
                                             this.verticalCenter = "57";
                                             this.horizontalCenter = "0";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "height":10,
                                                "width":10
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":Image,
                                          "id":"classImg",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":7,
                                                "y":6,
                                                "width":16,
                                                "height":16
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":Image,
                                          "id":"elementImg",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":24.35,
                                                "y":6,
                                                "width":16,
                                                "height":16
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":RoundedLabel,
                                          "id":"petLevel",
                                          "stylesFactory":function():void
                                          {
                                             this.right = "4";
                                             this.textAlign = "right";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {"y":5};
                                          }
                                       })]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":RoundedLabel,
                                 "id":"_GameIntroPanel_RoundedLabel2",
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":145,
                                       "y":175,
                                       "width":60
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":RoundedLabel,
                                 "id":"_GameIntroPanel_RoundedLabel3",
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":145,
                                       "y":201,
                                       "width":60
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":RoundedLabel,
                                 "id":"_GameIntroPanel_RoundedLabel4",
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":145,
                                       "y":227,
                                       "width":60
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":RoundedLabel,
                                 "id":"_GameIntroPanel_RoundedLabel5",
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":145,
                                       "y":253,
                                       "width":60
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":RoundedLabel,
                                 "id":"_GameIntroPanel_RoundedLabel6",
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":145,
                                       "y":279,
                                       "width":60
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextInput,
                                 "id":"ti_ll",
                                 "stylesFactory":function():void
                                 {
                                    this.textAlign = "center";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":206,
                                       "y":173,
                                       "width":180,
                                       "editable":false
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextInput,
                                 "id":"ti_mj",
                                 "stylesFactory":function():void
                                 {
                                    this.textAlign = "center";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":206,
                                       "y":199,
                                       "width":180,
                                       "editable":false
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextInput,
                                 "id":"ti_tz",
                                 "stylesFactory":function():void
                                 {
                                    this.textAlign = "center";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":206,
                                       "y":225,
                                       "width":180,
                                       "editable":false
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextInput,
                                 "id":"ti_zl",
                                 "stylesFactory":function():void
                                 {
                                    this.textAlign = "center";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":206,
                                       "y":251,
                                       "width":180,
                                       "editable":false
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextInput,
                                 "id":"ti_js",
                                 "stylesFactory":function():void
                                 {
                                    this.textAlign = "center";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":206,
                                       "y":277,
                                       "width":180,
                                       "editable":false
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":SimpleCanvas,
                                 "id":"simplecanvas1",
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":405,
                                       "y":182,
                                       "width":111,
                                       "height":111,
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":Image,
                                          "id":"_GameIntroPanel_Image4",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":0,
                                                "y":0
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":RoundedLabel,
                                          "id":"factor0",
                                          "stylesFactory":function():void
                                          {
                                             this.textAlign = "center";
                                             this.color = 15361583;
                                             this.horizontalCenter = "0";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {"y":2};
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":RoundedLabel,
                                          "id":"factor1",
                                          "stylesFactory":function():void
                                          {
                                             this.left = "91";
                                             this.color = 14689269;
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {"y":36};
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":RoundedLabel,
                                          "id":"factor2",
                                          "stylesFactory":function():void
                                          {
                                             this.left = "75";
                                             this.color = 16081443;
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {"y":88};
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":RoundedLabel,
                                          "id":"factor3",
                                          "stylesFactory":function():void
                                          {
                                             this.right = "75";
                                             this.color = 2329845;
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {"y":88};
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":RoundedLabel,
                                          "id":"factor4",
                                          "stylesFactory":function():void
                                          {
                                             this.right = "92";
                                             this.color = 9301547;
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {"y":36};
                                          }
                                       })]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":PentagonCanvas,
                                 "id":"propertyPentagon",
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":405,
                                       "y":182,
                                       "width":111,
                                       "height":111,
                                       "lineShow":false
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.right = "10";
                                    this.bottom = "66";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "width":100,
                                       "height":117,
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":ItemSlot,
                                          "id":"skillSlot1",
                                          "stylesFactory":function():void
                                          {
                                             this.borderStyle = "none";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "y":33,
                                                "x":13,
                                                "movable":false
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":ItemSlot,
                                          "id":"skillSlot2",
                                          "stylesFactory":function():void
                                          {
                                             this.borderStyle = "none";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "y":33,
                                                "x":53,
                                                "movable":false
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":ItemSlot,
                                          "id":"skillSlot3",
                                          "stylesFactory":function():void
                                          {
                                             this.borderStyle = "none";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "y":73,
                                                "x":13,
                                                "movable":false
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":ItemSlot,
                                          "id":"skillSlot4",
                                          "stylesFactory":function():void
                                          {
                                             this.borderStyle = "none";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "y":73,
                                                "x":53,
                                                "movable":false
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":RoundedLabel,
                                          "id":"_GameIntroPanel_RoundedLabel12",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "width":80,
                                                "x":10,
                                                "y":5.5
                                             };
                                          }
                                       })]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicGlowButton,
                                 "id":"_GameIntroPanel_BasicGlowButton12",
                                 "events":{"click":"___GameIntroPanel_BasicGlowButton12_click"},
                                 "stylesFactory":function():void
                                 {
                                    this.right = "156.15";
                                    this.paddingTop = 1;
                                    this.bottom = "20";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "styleName":"CrystalYellowButton",
                                       "labelPlacement":"bottom",
                                       "width":75,
                                       "height":25
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicGlowButton,
                                 "id":"_GameIntroPanel_BasicGlowButton13",
                                 "events":{"click":"___GameIntroPanel_BasicGlowButton13_click"},
                                 "stylesFactory":function():void
                                 {
                                    this.right = "239.15";
                                    this.paddingTop = 1;
                                    this.bottom = "20";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "styleName":"CrystalYellowButton",
                                       "labelPlacement":"bottom",
                                       "width":75,
                                       "height":25,
                                       "visible":false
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
                              "percentWidth":100,
                              "percentHeight":100,
                              "styleName":"CanvasBorder",
                              "verticalScrollPolicy":"off",
                              "horizontalScrollPolicy":"off",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.left = "10";
                                    this.right = "10";
                                    this.top = "10";
                                    this.bottom = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "horizontalScrollPolicy":"off",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":VBox,
                                          "id":"vb_levelUp",
                                          "stylesFactory":function():void
                                          {
                                             this.horizontalGap = 1;
                                             this.right = "0";
                                             this.left = "0";
                                             this.top = "0";
                                             this.bottom = "0";
                                          }
                                       })]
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
                              "percentWidth":100,
                              "percentHeight":100,
                              "styleName":"CanvasBorder",
                              "verticalScrollPolicy":"off",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.left = "10";
                                    this.right = "10";
                                    this.top = "10";
                                    this.bottom = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "horizontalScrollPolicy":"off",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":VBox,
                                          "id":"vb_earnMoney",
                                          "stylesFactory":function():void
                                          {
                                             this.horizontalGap = 1;
                                             this.right = "0";
                                             this.left = "0";
                                             this.top = "0";
                                             this.bottom = "0";
                                          }
                                       })]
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
                              "percentWidth":100,
                              "percentHeight":100,
                              "styleName":"CanvasBorder",
                              "verticalScrollPolicy":"off",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.left = "10";
                                    this.right = "10";
                                    this.top = "10";
                                    this.bottom = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "horizontalScrollPolicy":"off",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":VBox,
                                          "id":"vb_eqt",
                                          "stylesFactory":function():void
                                          {
                                             this.horizontalGap = 1;
                                             this.right = "0";
                                             this.left = "0";
                                             this.top = "0";
                                             this.bottom = "0";
                                          }
                                       })]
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
                              "percentWidth":100,
                              "percentHeight":100,
                              "styleName":"CanvasBorder",
                              "verticalScrollPolicy":"off",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.left = "10";
                                    this.right = "10";
                                    this.top = "10";
                                    this.bottom = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "horizontalScrollPolicy":"off",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":VBox,
                                          "id":"vb_sport",
                                          "stylesFactory":function():void
                                          {
                                             this.horizontalGap = 1;
                                             this.right = "0";
                                             this.left = "0";
                                             this.top = "0";
                                             this.bottom = "0";
                                          }
                                       })]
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
                              "percentWidth":100,
                              "percentHeight":100,
                              "styleName":"CanvasBorder",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "10";
                                    this.top = "10";
                                    this.left = "10";
                                    this.right = "198";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "styleName":"CanvasBorder",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":DataGrid,
                                          "id":"DG_fb",
                                          "events":{"itemClick":"__DG_fb_itemClick"},
                                          "stylesFactory":function():void
                                          {
                                             this.bottom = "10";
                                             this.left = "10";
                                             this.right = "10";
                                             this.top = "10";
                                             this.textAlign = "center";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "resizableColumns":false,
                                                "draggableColumns":false,
                                                "columns":[_GameIntroPanel_DataGridColumn6_i(),_GameIntroPanel_DataGridColumn7_i(),_GameIntroPanel_DataGridColumn8_i(),_GameIntroPanel_DataGridColumn9_i()]
                                             };
                                          }
                                       })]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.right = "10";
                                    this.bottom = "10";
                                    this.top = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "width":180,
                                       "styleName":"CanvasBorder",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":Image,
                                          "id":"img_fb",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":10,
                                                "y":10,
                                                "width":160,
                                                "height":120
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":LinkTextArea,
                                          "id":"TA_fb",
                                          "stylesFactory":function():void
                                          {
                                             this.backgroundAlpha = 0;
                                             this.fontSize = 12;
                                             this.left = "10";
                                             this.right = "10";
                                             this.color = 16777215;
                                             this.bottom = "10";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {"height":192};
                                          }
                                       })]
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
                              "percentWidth":100,
                              "percentHeight":100,
                              "styleName":"CanvasBorder",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "10";
                                    this.top = "10";
                                    this.left = "10";
                                    this.right = "198";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "styleName":"CanvasBorder",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":DataGrid,
                                          "id":"DG_boss",
                                          "events":{"itemClick":"__DG_boss_itemClick"},
                                          "stylesFactory":function():void
                                          {
                                             this.bottom = "10";
                                             this.left = "10";
                                             this.right = "10";
                                             this.top = "20";
                                             this.textAlign = "center";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "resizableColumns":false,
                                                "draggableColumns":false,
                                                "columns":[_GameIntroPanel_DataGridColumn10_i(),_GameIntroPanel_DataGridColumn11_i(),_GameIntroPanel_DataGridColumn12_i(),_GameIntroPanel_DataGridColumn13_i()]
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":RadioButton,
                                          "id":"_GameIntroPanel_RadioButton3",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":10,
                                                "y":1,
                                                "width":75,
                                                "groupName":"rgBoss",
                                                "selected":true
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":RadioButton,
                                          "id":"_GameIntroPanel_RadioButton4",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":86,
                                                "y":1,
                                                "width":100,
                                                "groupName":"rgBoss",
                                                "selected":false
                                             };
                                          }
                                       })]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":Canvas,
                                 "stylesFactory":function():void
                                 {
                                    this.right = "10";
                                    this.bottom = "10";
                                    this.top = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "width":180,
                                       "styleName":"CanvasBorder",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":CharactorShowCanvas,
                                          "id":"SC_boss",
                                          "stylesFactory":function():void
                                          {
                                             this.borderStyle = "none";
                                             this.verticalCenter = "-50";
                                             this.horizontalCenter = "10";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "height":10,
                                                "width":10
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":LinkTextArea,
                                          "id":"TA_boss",
                                          "stylesFactory":function():void
                                          {
                                             this.backgroundAlpha = 0;
                                             this.fontSize = 12;
                                             this.left = "10";
                                             this.right = "10";
                                             this.color = 16777215;
                                             this.bottom = "10";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "height":182,
                                                "horizontalScrollPolicy":"off",
                                                "verticalScrollPolicy":"off"
                                             };
                                          }
                                       })]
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
                              "styleName":"CanvasBorder",
                              "label":"loginAward",
                              "percentWidth":100,
                              "percentHeight":100,
                              "verticalScrollPolicy":"off",
                              "horizontalScrollPolicy":"off",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":List,
                                 "id":"List_fl",
                                 "events":{
                                    "change":"__List_fl_change",
                                    "creationComplete":"__List_fl_creationComplete"
                                 },
                                 "stylesFactory":function():void
                                 {
                                    this.borderSides = "0";
                                    this.backgroundAlpha = 0;
                                    this.fontWeight = "normal";
                                    this.fontFamily = "Arial";
                                    this.left = "4";
                                    this.textRollOverColor = 16366965;
                                    this.textSelectedColor = 1961723;
                                    this.top = "10";
                                    this.bottom = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {"width":113};
                                 }
                              }),new UIComponentDescriptor({
                                 "type":VRule,
                                 "stylesFactory":function():void
                                 {
                                    this.top = "5";
                                    this.bottom = "5";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {"x":120};
                                 }
                              }),new UIComponentDescriptor({
                                 "type":ViewStack,
                                 "id":"vs_fl",
                                 "stylesFactory":function():void
                                 {
                                    this.right = "10";
                                    this.bottom = "10";
                                    this.top = "10";
                                    this.left = "130";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {"childDescriptors":[new UIComponentDescriptor({
                                       "type":Canvas,
                                       "propertiesFactory":function():Object
                                       {
                                          return {
                                             "percentWidth":100,
                                             "percentHeight":100,
                                             "childDescriptors":[new UIComponentDescriptor({
                                                "type":BasicGlowButton,
                                                "id":"getGiftBtn",
                                                "events":{"click":"__getGiftBtn_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":47.5,
                                                      "y":74,
                                                      "styleName":"BtnStdRed2",
                                                      "enabled":false,
                                                      "width":50
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicGlowButton,
                                                "id":"getDiscountBtn",
                                                "events":{"click":"__getDiscountBtn_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":257.5,
                                                      "y":74,
                                                      "styleName":"BtnStdRed2",
                                                      "enabled":false,
                                                      "width":50
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicGlowButton,
                                                "id":"getContiBtn",
                                                "events":{"click":"__getContiBtn_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":47.5,
                                                      "y":193,
                                                      "styleName":"BtnStdRed2",
                                                      "enabled":false,
                                                      "width":50
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicGlowButton,
                                                "id":"getFestBtn",
                                                "events":{"click":"__getFestBtn_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":47.5,
                                                      "y":302,
                                                      "styleName":"BtnStdRed2",
                                                      "enabled":false,
                                                      "width":50
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":IntroText,
                                                "id":"_GameIntroPanel_IntroText1",
                                                "stylesFactory":function():void
                                                {
                                                   this.fontStyle = "normal";
                                                   this.fontWeight = "bold";
                                                   this.textAlign = "center";
                                                   this.fontSize = 12;
                                                   this.borderThickness = 0;
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":127.5,
                                                      "y":36,
                                                      "width":105,
                                                      "height":60,
                                                      "styleName":"CanvasBorder"
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":IntroText,
                                                "id":"_GameIntroPanel_IntroText2",
                                                "stylesFactory":function():void
                                                {
                                                   this.fontStyle = "normal";
                                                   this.fontWeight = "bold";
                                                   this.textAlign = "center";
                                                   this.fontSize = 12;
                                                   this.borderThickness = 0;
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":315.5,
                                                      "y":36,
                                                      "width":127,
                                                      "height":60,
                                                      "styleName":"CanvasBorder"
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":ItemSlot,
                                                "id":"dailySlot",
                                                "stylesFactory":function():void
                                                {
                                                   this.borderStyle = "none";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":56.5,
                                                      "y":34,
                                                      "movable":false,
                                                      "stackNum":1
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":ItemSlot,
                                                "id":"festSlot",
                                                "stylesFactory":function():void
                                                {
                                                   this.borderStyle = "none";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":56.5,
                                                      "y":262,
                                                      "stackNum":1,
                                                      "movable":false
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":DescriptionLabel,
                                                "id":"currentFestTxt",
                                                "stylesFactory":function():void
                                                {
                                                   this.textAlign = "center";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "y":229,
                                                      "width":152,
                                                      "height":22,
                                                      "x":135.5
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":IntroText,
                                                "id":"ta_festDesc",
                                                "stylesFactory":function():void
                                                {
                                                   this.fontStyle = "normal";
                                                   this.fontWeight = "bold";
                                                   this.fontSize = 12;
                                                   this.borderThickness = 0;
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":127.5,
                                                      "y":248,
                                                      "width":314,
                                                      "height":65,
                                                      "styleName":"CanvasBorder"
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":LinkButton,
                                                "id":"Btn_AllFest",
                                                "events":{"click":"__Btn_AllFest_click"},
                                                "stylesFactory":function():void
                                                {
                                                   this.fontSize = 12;
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "styleName":"DescriptionText",
                                                      "x":295.5,
                                                      "y":228,
                                                      "width":154,
                                                      "height":22
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":DescriptionLabel,
                                                "id":"lb_festdesc",
                                                "stylesFactory":function():void
                                                {
                                                   this.textAlign = "center";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":135.5,
                                                      "width":314,
                                                      "height":20,
                                                      "y":315
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":ItemSlot,
                                                "id":"DiscountSlot",
                                                "stylesFactory":function():void
                                                {
                                                   this.borderStyle = "none";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":267.5,
                                                      "y":34,
                                                      "movable":false
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":ItemSlot,
                                                "id":"contiSlot",
                                                "stylesFactory":function():void
                                                {
                                                   this.borderStyle = "none";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":56.5,
                                                      "y":151,
                                                      "movable":false
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":DescriptionLabel,
                                                "id":"_GameIntroPanel_DescriptionLabel3",
                                                "stylesFactory":function():void
                                                {
                                                   this.textAlign = "center";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":133.5,
                                                      "y":121,
                                                      "width":128,
                                                      "height":18
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":DescriptionLabel,
                                                "id":"_GameIntroPanel_DescriptionLabel4",
                                                "stylesFactory":function():void
                                                {
                                                   this.textAlign = "center";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":269.5,
                                                      "y":121,
                                                      "width":185,
                                                      "height":37
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":IntroText,
                                                "id":"_GameIntroPanel_IntroText4",
                                                "stylesFactory":function():void
                                                {
                                                   this.textAlign = "center";
                                                   this.fontWeight = "bold";
                                                   this.fontSize = 12;
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":127.5,
                                                      "y":147,
                                                      "width":314,
                                                      "height":80,
                                                      "styleName":"CanvasBorder"
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicTxtButton,
                                                "id":"_GameIntroPanel_BasicTxtButton1",
                                                "stylesFactory":function():void
                                                {
                                                   this.paddingLeft = 0;
                                                   this.paddingRight = 0;
                                                   this.paddingTop = 1;
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":35.5,
                                                      "y":7,
                                                      "width":90,
                                                      "height":19
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicTxtButton,
                                                "id":"_GameIntroPanel_BasicTxtButton2",
                                                "stylesFactory":function():void
                                                {
                                                   this.paddingLeft = 0;
                                                   this.paddingRight = 0;
                                                   this.paddingTop = 1;
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":247.5,
                                                      "y":7,
                                                      "width":90,
                                                      "height":19
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicTxtButton,
                                                "id":"_GameIntroPanel_BasicTxtButton3",
                                                "stylesFactory":function():void
                                                {
                                                   this.paddingLeft = 0;
                                                   this.paddingRight = 0;
                                                   this.paddingTop = 1;
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":35.5,
                                                      "y":121,
                                                      "width":90,
                                                      "height":19
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicTxtButton,
                                                "id":"_GameIntroPanel_BasicTxtButton4",
                                                "stylesFactory":function():void
                                                {
                                                   this.paddingLeft = 0;
                                                   this.paddingRight = 0;
                                                   this.paddingTop = 1;
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":35.5,
                                                      "y":235,
                                                      "width":90,
                                                      "height":19
                                                   };
                                                }
                                             })]
                                          };
                                       }
                                    }),new UIComponentDescriptor({
                                       "type":Canvas,
                                       "events":{"show":"___GameIntroPanel_Canvas22_show"},
                                       "propertiesFactory":function():Object
                                       {
                                          return {
                                             "percentWidth":100,
                                             "percentHeight":100,
                                             "childDescriptors":[new UIComponentDescriptor({
                                                "type":TextInput,
                                                "id":"ti",
                                                "events":{"mouseDown":"__ti_mouseDown"},
                                                "stylesFactory":function():void
                                                {
                                                   this.backgroundAlpha = 0;
                                                   this.cornerRadius = 0;
                                                   this.borderStyle = "none";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":237,
                                                      "y":72,
                                                      "width":135,
                                                      "height":20,
                                                      "maxChars":12
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":ItemSlot,
                                                "id":"i7",
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":290.5,
                                                      "y":167
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":ItemSlot,
                                                "id":"i8",
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":290.5,
                                                      "y":278
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicDelayButton,
                                                "id":"getAwardsByCode",
                                                "events":{"click":"__getAwardsByCode_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "clickDelay":60000,
                                                      "x":386.4,
                                                      "y":69,
                                                      "styleName":"BtnStdRed",
                                                      "width":58.1
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicDelayButton,
                                                "id":"getAwardsFromNet",
                                                "events":{"click":"__getAwardsFromNet_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "clickDelay":60000,
                                                      "x":386.4,
                                                      "y":172,
                                                      "styleName":"BtnStdRed",
                                                      "width":58.1
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicDelayButton,
                                                "id":"_GameIntroPanel_BasicDelayButton3",
                                                "events":{"click":"___GameIntroPanel_BasicDelayButton3_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "clickDelay":60000,
                                                      "x":386.4,
                                                      "y":283,
                                                      "styleName":"BtnStdRed",
                                                      "width":58.1
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":IntroText,
                                                "id":"_GameIntroPanel_IntroText5",
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":45.5,
                                                      "y":24,
                                                      "width":149.5,
                                                      "height":85
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":IntroText,
                                                "id":"_GameIntroPanel_IntroText6",
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":45.5,
                                                      "y":133,
                                                      "width":149.5,
                                                      "height":85
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":IntroText,
                                                "id":"_GameIntroPanel_IntroText7",
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":45.5,
                                                      "y":236,
                                                      "width":149.5,
                                                      "height":85
                                                   };
                                                }
                                             })]
                                          };
                                       }
                                    }),new UIComponentDescriptor({
                                       "type":Canvas,
                                       "events":{"show":"___GameIntroPanel_Canvas23_show"},
                                       "propertiesFactory":function():Object
                                       {
                                          return {
                                             "label":"BtnSysCash",
                                             "percentWidth":100,
                                             "percentHeight":100,
                                             "childDescriptors":[new UIComponentDescriptor({
                                                "type":Canvas,
                                                "stylesFactory":function():void
                                                {
                                                   this.left = "10";
                                                   this.right = "10";
                                                   this.top = "10";
                                                   this.bottom = "35";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "styleName":"RoundedGradientBorder",
                                                      "childDescriptors":[new UIComponentDescriptor({
                                                         "type":DataGrid,
                                                         "id":"cashDG",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "resizableColumns":false,
                                                               "draggableColumns":false,
                                                               "columns":[_GameIntroPanel_DataGridColumn14_i(),_GameIntroPanel_DataGridColumn15_i(),_GameIntroPanel_DataGridColumn16_i(),_GameIntroPanel_DataGridColumn17_i(),_GameIntroPanel_DataGridColumn18_i()]
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":LinkButton,
                                                         "id":"_GameIntroPanel_LinkButton2",
                                                         "events":{"click":"___GameIntroPanel_LinkButton2_click"},
                                                         "stylesFactory":function():void
                                                         {
                                                            this.textDecoration = "underline";
                                                            this.color = 16711680;
                                                         },
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":332,
                                                               "y":268
                                                            };
                                                         }
                                                      })]
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":DescriptionLabel,
                                                "id":"_GameIntroPanel_DescriptionLabel5",
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "x":54,
                                                      "y":315
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":RoundedButton,
                                                "id":"selectA",
                                                "events":{"click":"__selectA_click"},
                                                "stylesFactory":function():void
                                                {
                                                   this.right = "205";
                                                   this.bottom = "10";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "styleName":"BtnRed",
                                                      "width":40
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":RoundedButton,
                                                "id":"selectB",
                                                "events":{"click":"__selectB_click"},
                                                "stylesFactory":function():void
                                                {
                                                   this.right = "157";
                                                   this.bottom = "10";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "styleName":"BtnRed",
                                                      "width":40
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":RoundedButton,
                                                "id":"_GameIntroPanel_RoundedButton3",
                                                "events":{"click":"___GameIntroPanel_RoundedButton3_click"},
                                                "stylesFactory":function():void
                                                {
                                                   this.right = "10";
                                                   this.bottom = "10";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {"styleName":"BtnRed"};
                                                }
                                             })]
                                          };
                                       }
                                    }),new UIComponentDescriptor({
                                       "type":Canvas,
                                       "events":{"show":"___GameIntroPanel_Canvas25_show"},
                                       "propertiesFactory":function():Object
                                       {
                                          return {
                                             "label":"",
                                             "percentWidth":100,
                                             "percentHeight":100,
                                             "childDescriptors":[new UIComponentDescriptor({
                                                "type":Canvas,
                                                "stylesFactory":function():void
                                                {
                                                   this.left = "10";
                                                   this.right = "10";
                                                   this.top = "10";
                                                   this.bottom = "10";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "styleName":"RoundedGradientBorder",
                                                      "childDescriptors":[new UIComponentDescriptor({
                                                         "type":DataGrid,
                                                         "id":"trolleyDG",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "resizableColumns":false,
                                                               "draggableColumns":false,
                                                               "columns":[_GameIntroPanel_DataGridColumn19_i(),_GameIntroPanel_DataGridColumn20_i(),_GameIntroPanel_DataGridColumn21_i(),_GameIntroPanel_DataGridColumn22_i()]
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":RoundedButton,
                                                         "id":"selectACar",
                                                         "events":{"click":"__selectACar_click"},
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":164,
                                                               "y":284,
                                                               "styleName":"BtnRed",
                                                               "width":40
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":RoundedButton,
                                                         "id":"selectBCar",
                                                         "events":{"click":"__selectBCar_click"},
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":220,
                                                               "y":284,
                                                               "styleName":"BtnRed",
                                                               "width":40
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":RoundedButton,
                                                         "id":"toCar",
                                                         "events":{"click":"__toCar_click"},
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":279,
                                                               "y":284,
                                                               "styleName":"BtnRed",
                                                               "width":60
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":LinkButton,
                                                         "id":"_GameIntroPanel_LinkButton3",
                                                         "events":{"click":"___GameIntroPanel_LinkButton3_click"},
                                                         "stylesFactory":function():void
                                                         {
                                                            this.textDecoration = "underline";
                                                            this.color = 16711680;
                                                         },
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":340,
                                                               "y":284
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":DescriptionLabel,
                                                         "id":"_GameIntroPanel_DescriptionLabel6",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":44,
                                                               "y":307
                                                            };
                                                         }
                                                      })]
                                                   };
                                                }
                                             })]
                                          };
                                       }
                                    }),new UIComponentDescriptor({
                                       "type":Canvas,
                                       "events":{"show":"___GameIntroPanel_Canvas27_show"},
                                       "propertiesFactory":function():Object
                                       {
                                          return {
                                             "label":"",
                                             "percentWidth":100,
                                             "percentHeight":100,
                                             "childDescriptors":[new UIComponentDescriptor({
                                                "type":Canvas,
                                                "stylesFactory":function():void
                                                {
                                                   this.left = "10";
                                                   this.right = "10";
                                                   this.top = "10";
                                                   this.bottom = "10";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "styleName":"RoundedGradientBorder",
                                                      "childDescriptors":[new UIComponentDescriptor({
                                                         "type":DataGrid,
                                                         "id":"consumeActivity",
                                                         "stylesFactory":function():void
                                                         {
                                                            this.bottom = "120";
                                                            this.paddingTop = 4;
                                                            this.paddingBottom = 4;
                                                         },
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "resizableColumns":false,
                                                               "variableRowHeight":true,
                                                               "draggableColumns":false,
                                                               "columns":[_GameIntroPanel_DataGridColumn23_i(),_GameIntroPanel_DataGridColumn24_i()]
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":IntroText,
                                                         "id":"consumeActDate",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":46,
                                                               "y":220,
                                                               "width":350,
                                                               "height":60
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicDelayButton,
                                                         "id":"getConsumeAwardBtn",
                                                         "events":{"click":"__getConsumeAwardBtn_click"},
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "clickDelay":60000,
                                                               "x":160,
                                                               "y":285,
                                                               "height":19,
                                                               "styleName":"BtnStdRed",
                                                               "enabled":true,
                                                               "width":50
                                                            };
                                                         }
                                                      })]
                                                   };
                                                }
                                             })]
                                          };
                                       }
                                    }),new UIComponentDescriptor({
                                       "type":Canvas,
                                       "events":{"show":"___GameIntroPanel_Canvas29_show"},
                                       "propertiesFactory":function():Object
                                       {
                                          return {
                                             "label":"",
                                             "percentWidth":100,
                                             "percentHeight":100,
                                             "childDescriptors":[new UIComponentDescriptor({
                                                "type":BasicDelayButton,
                                                "id":"StageConsumeBtn0",
                                                "events":{"click":"__StageConsumeBtn0_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "clickDelay":1000,
                                                      "x":10,
                                                      "y":5,
                                                      "height":19,
                                                      "styleName":"BtnStdRed",
                                                      "enabled":true,
                                                      "visible":false,
                                                      "width":50
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicDelayButton,
                                                "id":"StageConsumeBtn1",
                                                "events":{"click":"__StageConsumeBtn1_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "clickDelay":1000,
                                                      "x":70,
                                                      "y":5,
                                                      "height":19,
                                                      "styleName":"BtnStdRed",
                                                      "enabled":true,
                                                      "visible":false,
                                                      "width":50
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicDelayButton,
                                                "id":"StageConsumeBtn2",
                                                "events":{"click":"__StageConsumeBtn2_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "clickDelay":1000,
                                                      "x":130,
                                                      "y":5,
                                                      "height":19,
                                                      "styleName":"BtnStdRed",
                                                      "enabled":true,
                                                      "visible":false,
                                                      "width":50
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicDelayButton,
                                                "id":"StageConsumeBtn3",
                                                "events":{"click":"__StageConsumeBtn3_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "clickDelay":1000,
                                                      "x":190,
                                                      "y":5,
                                                      "height":19,
                                                      "styleName":"BtnStdRed",
                                                      "enabled":true,
                                                      "visible":false,
                                                      "width":50
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicDelayButton,
                                                "id":"StageConsumeBtn4",
                                                "events":{"click":"__StageConsumeBtn4_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "clickDelay":1000,
                                                      "x":250,
                                                      "y":5,
                                                      "height":19,
                                                      "styleName":"BtnStdRed",
                                                      "enabled":true,
                                                      "visible":false,
                                                      "width":50
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":BasicDelayButton,
                                                "id":"StageConsumeBtn5",
                                                "events":{"click":"__StageConsumeBtn5_click"},
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "clickDelay":1000,
                                                      "x":310,
                                                      "y":5,
                                                      "height":19,
                                                      "styleName":"BtnStdRed",
                                                      "enabled":true,
                                                      "visible":false,
                                                      "width":90
                                                   };
                                                }
                                             }),new UIComponentDescriptor({
                                                "type":Canvas,
                                                "stylesFactory":function():void
                                                {
                                                   this.left = "10";
                                                   this.right = "10";
                                                   this.top = "30";
                                                   this.bottom = "10";
                                                },
                                                "propertiesFactory":function():Object
                                                {
                                                   return {
                                                      "styleName":"RoundedGradientBorder",
                                                      "childDescriptors":[new UIComponentDescriptor({
                                                         "type":ViewStack,
                                                         "id":"vs_stageConsume",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {"childDescriptors":[new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"childDescriptors":[new UIComponentDescriptor({
                                                                     "type":DataGrid,
                                                                     "id":"consumeActivity0",
                                                                     "stylesFactory":function():void
                                                                     {
                                                                        this.bottom = "120";
                                                                        this.paddingTop = 4;
                                                                        this.paddingBottom = 4;
                                                                     },
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "resizableColumns":false,
                                                                           "variableRowHeight":true,
                                                                           "draggableColumns":false,
                                                                           "columns":[_GameIntroPanel_DataGridColumn25_i(),_GameIntroPanel_DataGridColumn26_i()]
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":IntroText,
                                                                     "id":"consumeActDate0",
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "x":46,
                                                                           "y":220,
                                                                           "width":350,
                                                                           "height":60
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":BasicDelayButton,
                                                                     "id":"getStageConsumeAwardBtn0",
                                                                     "events":{"click":"__getStageConsumeAwardBtn0_click"},
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "clickDelay":6000,
                                                                           "x":160,
                                                                           "y":282,
                                                                           "height":19,
                                                                           "styleName":"BtnStdRed",
                                                                           "enabled":true,
                                                                           "width":50
                                                                        };
                                                                     }
                                                                  })]};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"childDescriptors":[new UIComponentDescriptor({
                                                                     "type":DataGrid,
                                                                     "id":"consumeActivity1",
                                                                     "stylesFactory":function():void
                                                                     {
                                                                        this.bottom = "120";
                                                                        this.paddingTop = 4;
                                                                        this.paddingBottom = 4;
                                                                     },
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "resizableColumns":false,
                                                                           "variableRowHeight":true,
                                                                           "draggableColumns":false,
                                                                           "columns":[_GameIntroPanel_DataGridColumn27_i(),_GameIntroPanel_DataGridColumn28_i()]
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":IntroText,
                                                                     "id":"consumeActDate1",
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "x":46,
                                                                           "y":220,
                                                                           "width":350,
                                                                           "height":60
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":BasicDelayButton,
                                                                     "id":"getConsumeAwardBtn1",
                                                                     "events":{"click":"__getConsumeAwardBtn1_click"},
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "clickDelay":6000,
                                                                           "x":160,
                                                                           "y":282,
                                                                           "height":19,
                                                                           "styleName":"BtnStdRed",
                                                                           "enabled":true,
                                                                           "width":50
                                                                        };
                                                                     }
                                                                  })]};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"childDescriptors":[new UIComponentDescriptor({
                                                                     "type":DataGrid,
                                                                     "id":"consumeActivity2",
                                                                     "stylesFactory":function():void
                                                                     {
                                                                        this.bottom = "120";
                                                                        this.paddingTop = 4;
                                                                        this.paddingBottom = 4;
                                                                     },
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "resizableColumns":false,
                                                                           "variableRowHeight":true,
                                                                           "draggableColumns":false,
                                                                           "columns":[_GameIntroPanel_DataGridColumn29_i(),_GameIntroPanel_DataGridColumn30_i()]
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":IntroText,
                                                                     "id":"consumeActDate2",
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "x":46,
                                                                           "y":220,
                                                                           "width":350,
                                                                           "height":60
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":BasicDelayButton,
                                                                     "id":"getConsumeAwardBtn2",
                                                                     "events":{"click":"__getConsumeAwardBtn2_click"},
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "clickDelay":6000,
                                                                           "x":160,
                                                                           "y":282,
                                                                           "height":19,
                                                                           "styleName":"BtnStdRed",
                                                                           "enabled":true,
                                                                           "width":50
                                                                        };
                                                                     }
                                                                  })]};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"childDescriptors":[new UIComponentDescriptor({
                                                                     "type":DataGrid,
                                                                     "id":"consumeActivity3",
                                                                     "stylesFactory":function():void
                                                                     {
                                                                        this.bottom = "120";
                                                                        this.paddingTop = 4;
                                                                        this.paddingBottom = 4;
                                                                     },
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "resizableColumns":false,
                                                                           "variableRowHeight":true,
                                                                           "draggableColumns":false,
                                                                           "columns":[_GameIntroPanel_DataGridColumn31_i(),_GameIntroPanel_DataGridColumn32_i()]
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":IntroText,
                                                                     "id":"consumeActDate3",
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "x":46,
                                                                           "y":220,
                                                                           "width":350,
                                                                           "height":60
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":BasicDelayButton,
                                                                     "id":"getConsumeAwardBtn3",
                                                                     "events":{"click":"__getConsumeAwardBtn3_click"},
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "clickDelay":6000,
                                                                           "x":160,
                                                                           "y":282,
                                                                           "height":19,
                                                                           "styleName":"BtnStdRed",
                                                                           "enabled":true,
                                                                           "width":50
                                                                        };
                                                                     }
                                                                  })]};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"childDescriptors":[new UIComponentDescriptor({
                                                                     "type":DataGrid,
                                                                     "id":"consumeActivity4",
                                                                     "stylesFactory":function():void
                                                                     {
                                                                        this.bottom = "120";
                                                                        this.paddingTop = 4;
                                                                        this.paddingBottom = 4;
                                                                     },
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "resizableColumns":false,
                                                                           "variableRowHeight":true,
                                                                           "draggableColumns":false,
                                                                           "columns":[_GameIntroPanel_DataGridColumn33_i(),_GameIntroPanel_DataGridColumn34_i()]
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":IntroText,
                                                                     "id":"consumeActDate4",
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "x":46,
                                                                           "y":220,
                                                                           "width":350,
                                                                           "height":60
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":BasicDelayButton,
                                                                     "id":"getConsumeAwardBtn4",
                                                                     "events":{"click":"__getConsumeAwardBtn4_click"},
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "clickDelay":6000,
                                                                           "x":160,
                                                                           "y":282,
                                                                           "height":19,
                                                                           "styleName":"BtnStdRed",
                                                                           "enabled":true,
                                                                           "width":50
                                                                        };
                                                                     }
                                                                  })]};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"childDescriptors":[new UIComponentDescriptor({
                                                                     "type":DataGrid,
                                                                     "id":"consumeActivity5",
                                                                     "stylesFactory":function():void
                                                                     {
                                                                        this.bottom = "120";
                                                                        this.paddingTop = 4;
                                                                        this.paddingBottom = 4;
                                                                     },
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "resizableColumns":false,
                                                                           "variableRowHeight":true,
                                                                           "draggableColumns":false,
                                                                           "columns":[_GameIntroPanel_DataGridColumn35_i()]
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":IntroText,
                                                                     "id":"consumeActDate5",
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "x":46,
                                                                           "y":95,
                                                                           "width":350,
                                                                           "height":185
                                                                        };
                                                                     }
                                                                  }),new UIComponentDescriptor({
                                                                     "type":BasicDelayButton,
                                                                     "id":"getConsumeAwardBtn5",
                                                                     "events":{"click":"__getConsumeAwardBtn5_click"},
                                                                     "propertiesFactory":function():Object
                                                                     {
                                                                        return {
                                                                           "clickDelay":6000,
                                                                           "x":160,
                                                                           "y":282,
                                                                           "height":19,
                                                                           "styleName":"BtnStdRed",
                                                                           "enabled":true,
                                                                           "width":50
                                                                        };
                                                                     }
                                                                  })]};
                                                               }
                                                            })]};
                                                         }
                                                      })]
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
                        "events":{
                           "show":"___GameIntroPanel_Canvas37_show",
                           "hide":"___GameIntroPanel_Canvas37_hide"
                        },
                        "propertiesFactory":function():Object
                        {
                           return {
                              "percentWidth":100,
                              "percentHeight":100,
                              "styleName":"CanvasBorder",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":Canvas,
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":10,
                                       "y":10,
                                       "width":420,
                                       "height":345,
                                       "styleName":"CanvasBorder",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":DataGrid,
                                          "id":"DG_diary",
                                          "stylesFactory":function():void
                                          {
                                             this.bottom = "10";
                                             this.left = "10";
                                             this.right = "10";
                                             this.top = "10";
                                             this.textAlign = "center";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "resizableColumns":false,
                                                "draggableColumns":false,
                                                "columns":[_GameIntroPanel_DataGridColumn36_i(),_GameIntroPanel_DataGridColumn37_i(),_GameIntroPanel_DataGridColumn38_i()]
                                             };
                                          }
                                       })]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":Canvas,
                                 "events":{"creationComplete":"___GameIntroPanel_Canvas39_creationComplete"},
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "x":435,
                                       "y":10,
                                       "width":184,
                                       "height":345,
                                       "styleName":"CanvasBorder",
                                       "horizontalScrollPolicy":"off",
                                       "verticalScrollPolicy":"off",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":BasicTxtButton,
                                          "id":"_GameIntroPanel_BasicTxtButton5",
                                          "stylesFactory":function():void
                                          {
                                             this.horizontalCenter = "0";
                                             this.fontSize = 16;
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "y":5,
                                                "mouseEnabled":false
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":BasicTxtButton,
                                          "id":"_GameIntroPanel_BasicTxtButton6",
                                          "stylesFactory":function():void
                                          {
                                             this.color = 65280;
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":10,
                                                "y":33
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":BasicTxtButton,
                                          "id":"totalAct",
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":135,
                                                "y":33,
                                                "text":"0"
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":BasicTxtButton,
                                          "id":"_GameIntroPanel_BasicTxtButton8",
                                          "stylesFactory":function():void
                                          {
                                             this.color = 16777215;
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":10,
                                                "y":56,
                                                "width":70
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":BasicTxtButton,
                                          "id":"idTimerText",
                                          "stylesFactory":function():void
                                          {
                                             this.color = 16711680;
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":72,
                                                "y":56,
                                                "width":70
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":VBox,
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "x":5,
                                                "y":80,
                                                "childDescriptors":[new UIComponentDescriptor({
                                                   "type":Canvas,
                                                   "propertiesFactory":function():Object
                                                   {
                                                      return {"childDescriptors":[new UIComponentDescriptor({
                                                         "type":ItemSlot,
                                                         "id":"actAward0",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":5,
                                                               "type":29,
                                                               "giid":3255
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicTxtButton,
                                                         "id":"_GameIntroPanel_BasicTxtButton10",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":50,
                                                               "y":10
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicGlowButton,
                                                         "id":"actBtn0",
                                                         "events":{"click":"__actBtn0_click"},
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "styleName":"BtnStdRed",
                                                               "x":135,
                                                               "y":5
                                                            };
                                                         }
                                                      })]};
                                                   }
                                                }),new UIComponentDescriptor({
                                                   "type":Canvas,
                                                   "propertiesFactory":function():Object
                                                   {
                                                      return {"childDescriptors":[new UIComponentDescriptor({
                                                         "type":ItemSlot,
                                                         "id":"actAward1",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":5,
                                                               "type":29,
                                                               "giid":3256
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicTxtButton,
                                                         "id":"_GameIntroPanel_BasicTxtButton11",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":50,
                                                               "y":10
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicGlowButton,
                                                         "id":"actBtn1",
                                                         "events":{"click":"__actBtn1_click"},
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "styleName":"BtnStdRed",
                                                               "x":135,
                                                               "y":5
                                                            };
                                                         }
                                                      })]};
                                                   }
                                                }),new UIComponentDescriptor({
                                                   "type":Canvas,
                                                   "propertiesFactory":function():Object
                                                   {
                                                      return {"childDescriptors":[new UIComponentDescriptor({
                                                         "type":ItemSlot,
                                                         "id":"actAward2",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":5,
                                                               "type":29,
                                                               "giid":3257
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicTxtButton,
                                                         "id":"_GameIntroPanel_BasicTxtButton12",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":50,
                                                               "y":10
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicGlowButton,
                                                         "id":"actBtn2",
                                                         "events":{"click":"__actBtn2_click"},
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "styleName":"BtnStdRed",
                                                               "x":135,
                                                               "y":5
                                                            };
                                                         }
                                                      })]};
                                                   }
                                                }),new UIComponentDescriptor({
                                                   "type":Canvas,
                                                   "propertiesFactory":function():Object
                                                   {
                                                      return {"childDescriptors":[new UIComponentDescriptor({
                                                         "type":ItemSlot,
                                                         "id":"actAward3",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":5,
                                                               "type":29,
                                                               "giid":3258
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicTxtButton,
                                                         "id":"_GameIntroPanel_BasicTxtButton13",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":50,
                                                               "y":10
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicGlowButton,
                                                         "id":"actBtn3",
                                                         "events":{"click":"__actBtn3_click"},
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "styleName":"BtnStdRed",
                                                               "x":135,
                                                               "y":5
                                                            };
                                                         }
                                                      })]};
                                                   }
                                                }),new UIComponentDescriptor({
                                                   "type":Canvas,
                                                   "propertiesFactory":function():Object
                                                   {
                                                      return {"childDescriptors":[new UIComponentDescriptor({
                                                         "type":ItemSlot,
                                                         "id":"actAward4",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":5,
                                                               "type":29,
                                                               "giid":3259
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicTxtButton,
                                                         "id":"_GameIntroPanel_BasicTxtButton14",
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "x":50,
                                                               "y":10
                                                            };
                                                         }
                                                      }),new UIComponentDescriptor({
                                                         "type":BasicGlowButton,
                                                         "id":"actBtn4",
                                                         "events":{"click":"__actBtn4_click"},
                                                         "propertiesFactory":function():Object
                                                         {
                                                            return {
                                                               "styleName":"BtnStdRed",
                                                               "x":135,
                                                               "y":5
                                                            };
                                                         }
                                                      })]};
                                                   }
                                                })]
                                             };
                                          }
                                       }),new UIComponentDescriptor({
                                          "type":BasicTxtButton,
                                          "id":"_GameIntroPanel_BasicTxtButton15",
                                          "stylesFactory":function():void
                                          {
                                             this.horizontalCenter = "0";
                                             this.color = 16777215;
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "y":282,
                                                "height":53
                                             };
                                          }
                                       })]
                                    };
                                 }
                              })]
                           };
                        }
                     }),new UIComponentDescriptor({
                        "type":Canvas,
                        "events":{"creationComplete":"___GameIntroPanel_Canvas45_creationComplete"},
                        "propertiesFactory":function():Object
                        {
                           return {
                              "percentWidth":100,
                              "percentHeight":100,
                              "styleName":"CanvasBorder",
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":Canvas,
                                 "id":"sysInfoCanvas",
                                 "stylesFactory":function():void
                                 {
                                    this.right = "20";
                                    this.left = "20";
                                    this.bottom = "20";
                                    this.top = "20";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "styleName":"PanelAnnouncement",
                                       "childDescriptors":[new UIComponentDescriptor({
                                          "type":LinkTextArea,
                                          "id":"systemInfo",
                                          "stylesFactory":function():void
                                          {
                                             this.color = 16777215;
                                             this.backgroundAlpha = 0;
                                             this.borderStyle = "none";
                                             this.left = "20";
                                             this.right = "20";
                                             this.top = "20";
                                             this.bottom = "20";
                                          },
                                          "propertiesFactory":function():Object
                                          {
                                             return {
                                                "text":"",
                                                "selectable":false,
                                                "editable":false
                                             };
                                          }
                                       })]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicGlowButton,
                                 "id":"noticeBtn0",
                                 "events":{"click":"__noticeBtn0_click"},
                                 "stylesFactory":function():void
                                 {
                                    this.left = "230";
                                    this.paddingTop = 1;
                                    this.bottom = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "styleName":"BtnStdRed2",
                                       "labelPlacement":"bottom",
                                       "width":75,
                                       "height":25
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicGlowButton,
                                 "id":"noticeBtn1",
                                 "events":{"click":"__noticeBtn1_click"},
                                 "stylesFactory":function():void
                                 {
                                    this.left = "325";
                                    this.paddingTop = 1;
                                    this.bottom = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "styleName":"BtnStdRed2",
                                       "labelPlacement":"bottom",
                                       "width":75,
                                       "height":25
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
      });
      
      private var _807442945TA_boss:LinkTextArea;
      
      private var _115591369idTimerText:BasicTxtButton;
      
      public function GameIntroPanel()
      {
         super();
         mx_internal::_document = this;
         this.width = 650;
         this.height = 450;
         this.styleName = "StandardContent";
         _GameIntroPanel_RadioButtonGroup1_i();
         _GameIntroPanel_RadioButtonGroup2_i();
         _GameIntroPanel_XML1_i();
         _GameIntroPanel_XML2_i();
         this.addEventListener("creationComplete",___GameIntroPanel_DragableCanvas1_creationComplete);
      }
      
      public static function GetDateTime(param1:String) : Date
      {
         var _loc2_:Array = null;
         var _loc3_:Array = null;
         var _loc4_:Array = null;
         if(param1.length > 0)
         {
            _loc2_ = param1.split(" ");
            _loc3_ = _loc2_[0].split("-");
            _loc4_ = _loc2_[1].split(":");
            return new Date(_loc3_[0],int(_loc3_[1]) - 1,_loc3_[2],_loc4_[0],_loc4_[1],_loc4_[2]);
         }
         return new Date(1970,1,1);
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         GameIntroPanel._watcherSetupUtil = param1;
      }
      
      public function __selectACar_click(param1:MouseEvent) : void
      {
         carItemShow(0);
      }
      
      public function set SC_boss(param1:CharactorShowCanvas) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1637688324SC_boss;
         if(_loc2_ !== param1)
         {
            this._1637688324SC_boss = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"SC_boss",_loc2_,param1));
         }
      }
      
      private function onGetDailyAward(param1:Object) : void
      {
         if(param1)
         {
            dailySlot.stackNum = 1;
            dailySlot.giid = 0;
            getGiftBtn.enabled = false;
         }
         changeMiniMapMsgBtnStyle();
      }
      
      [Bindable(event="propertyChange")]
      public function get vb_sport() : VBox
      {
         return this._896341983vb_sport;
      }
      
      private function _GameIntroPanel_DataGridColumn18_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn18 = _loc1_;
         _loc1_.dataField = "";
         _loc1_.width = 40;
         _loc1_.labelFunction = timeLimitCheck;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory5_c();
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn18",_GameIntroPanel_DataGridColumn18);
         return _loc1_;
      }
      
      public function ___GameIntroPanel_Canvas25_show(param1:FlexEvent) : void
      {
         initTrolley();
      }
      
      private function levelSortCompareFunction(param1:Object, param2:Object) : int
      {
         var _loc3_:RegExp = /\d+/;
         var _loc4_:Number = Number(_loc3_.exec(param1.Level)[0]);
         var _loc5_:Number = Number(_loc3_.exec(param2.Level)[0]);
         if(_loc4_ > _loc5_)
         {
            return -1;
         }
         if(_loc4_ == _loc5_)
         {
            return 0;
         }
         return 1;
      }
      
      private function initPenalConfig() : void
      {
         var _loc1_:XML = null;
         var _loc2_:XMLList = null;
         var _loc3_:XML = null;
         var _loc4_:Boolean = false;
         var _loc5_:Object = null;
         var _loc6_:String = null;
         var _loc7_:String = null;
         var _loc8_:String = null;
         var _loc9_:Array = null;
         var _loc10_:Array = null;
         var _loc11_:Array = null;
         var _loc12_:int = 0;
         var _loc13_:int = 0;
         var _loc14_:String = null;
         var _loc15_:String = null;
         var _loc16_:String = null;
         var _loc17_:String = null;
         var _loc18_:String = null;
         var _loc19_:String = null;
         var _loc20_:String = null;
         var _loc21_:String = null;
         var _loc22_:Object = null;
         var _loc23_:String = null;
         var _loc24_:Object = null;
         var _loc25_:Object = null;
         var _loc26_:Object = null;
         var _loc27_:Object = null;
         var _loc28_:Object = null;
         if(!panelConfig_load)
         {
            activityItemList = new ArrayCollection();
            enableActiveList = new ArrayCollection();
            levelUpActiveList = new ArrayCollection();
            earnMoneyActiveList = new ArrayCollection();
            equiptActiveList = new ArrayCollection();
            sportActiveList = new ArrayCollection();
            groundBossList = new ArrayCollection();
            airBossList = new ArrayCollection();
            fbList = new ArrayCollection();
            _loc1_ = new XML(xmlActivity);
            _loc2_ = _loc1_.Node;
            for each(_loc3_ in _loc2_.Activity)
            {
               _loc4_ = false;
               _loc5_ = new Object();
               _loc5_.idx = parseInt(_loc3_.@idx.toString());
               _loc5_.Name = _loc3_.@Name.toString();
               _loc5_.NPC = _loc3_.@NPC.toString();
               _loc5_.Level = _loc3_.@Level.toString();
               _loc5_.Line = _loc3_.@LINE.toString();
               _loc5_.Description = _loc3_.@Description.toString();
               _loc5_.url = ResManager.getIconUrl(parseInt(_loc3_.@resCode.toString()));
               _loc6_ = _loc3_.@NID.toString();
               _loc7_ = _loc3_.@MID.toString();
               _loc8_ = _loc3_.@HID.toString();
               _loc9_ = _loc6_ == "" ? new Array() : _loc6_.split(",");
               _loc10_ = _loc7_ == "" ? new Array() : _loc7_.split(",");
               _loc11_ = _loc8_ == "" ? new Array() : _loc8_.split(",");
               _loc12_ = 0;
               while(_loc12_ < _loc9_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc14_ = "|npc" + _loc13_ + "|";
                  _loc15_ = GameData.d[GamePredef.TBL_NPC][_loc9_[_loc12_]] ? GameData.d[GamePredef.TBL_NPC][_loc9_[_loc12_]].name : "系统";
                  _loc16_ = "<font color=\"#FF0000\"> <a href=\"event:L_N|" + _loc9_[_loc12_] + "|" + _loc15_ + "\">[" + _loc15_ + "]</a></font>";
                  _loc5_.Description = _loc5_.Description.replace(_loc14_,_loc16_);
                  _loc12_++;
               }
               _loc12_ = 0;
               while(_loc12_ < _loc10_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc17_ = "|map" + _loc13_ + "|";
                  _loc18_ = GameData.d[GamePredef.TBL_MAP][_loc10_[_loc12_]].name;
                  _loc19_ = "<font color=\"#0000FF\"> <a href=\"event:L_MA|" + _loc10_[_loc12_] + "|" + _loc18_ + "\">[" + _loc18_ + "]</a></font>";
                  _loc5_.Description = _loc5_.Description.replace(_loc17_,_loc19_);
                  _loc12_++;
               }
               _loc12_ = 0;
               while(_loc12_ < _loc11_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc20_ = "|help" + _loc13_ + "|";
                  _loc18_ = Language.ACTIVEPANEL_S[41];
                  _loc21_ = "<font color=\"#00FF00\"><a href=\"event:L_HELP|" + _loc11_[_loc12_] + "|" + _loc5_.Name + "\">[" + _loc18_ + "]</a></font>";
                  _loc5_.Description = _loc5_.Description.replace(_loc20_,_loc21_);
                  _loc12_++;
               }
               _loc5_.Time = TimeUtil.getTimeStr(_loc3_.@Time.toString());
               activityItemList.addItem(_loc5_);
            }
            for each(_loc3_ in _loc2_.Boss)
            {
               _loc22_ = new Object();
               _loc22_.id = parseInt(_loc3_.@NID.toString());
               _loc22_.level = _loc3_.@Level.toString();
               _loc22_.line = _loc3_.@LINE.toString();
               _loc22_.desc = _loc3_.@Description.toString();
               _loc22_.colorCode = GameData.d[GamePredef.TBL_NPC][_loc22_.id].colorCode;
               _loc22_.name = _loc3_.@Name.toString();
               _loc22_.url = ResManager.getResUrl(GameData.d[GamePredef.TBL_NPC][_loc22_.id].resCode);
               _loc22_.map = "";
               _loc22_.layer = GameData.d[GamePredef.TBL_NPC][_loc22_.id].layer;
               _loc23_ = _loc3_.@MID.toString();
               _loc10_ = _loc23_.split(",");
               _loc12_ = 0;
               while(_loc12_ < _loc10_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc17_ = "|map" + _loc13_ + "|";
                  _loc18_ = GameData.d[GamePredef.TBL_MAP][_loc10_[_loc12_]].name;
                  _loc19_ = "<font color=\"#87d708\"> <a href=\"event:L_MA|" + _loc10_[_loc12_] + "|" + _loc18_ + "\">[" + _loc18_ + "]</a></font>";
                  _loc22_.desc = _loc22_.desc.replace(_loc17_,_loc19_);
                  if(_loc12_ == 0)
                  {
                     _loc22_.map += _loc19_;
                  }
                  else
                  {
                     _loc22_.map += "," + _loc19_;
                  }
                  _loc12_++;
               }
               if(_loc22_.layer == 3)
               {
                  airBossList.addItem(_loc22_);
               }
               else
               {
                  groundBossList.addItem(_loc22_);
               }
            }
            for each(_loc3_ in _loc2_.FB)
            {
               _loc24_ = new Object();
               _loc24_.id = parseInt(_loc3_.@NID.toString());
               _loc24_.level = _loc3_.@Level.toString();
               _loc24_.desc = _loc3_.@Description.toString();
               _loc24_.name = _loc3_.@Name.toString();
               _loc24_.npcId = parseInt(_loc3_.@NID.toString());
               _loc24_.npcName = GameData.d[GamePredef.TBL_NPC][_loc24_.id].name;
               _loc24_.url = ResManager.getIconUrl(parseInt(_loc3_.@resCode.toString()));
               _loc24_.map = "";
               _loc16_ = "<font color=\"#fe6464\"> <a href=\"event:L_N|" + _loc24_.npcId + "|" + _loc24_.npcName + "\">[" + _loc24_.npcName + "]</a></font>";
               _loc24_.desc = _loc24_.desc.replace("|npc|",_loc16_);
               _loc24_.npcStr = _loc16_;
               _loc23_ = _loc3_.@MID.toString();
               _loc10_ = _loc23_.split(",");
               _loc12_ = 0;
               while(_loc12_ < _loc10_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc17_ = "|map" + _loc13_ + "|";
                  _loc18_ = GameData.d[GamePredef.TBL_MAP][_loc10_[_loc12_]].name;
                  _loc19_ = "<font color=\"#0000FF\"> <a href=\"event:L_MA|" + _loc10_[_loc12_] + "|" + _loc18_ + "\">[" + _loc18_ + "]</a></font>";
                  _loc24_.desc = _loc24_.desc.replace(_loc17_,_loc19_);
                  if(_loc12_ == 0)
                  {
                     _loc24_.map += _loc18_;
                  }
                  else
                  {
                     _loc24_.map += "," + _loc18_;
                  }
                  _loc12_++;
               }
               fbList.addItem(_loc24_);
            }
            for each(_loc3_ in _loc2_.LevelUp)
            {
               _loc25_ = new Object();
               _loc25_.name = _loc3_.@Name.toString();
               _loc25_.hard = parseInt(_loc3_.@Hard.toString());
               _loc25_.exp = parseInt(_loc3_.@Exp.toString());
               _loc25_.money = parseInt(_loc3_.@Money.toString());
               _loc25_.sx = parseInt(_loc3_.@Sx.toString());
               _loc25_.desc = _loc3_.@Description.toString();
               _loc25_.resCode = parseInt(_loc3_.@ResCode.toString());
               _loc25_.timeStr = TimeUtil.getTimeStr(_loc3_.@Time.toString());
               _loc6_ = _loc3_.@NID.toString();
               _loc9_ = _loc6_ == "" ? new Array() : _loc6_.split(",");
               _loc12_ = 0;
               while(_loc12_ < _loc9_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc14_ = "|npc" + _loc13_ + "|";
                  _loc15_ = GameData.d[GamePredef.TBL_NPC][_loc9_[_loc12_]].name;
                  _loc16_ = "<font color=\"#FF0000\"> <a href=\"event:L_N|" + _loc9_[_loc12_] + "|" + _loc15_ + "\">[" + _loc15_ + "]</a></font>";
                  _loc25_.desc = _loc25_.desc.replace(_loc14_,_loc16_);
                  _loc12_++;
               }
               levelUpActiveList.addItem(_loc25_);
            }
            for each(_loc3_ in _loc2_.EarnMoney)
            {
               _loc26_ = new Object();
               _loc26_.name = _loc3_.@Name.toString();
               _loc26_.hard = parseInt(_loc3_.@Hard.toString());
               _loc26_.exp = parseInt(_loc3_.@Exp.toString());
               _loc26_.money = parseInt(_loc3_.@Money.toString());
               _loc26_.resCode = parseInt(_loc3_.@ResCode.toString());
               _loc26_.desc = _loc3_.@Description.toString();
               _loc26_.timeStr = TimeUtil.getTimeStr(_loc3_.@Time.toString());
               _loc6_ = _loc3_.@NID.toString();
               _loc9_ = _loc6_ == "" ? new Array() : _loc6_.split(",");
               _loc12_ = 0;
               while(_loc12_ < _loc9_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc14_ = "|npc" + _loc13_ + "|";
                  _loc15_ = GameData.d[GamePredef.TBL_NPC][_loc9_[_loc12_]].name;
                  _loc16_ = "<font color=\"#FF0000\"> <a href=\"event:L_N|" + _loc9_[_loc12_] + "|" + _loc15_ + "\">[" + _loc15_ + "]</a></font>";
                  _loc26_.desc = _loc26_.desc.replace(_loc14_,_loc16_);
                  _loc12_++;
               }
               earnMoneyActiveList.addItem(_loc26_);
            }
            for each(_loc3_ in _loc2_.Treasure)
            {
               _loc27_ = new Object();
               _loc27_.name = _loc3_.@Name.toString();
               _loc27_.hard = parseInt(_loc3_.@Hard.toString());
               _loc27_.quality = parseInt(_loc3_.@Quality.toString());
               _loc27_.exp = parseInt(_loc3_.@Exp.toString());
               _loc27_.sx = parseInt(_loc3_.@Sx.toString());
               _loc27_.resCode = parseInt(_loc3_.@ResCode.toString());
               _loc27_.desc = _loc3_.@Description.toString();
               _loc27_.timeStr = TimeUtil.getTimeStr(_loc3_.@Time.toString());
               _loc7_ = _loc3_.@MID.toString();
               _loc6_ = _loc3_.@NID.toString();
               _loc9_ = _loc6_ == "" ? new Array() : _loc6_.split(",");
               _loc10_ = _loc7_ == "" ? new Array() : _loc7_.split(",");
               _loc12_ = 0;
               while(_loc12_ < _loc9_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc14_ = "|npc" + _loc13_ + "|";
                  _loc15_ = GameData.d[GamePredef.TBL_NPC][_loc9_[_loc12_]].name;
                  _loc16_ = "<font color=\"#FF0000\"> <a href=\"event:L_N|" + _loc9_[_loc12_] + "|" + _loc15_ + "\">[" + _loc15_ + "]</a></font>";
                  _loc27_.desc = _loc27_.desc.replace(_loc14_,_loc16_);
                  _loc12_++;
               }
               _loc12_ = 0;
               while(_loc12_ < _loc10_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc17_ = "|map" + _loc13_ + "|";
                  _loc18_ = GameData.d[GamePredef.TBL_MAP][_loc10_[_loc12_]].name;
                  _loc19_ = "<font color=\"#0000FF\"> <a href=\"event:L_MA|" + _loc10_[_loc12_] + "|" + _loc18_ + "\">[" + _loc18_ + "]</a></font>";
                  _loc27_.desc = _loc27_.desc.replace(_loc17_,_loc19_);
                  _loc12_++;
               }
               equiptActiveList.addItem(_loc27_);
            }
            for each(_loc3_ in _loc2_.Sports)
            {
               _loc28_ = new Object();
               _loc28_.name = _loc3_.@Name.toString();
               _loc28_.hard = parseInt(_loc3_.@Hard.toString());
               _loc28_.quality = parseInt(_loc3_.@Quality.toString());
               _loc28_.money = parseInt(_loc3_.@Money.toString());
               _loc28_.sx = parseInt(_loc3_.@Sx.toString());
               _loc28_.resCode = parseInt(_loc3_.@ResCode.toString());
               _loc28_.desc = _loc3_.@Description.toString();
               _loc28_.timeStr = TimeUtil.getTimeStr(_loc3_.@Time.toString());
               _loc7_ = _loc3_.@MID.toString();
               _loc6_ = _loc3_.@NID.toString();
               _loc9_ = _loc6_ == "" ? new Array() : _loc6_.split(",");
               _loc10_ = _loc7_ == "" ? new Array() : _loc7_.split(",");
               _loc12_ = 0;
               while(_loc12_ < _loc9_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc14_ = "|npc" + _loc13_ + "|";
                  _loc15_ = GameData.d[GamePredef.TBL_NPC][_loc9_[_loc12_]].name;
                  _loc16_ = "<font color=\"#FF0000\"> <a href=\"event:L_N|" + _loc9_[_loc12_] + "|" + _loc15_ + "\">[" + _loc15_ + "]</a></font>";
                  _loc28_.desc = _loc28_.desc.replace(_loc14_,_loc16_);
                  _loc12_++;
               }
               _loc12_ = 0;
               while(_loc12_ < _loc10_.length)
               {
                  _loc13_ = _loc12_ + 1;
                  _loc17_ = "|map" + _loc13_ + "|";
                  _loc18_ = GameData.d[GamePredef.TBL_MAP][_loc10_[_loc12_]].name;
                  _loc19_ = "<font color=\"#0000FF\"> <a href=\"event:L_MA|" + _loc10_[_loc12_] + "|" + _loc18_ + "\">[" + _loc18_ + "]</a></font>";
                  _loc28_.desc = _loc28_.desc.replace(_loc17_,_loc19_);
                  _loc12_++;
               }
               sportActiveList.addItem(_loc28_);
            }
            panelConfig_load = true;
            DG_active.dataProvider = activityItemList;
            DG_boss.dataProvider = groundBossList;
            DG_fb.dataProvider = fbList;
         }
         initDefaultViews();
      }
      
      private function _GameIntroPanel_DataGridColumn2_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn2 = _loc1_;
         _loc1_.width = 100;
         _loc1_.dataField = "NPC";
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn2",_GameIntroPanel_DataGridColumn2);
         return _loc1_;
      }
      
      public function ___GameIntroPanel_DragableCanvas1_creationComplete(param1:FlexEvent) : void
      {
         init();
      }
      
      public function set vb_sport(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._896341983vb_sport;
         if(_loc2_ !== param1)
         {
            this._896341983vb_sport = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"vb_sport",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_ClassFactory11_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = RendererItemArray;
         return _loc1_;
      }
      
      private function _GameIntroPanel_DataGridColumn29_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn29 = _loc1_;
         _loc1_.sortable = true;
         _loc1_.sortCompareFunction = sortConsumeAwardList;
         _loc1_.dataField = "key";
         _loc1_.width = 200;
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn29",_GameIntroPanel_DataGridColumn29);
         return _loc1_;
      }
      
      private function _GameIntroPanel_ClassFactory2_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = GameIntroPanel_inlineComponent2;
         _loc1_.properties = {"outerDocument":this};
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      private function get groundBossList() : ArrayCollection
      {
         return this._570251182groundBossList;
      }
      
      public function set getConsumeAwardBtn1(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._411634732getConsumeAwardBtn1;
         if(_loc2_ !== param1)
         {
            this._411634732getConsumeAwardBtn1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getConsumeAwardBtn1",_loc2_,param1));
         }
      }
      
      public function set getDiscountBtn(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1176746971getDiscountBtn;
         if(_loc2_ !== param1)
         {
            this._1176746971getDiscountBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getDiscountBtn",_loc2_,param1));
         }
      }
      
      public function set getConsumeAwardBtn2(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._411634733getConsumeAwardBtn2;
         if(_loc2_ !== param1)
         {
            this._411634733getConsumeAwardBtn2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getConsumeAwardBtn2",_loc2_,param1));
         }
      }
      
      public function set getConsumeAwardBtn3(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._411634734getConsumeAwardBtn3;
         if(_loc2_ !== param1)
         {
            this._411634734getConsumeAwardBtn3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getConsumeAwardBtn3",_loc2_,param1));
         }
      }
      
      public function set getConsumeAwardBtn4(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._411634735getConsumeAwardBtn4;
         if(_loc2_ !== param1)
         {
            this._411634735getConsumeAwardBtn4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getConsumeAwardBtn4",_loc2_,param1));
         }
      }
      
      public function set getConsumeAwardBtn5(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._411634736getConsumeAwardBtn5;
         if(_loc2_ !== param1)
         {
            this._411634736getConsumeAwardBtn5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getConsumeAwardBtn5",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get xmlActivity() : XML
      {
         return this._58843066xmlActivity;
      }
      
      public function __actBtn1_click(param1:MouseEvent) : void
      {
         getActAward(param1);
      }
      
      private function set nextConti(param1:int) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1191222340nextConti;
         if(_loc2_ !== param1)
         {
            this._1191222340nextConti = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nextConti",_loc2_,param1));
         }
      }
      
      private function onGetFestToday(param1:Object) : void
      {
         var _loc2_:Object = null;
         if(param1.id > 0)
         {
            _loc2_ = GameData.d[GamePredef.TBL_FEAST][param1.id];
            if(Boolean(param1.data) && Boolean(param1.data.aw))
            {
               _loc2_ = param1.data;
            }
            if(_loc2_)
            {
               if(param1.enable == 1)
               {
                  festSlot.giid = _loc2_.aw;
                  getFestBtn.enabled = true;
               }
               ta_festDesc.text = _loc2_.inf;
               ta_festDesc.visible = true;
               ta_festDesc.content.verticalScrollPolicy = "off";
               ta_festDesc.content.horizontalScrollPolicy = "off";
               currentFestTxt.text = Language.ACTIVEPANEL_S[4].toString().replace("{festv.na}",_loc2_.na);
               currentFestTxt.y = 230;
               Btn_AllFest.y = 228;
               lb_festdesc.y = 320;
            }
            else
            {
               currentFestTxt.text = Language.ACTIVEPANEL_S[5];
               currentFestTxt.y = 261;
               Btn_AllFest.y = 260;
               lb_festdesc.y = 314;
            }
         }
         else
         {
            ta_festDesc.visible = false;
            currentFestTxt.text = Language.ACTIVEPANEL_S[5];
            currentFestTxt.y = 261;
            Btn_AllFest.y = 260;
            lb_festdesc.y = 314;
         }
      }
      
      public function set xmlActivity(param1:XML) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._58843066xmlActivity;
         if(_loc2_ !== param1)
         {
            this._58843066xmlActivity = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"xmlActivity",_loc2_,param1));
         }
      }
      
      private function initFestToday() : void
      {
         _core.remote.call("getCurrentFeast",new Responder(onGetFestToday));
      }
      
      public function onSerchForGift(param1:Boolean) : void
      {
         var _loc2_:Object = null;
         if(param1)
         {
            _itemIcon = new Image();
            _loc2_ = _core.getTemplateData(GamePredef.TBL_ITEM_TEMPLATE,2059,false);
            if(_loc2_)
            {
               _itemIcon.source = ResManager.getIconUrl(_loc2_.iconCode);
               ResManager.setColorCode(_itemIcon,_loc2_.colorCode);
               i8.addChild(_itemIcon);
            }
         }
      }
      
      public function __DG_active_itemClick(param1:ListEvent) : void
      {
         onActItemClickHandler(param1);
      }
      
      private function onDiaryItemClickHandler(param1:ListEvent) : void
      {
      }
      
      private function _GameIntroPanel_RadioButtonGroup1_i() : RadioButtonGroup
      {
         var _loc1_:RadioButtonGroup = null;
         _loc1_ = new RadioButtonGroup();
         rgActives = _loc1_;
         _loc1_.addEventListener("itemClick",__rgActives_itemClick);
         _loc1_.initialized(this,"rgActives");
         return _loc1_;
      }
      
      public function set noticeBtn0(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1269814196noticeBtn0;
         if(_loc2_ !== param1)
         {
            this._1269814196noticeBtn0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"noticeBtn0",_loc2_,param1));
         }
      }
      
      public function set noticeBtn1(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1269814195noticeBtn1;
         if(_loc2_ !== param1)
         {
            this._1269814195noticeBtn1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"noticeBtn1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get actAward0() : ItemSlot
      {
         return this._939851611actAward0;
      }
      
      [Bindable(event="propertyChange")]
      public function get actAward1() : ItemSlot
      {
         return this._939851610actAward1;
      }
      
      [Bindable(event="propertyChange")]
      public function get actAward2() : ItemSlot
      {
         return this._939851609actAward2;
      }
      
      [Bindable(event="propertyChange")]
      public function get actAward3() : ItemSlot
      {
         return this._939851608actAward3;
      }
      
      [Bindable(event="propertyChange")]
      public function get actAward4() : ItemSlot
      {
         return this._939851607actAward4;
      }
      
      private function carItemShow(param1:int = 0) : void
      {
         var _loc5_:Object = null;
         carStyle = param1;
         selectACar.selected = param1 == 0;
         selectBCar.selected = param1 == 1;
         var _loc2_:Boolean = false;
         var _loc3_:Boolean = false;
         var _loc4_:ArrayCollection = new ArrayCollection();
         for each(_loc5_ in pointsCar)
         {
            if(_loc5_)
            {
               if(!_loc2_ && _loc5_.group == 0)
               {
                  _loc2_ = true;
               }
               if(!_loc3_ && _loc5_.group == 1)
               {
                  _loc3_ = true;
               }
               if(_loc5_.group == null || _loc5_.group == carStyle)
               {
                  _loc4_.addItem(_loc5_);
               }
            }
         }
         if(_loc2_ && _loc3_)
         {
            selectACar.visible = true;
            selectBCar.visible = true;
            selectACar.enabled = true;
            selectBCar.enabled = true;
         }
         else
         {
            selectACar.visible = false;
            selectBCar.visible = false;
            selectACar.enabled = false;
            selectBCar.enabled = false;
         }
         trolleyDG.dataProvider = _loc4_;
      }
      
      [Bindable(event="propertyChange")]
      public function get getConsumeAwardBtn() : BasicDelayButton
      {
         return this._1233647451getConsumeAwardBtn;
      }
      
      private function itemShow(param1:int = 0) : void
      {
         var _loc5_:Object = null;
         itemShowStyle = param1;
         selectA.selected = param1 == 0;
         selectB.selected = param1 == 1;
         var _loc2_:Boolean = false;
         var _loc3_:Boolean = false;
         var _loc4_:ArrayCollection = new ArrayCollection();
         for each(_loc5_ in points)
         {
            if(_loc5_)
            {
               if(!_loc2_ && _loc5_.group == 0)
               {
                  _loc2_ = true;
               }
               if(!_loc3_ && _loc5_.group == 1)
               {
                  _loc3_ = true;
               }
               if(_loc5_.group == null || _loc5_.group == itemShowStyle)
               {
                  _loc4_.addItem(_loc5_);
               }
            }
         }
         if(_loc2_ && _loc3_)
         {
            selectA.visible = true;
            selectB.visible = true;
            selectA.enabled = true;
            selectB.enabled = true;
         }
         else
         {
            selectA.visible = false;
            selectB.visible = false;
            selectA.enabled = false;
            selectB.enabled = false;
         }
         cashDG.dataProvider = _loc4_;
      }
      
      private function _GameIntroPanel_DataGridColumn16_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn16 = _loc1_;
         _loc1_.dataField = "binded";
         _loc1_.labelFunction = pointAwardBinded;
         _loc1_.width = 80;
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn16",_GameIntroPanel_DataGridColumn16);
         return _loc1_;
      }
      
      private function set groundBossList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._570251182groundBossList;
         if(_loc2_ !== param1)
         {
            this._570251182groundBossList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"groundBossList",_loc2_,param1));
         }
      }
      
      private function timeLimitCheck(param1:Object, param2:DataGridColumn) : String
      {
         return param1.start == undefined || param1.start == 0 ? Language.GAMEPREDEF_S[1] : Language.GAMEPREDEF_S[0];
      }
      
      [Bindable(event="propertyChange")]
      public function get factor1() : RoundedLabel
      {
         return this._1091882814factor1;
      }
      
      [Bindable(event="propertyChange")]
      public function get factor2() : RoundedLabel
      {
         return this._1091882813factor2;
      }
      
      private function changeActivesArr(param1:ItemClickEvent) : void
      {
         var _loc2_:* = undefined;
         if(param1.index == 0)
         {
            DG_active.dataProvider = activityItemList;
         }
         else
         {
            enableActiveList.removeAll();
            for(_loc2_ in activityItemList)
            {
               if(activityItemList.getItemAt(_loc2_).Level <= _core.player.level)
               {
                  enableActiveList.addItem(activityItemList.getItemAt(_loc2_));
               }
            }
            DG_active.dataProvider = enableActiveList;
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get factor0() : RoundedLabel
      {
         return this._1091882815factor0;
      }
      
      private function _GameIntroPanel_DataGridColumn27_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn27 = _loc1_;
         _loc1_.sortable = true;
         _loc1_.sortCompareFunction = sortConsumeAwardList;
         _loc1_.dataField = "key";
         _loc1_.width = 200;
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn27",_GameIntroPanel_DataGridColumn27);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get factor4() : RoundedLabel
      {
         return this._1091882811factor4;
      }
      
      public function __DG_fb_itemClick(param1:ListEvent) : void
      {
         onFbItemClickHandler(param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get factor3() : RoundedLabel
      {
         return this._1091882812factor3;
      }
      
      public function __getDiscountBtn_click(param1:MouseEvent) : void
      {
         buyDiscountGift();
      }
      
      public function __getConsumeAwardBtn5_click(param1:MouseEvent) : void
      {
         getStageConsumeAward(5);
      }
      
      public function ___GameIntroPanel_Canvas45_creationComplete(param1:FlexEvent) : void
      {
         loadSystemInfo();
      }
      
      private function initDailyAct() : void
      {
         _core.remote.call("getTodayOnlineTime",new Responder(onGetTodayOnlineTime));
      }
      
      private function _GameIntroPanel_DataGridColumn38_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn38 = _loc1_;
         _loc1_.width = 65;
         _loc1_.dataField = "_numStr";
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn38",_GameIntroPanel_DataGridColumn38);
         return _loc1_;
      }
      
      override public function set visible(param1:Boolean) : void
      {
         super.visible = param1;
         closeTimer();
         if(param1)
         {
            initLoginAward();
            if(vs.selectedIndex == 9)
            {
               initDailyAct();
            }
         }
      }
      
      public function autoClickForWordMsg(param1:int) : void
      {
         var _loc2_:* = undefined;
         tabBtnClick(0);
         for(_loc2_ in activityItemList)
         {
            if(activityItemList.getItemAt(_loc2_).idx == param1)
            {
               DG_active.selectedIndex = _loc2_;
               DG_active.scrollToIndex(_loc2_);
               activityDescription = "<font color=\'#FFFFFF\'>" + DG_active.selectedItem.Description + "</font>";
               break;
            }
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get actBtn2() : BasicGlowButton
      {
         return this._1162960632actBtn2;
      }
      
      [Bindable(event="propertyChange")]
      public function get actBtn3() : BasicGlowButton
      {
         return this._1162960631actBtn3;
      }
      
      [Bindable(event="propertyChange")]
      public function get DG_diary() : DataGrid
      {
         return this._344383225DG_diary;
      }
      
      public function __rgActives_itemClick(param1:ItemClickEvent) : void
      {
         changeActivesArr(param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get actBtn1() : BasicGlowButton
      {
         return this._1162960633actBtn1;
      }
      
      public function __selectBCar_click(param1:MouseEvent) : void
      {
         carItemShow(1);
      }
      
      [Bindable(event="propertyChange")]
      public function get actBtn4() : BasicGlowButton
      {
         return this._1162960630actBtn4;
      }
      
      public function set ti_tz(param1:TextInput) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._110351504ti_tz;
         if(_loc2_ !== param1)
         {
            this._110351504ti_tz = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ti_tz",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get actBtn0() : BasicGlowButton
      {
         return this._1162960634actBtn0;
      }
      
      private function _GameIntroPanel_DataGridColumn14_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn14 = _loc1_;
         _loc1_.dataField = "key";
         _loc1_.width = 110;
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn14",_GameIntroPanel_DataGridColumn14);
         return _loc1_;
      }
      
      private function doBuyPet(param1:Boolean) : void
      {
         var bagpanel:Object = null;
         var view:ConsumPanel = null;
         var gold:int = 0;
         var func:Function = null;
         var showString:String = null;
         var result:Boolean = param1;
         if(result)
         {
            if(!seletedItem.shopSlot)
            {
               return;
            }
            bagpanel = _core.view.getUI(ViewManager.PANEL_BAG);
            if(Boolean(bagpanel) && Boolean(bagpanel.goldSelected))
            {
               bagpanel.goldLockFlag = false;
            }
            view = ConsumPanel(_core.view.getUI(ViewManager.MAIN_CONSUMP));
            gold = int(seletedItem.shopSlot.gold);
            if(seletedItem.shopSlot.id)
            {
               func = function(param1:CloseEvent):void
               {
                  if(param1.detail == Alert.YES)
                  {
                     _core.remote.call("buySystemItemClient",new Responder(onBuyDisc),seletedItem.shopSlot.id,1);
                  }
               };
               showString = Language.ACTIVEPANEL_S[2];
               showString = showString.replace("{gold}",gold);
               showString = showString.replace("{selectedName}",selectedName);
               Alert.show(showString,Language.ACTIVEPANEL_S[3],Alert.YES | Alert.NO,this,func);
            }
         }
      }
      
      public function ___GameIntroPanel_RoundedButton3_click(param1:MouseEvent) : void
      {
         _core.view.changeVisible(ViewManager.PANEL_EXCHANGE);
      }
      
      [Bindable(event="propertyChange")]
      public function get vb_eqt() : VBox
      {
         return this._823291595vb_eqt;
      }
      
      public function set actAward0(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._939851611actAward0;
         if(_loc2_ !== param1)
         {
            this._939851611actAward0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"actAward0",_loc2_,param1));
         }
      }
      
      private function set petItemList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._32480112petItemList;
         if(_loc2_ !== param1)
         {
            this._32480112petItemList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"petItemList",_loc2_,param1));
         }
      }
      
      public function set actAward2(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._939851609actAward2;
         if(_loc2_ !== param1)
         {
            this._939851609actAward2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"actAward2",_loc2_,param1));
         }
      }
      
      private function onGetFlagDisc(param1:Object) : void
      {
         if(!param1 || param1 <= 0)
         {
            getDiscountBtn.enabled = false;
            return;
         }
         var _loc2_:Object = GameData.d[GamePredef.TBL_PLAN][param1];
         if(_loc2_)
         {
            DiscountSlot.type = _loc2_.ti;
            DiscountSlot.giid = _loc2_.ii;
            DiscountSlot.stackNum = _loc2_.n;
            getDiscountBtn.enabled = true;
         }
      }
      
      public function set getConsumeAwardBtn(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1233647451getConsumeAwardBtn;
         if(_loc2_ !== param1)
         {
            this._1233647451getConsumeAwardBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getConsumeAwardBtn",_loc2_,param1));
         }
      }
      
      public function set actAward1(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._939851610actAward1;
         if(_loc2_ !== param1)
         {
            this._939851610actAward1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"actAward1",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_DataGridColumn25_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn25 = _loc1_;
         _loc1_.sortable = true;
         _loc1_.sortCompareFunction = sortConsumeAwardList;
         _loc1_.dataField = "key";
         _loc1_.width = 200;
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn25",_GameIntroPanel_DataGridColumn25);
         return _loc1_;
      }
      
      public function set actAward4(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._939851607actAward4;
         if(_loc2_ !== param1)
         {
            this._939851607actAward4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"actAward4",_loc2_,param1));
         }
      }
      
      public function set actAward3(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._939851608actAward3;
         if(_loc2_ !== param1)
         {
            this._939851608actAward3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"actAward3",_loc2_,param1));
         }
      }
      
      private function buyContiGift() : void
      {
         var bagpanel:* = _core.view.getUI(ViewManager.PANEL_BAG);
         var func:Function = function(param1:String):void
         {
            _core.remote.call("unlockMoney",new Responder(doBuyContiGift),MD5.hash(param1));
         };
         if(bagpanel.goldDisable())
         {
            _core.view.getUI(ViewManager.PANEL_INPUT).showInput(Language.DELETE_BY_PASS[0],Language.ACTIVEPANEL_S[38],func);
         }
         else
         {
            doBuyContiGift(true);
         }
      }
      
      [Bindable(event="propertyChange")]
      private function get consumeAcMsg() : String
      {
         return this._885700253consumeAcMsg;
      }
      
      public function ___GameIntroPanel_Canvas27_show(param1:FlexEvent) : void
      {
         initConsumeAward();
      }
      
      [Bindable(event="propertyChange")]
      private function get activityDescription() : String
      {
         return this._975828627activityDescription;
      }
      
      [Bindable(event="propertyChange")]
      private function get continueDay() : int
      {
         return this._1132705419continueDay;
      }
      
      private function _GameIntroPanel_DataGridColumn36_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn36 = _loc1_;
         _loc1_.width = 150;
         _loc1_.dataField = "name";
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory15_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn36",_GameIntroPanel_DataGridColumn36);
         return _loc1_;
      }
      
      public function __tabBtn4_click(param1:MouseEvent) : void
      {
         tabBtnClick(4);
      }
      
      public function set factor0(param1:RoundedLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091882815factor0;
         if(_loc2_ !== param1)
         {
            this._1091882815factor0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"factor0",_loc2_,param1));
         }
      }
      
      private function getLoginGift() : void
      {
         if(Boolean(dailySlot.giid) && dailySlot.giid > 0)
         {
            _core.remote.call("getLoginAward",new Responder(onGetDailyAward));
         }
      }
      
      public function __ti_mouseDown(param1:MouseEvent) : void
      {
         param1.stopImmediatePropagation();
      }
      
      public function set factor2(param1:RoundedLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091882813factor2;
         if(_loc2_ !== param1)
         {
            this._1091882813factor2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"factor2",_loc2_,param1));
         }
      }
      
      public function set factor3(param1:RoundedLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091882812factor3;
         if(_loc2_ !== param1)
         {
            this._1091882812factor3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"factor3",_loc2_,param1));
         }
      }
      
      public function set factor4(param1:RoundedLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091882811factor4;
         if(_loc2_ !== param1)
         {
            this._1091882811factor4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"factor4",_loc2_,param1));
         }
      }
      
      public function set factor1(param1:RoundedLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091882814factor1;
         if(_loc2_ !== param1)
         {
            this._1091882814factor1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"factor1",_loc2_,param1));
         }
      }
      
      private function doBuyContiGift(param1:Boolean) : void
      {
         var bagpanel:Object = null;
         var shopSlot:Object = null;
         var i:int = 0;
         var func:Function = null;
         var item:Object = null;
         var showString:String = null;
         var result:Boolean = param1;
         if(result)
         {
            bagpanel = _core.view.getUI(ViewManager.PANEL_BAG);
            if(Boolean(bagpanel) && Boolean(bagpanel.goldSelected))
            {
               bagpanel.goldLockFlag = false;
            }
            shopSlot = new Object();
            i = 0;
            while(i <= GameData.d[GamePredef.TBL_SHOP_SLOT].length)
            {
               if(Boolean(GameData.d[GamePredef.TBL_SHOP_SLOT][i] && GameData.d[GamePredef.TBL_SHOP_SLOT][i].type == contiSlot.type && GameData.d[GamePredef.TBL_SHOP_SLOT][i].itemId == contiSlot.giid && GameData.d[GamePredef.TBL_SHOP_SLOT][i].st != 5 && GameData.d[GamePredef.TBL_SHOP_SLOT][i].money <= 0) && Boolean(GameData.d[GamePredef.TBL_SHOP_SLOT][i].gold > 0) && GameData.d[GamePredef.TBL_SHOP_SLOT][i].sid != GamePredef.VIP_SHOP_ID)
               {
                  shopSlot = GameData.d[GamePredef.TBL_SHOP_SLOT][i];
                  break;
               }
               i++;
            }
            if(shopSlot.id)
            {
               func = function(param1:CloseEvent):void
               {
                  if(param1.detail == Alert.YES)
                  {
                     _core.remote.call("buyContiGift",new Responder(onBuyConti),shopSlot.id);
                  }
               };
               item = GameData.d[contiSlot.type][contiSlot.giid];
               if(item)
               {
                  showString = Language.ACTIVEPANEL_S[7];
                  if(shopSlot.gold > 0)
                  {
                     showString = showString.replace("{shopSlot.gold}",shopSlot.gold);
                     showString = showString.replace("{item.name}",item.name);
                  }
                  else
                  {
                     showString = showString.replace("{shopSlot.gold}",item.gold);
                     showString = showString.replace("{item.name}",item.name);
                  }
                  Alert.show(showString,"",Alert.YES | Alert.NO,this,func);
               }
            }
         }
      }
      
      public function showStagePlatform(param1:int) : void
      {
         vs_stageConsume.selectedIndex = param1;
      }
      
      private function _GameIntroPanel_bindingsSetup() : Array
      {
         var result:Array = null;
         var binding:Binding = null;
         result = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[0];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            panelTitle.text = param1;
         },"panelTitle.text");
         result[0] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[1];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn0.label = param1;
         },"tabBtn0.label");
         result[1] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[2];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn1.label = param1;
         },"tabBtn1.label");
         result[2] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn2.label = param1;
         },"tabBtn2.label");
         result[3] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[4];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn3.label = param1;
         },"tabBtn3.label");
         result[4] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[24];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn4.label = param1;
         },"tabBtn4.label");
         result[5] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[28];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn5.label = param1;
         },"tabBtn5.label");
         result[6] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[5];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn6.label = param1;
         },"tabBtn6.label");
         result[7] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[6];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn7.label = param1;
         },"tabBtn7.label");
         result[8] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[8];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn8.label = param1;
         },"tabBtn8.label");
         result[9] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[31];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn9.label = param1;
         },"tabBtn9.label");
         result[10] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[42];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn10.label = param1;
         },"tabBtn10.label");
         result[11] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[9];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RadioButton1.label = param1;
         },"_GameIntroPanel_RadioButton1.label");
         result[12] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[10];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RadioButton2.label = param1;
         },"_GameIntroPanel_RadioButton2.label");
         result[13] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[27];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn1.headerText = param1;
         },"_GameIntroPanel_DataGridColumn1.headerText");
         result[14] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[28];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn2.headerText = param1;
         },"_GameIntroPanel_DataGridColumn2.headerText");
         result[15] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[29];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn3.headerText = param1;
         },"_GameIntroPanel_DataGridColumn3.headerText");
         result[16] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[52];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn4.headerText = param1;
         },"_GameIntroPanel_DataGridColumn4.headerText");
         result[17] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[30];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn5.headerText = param1;
         },"_GameIntroPanel_DataGridColumn5.headerText");
         result[18] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = activityDescription;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_LinkTextArea1.htmlText = param1;
         },"_GameIntroPanel_LinkTextArea1.htmlText");
         result[19] = binding;
         binding = new Binding(this,function():Object
         {
            return petItemList;
         },function(param1:Object):void
         {
            petDataList.dataProvider = param1;
         },"petDataList.dataProvider");
         result[20] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.PETPANEL_U[12];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RoundedLabel2.text = param1;
         },"_GameIntroPanel_RoundedLabel2.text");
         result[21] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.PETPANEL_U[13];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RoundedLabel3.text = param1;
         },"_GameIntroPanel_RoundedLabel3.text");
         result[22] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.PETPANEL_U[14];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RoundedLabel4.text = param1;
         },"_GameIntroPanel_RoundedLabel4.text");
         result[23] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.PETPANEL_U[15];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RoundedLabel5.text = param1;
         },"_GameIntroPanel_RoundedLabel5.text");
         result[24] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.PETPANEL_U[16];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RoundedLabel6.text = param1;
         },"_GameIntroPanel_RoundedLabel6.text");
         result[25] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.PET_PENTAGON;
         },function(param1:Object):void
         {
            _GameIntroPanel_Image4.source = param1;
         },"_GameIntroPanel_Image4.source");
         result[26] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.CHARSELECTCANVAS_U[17];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            factor0.text = param1;
         },"factor0.text");
         result[27] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT4];
         },function(param1:Array):void
         {
            factor0.filters = param1;
         },"factor0.filters");
         result[28] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.CHARSELECTCANVAS_U[18];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            factor1.text = param1;
         },"factor1.text");
         result[29] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT4];
         },function(param1:Array):void
         {
            factor1.filters = param1;
         },"factor1.filters");
         result[30] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.CHARSELECTCANVAS_U[19];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            factor2.text = param1;
         },"factor2.text");
         result[31] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT4];
         },function(param1:Array):void
         {
            factor2.filters = param1;
         },"factor2.filters");
         result[32] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.CHARSELECTCANVAS_U[20];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            factor3.text = param1;
         },"factor3.text");
         result[33] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT4];
         },function(param1:Array):void
         {
            factor3.filters = param1;
         },"factor3.filters");
         result[34] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.CHARSELECTCANVAS_U[21];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            factor4.text = param1;
         },"factor4.text");
         result[35] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_ROUNDED_TEXT4];
         },function(param1:Array):void
         {
            factor4.filters = param1;
         },"factor4.filters");
         result[36] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[25];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RoundedLabel12.text = param1;
         },"_GameIntroPanel_RoundedLabel12.text");
         result[37] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_S[0];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RoundedLabel12.toolTip = param1;
         },"_GameIntroPanel_RoundedLabel12.toolTip");
         result[38] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[1];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicGlowButton12.label = param1;
         },"_GameIntroPanel_BasicGlowButton12.label");
         result[39] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[2];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicGlowButton13.label = param1;
         },"_GameIntroPanel_BasicGlowButton13.label");
         result[40] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[11];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn6.headerText = param1;
         },"_GameIntroPanel_DataGridColumn6.headerText");
         result[41] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[12];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn7.headerText = param1;
         },"_GameIntroPanel_DataGridColumn7.headerText");
         result[42] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[14];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn8.headerText = param1;
         },"_GameIntroPanel_DataGridColumn8.headerText");
         result[43] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[15];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn9.headerText = param1;
         },"_GameIntroPanel_DataGridColumn9.headerText");
         result[44] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[11];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn10.headerText = param1;
         },"_GameIntroPanel_DataGridColumn10.headerText");
         result[45] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[12];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn11.headerText = param1;
         },"_GameIntroPanel_DataGridColumn11.headerText");
         result[46] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[13];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn12.headerText = param1;
         },"_GameIntroPanel_DataGridColumn12.headerText");
         result[47] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[14];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn13.headerText = param1;
         },"_GameIntroPanel_DataGridColumn13.headerText");
         result[48] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[29];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RadioButton3.label = param1;
         },"_GameIntroPanel_RadioButton3.label");
         result[49] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[30];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RadioButton4.label = param1;
         },"_GameIntroPanel_RadioButton4.label");
         result[50] = binding;
         binding = new Binding(this,function():Object
         {
            return flListItemArr;
         },function(param1:Object):void
         {
            List_fl.dataProvider = param1;
         },"List_fl.dataProvider");
         result[51] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getGiftBtn.label = param1;
         },"getGiftBtn.label");
         result[52] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[4];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getDiscountBtn.label = param1;
         },"getDiscountBtn.label");
         result[53] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[4];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getContiBtn.label = param1;
         },"getContiBtn.label");
         result[54] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getFestBtn.label = param1;
         },"getFestBtn.label");
         result[55] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[9];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_IntroText1.text = param1;
         },"_GameIntroPanel_IntroText1.text");
         result[56] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[10];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_IntroText2.text = param1;
         },"_GameIntroPanel_IntroText2.text");
         result[57] = binding;
         binding = new Binding(this,function():int
         {
            return GamePredef.TBL_ITEM_TEMPLATE;
         },function(param1:int):void
         {
            dailySlot.type = param1;
         },"dailySlot.type");
         result[58] = binding;
         binding = new Binding(this,function():int
         {
            return GamePredef.TBL_ITEM_TEMPLATE;
         },function(param1:int):void
         {
            festSlot.type = param1;
         },"festSlot.type");
         result[59] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[11];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            Btn_AllFest.label = param1;
         },"Btn_AllFest.label");
         result[60] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[12];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            lb_festdesc.text = param1;
         },"lb_festdesc.text");
         result[61] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[13].toString().replace("{continueDay}",continueDay);
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DescriptionLabel3.text = param1;
         },"_GameIntroPanel_DescriptionLabel3.text");
         result[62] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[14].toString().replace("{nextConti}",nextConti);
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DescriptionLabel4.text = param1;
         },"_GameIntroPanel_DescriptionLabel4.text");
         result[63] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[15];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_IntroText4.text = param1;
         },"_GameIntroPanel_IntroText4.text");
         result[64] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[16];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton1.label = param1;
         },"_GameIntroPanel_BasicTxtButton1.label");
         result[65] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[17];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton2.label = param1;
         },"_GameIntroPanel_BasicTxtButton2.label");
         result[66] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[18];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton3.label = param1;
         },"_GameIntroPanel_BasicTxtButton3.label");
         result[67] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[19];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton4.label = param1;
         },"_GameIntroPanel_BasicTxtButton4.label");
         result[68] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.AWARDALL_S[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getAwardsByCode.label = param1;
         },"getAwardsByCode.label");
         result[69] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.AWARDALL_S[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getAwardsFromNet.label = param1;
         },"getAwardsFromNet.label");
         result[70] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.SYSTEMSHOPPANEL_S[14];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicDelayButton3.toolTip = param1;
         },"_GameIntroPanel_BasicDelayButton3.toolTip");
         result[71] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.AWARDALL_S[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicDelayButton3.label = param1;
         },"_GameIntroPanel_BasicDelayButton3.label");
         result[72] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.AWARDALL_S[0];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_IntroText5.text = param1;
         },"_GameIntroPanel_IntroText5.text");
         result[73] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.AWARDALL_S[1];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_IntroText6.text = param1;
         },"_GameIntroPanel_IntroText6.text");
         result[74] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.AWARDALL_S[2];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_IntroText7.text = param1;
         },"_GameIntroPanel_IntroText7.text");
         result[75] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[34];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn14.headerText = param1;
         },"_GameIntroPanel_DataGridColumn14.headerText");
         result[76] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[35];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn15.headerText = param1;
         },"_GameIntroPanel_DataGridColumn15.headerText");
         result[77] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[55];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn16.headerText = param1;
         },"_GameIntroPanel_DataGridColumn16.headerText");
         result[78] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn17.headerText = param1;
         },"_GameIntroPanel_DataGridColumn17.headerText");
         result[79] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[59];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn18.headerText = param1;
         },"_GameIntroPanel_DataGridColumn18.headerText");
         result[80] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[69];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_LinkButton2.label = param1;
         },"_GameIntroPanel_LinkButton2.label");
         result[81] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[58];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DescriptionLabel5.text = param1;
         },"_GameIntroPanel_DescriptionLabel5.text");
         result[82] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[78];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            selectA.label = param1;
         },"selectA.label");
         result[83] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[79];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            selectB.label = param1;
         },"selectB.label");
         result[84] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[37];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_RoundedButton3.label = param1;
         },"_GameIntroPanel_RoundedButton3.label");
         result[85] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[39];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn19.headerText = param1;
         },"_GameIntroPanel_DataGridColumn19.headerText");
         result[86] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[55];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn20.headerText = param1;
         },"_GameIntroPanel_DataGridColumn20.headerText");
         result[87] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn21.headerText = param1;
         },"_GameIntroPanel_DataGridColumn21.headerText");
         result[88] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[59];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn22.headerText = param1;
         },"_GameIntroPanel_DataGridColumn22.headerText");
         result[89] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[78];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            selectACar.label = param1;
         },"selectACar.label");
         result[90] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[79];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            selectBCar.label = param1;
         },"selectBCar.label");
         result[91] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.SYSTEMSHOPPANEL_U[25];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            toCar.label = param1;
         },"toCar.label");
         result[92] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[70];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_LinkButton3.label = param1;
         },"_GameIntroPanel_LinkButton3.label");
         result[93] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[58];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DescriptionLabel6.text = param1;
         },"_GameIntroPanel_DescriptionLabel6.text");
         result[94] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[61];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn23.headerText = param1;
         },"_GameIntroPanel_DataGridColumn23.headerText");
         result[95] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn24.headerText = param1;
         },"_GameIntroPanel_DataGridColumn24.headerText");
         result[96] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = consumeAcMsg;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            consumeActDate.text = param1;
         },"consumeActDate.text");
         result[97] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getConsumeAwardBtn.label = param1;
         },"getConsumeAwardBtn.label");
         result[98] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[48];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            StageConsumeBtn0.label = param1;
         },"StageConsumeBtn0.label");
         result[99] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[49];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            StageConsumeBtn1.label = param1;
         },"StageConsumeBtn1.label");
         result[100] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[50];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            StageConsumeBtn2.label = param1;
         },"StageConsumeBtn2.label");
         result[101] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[51];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            StageConsumeBtn3.label = param1;
         },"StageConsumeBtn3.label");
         result[102] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[52];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            StageConsumeBtn4.label = param1;
         },"StageConsumeBtn4.label");
         result[103] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[53];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            StageConsumeBtn5.label = param1;
         },"StageConsumeBtn5.label");
         result[104] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[61];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn25.headerText = param1;
         },"_GameIntroPanel_DataGridColumn25.headerText");
         result[105] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn26.headerText = param1;
         },"_GameIntroPanel_DataGridColumn26.headerText");
         result[106] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = consumeAcMsg0;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            consumeActDate0.text = param1;
         },"consumeActDate0.text");
         result[107] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getStageConsumeAwardBtn0.label = param1;
         },"getStageConsumeAwardBtn0.label");
         result[108] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[61];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn27.headerText = param1;
         },"_GameIntroPanel_DataGridColumn27.headerText");
         result[109] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn28.headerText = param1;
         },"_GameIntroPanel_DataGridColumn28.headerText");
         result[110] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = consumeAcMsg1;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            consumeActDate1.text = param1;
         },"consumeActDate1.text");
         result[111] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getConsumeAwardBtn1.label = param1;
         },"getConsumeAwardBtn1.label");
         result[112] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[61];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn29.headerText = param1;
         },"_GameIntroPanel_DataGridColumn29.headerText");
         result[113] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn30.headerText = param1;
         },"_GameIntroPanel_DataGridColumn30.headerText");
         result[114] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = consumeAcMsg2;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            consumeActDate2.text = param1;
         },"consumeActDate2.text");
         result[115] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getConsumeAwardBtn2.label = param1;
         },"getConsumeAwardBtn2.label");
         result[116] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[61];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn31.headerText = param1;
         },"_GameIntroPanel_DataGridColumn31.headerText");
         result[117] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn32.headerText = param1;
         },"_GameIntroPanel_DataGridColumn32.headerText");
         result[118] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = consumeAcMsg3;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            consumeActDate3.text = param1;
         },"consumeActDate3.text");
         result[119] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getConsumeAwardBtn3.label = param1;
         },"getConsumeAwardBtn3.label");
         result[120] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[61];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn33.headerText = param1;
         },"_GameIntroPanel_DataGridColumn33.headerText");
         result[121] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn34.headerText = param1;
         },"_GameIntroPanel_DataGridColumn34.headerText");
         result[122] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = consumeAcMsg4;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            consumeActDate4.text = param1;
         },"consumeActDate4.text");
         result[123] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getConsumeAwardBtn4.label = param1;
         },"getConsumeAwardBtn4.label");
         result[124] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_S[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn35.headerText = param1;
         },"_GameIntroPanel_DataGridColumn35.headerText");
         result[125] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = consumeAcMsg5;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            consumeActDate5.text = param1;
         },"consumeActDate5.text");
         result[126] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.ACTIVEPANEL_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            getConsumeAwardBtn5.label = param1;
         },"getConsumeAwardBtn5.label");
         result[127] = binding;
         binding = new Binding(this,function():Object
         {
            return diaryList;
         },function(param1:Object):void
         {
            DG_diary.dataProvider = param1;
         },"DG_diary.dataProvider");
         result[128] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[32];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn36.headerText = param1;
         },"_GameIntroPanel_DataGridColumn36.headerText");
         result[129] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[34];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn37.headerText = param1;
         },"_GameIntroPanel_DataGridColumn37.headerText");
         result[130] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[33];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_DataGridColumn38.headerText = param1;
         },"_GameIntroPanel_DataGridColumn38.headerText");
         result[131] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[39];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton5.label = param1;
         },"_GameIntroPanel_BasicTxtButton5.label");
         result[132] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton6.text = param1;
         },"_GameIntroPanel_BasicTxtButton6.text");
         result[133] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[43];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton8.text = param1;
         },"_GameIntroPanel_BasicTxtButton8.text");
         result[134] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[37].replace("{num}",30);
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton10.text = param1;
         },"_GameIntroPanel_BasicTxtButton10.text");
         result[135] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[38];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            actBtn0.label = param1;
         },"actBtn0.label");
         result[136] = binding;
         binding = new Binding(this,function():Boolean
         {
            return _haveDiaryAwarded ? false : Number(totalAct.text) >= 30;
         },function(param1:Boolean):void
         {
            actBtn0.enabled = param1;
         },"actBtn0.enabled");
         result[137] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[37].replace("{num}",60);
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton11.text = param1;
         },"_GameIntroPanel_BasicTxtButton11.text");
         result[138] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[38];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            actBtn1.label = param1;
         },"actBtn1.label");
         result[139] = binding;
         binding = new Binding(this,function():Boolean
         {
            return _haveDiaryAwarded ? false : Number(totalAct.text) >= 60;
         },function(param1:Boolean):void
         {
            actBtn1.enabled = param1;
         },"actBtn1.enabled");
         result[140] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[37].replace("{num}",120);
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton12.text = param1;
         },"_GameIntroPanel_BasicTxtButton12.text");
         result[141] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[38];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            actBtn2.label = param1;
         },"actBtn2.label");
         result[142] = binding;
         binding = new Binding(this,function():Boolean
         {
            return _haveDiaryAwarded ? false : Number(totalAct.text) >= 120;
         },function(param1:Boolean):void
         {
            actBtn2.enabled = param1;
         },"actBtn2.enabled");
         result[143] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[37].replace("{num}",210);
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton13.text = param1;
         },"_GameIntroPanel_BasicTxtButton13.text");
         result[144] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[38];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            actBtn3.label = param1;
         },"actBtn3.label");
         result[145] = binding;
         binding = new Binding(this,function():Boolean
         {
            return _haveDiaryAwarded ? false : Number(totalAct.text) >= 210;
         },function(param1:Boolean):void
         {
            actBtn3.enabled = param1;
         },"actBtn3.enabled");
         result[146] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[37].replace("{num}",360);
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton14.text = param1;
         },"_GameIntroPanel_BasicTxtButton14.text");
         result[147] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[38];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            actBtn4.label = param1;
         },"actBtn4.label");
         result[148] = binding;
         binding = new Binding(this,function():Boolean
         {
            return _haveDiaryAwarded ? false : Number(totalAct.text) >= 360;
         },function(param1:Boolean):void
         {
            actBtn4.enabled = param1;
         },"actBtn4.enabled");
         result[149] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[40];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _GameIntroPanel_BasicTxtButton15.htmlText = param1;
         },"_GameIntroPanel_BasicTxtButton15.htmlText");
         result[150] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[46];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            noticeBtn0.label = param1;
         },"noticeBtn0.label");
         result[151] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.GAMEINTROPANEL_U[47];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            noticeBtn1.label = param1;
         },"noticeBtn1.label");
         result[152] = binding;
         return result;
      }
      
      public function __StageConsumeBtn4_click(param1:MouseEvent) : void
      {
         showStagePlatform(4);
      }
      
      public function initLoginAward() : void
      {
         if(!flag["loginAward"])
         {
            _core.remote.call("getTodayAward",new Responder(onGetTodayAward));
            initFestToday();
         }
         flag["loginAward"] = true;
         changeMiniMapMsgBtnStyle();
      }
      
      private function _GameIntroPanel_DataGridColumn12_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn12 = _loc1_;
         _loc1_.width = 100;
         _loc1_.dataField = "line";
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn12",_GameIntroPanel_DataGridColumn12);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get _selectedDesc() : TextArea
      {
         return this._436537771_selectedDesc;
      }
      
      public function __petDataList_itemClick(param1:ListEvent) : void
      {
         onPetItemClickHandler(param1);
      }
      
      public function __tabBtn9_click(param1:MouseEvent) : void
      {
         tabBtnClick(9);
      }
      
      public function set getContiBtn(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1510655195getContiBtn;
         if(_loc2_ !== param1)
         {
            this._1510655195getContiBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getContiBtn",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_DataGridColumn23_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn23 = _loc1_;
         _loc1_.sortable = true;
         _loc1_.sortCompareFunction = sortConsumeAwardList;
         _loc1_.dataField = "key";
         _loc1_.width = 160;
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn23",_GameIntroPanel_DataGridColumn23);
         return _loc1_;
      }
      
      public function set consumeActDate0(param1:IntroText) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._839070484consumeActDate0;
         if(_loc2_ !== param1)
         {
            this._839070484consumeActDate0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActDate0",_loc2_,param1));
         }
      }
      
      public function set consumeActDate4(param1:IntroText) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._839070480consumeActDate4;
         if(_loc2_ !== param1)
         {
            this._839070480consumeActDate4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActDate4",_loc2_,param1));
         }
      }
      
      public function set consumeActDate1(param1:IntroText) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._839070483consumeActDate1;
         if(_loc2_ !== param1)
         {
            this._839070483consumeActDate1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActDate1",_loc2_,param1));
         }
      }
      
      public function set consumeActDate3(param1:IntroText) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._839070481consumeActDate3;
         if(_loc2_ !== param1)
         {
            this._839070481consumeActDate3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActDate3",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_DataGridColumn34_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn34 = _loc1_;
         _loc1_.sortable = false;
         _loc1_.width = 340;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory13_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn34",_GameIntroPanel_DataGridColumn34);
         return _loc1_;
      }
      
      public function set consumeActDate5(param1:IntroText) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._839070479consumeActDate5;
         if(_loc2_ !== param1)
         {
            this._839070479consumeActDate5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActDate5",_loc2_,param1));
         }
      }
      
      public function set i8(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._3311i8;
         if(_loc2_ !== param1)
         {
            this._3311i8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"i8",_loc2_,param1));
         }
      }
      
      public function set consumeActDate2(param1:IntroText) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._839070482consumeActDate2;
         if(_loc2_ !== param1)
         {
            this._839070482consumeActDate2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActDate2",_loc2_,param1));
         }
      }
      
      public function ___GameIntroPanel_LinkButton2_click(param1:MouseEvent) : void
      {
         linkbutton_clickHandler(1);
      }
      
      public function set DG_diary(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._344383225DG_diary;
         if(_loc2_ !== param1)
         {
            this._344383225DG_diary = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"DG_diary",_loc2_,param1));
         }
      }
      
      public function set actBtn2(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1162960632actBtn2;
         if(_loc2_ !== param1)
         {
            this._1162960632actBtn2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"actBtn2",_loc2_,param1));
         }
      }
      
      private function changeBossArr(param1:ItemClickEvent) : void
      {
         if(param1.index == 0)
         {
            DG_boss.dataProvider = groundBossList;
         }
         else
         {
            DG_boss.dataProvider = airBossList;
         }
      }
      
      public function set actBtn3(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1162960631actBtn3;
         if(_loc2_ !== param1)
         {
            this._1162960631actBtn3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"actBtn3",_loc2_,param1));
         }
      }
      
      public function set actBtn0(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1162960634actBtn0;
         if(_loc2_ !== param1)
         {
            this._1162960634actBtn0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"actBtn0",_loc2_,param1));
         }
      }
      
      public function set actBtn4(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1162960630actBtn4;
         if(_loc2_ !== param1)
         {
            this._1162960630actBtn4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"actBtn4",_loc2_,param1));
         }
      }
      
      public function set actBtn1(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1162960633actBtn1;
         if(_loc2_ !== param1)
         {
            this._1162960633actBtn1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"actBtn1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get contiSlot() : ItemSlot
      {
         return this._404225515contiSlot;
      }
      
      [Bindable(event="propertyChange")]
      public function get getStageConsumeAwardBtn0() : BasicDelayButton
      {
         return this._1083063779getStageConsumeAwardBtn0;
      }
      
      public function set i7(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._3310i7;
         if(_loc2_ !== param1)
         {
            this._3310i7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"i7",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_DataGridColumn10_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn10 = _loc1_;
         _loc1_.width = 70;
         _loc1_.dataField = "name";
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn10",_GameIntroPanel_DataGridColumn10);
         return _loc1_;
      }
      
      private function set airBossList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._634901781airBossList;
         if(_loc2_ !== param1)
         {
            this._634901781airBossList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"airBossList",_loc2_,param1));
         }
      }
      
      private function getFestGift() : void
      {
         _core.remote.call("takeFeastGift",new Responder(onGetFestGift));
      }
      
      public function __actBtn4_click(param1:MouseEvent) : void
      {
         getActAward(param1);
      }
      
      private function onPetItemClickHandler(param1:ListEvent) : void
      {
         var _loc3_:String = null;
         var _loc4_:String = null;
         var _loc18_:Object = null;
         var _loc19_:* = undefined;
         var _loc20_:* = undefined;
         if(_selectedURL.url != param1.itemRenderer.data.URL)
         {
            _selectedURL.url = param1.itemRenderer.data.URL;
         }
         _selectedDesc.text = param1.itemRenderer.data.Description;
         selectedID = param1.itemRenderer.data.ID;
         seletedItem = param1.itemRenderer.data;
         selectedName = param1.itemRenderer.data.text;
         if(param1.itemRenderer.data.ID == "-1")
         {
         }
         var _loc2_:Object = GameData.d[GamePredef.TBL_CREATURE][param1.itemRenderer.data.cid];
         var _loc5_:int = Math.round(_loc2_.aptStrength * 0.8);
         var _loc6_:int = Math.round(_loc2_.aptStrength * 1.2);
         if(_loc5_ >= 1000)
         {
            _loc3_ = _loc5_.toString();
         }
         else
         {
            _loc3_ = _loc5_.toString() + " ";
         }
         if(_loc6_ >= 1000)
         {
            _loc4_ = _loc6_.toString();
         }
         else
         {
            _loc4_ = _loc6_.toString() + " ";
         }
         ti_ll.text = Language.GAMEINTROPANEL_U[23].toString().replace("{min}",_loc3_).replace("{max}",_loc4_);
         var _loc7_:int = Math.round(_loc2_.aptAgility * 0.8);
         var _loc8_:int = Math.round(_loc2_.aptAgility * 1.2);
         if(_loc7_ >= 1000)
         {
            _loc3_ = _loc7_.toString();
         }
         else
         {
            _loc3_ = _loc7_.toString() + " ";
         }
         if(_loc8_ >= 1000)
         {
            _loc4_ = _loc8_.toString();
         }
         else
         {
            _loc4_ = _loc8_.toString() + " ";
         }
         ti_mj.text = Language.GAMEINTROPANEL_U[23].toString().replace("{min}",_loc3_).replace("{max}",_loc4_);
         var _loc9_:int = Math.round(_loc2_.aptStamina * 0.8);
         var _loc10_:int = Math.round(_loc2_.aptStamina * 1.2);
         if(_loc9_ >= 1000)
         {
            _loc3_ = _loc9_.toString();
         }
         else
         {
            _loc3_ = _loc9_.toString() + " ";
         }
         if(_loc10_ >= 1000)
         {
            _loc4_ = _loc10_.toString();
         }
         else
         {
            _loc4_ = _loc10_.toString() + " ";
         }
         ti_tz.text = Language.GAMEINTROPANEL_U[23].toString().replace("{min}",_loc3_).replace("{max}",_loc4_);
         var _loc11_:int = Math.round(_loc2_.aptIntelligence * 0.8);
         var _loc12_:int = Math.round(_loc2_.aptIntelligence * 1.2);
         if(_loc11_ >= 1000)
         {
            _loc3_ = _loc11_.toString();
         }
         else
         {
            _loc3_ = _loc11_.toString() + " ";
         }
         if(_loc12_ >= 1000)
         {
            _loc4_ = _loc12_.toString();
         }
         else
         {
            _loc4_ = _loc12_.toString() + " ";
         }
         ti_zl.text = Language.GAMEINTROPANEL_U[23].toString().replace("{min}",_loc3_).replace("{max}",_loc4_);
         var _loc13_:int = Math.round(_loc2_.aptEnergy * 0.8);
         var _loc14_:int = Math.round(_loc2_.aptEnergy * 1.2);
         if(_loc13_ >= 1000)
         {
            _loc3_ = _loc13_.toString();
         }
         else
         {
            _loc3_ = _loc13_.toString() + " ";
         }
         if(_loc14_ >= 1000)
         {
            _loc4_ = _loc14_.toString();
         }
         else
         {
            _loc4_ = _loc14_.toString() + " ";
         }
         ti_js.text = Language.GAMEINTROPANEL_U[23].toString().replace("{min}",_loc3_).replace("{max}",_loc4_);
         classImg.source = ResManager.CREATURE_CLASS[_loc2_.classId];
         classImg.toolTip = GamePredef.CREATURE_QLEVEL[_loc2_.qLevel] + GamePredef.CREATURE_CLASS_INFO[_loc2_.classId];
         elementImg.source = ResManager.ELEMENT_KIND[_loc2_.element];
         elementImg.toolTip = GamePredef.ELEMENT_INFO[_loc2_.element];
         petLevel.text = Language.TIPCRE_S[11].toString().replace("{vo.useLv}",_loc2_.useLv);
         if(_core.player.level >= _loc2_.useLv)
         {
            petLevel.setStyle("color",PET_CAN_USE_COLOR);
         }
         else
         {
            petLevel.setStyle("color",PET_CAN_NOT_USE_COLOR);
         }
         propertyPentagon.setName = ["　","　","　","　","　"];
         propertyPentagon.showProperty(10000,[Math.round(_loc2_.aptStrength * 0.8),Math.round(_loc2_.aptAgility * 0.8),Math.round(_loc2_.aptStamina * 0.8),Math.round(_loc2_.aptIntelligence * 0.8),Math.round(_loc2_.aptEnergy * 0.8)],[Math.round(_loc2_.aptStrength * 1.2),Math.round(_loc2_.aptAgility * 1.2),Math.round(_loc2_.aptStamina * 1.2),Math.round(_loc2_.aptIntelligence * 1.2),Math.round(_loc2_.aptEnergy * 1.2)]);
         var _loc15_:Object = _core.data.gameDataIndex[GamePredef.TBL_CREATURE_SKILL][param1.itemRenderer.data.cid];
         var _loc16_:int = 1;
         var _loc17_:int = 1;
         while(_loc17_ < 5)
         {
            this["skillSlot" + _loc17_].clean();
            _loc17_++;
         }
         for each(_loc18_ in _loc15_)
         {
            this["skillSlot" + _loc16_].giid = _loc18_.sid;
            this["skillSlot" + _loc16_].type = GamePredef.TBL_SKILL;
            if(_core.data.hasData(GamePredef.TBL_SKILL,_loc18_.sid))
            {
               _loc20_ = _core.data.getGameData(GamePredef.TBL_SKILL,_loc18_.id);
               this["skillSlot" + _loc16_].slotData = _loc20_;
            }
            _loc16_++;
         }
         for(_loc19_ in spec_skill)
         {
            if(ToolKit.isEqual(param1.itemRenderer.data.cid,_loc19_))
            {
               this["skillSlot" + _loc16_].giid = Number(spec_skill[_loc19_]);
               this["skillSlot" + _loc16_].type = GamePredef.TBL_SKILL;
               if(_core.data.hasData(GamePredef.TBL_SKILL,Number(spec_skill[_loc19_])))
               {
                  _loc20_ = _core.data.getGameData(GamePredef.TBL_SKILL,Number(spec_skill[_loc19_]));
                  this["skillSlot" + _loc16_].slotData = _loc20_;
               }
               _loc16_++;
            }
         }
      }
      
      private function _GameIntroPanel_DataGridColumn21_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn21 = _loc1_;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory6_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn21",_GameIntroPanel_DataGridColumn21);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get DG_active() : DataGrid
      {
         return this._2118150722DG_active;
      }
      
      private function setAwardSlotColr() : void
      {
         var _loc1_:int = 0;
         var _loc2_:ItemSlot = null;
         _loc1_ = 0;
         while(_loc1_ <= 4)
         {
            _loc2_ = this["actAward" + _loc1_];
            if(_loc2_)
            {
               _loc2_.setStyleName(_loc1_);
            }
            _loc1_++;
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sysInfoCanvas() : Canvas
      {
         return this._732738989sysInfoCanvas;
      }
      
      public function __getConsumeAwardBtn3_click(param1:MouseEvent) : void
      {
         getStageConsumeAward(3);
      }
      
      public function canGetDiaryAward() : Boolean
      {
         if(Boolean(totalAct) && Boolean(totalAct.text) && Number(totalAct.text) >= 30)
         {
            if(!_haveDiaryAwarded)
            {
               return true;
            }
         }
         return false;
      }
      
      private function getActAward(param1:Event) : void
      {
         var func:Function = null;
         var event:Event = param1;
         var btn:Object = event.currentTarget;
         var id:Number = Number(String(btn.id).substr(-1));
         func = function(param1:Object):void
         {
            if(param1)
            {
               _haveDiaryAwarded = param1.f;
            }
         };
         _core.remote.call("getDailyActAward",new Responder(func),id);
      }
      
      private function _GameIntroPanel_DataGridColumn32_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn32 = _loc1_;
         _loc1_.sortable = false;
         _loc1_.width = 340;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory12_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn32",_GameIntroPanel_DataGridColumn32);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      private function get _haveDiaryAwarded() : Boolean
      {
         return this._534379936_haveDiaryAwarded;
      }
      
      public function __List_fl_creationComplete(param1:FlexEvent) : void
      {
         List_fl.selectedIndex = 0;
      }
      
      public function set vb_eqt(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._823291595vb_eqt;
         if(_loc2_ !== param1)
         {
            this._823291595vb_eqt = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"vb_eqt",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get propertyPentagon() : PentagonCanvas
      {
         return this._805962357propertyPentagon;
      }
      
      private function _GameIntroPanel_XML2_i() : XML
      {
         var _loc1_:XML = null;
         _loc1_ = <PetList><Pet Name="Kỳ Kỳ" ID="3624" CID="1270" Description="Kỳ Kỳ là một tinh linh của tộc người Naga truyền thuyết, nắm giữ sức mạnh hắc ám vô biên của vùng biển cổ xưa và chỉ có Kỳ Kỳ mới có khả năng thi triển năng lực huyền bí của tộc Naga"></Pet><Pet Name="Camy" ID="3254" CID="1088" Description="Camy là truyền nhân của dòng tộc ác ma. Nhờ vào những ca khúc 《Linh Hồn Khúc》 ai oán, thần bí mà có thể trói buộc được linh hồn của đối phương, làm kẻ thù mất đi khả năng tự hồi phục và trị liệu. Đây cũng là kỹ năng làm cho người khác khiếp sợ trong hệ Ác Ma."></Pet><Pet Name="Linh Long" ID="3615" CID="902" Description="Linh Long, một cô gái năng động của dòng dõi nhà Rồng, rất thích được cùng em gái ra tay nghĩa hiệp, trừ gian diệt bạo. Linh Long không những có thể làm kẻ địch phải khốn đốn mà còn có cách tự bảo vệ bản thân mình."></Pet><Pet Name="Tiểu Linh Long" ID="3616" CID="921" Description="Cô em gái, Tiểu Linh Long, rất giống chị mình, thừa hưởng sức mạnh thần kỳ, có khả năng chống sát thương thấp nhất."></Pet><Pet Name="Pony" ID="3402" CID="1177" Description="Pony là một truyền nhân nhí dễ thương của gia tộc Ngựa Một Sừng, luôn mong muốn đem lại hòa bình cho thế giới. Sở hữu ma pháp trị liệu thần thánh của gia tộc và rất ghét chiến tranh."></Pet><Pet Name="Loni" ID="3312" CID="1151" Description="Loni vốn là con gái của Đông Hải Long Vương, thông minh đáng yêu, hiền lành, tốt bụng, và đặc biệt luôn hiếu kỳ với cuộc sống của nhân gian. Sở hữu kỹ năng ma pháp bí chú lợi hại, nhưng do tuổi còn quá nhỏ, công lực bí chú chưa được phát huy ổn định."></Pet><Pet Name="Nấm Điện" ID="2815" CID="953" Description="Nấm Điện xuất thân từ vương quốc nấm xa xôi, nghe nói bọn yêu ma từng dụ dỗ Nấm Điện chống lại các gia tộc, nhưng Nấm Điện chính nghĩa đã không nghe theo. Nấm Điện có đòn tấn công sát thương quy mô lớn, là pet thích hợp dùng để luyện cấp 50 - 80."></Pet><Pet Name="Thỏ Baby" ID="2789" CID="903" Description="Tuy có vẻ ngoài vô cùng đáng yêu nhưng sức chiến đấu của pet này thật sự rất đáng nể. Với bản chất thông minh, kế thừa và phát huy được các ưu thế của pet hệ người, ngoài ra còn sở hữu 2 kỹ năng tấn công ma pháp liên tục và ngăn chặn sát thương, Thỏ Baby thực sự là một đối thủ đáng gờm trên chiến trường."></Pet><Pet Name="Nhím Xanh" ID="2516" CID="876" Description="Nhím Xanh là tinh linh cao cấp, tuy vẻ ngoài đáng yêu và có chút yếu ớt nhưng bên trong lại có sức mạnh kinh hồn mà bản thân chưa biết. Có thể học được tất cả kỹ năng hệ thực vật. Hai kỹ năng đặc biệt nhất là Tiêu Nhược và Phản Xạ. Khi lâm vào hoàn cảnh sinh tử, Nhím Xanh sẽ phát huy tối đa sức mạnh của mình."></Pet><Pet Name="Momo" ID="2262" CID="776" Description="Là người thừa kế duy nhất của hoàng tộc vương quốc máy móc, vẻ mặt đáng yêu thánh thiện, Momo sở hữu những kỹ năng sử dụng năng lượng sóng điện như Mê Tâm hay Khóa Mục Tiêu, khiến đối thương trúng sát thương trong chớp mắt. Ngoài ra các kỹ năng hệ máy như Da Kháng Tính, Tự Hồi Phục cũng khiến Momo trở thành một pet đáng yêu nhưng không kém phần nguy hiểm."></Pet><Pet Name="Kim Hổ" ID="2128" CID="735" Description="Chúa sơn lâm đã xuất hiện! Đừng nhìn vẻ bề ngoài đáng yêu của pet mà xem thường nhé. Các kỹ năng hấp thu HP của Kim Hổ tạo sát thương cực mạnh, khiến cho pet này có năng lực chiến đấu mạnh mẽ trên chiến trường và sức chịu đựng bền bỉ."></Pet><Pet Name="Dứa Mật" ID="1532" CID="488" Description="Không nên xem thường quả dứa bé nhỏ này, chất độc trên người nó khiến cho loài rồng cũng phải kiêng dè. Các kỹ năng độc và hồi HP của pet này đều rất đáng nể."></Pet><Pet Name="Hoàng Tử Thiên Sứ" ID="2084" CID="721" Description="Hoàng Tử Thiên Sứ là niềm tự hào của Tộc Thiên Sứ, có khả năng dẫn dắt sức mạnh thần thánh, bảo vệ và tăng sức chiến đấu cho bản thân và đồng đội."></Pet><Pet Name="Công Chúa Ác Ma" ID="2085" CID="722" Description="Đừng để vẻ đẹp của Công Chúa Ác Ma đánh lừa bạn, khả năng phá hoại của cô ấy khiến cho Ma Vương cũng phải ngán ngẩm, bản lĩnh dẫn dắt sức mạnh ma giới sẽ tạo sát thương cực mạnh cho kẻ địch."></Pet><Pet Name="Thần Long Viễn Cổ" ID="1529" CID="487" Description="Long tộc là chủng tộc pet cao quý trên Vô Ưu Đại Lục, khả năng miễn 70% sát thương khiến cho kẻ địch phải chùn bước. Nếu có thêm các kỹ năng hỗ trợ, pet rồng sẽ khiến cho kẻ nào dám đương đầu đều sẽ hối hận!"></Pet><Pet Name="Thiên Sứ Mít Ướt" ID="1326" CID="19" Description="Thiên Sứ Mít Ướt là hóa thân của thần Tình Yêu, vì thế có nhiều kỹ năng rất kỳ diệu. Nếu sở hữu Hào Quang Ái Thần, pet sẽ có khả năng trị liệu cho nhiều người, nếu có kỹ năng Mũi Tên Cupid, pet sẽ khiến cho nhiều địch thủ rơi vào trạng thái hỗn loạn, đặc biệt là kỹ năng Lời Ngọt Ngào có thể cùng lúc gây sát thương cho 10 mục tiêu, là kỹ năng cực kỳ lợi hại khi luyện cấp."></Pet><Pet Name="Ác Ma Quấy Phá" ID="1326" CID="20" Description="Ác Ma Quấy Phá có năng lực phá hoại cực mạnh. Nếu sở hữu Ác Ma Chi Kích, pet sẽ có năng lực sát thương cực mạnh, nếu có Tình Yêu Ngụy Kế, pet sẽ tạo sát thương cho số đông, đặc biệt là kỹ năng Lời Ngọt Ngào có thể cùng lúc gây sát thương cho 10 mục tiêu, là kỹ năng cực kỳ lợi hại khi luyện cấp."></Pet><Pet Name="Kim Ngưu" ID="1178" CID="367" Description="Thực lực của Kim Ngưu là quá rõ ràng, các điểm tư chất cao, sức tấn công mạnh và lượng HP dồi dào, cộng thêm vẻ ngoài đáng sợ đã khiến Kim Ngưu trở thành 1 trong những pet đáng gờm trên Vô Ưu Đại Lục. Một pet Kim Ngưu có kỹ năng Dã Thú Cuồng Vũ chính là mục tiêu mà nhiều người muốn đạt đến."></Pet><Pet Name="Đinh Long" ID="1877" CID="486" Description="Long tộc là chủng tộc pet cao quý trên Vô Ưu Đại Lục, khả năng miễn 70% sát thương khiến cho kẻ địch phải chùn bước. Nếu có thêm các kỹ năng hỗ trợ, pet rồng sẽ khiến cho kẻ nào dám đương đầu đều sẽ hối hận!"></Pet><Pet Name="Y Tá MM" ID="2019" CID="71" Description="Y Tá MM là một y tá đẳng cấp của gia tộc Đông Huyền, vừa tận tâm, vừa ôn hòa, dễ mến. Bằng tài năng và sự chân thành, có Y Tá MM bên cạnh, mọi vết thương trên người đều sẽ được trị khỏi. Tuy nhiên trong những cuộc chiến sinh tử, Y Tá MM luôn có năng lực sinh tồn hơn bất kỳ ai cả.Đây là đặc điểm khiến cho đối thủ phải e dè."></Pet><Pet Name="Tinh Linh Hộ Thú" ID="1398" CID="447" Description="Tinh Linh Hộ Thú tuy không sở hữu sức tấn công mạnh mẽ, cũng không có ma pháp huyền diệu, nhưng độ trung thành của pet này là không thể xem thường. Khả năng liều mình ngăn chặn tấn công vật lý cho chủ nhân và đồng đội chắc chắn sẽ khiến bạn yên tâm trên bước đường chiến đấu."></Pet><Pet Name="Hổ Bì Dương" ID="1310" CID="91" Description="Chú dê con bé nhỏ này rất thích hợp cho những người chơi mới do có sức tấn công mạnh, tốc độ nhanh, bạo kích cao, lại có thuộc tính ám hỗ trợ, điểm yếu là lượng HP tương đối thấp và dễ bị pet thuộc tính quang khắc chế."></Pet><Pet Name="Chim Ưng" ID="3574" CID="91" Description="Loài chim có sức mạnh phi thường, khi săn mồi có tốc độ nhanh như chớp làm đối phương không kịp né tránh~"></Pet><Pet Name="Hắc Nhân Mã" ID="4190" CID="1672" Description="Thần thú trong truyền thuyết, là đứa con tụ hợp sức mạnh của đất trời"></Pet><Pet Name="Đại Thánh Chí Tôn" ID="5937" CID="2145" Description="Tề Thiên Đại Thánh, nhất thế chí tôn, đi nam về bắc, lên trời xuống đất, thần kỳ bách biến."></Pet><Pet Name="Moltres" ID="6132" CID="2221" Description="Chim phượng hoàng sinh là từ ngọn lửa bất tử phương nam. Mỗi lần chết đi, quanh thân sẽ xuất hiện vòng lửa, sau đó tiếp tiếp tục từ lửa mà tái sinh, đồng thời sức mạnh càng tăng gấp bội phần"></Pet><Pet Name="Võ Sĩ Shiba" ID="6297" CID="2246" Description="Vì tấm lòng yêu thương nhân loại, Shiba được xem là sứ giả hòa bình may mắn"></Pet></PetList>;
         xmlPet = _loc1_;
         return _loc1_;
      }
      
      private function clickNotice(param1:uint) : void
      {
         var _loc2_:URLLoader = null;
         var _loc3_:String = null;
         var _loc4_:Date = null;
         noticeBtn0.selected = false;
         noticeBtn1.selected = false;
         this["noticeBtn" + param1].selected = true;
         if(noticeDataArr[param1])
         {
            systemInfo.htmlText = noticeDataArr[param1];
            systemInfo.verticalScrollPosition = 0;
         }
         else
         {
            _loc2_ = new URLLoader();
            _loc2_.addEventListener(ProgressEvent.PROGRESS,loadProgressHandler);
            _loc2_.addEventListener(IOErrorEvent.IO_ERROR,loadErrorHandler);
            _loc2_.addEventListener(Event.COMPLETE,loadCompleteHandler);
            if(param1 == 0)
            {
               _loc3_ = GamePredef.PATH_INFO;
            }
            else
            {
               _loc4_ = new Date();
               _loc3_ = GamePredef.PATH_ACTIVITY_NOTICE + "?v=" + _loc4_.getTime();
            }
            _loc2_.load(new URLRequest(_loc3_));
            this["noticeLoader" + param1] = _loc2_;
         }
      }
      
      private function _GameIntroPanel_DataGridColumn9_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn9 = _loc1_;
         _loc1_.width = 120;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory2_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn9",_GameIntroPanel_DataGridColumn9);
         return _loc1_;
      }
      
      public function set ti_zl(param1:TextInput) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._110351676ti_zl;
         if(_loc2_ !== param1)
         {
            this._110351676ti_zl = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ti_zl",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_ClassFactory9_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = RendererItemArray;
         return _loc1_;
      }
      
      private function loadProgressHandler(param1:ProgressEvent) : void
      {
         systemInfo.text = Language.LOGINCANVAS_S[2] + param1.bytesLoaded + "/" + param1.bytesTotal;
      }
      
      private function initVBox(param1:int) : void
      {
         var _loc2_:int = 0;
         var _loc3_:ActivityDetail = null;
         switch(param1)
         {
            case 2:
               if(!activeVbInitFlag)
               {
                  _loc2_ = 0;
                  while(_loc2_ < levelUpActiveList.length)
                  {
                     _loc3_ = new ActivityDetail();
                     _loc3_.prop = levelUpActiveList.getItemAt(_loc2_);
                     vb_levelUp.addChild(_loc3_);
                     _loc2_++;
                  }
                  activeVbInitFlag = true;
               }
               break;
            case 3:
               if(!earnMoneyVbInitFlag)
               {
                  _loc2_ = 0;
                  while(_loc2_ < earnMoneyActiveList.length)
                  {
                     _loc3_ = new ActivityDetail();
                     _loc3_.prop = earnMoneyActiveList.getItemAt(_loc2_);
                     vb_earnMoney.addChild(_loc3_);
                     _loc2_++;
                  }
                  earnMoneyVbInitFlag = true;
               }
               break;
            case 4:
               if(!eqtVbInitFlag)
               {
                  _loc2_ = 0;
                  while(_loc2_ < equiptActiveList.length)
                  {
                     _loc3_ = new ActivityDetail();
                     _loc3_.prop = equiptActiveList.getItemAt(_loc2_);
                     vb_eqt.addChild(_loc3_);
                     _loc2_++;
                  }
                  eqtVbInitFlag = true;
               }
               break;
            case 5:
               if(!sportVbInitFlag)
               {
                  _loc2_ = 0;
                  while(_loc2_ < sportActiveList.length)
                  {
                     _loc3_ = new ActivityDetail();
                     _loc3_.prop = sportActiveList.getItemAt(_loc2_);
                     vb_sport.addChild(_loc3_);
                     _loc2_++;
                  }
                  sportVbInitFlag = true;
               }
               break;
            case 9:
               if(!flag["diary"])
               {
                  clearDiaryProgress();
                  _core.remote.call("getCharDiaryData",new Responder(onGetDiaryData));
                  flag["diary"] = true;
               }
         }
      }
      
      public function ___GameIntroPanel_Canvas29_show(param1:FlexEvent) : void
      {
         initStageConsumeAward();
      }
      
      public function initStageConsumeAward() : *
      {
         _core.remote.getStageConsumeAwardList();
      }
      
      private function pointAwardBinded(param1:Object, param2:DataGridColumn) : String
      {
         return param1.binded == undefined || param1.binded == 1 ? Language.ACTIVEPANEL_S[56] : Language.ACTIVEPANEL_S[57];
      }
      
      public function flTabBtnClick(param1:int) : void
      {
         List_fl.selectedIndex = param1;
         vs_fl.selectedIndex = param1;
      }
      
      [Bindable(event="propertyChange")]
      public function get panelTitle() : BasicTitleCanvas
      {
         return this._1287834292panelTitle;
      }
      
      [Bindable(event="propertyChange")]
      private function get enableActiveList() : ArrayCollection
      {
         return this._1809115815enableActiveList;
      }
      
      [Bindable(event="propertyChange")]
      public function get getAwardsByCode() : BasicDelayButton
      {
         return this._425076048getAwardsByCode;
      }
      
      private function onGetContiDay(param1:Array) : void
      {
         var _loc2_:int = 0;
         var _loc3_:Object = null;
         continueDay = param1[0];
         if(param1[0] >= 408)
         {
            nextConti = 30 - (param1[0] - 408) % 30;
         }
         else
         {
            _loc2_ = 0;
            while(_loc2_ < CONTI_GIFT_DAY.length)
            {
               if(CONTI_GIFT_DAY[_loc2_] > param1[0])
               {
                  nextConti = CONTI_GIFT_DAY[_loc2_] - param1[0];
                  break;
               }
               _loc2_++;
            }
         }
         if(param1[1] > 0)
         {
            _loc3_ = GameData.d[GamePredef.TBL_PLAN][param1[1]];
            contiSlot.type = _loc3_.ti;
            contiSlot.giid = _loc3_.ii;
            contiSlot.stackNum = _loc3_.n;
            getContiBtn.enabled = true;
         }
      }
      
      public function set vs_stageConsume(param1:ViewStack) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._536153440vs_stageConsume;
         if(_loc2_ !== param1)
         {
            this._536153440vs_stageConsume = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"vs_stageConsume",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get selectA() : RoundedButton
      {
         return this._1978100421selectA;
      }
      
      [Bindable(event="propertyChange")]
      public function get selectB() : RoundedButton
      {
         return this._1978100422selectB;
      }
      
      private function set consumeAcMsg(param1:String) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._885700253consumeAcMsg;
         if(_loc2_ !== param1)
         {
            this._885700253consumeAcMsg = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeAcMsg",_loc2_,param1));
         }
      }
      
      public function __tabBtn10_click(param1:MouseEvent) : void
      {
         tabBtnClick(10);
      }
      
      private function onGetDiaryData(param1:Object) : void
      {
         var _loc2_:Object = null;
         var _loc3_:Boolean = false;
         var _loc4_:String = null;
         if(param1)
         {
            _loc2_ = _core.data.gameData[GamePredef.TBL_DIARY];
            _loc3_ = false;
            for(_loc4_ in param1)
            {
               if(Boolean(param1[_loc4_]) && _loc2_.hasOwnProperty(_loc4_))
               {
                  _loc2_[_loc4_]._num = param1[_loc4_];
                  if(_loc2_[_loc4_].max > 0)
                  {
                     _loc2_[_loc4_]._numStr = _loc2_[_loc4_]._num + "/" + _loc2_[_loc4_].max;
                  }
                  else
                  {
                     _loc2_[_loc4_]._numStr = _loc2_[_loc4_]._num + "/" + Language.GAMEINTROPANEL_U[41];
                  }
                  if(_loc2_[_loc4_]._num == _loc2_[_loc4_].max)
                  {
                     _loc2_[_loc4_]._st = 1;
                     _loc3_ = true;
                  }
               }
            }
            if(_loc3_)
            {
               diaryList.sort = _sortForDiary;
               diaryList.refresh();
            }
            DG_diary.dataProvider = diaryList;
            if(Boolean(param1.act) && param1.act > 0)
            {
               totalAct.text = String(param1.act);
            }
            _haveDiaryAwarded = Boolean(param1.ad);
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get selectACar() : RoundedButton
      {
         return this._1656558897selectACar;
      }
      
      private function _GameIntroPanel_DataGridColumn30_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn30 = _loc1_;
         _loc1_.sortable = false;
         _loc1_.width = 340;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory11_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn30",_GameIntroPanel_DataGridColumn30);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get getGiftBtn() : BasicGlowButton
      {
         return this._1064241878getGiftBtn;
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn10() : BasicGlowButton
      {
         return this._933747994tabBtn10;
      }
      
      private function onGetFestGift(param1:Object) : void
      {
         if(param1)
         {
            festSlot.giid = 0;
            getFestBtn.enabled = false;
         }
         changeMiniMapMsgBtnStyle();
      }
      
      private function set continueDay(param1:int) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1132705419continueDay;
         if(_loc2_ !== param1)
         {
            this._1132705419continueDay = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"continueDay",_loc2_,param1));
         }
      }
      
      private function set activityDescription(param1:String) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._975828627activityDescription;
         if(_loc2_ !== param1)
         {
            this._975828627activityDescription = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"activityDescription",_loc2_,param1));
         }
      }
      
      public function __tabBtn2_click(param1:MouseEvent) : void
      {
         tabBtnClick(2);
      }
      
      private function dateFormatter2(param1:Number) : String
      {
         if(!param1)
         {
            return "";
         }
         var _loc2_:Date = new Date(param1 * 1000);
         return _loc2_.getFullYear() + "-" + (_loc2_.getMonth() + 1) + "-" + _loc2_.getDate() + " " + _loc2_.getHours() + ":" + _loc2_.getMinutes() + ":" + _loc2_.getSeconds();
      }
      
      public function onGiftRemain() : void
      {
         i8.addChild(_itemIcon);
      }
      
      public function __noticeBtn1_click(param1:MouseEvent) : void
      {
         clickNotice(1);
      }
      
      [Bindable(event="propertyChange")]
      public function get img_active() : Image
      {
         return this._1803236098img_active;
      }
      
      public function set Btn_AllFest(param1:LinkButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2096601730Btn_AllFest;
         if(_loc2_ !== param1)
         {
            this._2096601730Btn_AllFest = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"Btn_AllFest",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_DataGridColumn7_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn7 = _loc1_;
         _loc1_.width = 65;
         _loc1_.dataField = "level";
         _loc1_.sortCompareFunction = levelSortCompareFunction2;
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn7",_GameIntroPanel_DataGridColumn7);
         return _loc1_;
      }
      
      public function set festSlot(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._223647102festSlot;
         if(_loc2_ !== param1)
         {
            this._223647102festSlot = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"festSlot",_loc2_,param1));
         }
      }
      
      public function set vs_fl(param1:ViewStack) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._112496008vs_fl;
         if(_loc2_ !== param1)
         {
            this._112496008vs_fl = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"vs_fl",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_ClassFactory7_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = GameIntroPanel_inlineComponent5;
         _loc1_.properties = {"outerDocument":this};
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get _selectedURL() : CharactorShowCanvas
      {
         return this._401544427_selectedURL;
      }
      
      public function set xmlPet(param1:XML) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._755507832xmlPet;
         if(_loc2_ !== param1)
         {
            this._755507832xmlPet = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"xmlPet",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get cashDG() : DataGrid
      {
         return this._1367571722cashDG;
      }
      
      private function onGetFlagAward(param1:Object) : void
      {
         if(!param1 || param1 <= 0)
         {
            getGiftBtn.enabled = false;
            return;
         }
         var _loc2_:Object = GameData.d[GamePredef.TBL_PLAN][param1];
         if(_loc2_)
         {
            dailySlot.type = _loc2_.ti;
            dailySlot.giid = _loc2_.ii;
            dailySlot.stackNum = _loc2_.n;
            getGiftBtn.enabled = true;
         }
      }
      
      public function __StageConsumeBtn2_click(param1:MouseEvent) : void
      {
         showStagePlatform(2);
      }
      
      [Bindable(event="propertyChange")]
      public function get classImg() : Image
      {
         return this._692413227classImg;
      }
      
      [Bindable(event="propertyChange")]
      private function get consumeAcMsg0() : String
      {
         return this._1686904019consumeAcMsg0;
      }
      
      [Bindable(event="propertyChange")]
      private function get consumeAcMsg1() : String
      {
         return this._1686904018consumeAcMsg1;
      }
      
      [Bindable(event="propertyChange")]
      private function get consumeAcMsg2() : String
      {
         return this._1686904017consumeAcMsg2;
      }
      
      [Bindable(event="propertyChange")]
      private function get consumeAcMsg4() : String
      {
         return this._1686904015consumeAcMsg4;
      }
      
      [Bindable(event="propertyChange")]
      private function get consumeAcMsg5() : String
      {
         return this._1686904014consumeAcMsg5;
      }
      
      public function iniGift() : void
      {
         _core.remote.call("serchForGift",new Responder(onSerchForGift));
         getGameGift();
      }
      
      public function __tabBtn7_click(param1:MouseEvent) : void
      {
         tabBtnClick(7);
      }
      
      [Bindable(event="propertyChange")]
      private function get consumeAcMsg3() : String
      {
         return this._1686904016consumeAcMsg3;
      }
      
      [Bindable(event="propertyChange")]
      public function get rgBoss() : RadioButtonGroup
      {
         return this._934044862rgBoss;
      }
      
      [Bindable(event="propertyChange")]
      public function get getAwardsFromNet() : BasicDelayButton
      {
         return this._1197257913getAwardsFromNet;
      }
      
      public function set petLevel(param1:RoundedLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._464115109petLevel;
         if(_loc2_ !== param1)
         {
            this._464115109petLevel = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"petLevel",_loc2_,param1));
         }
      }
      
      public function set petDataList(param1:List) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._579057063petDataList;
         if(_loc2_ !== param1)
         {
            this._579057063petDataList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"petDataList",_loc2_,param1));
         }
      }
      
      public function set DG_boss(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1950825047DG_boss;
         if(_loc2_ !== param1)
         {
            this._1950825047DG_boss = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"DG_boss",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get ti_js() : TextInput
      {
         return this._110351187ti_js;
      }
      
      public function set _selectedDesc(param1:TextArea) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._436537771_selectedDesc;
         if(_loc2_ !== param1)
         {
            this._436537771_selectedDesc = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"_selectedDesc",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      private function get sportActiveList() : ArrayCollection
      {
         return this._1858597720sportActiveList;
      }
      
      [Bindable(event="propertyChange")]
      public function get toCar() : RoundedButton
      {
         return this._110502745toCar;
      }
      
      public function ___GameIntroPanel_BasicGlowButton12_click(param1:MouseEvent) : void
      {
         _core.deal();
      }
      
      public function set StageConsumeBtn0(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1632084558StageConsumeBtn0;
         if(_loc2_ !== param1)
         {
            this._1632084558StageConsumeBtn0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"StageConsumeBtn0",_loc2_,param1));
         }
      }
      
      public function set StageConsumeBtn1(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1632084557StageConsumeBtn1;
         if(_loc2_ !== param1)
         {
            this._1632084557StageConsumeBtn1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"StageConsumeBtn1",_loc2_,param1));
         }
      }
      
      public function set StageConsumeBtn2(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1632084556StageConsumeBtn2;
         if(_loc2_ !== param1)
         {
            this._1632084556StageConsumeBtn2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"StageConsumeBtn2",_loc2_,param1));
         }
      }
      
      public function set StageConsumeBtn4(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1632084554StageConsumeBtn4;
         if(_loc2_ !== param1)
         {
            this._1632084554StageConsumeBtn4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"StageConsumeBtn4",_loc2_,param1));
         }
      }
      
      public function makeGiftCount(param1:Object) : void
      {
         var _loc2_:* = undefined;
         if(obj)
         {
            for(_loc2_ in param1)
            {
               delete obj[_loc2_];
               if(giftCount <= 0)
               {
                  giftCount = 0;
               }
               else
               {
                  giftCount = giftCount - 1;
               }
            }
         }
         if(giftCount > 0)
         {
            _core.sysMidMsg(Language.AWARDCODEPANEL_S[3].toString().replace("{num}",giftCount));
         }
         else
         {
            _core.sysMidMsg(Language.AWARDCODEPANEL_S[2]);
            i7.removeAllChildren();
         }
      }
      
      public function set StageConsumeBtn5(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1632084553StageConsumeBtn5;
         if(_loc2_ !== param1)
         {
            this._1632084553StageConsumeBtn5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"StageConsumeBtn5",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      private function get fbList() : ArrayCollection
      {
         return this._1281920134fbList;
      }
      
      [Bindable(event="propertyChange")]
      public function get systemInfo() : LinkTextArea
      {
         return this._642554749systemInfo;
      }
      
      public function set StageConsumeBtn3(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1632084555StageConsumeBtn3;
         if(_loc2_ !== param1)
         {
            this._1632084555StageConsumeBtn3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"StageConsumeBtn3",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_DataGridColumn5_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn5 = _loc1_;
         _loc1_.width = 40;
         _loc1_.dataField = "Level";
         _loc1_.sortCompareFunction = levelSortCompareFunction;
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn5",_GameIntroPanel_DataGridColumn5);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get ti_ll() : TextInput
      {
         return this._110351242ti_ll;
      }
      
      private function _GameIntroPanel_ClassFactory14_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = RendererItemArray;
         return _loc1_;
      }
      
      private function _GameIntroPanel_ClassFactory5_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = GameIntroPanel_inlineComponent4;
         _loc1_.properties = {"outerDocument":this};
         return _loc1_;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:GameIntroPanel = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _GameIntroPanel_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_GameIntroPanelWatcherSetupUtil");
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
      
      public function moveGiftToBag() : void
      {
         if(giftCount == 0)
         {
            return;
         }
         if(obj)
         {
            _core.remote.call("getGameGift",null,obj);
         }
      }
      
      private function setOnlineActiveTimerText() : void
      {
         var _loc1_:Number = NaN;
         var _loc2_:Number = NaN;
         var _loc3_:String = null;
         _loc1_ = Math.floor(dailyActOnlineObj.time / 60);
         _loc1_ = _loc1_ ? _loc1_ : 0;
         _loc2_ = dailyActOnlineObj.time - _loc1_ * 60;
         _loc2_ = _loc2_ ? _loc2_ : 0;
         _loc3_ = _loc1_ + Language.GAMEINTROPANEL_U[44] + _loc2_ + Language.GAMEINTROPANEL_U[45];
         idTimerText.text = _loc3_;
      }
      
      public function ___GameIntroPanel_BasicDelayButton3_click(param1:MouseEvent) : void
      {
         systemAward();
      }
      
      [Bindable(event="propertyChange")]
      public function get ti_mj() : TextInput
      {
         return this._110351271ti_mj;
      }
      
      private function onActItemClickHandler(param1:ListEvent) : void
      {
         activityDescription = param1.itemRenderer.data.Description;
         img_active.source = param1.itemRenderer.data.url;
      }
      
      public function __actBtn2_click(param1:MouseEvent) : void
      {
         getActAward(param1);
      }
      
      public function __selectA_click(param1:MouseEvent) : void
      {
         itemShow(0);
      }
      
      private function buyDiscountGift() : void
      {
         var bagpanel:* = _core.view.getUI(ViewManager.PANEL_BAG);
         var func:Function = function(param1:String):void
         {
            _core.remote.call("unlockMoney",new Responder(doBuyDiscountGift),MD5.hash(param1));
         };
         if(bagpanel.goldDisable())
         {
            _core.view.getUI(ViewManager.PANEL_INPUT).showInput(Language.DELETE_BY_PASS[0],Language.ACTIVEPANEL_S[38],func);
         }
         else
         {
            doBuyDiscountGift(true);
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActDate() : IntroText
      {
         return this._719803452consumeActDate;
      }
      
      [Bindable(event="propertyChange")]
      public function get TA_fb() : LinkTextArea
      {
         return this._79606734TA_fb;
      }
      
      public function __getConsumeAwardBtn1_click(param1:MouseEvent) : void
      {
         getStageConsumeAward(1);
      }
      
      [Bindable(event="propertyChange")]
      public function get List_fl() : List
      {
         return this._1846619111List_fl;
      }
      
      public function set DG_fb(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._65009144DG_fb;
         if(_loc2_ !== param1)
         {
            this._65009144DG_fb = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"DG_fb",_loc2_,param1));
         }
      }
      
      private function onGetTodayOnlineTime(param1:Object) : void
      {
         dailyActOnlineObj.time = param1.t;
         dailyActOnlineObj.times = param1.f != undefined ? param1.f : 0;
         setOnlineActiveTimerText();
         closeTimer();
         onlineTimer = new Timer(60000);
         onlineTimer.addEventListener(TimerEvent.TIMER,onTimer,false,0,false);
         onlineTimer.start();
      }
      
      [Bindable(event="propertyChange")]
      public function get SC_boss() : CharactorShowCanvas
      {
         return this._1637688324SC_boss;
      }
      
      private function _GameIntroPanel_DataGridColumn19_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn19 = _loc1_;
         _loc1_.dataField = "key";
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn19",_GameIntroPanel_DataGridColumn19);
         return _loc1_;
      }
      
      public function set TA_boss(param1:LinkTextArea) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._807442945TA_boss;
         if(_loc2_ !== param1)
         {
            this._807442945TA_boss = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"TA_boss",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_DataGridColumn3_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn3 = _loc1_;
         _loc1_.width = 193;
         _loc1_.dataField = "Time";
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn3",_GameIntroPanel_DataGridColumn3);
         return _loc1_;
      }
      
      public function set vb_earnMoney(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554912757vb_earnMoney;
         if(_loc2_ !== param1)
         {
            this._1554912757vb_earnMoney = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"vb_earnMoney",_loc2_,param1));
         }
      }
      
      public function setGameAwardGiftState(param1:Boolean) : void
      {
         var _loc2_:Object = null;
         if(param1 == 1 || param1 == "1")
         {
            _itemIcon = new Image();
            _loc2_ = _core.getTemplateData(GamePredef.TBL_ITEM_TEMPLATE,2059,false);
            _itemIcon.source = ResManager.getIconUrl(_loc2_.iconCode);
            ResManager.setColorCode(_itemIcon,_loc2_.colorCode);
            i8.addChild(_itemIcon);
         }
      }
      
      private function _GameIntroPanel_ClassFactory12_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = RendererItemArray;
         return _loc1_;
      }
      
      private function _GameIntroPanel_ClassFactory3_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = GameIntroPanel_inlineComponent3;
         _loc1_.properties = {"outerDocument":this};
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get getDiscountBtn() : BasicGlowButton
      {
         return this._1176746971getDiscountBtn;
      }
      
      private function loadErrorHandler(param1:IOErrorEvent) : void
      {
         param1.currentTarget.removeEventListener(ProgressEvent.PROGRESS,loadProgressHandler);
         param1.currentTarget.removeEventListener(IOErrorEvent.IO_ERROR,loadErrorHandler);
         param1.currentTarget.removeEventListener(Event.COMPLETE,loadCompleteHandler);
         systemInfo.text = Language.LOGINCANVAS_S[3];
      }
      
      [Bindable(event="propertyChange")]
      public function get getConsumeAwardBtn1() : BasicDelayButton
      {
         return this._411634732getConsumeAwardBtn1;
      }
      
      private function closeTimer() : void
      {
         if(onlineTimer != undefined)
         {
            onlineTimer.stop();
            onlineTimer.removeEventListener(TimerEvent.TIMER,onTimer);
            onlineTimer = null;
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get getConsumeAwardBtn4() : BasicDelayButton
      {
         return this._411634735getConsumeAwardBtn4;
      }
      
      [Bindable(event="propertyChange")]
      public function get getConsumeAwardBtn5() : BasicDelayButton
      {
         return this._411634736getConsumeAwardBtn5;
      }
      
      public function set contiSlot(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._404225515contiSlot;
         if(_loc2_ !== param1)
         {
            this._404225515contiSlot = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"contiSlot",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get getConsumeAwardBtn2() : BasicDelayButton
      {
         return this._411634733getConsumeAwardBtn2;
      }
      
      private function initTrolley() : void
      {
         _core.remote.call("getShopAward",new Responder(onGetShopAward));
      }
      
      public function set getStageConsumeAwardBtn0(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1083063779getStageConsumeAwardBtn0;
         if(_loc2_ !== param1)
         {
            this._1083063779getStageConsumeAwardBtn0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getStageConsumeAwardBtn0",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get getConsumeAwardBtn3() : BasicDelayButton
      {
         return this._411634734getConsumeAwardBtn3;
      }
      
      public function set skillSlot2(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1596220963skillSlot2;
         if(_loc2_ !== param1)
         {
            this._1596220963skillSlot2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"skillSlot2",_loc2_,param1));
         }
      }
      
      public function set skillSlot3(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1596220964skillSlot3;
         if(_loc2_ !== param1)
         {
            this._1596220964skillSlot3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"skillSlot3",_loc2_,param1));
         }
      }
      
      public function set skillSlot4(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1596220965skillSlot4;
         if(_loc2_ !== param1)
         {
            this._1596220965skillSlot4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"skillSlot4",_loc2_,param1));
         }
      }
      
      public function set skillSlot1(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1596220962skillSlot1;
         if(_loc2_ !== param1)
         {
            this._1596220962skillSlot1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"skillSlot1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get noticeBtn0() : BasicGlowButton
      {
         return this._1269814196noticeBtn0;
      }
      
      [Bindable(event="propertyChange")]
      public function get noticeBtn1() : BasicGlowButton
      {
         return this._1269814195noticeBtn1;
      }
      
      private function set equiptActiveList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2088576552equiptActiveList;
         if(_loc2_ !== param1)
         {
            this._2088576552equiptActiveList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"equiptActiveList",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      private function get nextConti() : int
      {
         return this._1191222340nextConti;
      }
      
      private function _GameIntroPanel_RadioButtonGroup2_i() : RadioButtonGroup
      {
         var _loc1_:RadioButtonGroup = null;
         _loc1_ = new RadioButtonGroup();
         rgBoss = _loc1_;
         _loc1_.addEventListener("itemClick",__rgBoss_itemClick);
         _loc1_.initialized(this,"rgBoss");
         return _loc1_;
      }
      
      private function changeMiniMapMsgBtnStyle() : void
      {
         var _loc1_:int = 0;
         if(getFestBtn.enabled == true)
         {
            _loc1_ = 1;
         }
         if(_core.player.level < 30 && _loc1_ == 1)
         {
            getFestBtn.enabled = false;
         }
         if(_core.player.level < 30 && _loc1_ == 1)
         {
            getFestBtn.enabled = true;
         }
      }
      
      private function initCash() : void
      {
         _core.remote.call("getPointAward",new Responder(onGetPoint));
      }
      
      private function initPets() : void
      {
         var _loc1_:int = 0;
         var _loc2_:XML = null;
         var _loc3_:XML = null;
         var _loc4_:Object = null;
         var _loc5_:Object = null;
         var _loc6_:int = 0;
         if(!pets_load)
         {
            _loc1_ = 67;
            petItemList = new ArrayCollection();
            _loc2_ = new XML(xmlPet);
            for each(_loc3_ in _loc2_.Pet)
            {
               _loc4_ = new Object();
               _loc4_.text = _loc3_.@Name.toString();
               _loc4_.ID = _loc3_.@ID.toString();
               _loc4_.Level = _loc3_.@Level.toString();
               _loc4_.Description = _loc3_.@Description.toString();
               _loc4_.cid = parseInt(_loc3_.@CID.toString());
               _loc4_.URL = ResManager.getResUrl(GameData.d[GamePredef.TBL_CREATURE][_loc3_.@CID.toString()].resCode);
               _loc4_.icon = ResManager.ICON_PET_STANDBY;
               _loc5_ = new Object();
               _loc6_ = 0;
               while(_loc6_ <= GameData.d[GamePredef.TBL_SHOP_SLOT].length)
               {
                  if(Boolean(GameData.d[GamePredef.TBL_SHOP_SLOT][_loc6_] && GameData.d[GamePredef.TBL_SHOP_SLOT][_loc6_].type == GamePredef.TBL_ITEM_TEMPLATE && GameData.d[GamePredef.TBL_SHOP_SLOT][_loc6_].itemId == _loc4_.ID && GameData.d[GamePredef.TBL_SHOP_SLOT][_loc6_].st != 5) && Boolean(GameData.d[GamePredef.TBL_SHOP_SLOT][_loc6_].sid == _loc1_) && GameData.d[GamePredef.TBL_SHOP_SLOT][_loc6_].gold >= 0)
                  {
                     _loc4_.shopSlot = GameData.d[GamePredef.TBL_SHOP_SLOT][_loc6_];
                     petItemList.addItem(_loc4_);
                  }
                  _loc6_++;
               }
               if(_loc4_.ID == "-1")
               {
                  _loc4_.shopSlot = null;
                  petItemList.addItem(_loc4_);
               }
            }
            pets_load = true;
         }
      }
      
      private function _GameIntroPanel_DataGridColumn17_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn17 = _loc1_;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory4_c();
         _loc1_.width = 80;
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn17",_GameIntroPanel_DataGridColumn17);
         return _loc1_;
      }
      
      private function onFbItemClickHandler(param1:ListEvent) : void
      {
         img_fb.source = param1.itemRenderer.data.url;
         TA_fb.htmlText = param1.itemRenderer.data.desc;
      }
      
      public function __tabBtn0_click(param1:MouseEvent) : void
      {
         tabBtnClick(0);
      }
      
      private function _GameIntroPanel_DataGridColumn1_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn1 = _loc1_;
         _loc1_.width = 85;
         _loc1_.dataField = "Name";
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn1",_GameIntroPanel_DataGridColumn1);
         return _loc1_;
      }
      
      public function set DG_active(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2118150722DG_active;
         if(_loc2_ !== param1)
         {
            this._2118150722DG_active = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"DG_active",_loc2_,param1));
         }
      }
      
      private function take() : void
      {
         if(!_core.player.enoughBag(1))
         {
            _core.sysMidNote(Language.AWARDCODEPANEL_S[0]);
            return;
         }
         var _loc1_:String = ti.text.slice(0,1);
         if(Boolean(ti.text) && Boolean(ti.text.length) && (_loc1_ == PRE_1 || _loc1_ == PRE_2 || _loc1_ == PRE_3 || _loc1_ == PRE_A || _loc1_ == PRE_O || ti.text.length == 9) > 0)
         {
            _core.remote.uc(ti.text);
         }
         ti.text = "";
      }
      
      private function _GameIntroPanel_ClassFactory10_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = RendererItemArray;
         return _loc1_;
      }
      
      private function _GameIntroPanel_DataGridColumn28_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn28 = _loc1_;
         _loc1_.sortable = false;
         _loc1_.width = 340;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory10_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn28",_GameIntroPanel_DataGridColumn28);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get ti_tz() : TextInput
      {
         return this._110351504ti_tz;
      }
      
      private function _GameIntroPanel_ClassFactory1_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = GameIntroPanel_inlineComponent1;
         _loc1_.properties = {"outerDocument":this};
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      private function get petItemList() : ArrayCollection
      {
         return this._32480112petItemList;
      }
      
      public function __StageConsumeBtn0_click(param1:MouseEvent) : void
      {
         showStagePlatform(0);
      }
      
      private function onTimer(param1:TimerEvent) : void
      {
         var _loc2_:Date = null;
         _loc2_ = new Date();
         timerDate = _loc2_.getDate();
         if(initDate != timerDate)
         {
            dailyActOnlineObj = {
               "time":0,
               "times":0
            };
            initDate = timerDate;
         }
         dailyActOnlineObj.time += 1;
         setOnlineActiveTimerText();
      }
      
      public function set rgActives(param1:RadioButtonGroup) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._267684296rgActives;
         if(_loc2_ !== param1)
         {
            this._267684296rgActives = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"rgActives",_loc2_,param1));
         }
      }
      
      public function ___GameIntroPanel_Canvas37_show(param1:FlexEvent) : void
      {
         initDailyAct();
      }
      
      public function set sysInfoCanvas(param1:Canvas) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._732738989sysInfoCanvas;
         if(_loc2_ !== param1)
         {
            this._732738989sysInfoCanvas = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sysInfoCanvas",_loc2_,param1));
         }
      }
      
      public function __tabBtn5_click(param1:MouseEvent) : void
      {
         tabBtnClick(5);
      }
      
      private function dateFormatter(param1:int) : String
      {
         if(!param1)
         {
            return "";
         }
         var _loc2_:Date = new Date(param1 * 1000);
         return _loc2_.getMonth() + 1 + "-" + _loc2_.getDate() + " " + _loc2_.getHours() + ":" + _loc2_.getMinutes();
      }
      
      private function buyPet() : void
      {
         var bagpanel:* = _core.view.getUI(ViewManager.PANEL_BAG);
         var func:Function = function(param1:String):void
         {
            _core.remote.call("unlockMoney",new Responder(doBuyPet),MD5.hash(param1));
         };
         if(bagpanel.goldDisable())
         {
            _core.view.getUI(ViewManager.PANEL_INPUT).showInput(Language.DELETE_BY_PASS[0],Language.ACTIVEPANEL_S[38],func);
         }
         else
         {
            doBuyPet(true);
         }
      }
      
      public function __getStageConsumeAwardBtn0_click(param1:MouseEvent) : void
      {
         getStageConsumeAward(0);
      }
      
      private function set _haveDiaryAwarded(param1:Boolean) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._534379936_haveDiaryAwarded;
         if(_loc2_ !== param1)
         {
            this._534379936_haveDiaryAwarded = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"_haveDiaryAwarded",_loc2_,param1));
         }
      }
      
      public function set consumeActivity0(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._836980325consumeActivity0;
         if(_loc2_ !== param1)
         {
            this._836980325consumeActivity0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActivity0",_loc2_,param1));
         }
      }
      
      public function set consumeActivity3(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._836980328consumeActivity3;
         if(_loc2_ !== param1)
         {
            this._836980328consumeActivity3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActivity3",_loc2_,param1));
         }
      }
      
      public function set consumeActivity4(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._836980329consumeActivity4;
         if(_loc2_ !== param1)
         {
            this._836980329consumeActivity4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActivity4",_loc2_,param1));
         }
      }
      
      private function initConsume() : *
      {
         _core.remote.call("getConsume",new Responder(onGetConsume));
      }
      
      public function set consumeActivity2(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._836980327consumeActivity2;
         if(_loc2_ !== param1)
         {
            this._836980327consumeActivity2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActivity2",_loc2_,param1));
         }
      }
      
      public function set consumeActivity1(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._836980326consumeActivity1;
         if(_loc2_ !== param1)
         {
            this._836980326consumeActivity1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActivity1",_loc2_,param1));
         }
      }
      
      public function __StageConsumeBtn5_click(param1:MouseEvent) : void
      {
         showStagePlatform(5);
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActDate0() : IntroText
      {
         return this._839070484consumeActDate0;
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActDate1() : IntroText
      {
         return this._839070483consumeActDate1;
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActDate2() : IntroText
      {
         return this._839070482consumeActDate2;
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActDate3() : IntroText
      {
         return this._839070481consumeActDate3;
      }
      
      private function initConsumeAward() : *
      {
         _core.remote.getConsumeAwardList();
      }
      
      private function _GameIntroPanel_DataGridColumn15_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn15 = _loc1_;
         _loc1_.dataField = "value";
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn15",_GameIntroPanel_DataGridColumn15);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get getContiBtn() : BasicGlowButton
      {
         return this._1510655195getContiBtn;
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActDate4() : IntroText
      {
         return this._839070480consumeActDate4;
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActDate5() : IntroText
      {
         return this._839070479consumeActDate5;
      }
      
      private function loadSystemInfo() : void
      {
         clickNotice(0);
      }
      
      [Bindable(event="propertyChange")]
      public function get i7() : ItemSlot
      {
         return this._3310i7;
      }
      
      [Bindable(event="propertyChange")]
      public function get i8() : ItemSlot
      {
         return this._3311i8;
      }
      
      public function set propertyPentagon(param1:PentagonCanvas) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._805962357propertyPentagon;
         if(_loc2_ !== param1)
         {
            this._805962357propertyPentagon = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"propertyPentagon",_loc2_,param1));
         }
      }
      
      public function set consumeActivity5(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._836980330consumeActivity5;
         if(_loc2_ !== param1)
         {
            this._836980330consumeActivity5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActivity5",_loc2_,param1));
         }
      }
      
      private function set activityItemList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._296859264activityItemList;
         if(_loc2_ !== param1)
         {
            this._296859264activityItemList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"activityItemList",_loc2_,param1));
         }
      }
      
      public function init() : void
      {
         var _loc1_:Date = new Date();
         initDate = _loc1_.getDate();
         initPets();
         initPenalConfig();
         _sortForDiary.fields = [new SortField("_st",false,false,true),new SortField("pos",false,false,true),new SortField("id",false,false,true)];
      }
      
      public function set tabBtn0(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554141559tabBtn0;
         if(_loc2_ !== param1)
         {
            this._1554141559tabBtn0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn0",_loc2_,param1));
         }
      }
      
      public function set tabBtn1(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554141558tabBtn1;
         if(_loc2_ !== param1)
         {
            this._1554141558tabBtn1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      private function get airBossList() : ArrayCollection
      {
         return this._634901781airBossList;
      }
      
      public function set tabBtn2(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554141557tabBtn2;
         if(_loc2_ !== param1)
         {
            this._1554141557tabBtn2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn2",_loc2_,param1));
         }
      }
      
      public function set ti(param1:TextInput) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._3701ti;
         if(_loc2_ !== param1)
         {
            this._3701ti = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ti",_loc2_,param1));
         }
      }
      
      public function set tabBtn3(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554141556tabBtn3;
         if(_loc2_ !== param1)
         {
            this._1554141556tabBtn3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn3",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_DataGridColumn26_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn26 = _loc1_;
         _loc1_.sortable = false;
         _loc1_.width = 340;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory9_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn26",_GameIntroPanel_DataGridColumn26);
         return _loc1_;
      }
      
      public function set tabBtn4(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554141555tabBtn4;
         if(_loc2_ !== param1)
         {
            this._1554141555tabBtn4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn4",_loc2_,param1));
         }
      }
      
      public function set tabBtn6(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554141553tabBtn6;
         if(_loc2_ !== param1)
         {
            this._1554141553tabBtn6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn6",_loc2_,param1));
         }
      }
      
      public function autoClick(param1:int) : void
      {
         tabBtnClick(param1);
         if(param1 == 7)
         {
            flTabBtnClick(0);
         }
      }
      
      public function set tabBtn8(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554141551tabBtn8;
         if(_loc2_ !== param1)
         {
            this._1554141551tabBtn8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn8",_loc2_,param1));
         }
      }
      
      public function set tabBtn9(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554141550tabBtn9;
         if(_loc2_ !== param1)
         {
            this._1554141550tabBtn9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn9",_loc2_,param1));
         }
      }
      
      public function getStageConsumeAward(param1:int) : *
      {
         var _loc4_:Number = NaN;
         var _loc5_:Number = NaN;
         var _loc2_:Date = new Date();
         var _loc3_:Number = _loc2_.getTime() / 1000;
         if(Boolean(this["consumeActivity" + param1].dataProvider) && Boolean(this["consumeActivity" + param1].dataProvider.getItemAt(0)))
         {
            _loc4_ = Number(this["consumeActivity" + param1].dataProvider.getItemAt(0).end);
            _loc5_ = Number(this["consumeActivity" + param1].dataProvider.getItemAt(0).start);
            if(_loc3_ > _loc4_ && param1 < 5 || _loc3_ > _loc5_ && param1 == 5)
            {
               _core.remote.takeStageConsumeAward(param1);
            }
            else
            {
               Alert.show(Language.SYSTEMSHOPPANEL_U[62],"",Alert.YES,null,null);
            }
         }
         else
         {
            Alert.show(Language.SYSTEMSHOPPANEL_U[63],"",Alert.YES,null,null);
         }
      }
      
      private function _GameIntroPanel_DataGridColumn37_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn37 = _loc1_;
         _loc1_.width = 65;
         _loc1_.dataField = "act";
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn37",_GameIntroPanel_DataGridColumn37);
         return _loc1_;
      }
      
      public function set tabBtn5(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554141554tabBtn5;
         if(_loc2_ !== param1)
         {
            this._1554141554tabBtn5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn5",_loc2_,param1));
         }
      }
      
      public function newServerActLink(param1:int) : void
      {
         tabBtnClick(8);
         if(param1 == 14)
         {
            flTabBtnClick(param1 - 9);
         }
         else
         {
            flTabBtnClick(param1 - 8);
         }
      }
      
      public function set lb_festdesc(param1:DescriptionLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1733959322lb_festdesc;
         if(_loc2_ !== param1)
         {
            this._1733959322lb_festdesc = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"lb_festdesc",_loc2_,param1));
         }
      }
      
      public function set tabBtn7(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1554141552tabBtn7;
         if(_loc2_ !== param1)
         {
            this._1554141552tabBtn7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn7",_loc2_,param1));
         }
      }
      
      public function ___GameIntroPanel_LinkButton3_click(param1:MouseEvent) : void
      {
         linkbutton_clickHandler(2);
      }
      
      [Bindable(event="propertyChange")]
      public function get ti_zl() : TextInput
      {
         return this._110351676ti_zl;
      }
      
      public function __actBtn0_click(param1:MouseEvent) : void
      {
         getActAward(param1);
      }
      
      public function __toCar_click(param1:MouseEvent) : void
      {
         openShopTrolley();
      }
      
      public function __getContiBtn_click(param1:MouseEvent) : void
      {
         buyContiGift();
      }
      
      public function set getFestBtn(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._74227366getFestBtn;
         if(_loc2_ !== param1)
         {
            this._74227366getFestBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getFestBtn",_loc2_,param1));
         }
      }
      
      public function __getConsumeAwardBtn_click(param1:MouseEvent) : void
      {
         getConsumeAward();
      }
      
      public function reset() : void
      {
         if(!initialized)
         {
            return;
         }
         flag = new Object();
         dailySlot.clean();
         DiscountSlot.clean();
         contiSlot.clean();
         festSlot.clean();
         getGiftBtn.enabled = false;
         getDiscountBtn.enabled = false;
         getContiBtn.enabled = false;
         getFestBtn.enabled = false;
         _haveDiaryAwarded = false;
         totalAct.text = "0";
      }
      
      private function set enableActiveList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1809115815enableActiveList;
         if(_loc2_ !== param1)
         {
            this._1809115815enableActiveList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"enableActiveList",_loc2_,param1));
         }
      }
      
      public function __rgBoss_itemClick(param1:ItemClickEvent) : void
      {
         changeBossArr(param1);
      }
      
      public function set totalAct(param1:BasicTxtButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._849924434totalAct;
         if(_loc2_ !== param1)
         {
            this._849924434totalAct = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"totalAct",_loc2_,param1));
         }
      }
      
      public function set trolleyDG(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._529071784trolleyDG;
         if(_loc2_ !== param1)
         {
            this._529071784trolleyDG = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"trolleyDG",_loc2_,param1));
         }
      }
      
      public function set getAwardsByCode(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._425076048getAwardsByCode;
         if(_loc2_ !== param1)
         {
            this._425076048getAwardsByCode = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getAwardsByCode",_loc2_,param1));
         }
      }
      
      private function onBossItemClickHandler(param1:ListEvent) : void
      {
         if(SC_boss.url != param1.itemRenderer.data.url)
         {
            SC_boss.url = param1.itemRenderer.data.url;
         }
         TA_boss.htmlText = param1.itemRenderer.data.desc;
         SC_boss.color = param1.itemRenderer.data.colorCode;
      }
      
      private function _GameIntroPanel_DataGridColumn13_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn13 = _loc1_;
         _loc1_.width = 100;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory3_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn13",_GameIntroPanel_DataGridColumn13);
         return _loc1_;
      }
      
      private function systemAward() : void
      {
         _core.remote.gtg();
         i8.removeAllChildren();
      }
      
      public function set panelTitle(param1:BasicTitleCanvas) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1287834292panelTitle;
         if(_loc2_ !== param1)
         {
            this._1287834292panelTitle = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"panelTitle",_loc2_,param1));
         }
      }
      
      public function set img_fb(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1185079624img_fb;
         if(_loc2_ !== param1)
         {
            this._1185079624img_fb = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"img_fb",_loc2_,param1));
         }
      }
      
      public function getStageConsumeAwardList(param1:Object, param2:Object) : *
      {
         var _loc4_:int = 0;
         var _loc5_:ArrayCollection = null;
         var _loc6_:* = undefined;
         var _loc7_:Object = null;
         var _loc8_:Object = null;
         var _loc9_:String = null;
         var _loc10_:int = 0;
         var _loc3_:* = Number(param1.stageNum);
         _loc4_ = _loc3_;
         while(_loc4_ <= 5)
         {
            this["StageConsumeBtn" + _loc4_].visible = false;
            _loc4_++;
         }
         _loc4_ = 0;
         while(_loc4_ < _loc3_)
         {
            this["StageConsumeBtn" + _loc4_].visible = true;
            _loc5_ = new ArrayCollection();
            if(Boolean(param1[_loc4_]) && Boolean(param1[_loc4_].awardList))
            {
               for(_loc6_ in param1[_loc4_].awardList)
               {
                  _loc7_ = param1[_loc4_].awardList[_loc6_];
                  _loc8_ = new Object();
                  _loc8_.id = int(_loc6_);
                  if(_loc7_.max <= 0)
                  {
                     _loc8_.key = Language.SYSTEMSHOPPANEL_U[56] + _loc7_.min;
                  }
                  else
                  {
                     _loc8_.key = _loc7_.min + "<=" + Language.SYSTEMSHOPPANEL_U[55] + "<=" + _loc7_.max;
                  }
                  _loc8_.start = Number(param1[_loc4_].start);
                  _loc8_.end = Number(param1[_loc4_].end);
                  _loc8_.array = _loc7_.award;
                  _loc8_.point = _loc7_.point;
                  _loc8_.i = int(_loc7_.min);
                  _loc5_.addItem(_loc8_);
               }
               if(Boolean(param1[_loc4_].start) && Boolean(param1[_loc4_].end))
               {
                  _loc9_ = Language.ACTIVEPANEL_S[60].replace("{start}",dateFormatter2(param1[_loc4_].start));
                  _loc9_ = _loc9_.replace("{end}",dateFormatter2(param1[_loc4_].end));
                  if(Boolean(param2 && param2[_loc4_] && param2[_loc4_].total && param2[_loc4_].start) && Boolean(Number(param2[_loc4_].start) == Number(param1[_loc4_].start)) && Boolean(param2[_loc4_].end) && Number(param2[_loc4_].end) == Number(param1[_loc4_].end))
                  {
                     _loc9_ = _loc9_.replace("{money}",param2[_loc4_].total);
                  }
                  else
                  {
                     _loc9_ = _loc9_.replace("{money}",0);
                  }
                  if(Boolean(param1[5]) && Boolean(param1[5].end))
                  {
                     _loc9_ += Language.ACTIVEPANEL_S[85].replace("{time}",dateFormatter2(param1[5].end));
                  }
                  else
                  {
                     _loc9_ += Language.ACTIVEPANEL_S[62];
                  }
                  if(Boolean(param1[5]) && Boolean(param1[5].awardList) && Boolean(param1[5].awardList[0]) && Boolean(param1[5].awardList[0].award) && Boolean(param1[5].awardList[0].award[0]))
                  {
                     _loc9_ += Language.ACTIVEPANEL_S[80].replace("{money}",param1[_loc4_].limit);
                  }
                  this["consumeAcMsg" + _loc4_] = _loc9_;
                  this["consumeActDate" + _loc4_].text = this["consumeAcMsg" + _loc4_];
               }
               else
               {
                  this["consumeActDate" + _loc4_].text = Language.SYSTEMSHOPPANEL_U[52] + Language.ACTIVEPANEL_S[62];
               }
            }
            this["consumeActivity" + _loc4_].dataProvider = _loc5_;
            _loc4_++;
         }
         _loc5_ = new ArrayCollection();
         if(Boolean(param1[5]) && Boolean(param1[5].awardList) && Boolean(param1[5].awardList[0]) && Boolean(param1[5].awardList[0].award) && Boolean(param1[5].awardList[0].award[0]))
         {
            this["StageConsumeBtn5"].visible = true;
            for(_loc6_ in param1[5].awardList)
            {
               _loc7_ = param1[5].awardList[_loc6_];
               _loc8_ = new Object();
               _loc8_.id = int(_loc6_);
               _loc8_.start = Number(param1[5].start);
               _loc8_.end = Number(param1[5].end);
               _loc8_.array = _loc7_.award;
               _loc8_.point = _loc7_.point;
               _loc5_.addItem(_loc8_);
            }
            if(param1[5].enable)
            {
               _loc9_ = Language.ACTIVEPANEL_S[82];
               _loc10_ = 0;
               while(_loc10_ < _loc3_)
               {
                  _loc9_ += Language.ACTIVEPANEL_S[81].replace("{num}",_loc10_ + 1).replace("{money}",param1[_loc10_].limit);
                  _loc10_++;
               }
               _loc9_ += Language.ACTIVEPANEL_S[83];
               _loc10_ = 0;
               while(_loc10_ < _loc3_)
               {
                  if(Boolean(param2 && param2[_loc10_] && param2[_loc10_].start) && Boolean(Number(param2[_loc10_].start) == Number(param1[_loc10_].start)) && Boolean(param2[_loc10_].end) && Number(param2[_loc10_].end) == Number(param1[_loc10_].end))
                  {
                     _loc9_ += Language.ACTIVEPANEL_S[84].replace("{num}",_loc10_ + 1).replace("{money}",param2[_loc10_].total);
                  }
                  else
                  {
                     _loc9_ += Language.ACTIVEPANEL_S[84].replace("{num}",_loc10_ + 1).replace("{money}",0);
                  }
                  _loc10_++;
               }
               if(Boolean(param1[5]) && Boolean(param1[5].end) && Boolean(param1[5].start))
               {
                  _loc9_ += Language.ACTIVEPANEL_S[86].replace("{time1}",dateFormatter2(param1[5].start)).replace("{time2}",dateFormatter2(param1[5].end));
               }
               this["consumeAcMsg5"] = _loc9_;
               this["consumeActDate5"].text = this["consumeAcMsg5"];
            }
         }
         this["consumeActivity5"].dataProvider = _loc5_;
      }
      
      public function set vs(param1:ViewStack) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._3773vs;
         if(_loc2_ !== param1)
         {
            this._3773vs = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"vs",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get vs_stageConsume() : ViewStack
      {
         return this._536153440vs_stageConsume;
      }
      
      [Bindable(event="propertyChange")]
      public function get Btn_AllFest() : LinkButton
      {
         return this._2096601730Btn_AllFest;
      }
      
      private function _GameIntroPanel_DataGridColumn24_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn24 = _loc1_;
         _loc1_.sortable = false;
         _loc1_.width = 340;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory8_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn24",_GameIntroPanel_DataGridColumn24);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get festSlot() : ItemSlot
      {
         return this._223647102festSlot;
      }
      
      [Bindable(event="propertyChange")]
      public function get vs_fl() : ViewStack
      {
         return this._112496008vs_fl;
      }
      
      public function set selectA(param1:RoundedButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1978100421selectA;
         if(_loc2_ !== param1)
         {
            this._1978100421selectA = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"selectA",_loc2_,param1));
         }
      }
      
      public function set selectB(param1:RoundedButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1978100422selectB;
         if(_loc2_ !== param1)
         {
            this._1978100422selectB = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"selectB",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get xmlPet() : XML
      {
         return this._755507832xmlPet;
      }
      
      public function set selectACar(param1:RoundedButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1656558897selectACar;
         if(_loc2_ !== param1)
         {
            this._1656558897selectACar = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"selectACar",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get petLevel() : RoundedLabel
      {
         return this._464115109petLevel;
      }
      
      public function __getConsumeAwardBtn4_click(param1:MouseEvent) : void
      {
         getStageConsumeAward(4);
      }
      
      private function _GameIntroPanel_DataGridColumn35_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn35 = _loc1_;
         _loc1_.sortable = false;
         _loc1_.width = 340;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory14_c();
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn35",_GameIntroPanel_DataGridColumn35);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get DG_boss() : DataGrid
      {
         return this._1950825047DG_boss;
      }
      
      public function set getGiftBtn(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1064241878getGiftBtn;
         if(_loc2_ !== param1)
         {
            this._1064241878getGiftBtn = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getGiftBtn",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get petDataList() : List
      {
         return this._579057063petDataList;
      }
      
      [Bindable(event="propertyChange")]
      public function get StageConsumeBtn0() : BasicDelayButton
      {
         return this._1632084558StageConsumeBtn0;
      }
      
      [Bindable(event="propertyChange")]
      public function get StageConsumeBtn1() : BasicDelayButton
      {
         return this._1632084557StageConsumeBtn1;
      }
      
      [Bindable(event="propertyChange")]
      public function get StageConsumeBtn3() : BasicDelayButton
      {
         return this._1632084555StageConsumeBtn3;
      }
      
      [Bindable(event="propertyChange")]
      public function get StageConsumeBtn4() : BasicDelayButton
      {
         return this._1632084554StageConsumeBtn4;
      }
      
      [Bindable(event="propertyChange")]
      public function get StageConsumeBtn5() : BasicDelayButton
      {
         return this._1632084553StageConsumeBtn5;
      }
      
      public function getGameGift() : void
      {
         _core.remote.searchGameGift();
      }
      
      public function sortConsumeAwardList(param1:Object, param2:Object) : *
      {
         var _loc3_:int = int(param1.id);
         var _loc4_:int = int(param2.id);
         return ObjectUtil.numericCompare(_loc3_,_loc4_);
      }
      
      public function clearDiaryProgress() : void
      {
         var _loc3_:String = null;
         var _loc4_:Sort = null;
         var _loc5_:Object = null;
         var _loc6_:Object = null;
         var _loc1_:ArrayCollection = new ArrayCollection();
         var _loc2_:Object = _core.data.gameData[GamePredef.TBL_DIARY];
         for(_loc3_ in _loc2_)
         {
            _loc5_ = _loc2_[_loc3_];
            if(_loc5_)
            {
               _loc6_ = _loc5_;
               if(_loc5_.max > 0)
               {
                  _loc6_._numStr = "0/" + _loc5_.max;
               }
               else
               {
                  _loc6_._numStr = "0/" + Language.GAMEINTROPANEL_U[41];
               }
               _loc6_._num = 0;
               _loc6_._st = 0;
               _loc1_.addItem(_loc6_);
            }
         }
         _loc4_ = new Sort();
         _loc4_.fields = [new SortField("pos",false,false,true),new SortField("id",false,false,true)];
         _loc1_.sort = _loc4_;
         _loc1_.refresh();
         diaryList = _loc1_;
      }
      
      public function set vb_levelUp(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._322625876vb_levelUp;
         if(_loc2_ !== param1)
         {
            this._322625876vb_levelUp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"vb_levelUp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get StageConsumeBtn2() : BasicDelayButton
      {
         return this._1632084556StageConsumeBtn2;
      }
      
      public function set tabBtn10(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._933747994tabBtn10;
         if(_loc2_ !== param1)
         {
            this._933747994tabBtn10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn10",_loc2_,param1));
         }
      }
      
      public function onGetShopAward(param1:Object) : void
      {
         var _loc5_:* = undefined;
         var _loc6_:Object = null;
         var _loc7_:Object = null;
         var _loc2_:ArrayCollection = new ArrayCollection();
         var _loc3_:Date = new Date();
         var _loc4_:int = _loc3_.getTime() / 1000;
         for(_loc5_ in param1)
         {
            _loc6_ = param1[_loc5_];
            if(_loc5_ != "firstTime")
            {
               if(_loc5_ != "information")
               {
                  if(_loc6_.start == undefined || _loc6_.end == undefined || _loc6_.start == 0 && _loc6_.end == 0 || _loc4_ >= _loc6_.start && (_loc4_ <= _loc6_.end || _loc6_.end == 0))
                  {
                     _loc7_ = new Object();
                     _loc7_.id = int(_loc5_);
                     if(_loc6_.j <= 0)
                     {
                        _loc7_.key = Language.SYSTEMSHOPPANEL_U[43] + _loc6_.i;
                     }
                     else
                     {
                        _loc7_.key = _loc6_.i + "<=" + Language.SYSTEMSHOPPANEL_U[42] + "<" + _loc6_.j;
                     }
                     _loc7_.type = _loc6_.itemType;
                     _loc7_.itemId = _loc6_.itemId;
                     _loc7_.binded = _loc6_.binded;
                     _loc7_.start = _loc6_.start;
                     _loc7_.group = 0;
                     if(_loc6_.group)
                     {
                        _loc7_.group = _loc6_.group;
                     }
                     if(_loc6_.start)
                     {
                        _loc7_.timeRange = Language.SYSTEMSHOPPANEL_U[53] + dateFormatter(_loc7_.start) + " " + Language.SYSTEMSHOPPANEL_U[51];
                        _loc7_.timeRange += _loc6_.end ? dateFormatter(_loc6_.end) : Language.SYSTEMSHOPPANEL_U[54];
                     }
                     else
                     {
                        _loc7_.timeRange = Language.SYSTEMSHOPPANEL_U[52];
                     }
                     _loc7_.q = _loc6_.quality;
                     _loc2_.addItem(_loc7_);
                  }
               }
            }
         }
         pointsCar = _loc2_;
         carItemShow();
      }
      
      private function set earnMoneyActiveList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1142482604earnMoneyActiveList;
         if(_loc2_ !== param1)
         {
            this._1142482604earnMoneyActiveList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"earnMoneyActiveList",_loc2_,param1));
         }
      }
      
      private function initDefaultViews() : void
      {
         var _loc1_:Object = activityItemList.getItemAt(0);
         var _loc2_:ListEvent = new ListEvent(ListEvent.ITEM_CLICK);
         _loc2_.itemRenderer = new DataGridItemRenderer();
         _loc2_.itemRenderer.data = _loc1_;
         onActItemClickHandler(_loc2_);
         var _loc3_:Object = fbList.getItemAt(0);
         var _loc4_:ListEvent = new ListEvent(ListEvent.ITEM_CLICK);
         _loc4_.itemRenderer = new DataGridItemRenderer();
         _loc4_.itemRenderer.data = _loc3_;
         onFbItemClickHandler(_loc4_);
         var _loc5_:Object = groundBossList.getItemAt(0);
         var _loc6_:ListEvent = new ListEvent(ListEvent.ITEM_CLICK);
         _loc6_.itemRenderer = new DataGridItemRenderer();
         _loc6_.itemRenderer.data = _loc5_;
         onBossItemClickHandler(_loc6_);
         var _loc7_:Object = petItemList.getItemAt(0);
         var _loc8_:ListEvent = new ListEvent(ListEvent.ITEM_CLICK);
         _loc8_.itemRenderer = new DataGridItemRenderer();
         _loc8_.itemRenderer.data = _loc7_;
         onPetItemClickHandler(_loc8_);
      }
      
      private function _GameIntroPanel_DataGridColumn11_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn11 = _loc1_;
         _loc1_.width = 70;
         _loc1_.dataField = "level";
         _loc1_.sortCompareFunction = levelSortCompareFunction2;
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn11",_GameIntroPanel_DataGridColumn11);
         return _loc1_;
      }
      
      public function set cashDG(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1367571722cashDG;
         if(_loc2_ !== param1)
         {
            this._1367571722cashDG = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"cashDG",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get vb_earnMoney() : VBox
      {
         return this._1554912757vb_earnMoney;
      }
      
      [Bindable(event="propertyChange")]
      public function get DG_fb() : DataGrid
      {
         return this._65009144DG_fb;
      }
      
      public function set DiscountSlot(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._713858815DiscountSlot;
         if(_loc2_ !== param1)
         {
            this._713858815DiscountSlot = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"DiscountSlot",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get TA_boss() : LinkTextArea
      {
         return this._807442945TA_boss;
      }
      
      private function set diaryList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1521020673diaryList;
         if(_loc2_ !== param1)
         {
            this._1521020673diaryList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"diaryList",_loc2_,param1));
         }
      }
      
      public function set img_active(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1803236098img_active;
         if(_loc2_ !== param1)
         {
            this._1803236098img_active = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"img_active",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_DataGridColumn22_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn22 = _loc1_;
         _loc1_.dataField = "";
         _loc1_.width = 40;
         _loc1_.labelFunction = timeLimitCheck;
         _loc1_.itemRenderer = _GameIntroPanel_ClassFactory7_c();
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn22",_GameIntroPanel_DataGridColumn22);
         return _loc1_;
      }
      
      private function loadCompleteHandler(param1:Event) : void
      {
         var _loc2_:String = null;
         param1.currentTarget.removeEventListener(ProgressEvent.PROGRESS,loadProgressHandler);
         param1.currentTarget.removeEventListener(IOErrorEvent.IO_ERROR,loadErrorHandler);
         param1.currentTarget.removeEventListener(Event.COMPLETE,loadCompleteHandler);
         _loc2_ = "<font color=\'#FFFFFF\'>" + param1.currentTarget.data + "</font>";
         systemInfo.htmlText = _loc2_;
         systemInfo.verticalScrollPosition = 0;
         if(param1.currentTarget == noticeLoader0)
         {
            noticeDataArr[0] = _loc2_;
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get skillSlot3() : ItemSlot
      {
         return this._1596220964skillSlot3;
      }
      
      [Bindable(event="propertyChange")]
      public function get skillSlot4() : ItemSlot
      {
         return this._1596220965skillSlot4;
      }
      
      private function _GameIntroPanel_DataGridColumn33_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn33 = _loc1_;
         _loc1_.sortable = true;
         _loc1_.sortCompareFunction = sortConsumeAwardList;
         _loc1_.dataField = "key";
         _loc1_.width = 200;
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn33",_GameIntroPanel_DataGridColumn33);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      private function get equiptActiveList() : ArrayCollection
      {
         return this._2088576552equiptActiveList;
      }
      
      public function set _selectedURL(param1:CharactorShowCanvas) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._401544427_selectedURL;
         if(_loc2_ !== param1)
         {
            this._401544427_selectedURL = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"_selectedURL",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get skillSlot1() : ItemSlot
      {
         return this._1596220962skillSlot1;
      }
      
      [Bindable(event="propertyChange")]
      public function get skillSlot2() : ItemSlot
      {
         return this._1596220963skillSlot2;
      }
      
      public function __tabBtn3_click(param1:MouseEvent) : void
      {
         tabBtnClick(3);
      }
      
      public function getConsumeAward() : *
      {
         var _loc3_:Number = NaN;
         var _loc1_:Date = new Date();
         var _loc2_:Number = _loc1_.getTime() / 1000;
         if(Boolean(consumeActivity.dataProvider) && Boolean(consumeActivity.dataProvider.getItemAt(0)))
         {
            _loc3_ = Number(consumeActivity.dataProvider.getItemAt(0).end);
            if(_loc2_ > _loc3_)
            {
               _core.remote.takeConsumeAward();
            }
            else
            {
               Alert.show(Language.SYSTEMSHOPPANEL_U[62],"",Alert.YES,null,null);
            }
         }
         else
         {
            Alert.show(Language.SYSTEMSHOPPANEL_U[63],"",Alert.YES,null,null);
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get rgActives() : RadioButtonGroup
      {
         return this._267684296rgActives;
      }
      
      public function initSystemAward() : void
      {
         iniGift();
      }
      
      private function linkbutton_clickHandler(param1:int) : void
      {
         if(param1 == 1)
         {
            navigateToURL(new URLRequest("http://vuaphapthuat.go.vn/bai-viet/huong-dan-tham-gia-su-kien-nap/4189.html"),"_blank");
         }
         else if(param1 == 2)
         {
            navigateToURL(new URLRequest("http://vuaphapthuat.go.vn/bai-viet/huong-dan-tham-gia-su-kien-xe-hang/4188.html"),"_blank");
         }
      }
      
      public function set classImg(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._692413227classImg;
         if(_loc2_ !== param1)
         {
            this._692413227classImg = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"classImg",_loc2_,param1));
         }
      }
      
      public function onGetGameGift(param1:String) : void
      {
         var _loc3_:Object = null;
         obj = com.adobe.serialization.json.JSON.decode(param1);
         var _loc2_:ArrayCollection = new ArrayCollection();
         for each(_loc3_ in obj)
         {
            giftCount += 1;
            _loc2_.addItem(_loc3_);
         }
         if(giftCount == 0)
         {
            return;
         }
         _itemIcon = new Image();
         var _loc4_:Object = _core.getTemplateData(GamePredef.TBL_ITEM_TEMPLATE,_loc2_[0].giftid,false);
         if(_loc4_)
         {
            _itemIcon.source = ResManager.getIconUrl(_loc4_.iconCode);
            ResManager.setColorCode(_itemIcon,_loc4_.colorCode);
            i7.addChild(_itemIcon);
         }
      }
      
      private function set consumeAcMsg0(param1:String) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1686904019consumeAcMsg0;
         if(_loc2_ !== param1)
         {
            this._1686904019consumeAcMsg0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeAcMsg0",_loc2_,param1));
         }
      }
      
      private function onBuyDisc(param1:Boolean) : void
      {
         if(param1)
         {
            DiscountSlot.giid = 0;
            getDiscountBtn.enabled = false;
         }
      }
      
      public function set consumeActivity(param1:DataGrid) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._804284629consumeActivity;
         if(_loc2_ !== param1)
         {
            this._804284629consumeActivity = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActivity",_loc2_,param1));
         }
      }
      
      public function __StageConsumeBtn3_click(param1:MouseEvent) : void
      {
         showStagePlatform(3);
      }
      
      private function set consumeAcMsg4(param1:String) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1686904015consumeAcMsg4;
         if(_loc2_ !== param1)
         {
            this._1686904015consumeAcMsg4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeAcMsg4",_loc2_,param1));
         }
      }
      
      public function set selectBCar(param1:RoundedButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1656529106selectBCar;
         if(_loc2_ !== param1)
         {
            this._1656529106selectBCar = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"selectBCar",_loc2_,param1));
         }
      }
      
      private function set consumeAcMsg5(param1:String) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1686904014consumeAcMsg5;
         if(_loc2_ !== param1)
         {
            this._1686904014consumeAcMsg5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeAcMsg5",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActivity0() : DataGrid
      {
         return this._836980325consumeActivity0;
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActivity3() : DataGrid
      {
         return this._836980328consumeActivity3;
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActivity4() : DataGrid
      {
         return this._836980329consumeActivity4;
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActivity5() : DataGrid
      {
         return this._836980330consumeActivity5;
      }
      
      private function set consumeAcMsg1(param1:String) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1686904018consumeAcMsg1;
         if(_loc2_ !== param1)
         {
            this._1686904018consumeAcMsg1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeAcMsg1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActivity1() : DataGrid
      {
         return this._836980326consumeActivity1;
      }
      
      public function __petDataList_mouseDown(param1:MouseEvent) : void
      {
         param1.stopImmediatePropagation();
      }
      
      public function set currentFestTxt(param1:DescriptionLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1742477111currentFestTxt;
         if(_loc2_ !== param1)
         {
            this._1742477111currentFestTxt = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"currentFestTxt",_loc2_,param1));
         }
      }
      
      public function __getAwardsFromNet_click(param1:MouseEvent) : void
      {
         moveGiftToBag();
      }
      
      private function set consumeAcMsg3(param1:String) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1686904016consumeAcMsg3;
         if(_loc2_ !== param1)
         {
            this._1686904016consumeAcMsg3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeAcMsg3",_loc2_,param1));
         }
      }
      
      public function cancel() : void
      {
         hide();
      }
      
      public function ___GameIntroPanel_Canvas22_show(param1:FlexEvent) : void
      {
         initSystemAward();
      }
      
      [Bindable(event="propertyChange")]
      public function get ti() : TextInput
      {
         return this._3701ti;
      }
      
      public function set idTimerText(param1:BasicTxtButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._115591369idTimerText;
         if(_loc2_ !== param1)
         {
            this._115591369idTimerText = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"idTimerText",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActivity2() : DataGrid
      {
         return this._836980327consumeActivity2;
      }
      
      private function set consumeAcMsg2(param1:String) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1686904017consumeAcMsg2;
         if(_loc2_ !== param1)
         {
            this._1686904017consumeAcMsg2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeAcMsg2",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_DataGridColumn20_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn20 = _loc1_;
         _loc1_.dataField = "binded";
         _loc1_.labelFunction = pointAwardBinded;
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn20",_GameIntroPanel_DataGridColumn20);
         return _loc1_;
      }
      
      public function set elementImg(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._575917863elementImg;
         if(_loc2_ !== param1)
         {
            this._575917863elementImg = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"elementImg",_loc2_,param1));
         }
      }
      
      public function __tabBtn8_click(param1:MouseEvent) : void
      {
         tabBtnClick(8);
      }
      
      public function set rgBoss(param1:RadioButtonGroup) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._934044862rgBoss;
         if(_loc2_ !== param1)
         {
            this._934044862rgBoss = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"rgBoss",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn3() : BasicGlowButton
      {
         return this._1554141556tabBtn3;
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn4() : BasicGlowButton
      {
         return this._1554141555tabBtn4;
      }
      
      public function __getFestBtn_click(param1:MouseEvent) : void
      {
         getFestGift();
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn0() : BasicGlowButton
      {
         return this._1554141559tabBtn0;
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn1() : BasicGlowButton
      {
         return this._1554141558tabBtn1;
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn2() : BasicGlowButton
      {
         return this._1554141557tabBtn2;
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn7() : BasicGlowButton
      {
         return this._1554141552tabBtn7;
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn8() : BasicGlowButton
      {
         return this._1554141551tabBtn8;
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn9() : BasicGlowButton
      {
         return this._1554141550tabBtn9;
      }
      
      [Bindable(event="propertyChange")]
      public function get lb_festdesc() : DescriptionLabel
      {
         return this._1733959322lb_festdesc;
      }
      
      public function set getAwardsFromNet(param1:BasicDelayButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1197257913getAwardsFromNet;
         if(_loc2_ !== param1)
         {
            this._1197257913getAwardsFromNet = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"getAwardsFromNet",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn6() : BasicGlowButton
      {
         return this._1554141553tabBtn6;
      }
      
      public function ___GameIntroPanel_BasicGlowButton13_click(param1:MouseEvent) : void
      {
         buyPet();
      }
      
      private function _GameIntroPanel_DataGridColumn31_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn31 = _loc1_;
         _loc1_.sortable = true;
         _loc1_.sortCompareFunction = sortConsumeAwardList;
         _loc1_.dataField = "key";
         _loc1_.width = 200;
         _loc1_.setStyle("fontSize",12);
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn31",_GameIntroPanel_DataGridColumn31);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get getFestBtn() : BasicGlowButton
      {
         return this._74227366getFestBtn;
      }
      
      [Bindable(event="propertyChange")]
      public function get trolleyDG() : DataGrid
      {
         return this._529071784trolleyDG;
      }
      
      [Bindable(event="propertyChange")]
      public function get vb_levelUp() : VBox
      {
         return this._322625876vb_levelUp;
      }
      
      public function set ti_js(param1:TextInput) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._110351187ti_js;
         if(_loc2_ !== param1)
         {
            this._110351187ti_js = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ti_js",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get totalAct() : BasicTxtButton
      {
         return this._849924434totalAct;
      }
      
      public function set toCar(param1:RoundedButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._110502745toCar;
         if(_loc2_ !== param1)
         {
            this._110502745toCar = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"toCar",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      private function get earnMoneyActiveList() : ArrayCollection
      {
         return this._1142482604earnMoneyActiveList;
      }
      
      private function set sportActiveList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1858597720sportActiveList;
         if(_loc2_ !== param1)
         {
            this._1858597720sportActiveList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sportActiveList",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get img_fb() : Image
      {
         return this._1185079624img_fb;
      }
      
      [Bindable(event="propertyChange")]
      private function get activityItemList() : ArrayCollection
      {
         return this._296859264activityItemList;
      }
      
      private function _GameIntroPanel_XML1_i() : XML
      {
         var _loc1_:XML = null;
         _loc1_ = <Panel><Node name="Activity"><Activity Name="Mê Trận" linkType="2" resCode="3130090000062" idx="" NID="881" NPC="Hệ Thống" MID="2007" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="120" Description="Người chơi nhấp chọn Icon trên cùng để mở giao diện Mê Trận. Theo truyền thuyết, đây là 1 hang động thần bí được phát hiện tại Mã Thạch Tuyết, bên trong chứa nhiều kho báu giá trị! Tuy nhiên, các cạm bẫy, cơ quan ở đây cũng thuộc loại nguy hiểm nhất Đại Lục. Hãy cẩn thận!" Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200170016','description':'Công trạng'},'2':{'itemId':'-1','iconCode':'4030200180205','description':'Vật Phẩm liên quan đến Thú Cưỡi&#10;Ấn Chương, Nguyên Tố Quả Thực'}}"></Activity><Activity Name="Ma Binh Giáng Thế" linkType="4" resCode="3130090000060" idx="" NID="" NPC="Thiên Đường Thần Thánh" MID="71" LINE="6-7" Time="-1|00:00-23:59" Level="120" Description="Trong thời gian sự kiện, tại |map1| sẽ xuất hiện 1 đám ma binh, người chơi sau khi chuyển sinh có thể đánh bại bọn ma binh này (đề nghị lập nhọm người), sau khi đánh bại chúng sẽ nhận được Nguyên Tố Quả Thực và phần thưởng công trạng. Mọi người hãy có gắng nhé!" Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180041','description':'Ngân phiếu'},'2':{'itemId':'-1','iconCode':'4030200170016','description':'Công trạng'},'3':{'itemId':'-1','iconCode':'4030200180205','description':'Nguyên Tố Quả Thực'}}"></Activity><Activity Name="Chiến Trường Dũng Sĩ" linkType="2" resCode="3130090000058" idx="" NID="861" NPC="Hệ Thống" MID="" LINE="Kênh 1" HID="1405" Time="4|21:00-22:00" Level="50" Description="Chiến Trường Dũng Sĩ là sự kiện thi đấu 3v3 giữa những dũng sĩ sức mạnh vô song của Đại Lục Vô Ưu. Phần thưởng sự kiện có thể đến Shop Điểm Thưởng Giác Đấu Đông Huyền Thành(296,160) để nhận. Ngoài ra còn có những danh hiệu vinh danh dũng sĩ xuất sắc, chi tiết có thể nhấn |help1| để xem." Award="{'0':{'itemId':'-1','iconCode':'4030200180041','description':'Đá Tẩy Luyện'}}"></Activity><Activity Name="BOSS Thế Giới" linkType="3" resCode="3130090000037" idx="" NID="" NPC="Hệ Thống" MID="3" LINE="Kênh 3" Time="1,3,5|14:30-15:00" Level="50" Description="Ngày Tận Thế đã gần kề! Một lần nữa tai họa lại ập xuống Đại Lục Vô Ưu, các dũng sĩ cấp độ 50 trở lên hãy mau đến kênh 3 Đăng Vân Địa để tiêu diệt BOSS Thế Giới Hydra!" Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180041','description':'Ngân phiếu'},'2':{'itemId':'-1','iconCode':'4030200170016','description':'Chiến tích'},'3':{'itemId':'-1','iconCode':'4030200180205','description':'Vật phẩm phong phú: Thẻ Biến Hình độc đáo&#10;Bảo Thạch, Nội Đơn Nhiên Thiêu'}}"></Activity><Activity Name="Võ Đài Đông Huyền" linkType="1" resCode="3130090000036" idx="" NID="1799" NPC="Vệ Sĩ Gia Tộc" MID="9" LINE="Kênh 7" HID="1404" Time="0|19:00-20:00" Level="50" Description="Từng tốp quái vật lũ lượt xâm nhập vào Đại Lục Vô Ưu, cần phải có năng lực siêu phàm mới có thể tiêu diệt được đám quái vật này. Tộc Trưởng Bối Tư đã chia thành 2 đội quân để quyết đấu cùng bọn chúng, hãy đến |map1| gặp |npc1| để tham gia, thông tin chi tiết nhấn |help1|." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200170015','description':'Kim phiếu'}}"></Activity><Activity Name="Chu Ma Điện" linkType="1" resCode="3130090000035" idx="" NID="1776" NPC="Sứ Giả Ma Điện" MID="61" LINE="7" Time="-1|13:00-14:00" Level="120" Description="Trong thời gian sự kiện, các cư dân có thể đến |map1| gặp |npc1| để tham gia sự kiện. Đánh bại các quái vật trong Chu Ma Điện sẽ nhận được vô số phần thường giá trị." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180041','description':'Ngân phiếu'},'2':{'itemId':'-1','iconCode':'4030200180205','description':'Vật phẩm phong phú: các loại Linh Hồn Thạch, Cánh Ánh Sáng, vật phẩm liên quan đến cánh.'}}"></Activity><Activity Name="Cường đạo bang hội" linkType="3" resCode="3130090000033" idx="" NID="949" NPC="Hệ Thống" MID="" LINE="Kênh 2" Time="-1|12:00-22:00" Level="30" Description="Khi có 5 bang hội cấp 3 trở lên trong server, sau một khoảng thời gian nhất định hệ thống sẽ chọn ngẫu nhiên một đám cường đạo quấy phá. Bang hội phải có ít nhất nhóm 3 người mới có thể đánh đuổi được cường đạo. Đánh đuổi thành công sẽ nhận được các phần thưởng cống hiến cho bang hội. Sau 1 giờ vẫn không đánh đuổi được chúng xem như thất bại và bị trừ mất một số tiền." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200170015','description':'Cống hiến bang'}}"></Activity><Activity Name="Đấu trường Pet" linkType="2" resCode="3130090000032" idx="" NID="834" NPC="Hệ Thống" MID="" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="35" Description="rong thời gian sự kiện, người chơi có cấp độ 35 trở lên đều có thể tham gia đấu trường pet liên server. Người chiến thắng có thể nhận được điểm thưởng cho pet và đổi được kinh nghiệm." Award="{'0':{'itemId':'-1','iconCode':'4030200170054','description':'Điểm thưởng đấu pet, có thể dùng để mua&#10;các loại sách kỹ năng siêu cấp'}}"></Activity><Activity Name="Thi câu cá" linkType="1" resCode="3130090000031" idx="" NID="1572" NPC="Sứ Giả Thi Câu Cá" MID="9" LINE="Kênh 1" Time="6|14:00-15:00" Level="50" Description="Trong thời gian sự kiện người chơi có thể đến |map1| gặp |npc1| vào Nơi Thi Câu Cá, phải đổi điểm thưởng thi câu trong thời gian quy định. 3 người có điểm cao nhất sẽ nhận được phần thưởng." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180041','description':'Ngân phiếu'},'2':{'itemId':'-1','iconCode':'4030200170016','description':'Danh hiệu câu cá đặc biệt&#10;có thể gia tăng thuộc tính'}}"></Activity><Activity Name="Đoạt bảo kỳ binh" linkType="1" resCode="3130090000006" idx="" NID="47" NPC="Sứ Giả Đoạt Bảo" MID="9" LINE="Kênh 3-7" HID="1403" Time="5|19:00-20:10" Level="40" Description="Trong Đấu Trường Đoạt Bảo có rất nhiều mỏ khoáng trữ lượng lớn, các cổ vật của những dũng sĩ năm xưa còn sót lại cũng rất nhiều, đang chờ đợi người có duyên đến sở hữu. Hiện tại đấu trường đã mở cửa cho các thành viên vào khám phá. Có thể đến |map1| gặp |npc1| để vào. Chi tiết vui lòng nhấn |help1| để biết thêm." Award="{'0':{'itemId':'-1','iconCode':'4030200180205','description':'Các nguyên liệu cao cấp&#10;và pet thần thú, còn có cơ hội&#10;nhận trang bị cam.'}}"></Activity><Activity Name="Đố vui có thưởng" linkType="2" resCode="3130090000002" idx="" NID="825" NPC="Hệ Thống" MID="" LINE="Tất cả kênh" Time="1,3,5|20:00-20:20" Level="10" Description="Trong thời gian sự kiện sẽ tổ chức cuộc thi trả lời câu hỏi trên toàn server, tất cả người chơi online đều có thể đăng ký tham gia, tùy vào số điểm nhận được mà người chơi sẽ nhận được phần thưởng kinh nghiệm tương ứng." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200170016','description':'Phần thưởng thành tựu dành riêng sự kiện.'}}"></Activity><Activity Name="Tiệm thuốc Đông Huyền" linkType="1" resCode="3130090000030" idx="" NID="412" NPC="Tiệm thuốc Bác Sĩ Vương" MID="9" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="50" Description="Ở |map1|, |npc1| cần thêm một số dược liệu quý hiếm cho tiệm thuốc, người chơi cần giúp ông ấy thu thập, sau khi hoàn thành nhiệm vụ sẽ nhận được phần thưởng kinh nghiệm hậu hĩnh. Mỗi ngày có thể làm 2 lần." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'}}"></Activity><Activity Name="Nông trường pháp thuật" linkType="1" esCode="3130090000029" idx="" NID="1263" NPC="Nông Dân" MID="57" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="50" Description="Ở |map1|, |npc1| cần một lượng nông sản, người chơi cần giúp ông ấy trồng thêm một số nông sản, sau khi hoàn thành nhiệm vụ sẽ nhận được phần thưởng kinh nghiệm hậu hĩnh, còn có xác suất nhận được hạt giống quý hiếm và vật phẩm nhuộm. Mỗi ngày có thể làm 2 lần." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180293','description':'Phần thưởng nhuộm màu cho pet và nhân vật'}}"></Activity><Activity Name="Hồ Đông Huyền" linkType="1" resCode="3130090000025" idx="" NID="280" NPC="Tiệm Pet Tôn Lệ" MID="9" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="50" Description="Tại |map1|, |npc1| cần làm đẹp các ao hồ ở Đông Huyền Thành, người chơi cần giúp đỡ thu thập các loại cá cảnh, sau khi hoàn thành nhiệm vụ sẽ nhận được kinh nghiệm và dụng cụ bắt cá. Mỗi ngày có thể làm 2 lần." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'}}"></Activity><Activity Name="Nhiệm vụ 200 vòng" linkType="1" resCode="3130090000001" idx="" NID="48" NPC="Trưởng Lão Quyến Cố" MID="30" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="70" Description="Người chơi có thể đến |map1| gặp |npc1| trả một lượng bạc nhất định (tùy thuộc cấp độ nhân vật) và nhận nhiệm vụ, sau khi hoàn thành sẽ nhận được kinh nghiệm và vật phẩm quý (chẳng hạn như nội đơn pet cao cấp, ma thú yếu quyết cho pet cao cấp). Nếu bỏ cuộc giữa chừng hoặc đã làm xong 200 vòng thì cần chờ 72 giờ sau mới có thể nhận lại." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180205','description':'Các loại nội đơn pet cao cấp và&#10;yếu quyết ma thú cao cấp'}}"></Activity><Activity Name="Nhiệm vụ gia tộc" linkType="-1" resCode="3130090000022" idx="" NID="310,311,312,427,489,639" NPC="Đạo Sư Gia Tộc" MID="" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="20" Description="Giúp Đạo Sư (Chiến Binh:|npc1|, Danh Y:|npc2|, Nhạc Cộng:|npc3|, Thợ Săn:|npc4|, Xạ Thủ:|npc5|, Hiệp Sĩ:|npc6|) hoàn thành các loại nhiệm vụ tìm người, bắt pet, tìm vật, tuần tra để nhận phần thưởng, mỗi ngày có thể hoàn thành 2 vòng (mỗi vòng 10 nhiệm vụ). Khi hoàn thành nhiệm vụ thứ 10 sẽ nhận được Bảo Rương Thần Bí." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180205','description':'Bảo Rương Thần Bí'}}"></Activity><Activity Name="Cây Ước Nguyện" linkType="1" resCode="3130090000027" idx="" NID="387" NPC="Cây Ước Nguyện" MID="34" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="10" Description="Tại vùng đất |map1| tươi đẹp có 1 |npc1| thần kỳ, tương truyền chỉ cần đến đây treo Kết Ước Nguyện lên cây thì sẽ có thể nhận được vật phẩm mà mình mơ ước, cơ hội nhận được vật phẩm, trang bị và pet tùy thuộc vào cách người chơi ước nguyện. Người chơi mỗi ngày có thể ước miễn phí 5 lần. Kết Ước Nguyện có thể nhận được khi đánh quái." Award="{'0':{'itemId':'-1','iconCode':'4030200180205','description':'Các vật phẩm, trang bị,&#10;pet và thần khí quý hiếm'}}"></Activity><Activity Name="Bang hội chiến" linkType="1" resCode="3130090000034" idx="" NID="211,211" NPC="Quản Lý Bang Hội Chiến" MID="9,9" LINE="Kênh 2" HID="0904" Time="4|20:00-21:00" Level="30" Description="Bang hội chiến là hình thức PK theo nhóm được tiến hành sau khi các thành viên của các bang hội đăng ký tham gia và được chia nhóm, từ thứ 2 đến thứ 5 hàng tuần, bang chủ có thể đến kênh 2 |map1| gặp |npc1| để đăng ký tham gia. Đến kênh 2 |map1| gặp |npc1| để vào. Sau khi chiến thắng sẽ nhận được phần thưởng kinh nghiệm và vật phẩm. Nhấn vào |help1| để xem thông tin chi tiết." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm nhân vật và&#10;kinh nghiệm bang'},'1':{'itemId':'-1','iconCode':'4030200180041','description':'Ngân phiếu'},'2':{'itemId':'-1','iconCode':'4030200170015','description':'điểm cống hiến bang'},'3':{'itemId':'-1','iconCode':'4030200180205','description':'Thăng Tinh Thạch và&#10;các loại sách kỹ năng, pet thần thú'}}"></Activity><Activity Name="Giác đấu Đông Huyền" linkType="1" resCode="3130090000005" idx="3" NID="1514" NPC="Hướng Dẫn Giác Đấu" MID="9" LINE="Kênh 6" HID="1401" Time="6|20:00-21:00" Level="30" Description="Đấu trường Đông Huyền là sự kiện để người chơi thi đấu với nhau, đặc điểm chính của sự kiện này là hệ thống sẽ tự sắp xếp đối thủ thích hợp cho người chơi, việc này sẽ đảm bảo được tính công bằng khi thi đấu, người chơi ở mọi cấp độ đều có thể tìm thấy niềm vui nơi đây. Đã sẵn sàng rồi chứ? Hãy mau đến |map1| gặp |npc1| để vào. Điểm thưởng và huy chương sau khi nhận được có thể đến Đông Huyền Thành (296,160) gặp Cửa Hàng Điểm Thưởng Giác Đấu để đổi lấy phần thưởng. Nhấn vào |help1| để xem thêm thông tin chi tiết." Award="{'0':{'itemId':'-1','iconCode':'4030200170054','description':'Điểm thưởng giác đấu, huy chương&#10;Có thể dùng để đổi các bảo thạch kháng,&#10;thần khí phụ và cánh ánh sáng.'}}"></Activity><Activity Name="Đấu trường Achilles" linkType="1" resCode="3130090000011" idx="4" NID="1522" NPC="Quản Lý Đấu Liên Server" MID="30" LINE="Kênh 1" HID="1402" Time="5|19:00-22:00" Level="50" Description="Đấu trường Achilles là sự kiện thi đấu liên server, người chơi ở các server khác nhau có thể đến đây so tài với nhau, từ đó nhận được điểm thưởng và Huy chương Achilles. Đã sẵn sàng rồi chứ? Hãy mau đến |map1| gặp |npc1| để vào. Điểm thưởng và huy chương sau khi nhận được có thể đến Đông Huyền Thành (296,160) gặp Cửa Hàng Điểm Thưởng Giác Đấu để đổi lấy phần thưởng. Nhấn vào |help1| để xem thêm thông tin chi tiết." Award="{'0':{'itemId':'-1','iconCode':'4030200170054','description':'Điểm thưởng và huy chương&#10;Có thể dùng để đổi các bảo thạch kháng,&#10;thần khí phụ và cánh ánh sáng.'}}"></Activity><Activity Name="Nhiệm Vụ Trừ Ma" linkType="1" resCode="3130090000007" idx="" NID="3" NPC="Quan Quân Nhu" MID="9" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="50" Description="Có thể đến |map1| gặp |npc1| để nhận nhiệm vụ, mỗi ngày thực hiện 1 vòng nhiệm vụ (1 vòng là 10 nhiệm vụ), mỗi lần hoàn thành nhiệm vụ sẽ có cơ hội nhận thần khí chính, Thâm Hồng Tinh, Hoán Thần Thạch. Hoàn thành 3 nhiệm vụ sẽ có cơ hội nhận Kết Tinh Trí Thạch, dùng để đổi trang bị pet ở Tiệm Pet Tôn Lệ. Hoàn thành nhiệm vụ thứ 5, 10 sẽ nhận được Bảo Rương Thần Bí, hoàn thành nhiệm vụ thứ 10 sẽ nhận được Ấn Chương Bất Khuất, xác suất nhận Ấn Chương Huy Nguyệt." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180205','description':'Trang bị pet, thần khí chính, Thầm Hồng Tinh&#10;Hoán Thần Thạch, Bảo Rương Thần Bí, Ấn Chương Bất Khuất, Ấn Chương Huy Nguyệt'}}"></Activity><Activity Name="Không Gian Đa Chiều" linkType="1" resCode="3130090000019" idx="" NID="1166" NPC="Reck" MID="55" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="50" Description="Có thể đến |map1| gặp |npc1| nhận nhiệm vụ. Điêu Linh Thôn dạo này phát ra một khe năng lượng vô cùng thần bí. Nghe nói bên trong khe năng lượng ấy là vô vàn kỳ trân dị bảo！Reck - Cháu Trai Thôn Trưởng có thể giúp bạn đến không gian kỳ diệu này để thám hiểm, hãy nhớ mang theo vật phẩm ohi hành nhé." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm,'},'1':{'itemId':'-1','iconCode':'4030200180205','description':'Phần thưởng'}}"></Activity><Activity Name="Nhiệm Vụ Thần Tu" linkType="1" resCode="3130090000018" idx="" NID="929" NPC="Thành Chủ Quyến Cố" MID="30" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="50" Description="Người chơi có thể tự mình hoặc lập nhóm đến |map1| gặp |npc1| để nhận nhiệm vụ， căn cứ vào chỉ thị hãy tìm và tiêu diệt 72 ma thần của Solomon. Hoàn thành nhiệm vụ sẽ nhận được rất nhiều điểm thần tu." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200160012','description':'Điểm thần tu'},'2':{'itemId':'-1','iconCode':'4030200180205','description':'Kết Tinh Thần Tu'}}"></Activity><Activity Name="Nhiệm Vụ Trị An" linkType="1" resCode="3130090000008" idx="" NID="277" NPC="Trưởng Cận Vệ Đông Huyền" MID="9" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="30" Description="Có thể đến |map1| gặp |npc1| để nhận nhiệm vụ, mỗi thực hiện 1 vòng nhiệm vụ (1 vòng là 10 nhiệm vụ), dựa vào chỉ thị trên Mật Lệnh Hải Tặc để tìm và tiêu diệt quái vật. Sau khi hoàn thành nhiệm vụ, nếu may mắn bạn sẽ nhận được Bản Đồ Kho Báu và Bản Đồ Kho Báu Cao Cấp. Hoàn thành nhiệm vụ thứ 3 sẽ nhận được chiến tích. Hoàn thành nhiệm vụ thứ 5, 10 sẽ nhận được Bảo Rương Thần Bí. Hoàn thành nhiệm vụ thứ 10 còn được nhận Ấn Chương Bất Khuất." Award="{'0':{'itemId':'-1','iconCode':'4030200180041','description':'Ngân phiếu, Bạc'},'1':{'itemId':'-1','iconCode':'4030200180205','description':'Bản Đồ Kho Báu, Bản Đồ Kho Báu Cao Cấp, Bảo Rương Thần Bí,&#10;Ấn Chương Bất Khuất'}}"></Activity><Activity Name="Luyện Pet" linkType="1" resCode="3130090000025" idx="" NID="280" NPC="Tiệm Pet Tôn Lệ" MID="9" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="50" Description="Tại |map1|, |npc1| đang huấn luyện pet, chỉ cần giúp cô ấy làm 1 số nhiệm vụ, cô ấy sẽ giúp pet của bạn tinh anh hơn. Mỗi ngày có thể làm 1 vòng nhiệm vụ (tương đương 20 nhiệm vụ). Hoàn thành nhiệm vụ 10, 20 sẽ nhận được Bảo Rương Thần Bí." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180205','description':'Bảo Rương Thần Bí'}}"></Activity><Activity Name="Nhiệm Vụ Tu Hành" linkType="1" resCode="3130090000020" idx="" NID="434" NPC="Trưởng Lão Vô Ưu Tộc" MID="4" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="70" Description="Đến |map1| gặp |npc1| để nhận nhiệm vụ. Mỗi ngày có thể làm 1 vòng nhiệm vụ (tương đương 20 nhiệm vụ). Hoàn thành nhiệm vụ 10, 20 sẽ nhận được Bảo Rương Thần Bí." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180205','description':'Bảo Rương Thần Bí'}}"></Activity><Activity Name="Nhiệm Vụ Treo Thưởng" linkType="1" resCode="3130090000021" idx="" NID="568,569" NPC="Bảng Nhiệm Vụ Treo Thưởng" MID="9,10" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="10" Description="Hãy đến |map1| tìm |npc1| và đến |map2| tìm |npc2|, ở đây có rất nhiều nhiệm vụ treo thưởng với độ khó và phần thưởng khác nhau, nếu hoàn thành sẽ nhận được phần thưởng kinh nghiệm hậu hĩnh, hoàn thành các nhiệm vụ cấp 30 trở lên còn có thể nhận được Lệnh Bài Treo Thưởng và nguyên liệu chế tạo. Mỗi ngày có thể làm miễn phí 10 lần, có thể dùng Đông Huyền Lệnh Kỳ để làm mới bảng nhiệm vụ, tối đa có thể làm mới 4 lần." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'}}"></Activity><Activity Name="Truyền thuyết thủ hộ" linkType="1" resCode="3130090000003" idx="" NID="936" NPC="Vệ Sĩ Quyến Cố" MID="30" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="20" Description="Vô Ưu Đại Lục từng là một mảnh đất tràn đầy linh khí, nhưng gần đây do yêu ma xâm nhập mà linh khí nơi đây bị suy giảm, ảnh hưởng đến sự tu luyện của các thành viên. Vì thế, để giúp cho các thành viên mới có thể dễ dàng luyện cấp, trách nhiệm của các thành viên cấp độ cao là phải đánh bại Yêu thú ở các bản đồ. Mỗi ngày có thể đến |map1| gặp |npc1| để nhận 5 lần nhiệm vụ “Khiêu chiến Yêu thú”. Tại mỗi bản đồ hoang dã đều có 1 Yêu thú, đánh bại Yêu thú nơi nào sẽ trở thành Thủ hộ của nơi đó. Cấp độ tối thiểu để khiêu chiến Yêu thú = Cấp độ tối thiểu vào bản đồ + 20, cấp độ tối đa để khiêu chiến Yêu thú = cấp độ tối thiểu vào bản đồ + 40, có thể xem cấp độ tối thiểu vào bản đồ trên bản đồ thế giới. Có thể khiêu chiến 1 người hoặc lập nhóm 2 người. Mỗi khi tiêu diệt Yêu thú đều có xác suất nhận được Linh Hồn Thạch." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180205','description':'Sau khi hoàn thành nhiệm vụ sẽ nhận&#10;các loại Linh Hồn Thạch.'}}"></Activity><Activity Name="Thương Nhân Đạo Cụ" linkType="1" resCode="3130090000017" idx="" NID="411" NPC="Thương Nhân Đạo Cụ" MID="" LINE="Tất cả kênh" Time="-1|00:00-23:59" Level="10" Description="Thương Nhân Đạo Cụ là người có hành tung bất định, thích phiêu dạt khắp nơi, muốn gặp được ông ta không phải là chuyện dễ dàng. Rất nhiều người muốn gặp được ông ấy do ông ta luôn mang theo bên mình rất nhiều bảo thạch quý giá. Chỉ cần gặp được ông ấy, bạn sẽ có thể đổi miễn phí bảo thạch với ông ấy. Gần đây mọi người còn đồn đại ông ấy đang mở một dịch vụ buôn bán mới, đó là dùng vàng mua vật phẩm bán đổi lấy bạc." Award="{'0':{'itemId':'-1','iconCode':'4030200180205','description':'Các loại sách kỹ năng pet,&#10;các loại bảo thạch, còn được tham gia&#10;nhiệm vụ đổi bảo thạch.'}}"></Activity><Activity Name="Bảo Vệ Vô Ưu" linkType="4" resCode="3130090000010" idx="" NID="" NPC="Liên Minh Tà Ác" MID="11,12,13,15,25,32,39" LINE="Kênh 3-5" Time="0,1,2,3,4|19:00-20:00" Level="30" Description="Trong thời gian sự kiện，tại |map1|，|map2|，|map3|，|map4|，|map5|，|map6|，|map7| sẽ xuất hiện 1 đám hải tặc quấy phá. Tiêu diệt được chúng sẽ nhận được'Kinh nghiệm'và nhiều phần thưởng quý." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180205','description':'Có cơ hội nhận Bản Đồ Kho Báu,&#10;Ngũ Sắc Thần Thạch và&#10;nhiều vật phẩm khác'}}"></Activity><Activity Name="Hái nấm và trái cây" linkType="1" resCode="3130090000013" idx="" NID="376" NPC="Nhà Hàng Âu Dương" MID="9" LINE="Kênh 3-5" Time="0,2,4,6|15:00-15:30" Level="20" Description="Sau những trận mưa rào, ở các khu vực màu mỡ như Đông Xuất Vân, Lê Dương Bắc, Lê Dương Đảo... sẽ xuất hiện rất nhiều nấm và trái cây, khi ấy |npc1| ở |map1| sẽ nhờ người giúp đi thu thập, nếu muốn kiếm thêm chút thu nhập thì hãy nhanh đến đó báo danh đi! Có lúc sẽ có bọn cướp đến cướp trái cây và nấm, vì thế nếu muốn yên tâm hái nấm thì trước tiên nên đuổi bọn cướp đi trước, có thể còn có cơ hội nhận được nhiều vật phẩm quý trên người bọn cướp đấy." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200180041','description':'Ngân phiếu'}}"></Activity><Activity Name="Ác Linh Hiện Thế" linkType="4" resCode="3130090000009" idx="" NID="" NPC="Ác Linh" MID="14,14,42" LINE="Kênh 3-5" Time="6|19:00-20:00" Level="50" Description="|map1| luôn là nơi tụ tập của bọn cô hồn dạ quỷ! Các tộc trưởng phải tốn nhiều công sức mỗi năm phong ấn lại nơi này. Nhưng lúc này tại kênh 3, 4, 5 map |map2|, phong ấn bị phá vỡ và bọn chúng đã chạy thoát đến |map3| chuẩn bị làm loạn! Hãy nhanh chóng thu phục chúng." Award="{'0':{'itemId':'-1','iconCode':'4030200180347','description':'Kinh nghiệm'},'1':{'itemId':'-1','iconCode':'4030200020001','description':'Phần thưởng nguyên liệu.'}}"></Activity></Node><Node name="Boss"><Boss Name="Thất Sắc Kê" NID="706" MID="3" LINE="Tất cả kênh" Level="5" Description="Giới thiệu BOSS: Lông đuôi của loại Thất Kê Sắc này có 7 màu sặc sỡ, là loại quái có mức độ nguy hiểm giống như Kê Vương ở Vân Đài.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Thỏ Điên Răng Vổ" NID="707" MID="2" LINE="Tất cả kênh" Level="10" Description="Giới thiệu BOSS: Thỏ Răng Vố vốn là một sinh vật nhỏ bé đáng yêu ở Vô Ưu Đại Lục, nhưng từ khi bị tác động của một sức mạnh thần bí nào đó, chúng ngày càng trở nên điên cuồng, chúng thường tấn công người qua đường một cách hung tợn, dần dần, mọi người gọi chúng là Thỏ Điên.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Trưởng Lão Sơn Quái" NID="708" MID="4" LINE="Tất cả kênh" Level="15" Description="Giới thiệu BOSS: Thật ra loại tiểu quái độc nhãn này không phải là quái vật, chúng vốn là các Tinh Linh Nham Thạch tu hành trong núi, sống thành quần thể trong rừng sâu, mỗi quần thể do một vị trưởng lão dẫn đầu. Loại tinh linh này không thích tấn công, nhưng lại có ý thức mạnh mẽ về lãnh địa, chúng sẽ dồn hết sức tấn công con người nếu họ xâm chiếm lãnh địa của chúng.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Ma Vương Bát Giác" NID="709" MID="15" LINE="Tất cả kênh" Level="20" Description="Giới thiệu BOSS: Người thống trị toàn bộ Lê Dương Hồ chính là bộ tộc Bạch Tuộc, tộc trưởng của họ là một con Bạch Tuộc khổng lồ tự xưng là Ma Vương Bát Giác, tên này có dã tâm vô cùng to lớn, hắn không chỉ xưng bá ở Lê Dương Hồ mà còn tuyên bố muốn thống trị thế giới dưới nước ở trên toàn Đại Lục.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Quân Sư Cẩu Đầu" NID="710" MID="40" LINE="Tất cả kênh" Level="20" Description="Giới thiệu BOSS: Nhóm Đạo Tặc Sa Mạc tàn sát bừa bãi ở phía Tây của Vô Ưu Đại Lục, là cơn ác mộng của mọi thương nhân, hai tên Quân Sư Cẩu Đầu của chúng là những kẻ rất biết bày mưu tính kế, chúng đã thống lĩnh nhóm đạo tặc chiếm cứ Thiên Lục Châu duy nhất trên sa mạc.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Gấu Tuyết Tàn Bạo" NID="713" MID="33" LINE="Tất cả kênh" Level="25" Description="Giới thiệu BOSS: Gấu Tuyết Tàn Bạo chính là vương giả trong Lạp Tuyết Địa, lớp da lông dày đã tạo nên khả năng phòng ngự tuyệt vời cho chúng, những cái vuốt sắc bén chính là vũ khí tấn công tạo ra sức sát thương cao nhất.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Ốc Giáo Quan" NID="711" MID="17" LINE="Tất cả kênh" Level="30" Description="Giới thiệu BOSS: Tập đoàn Ốc là kẻ bám đuôi bộ tộc Bạch Tuộc tren Lê Dương Hồ, Ốc Giáo Quan lợi dụng ưu thế của lớp vỏ cứng cáp vốn có của ốc để huấn luyện ra nhiều nhóm Cận Vệ giỏi cho Đại Vương Bạch Tuộc.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Cổ Thụ Lão Yêu" NID="712" MID="26" LINE="Tất cả kênh" Level="30" Description="Giới thiệu BOSS: Sống trong rừng cổ thụ ở Quang Bình Nguyên, có một số cổ thụ lâu đời đã hóa thành tinh, nhưng bản tính của những cổ thụ này vốn rất ôn hòa, chỉ khi nào gặp nguy hiểm mới tấn công.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Chiến Thần Sói" NID="714" MID="41" LINE="Tất cả kênh" Level="35" Description="Giới thiệu BOSS: Sói là một sinh vật hung tàn và khát máu, nhưng Sói cũng có nguyên tắc riêng của Sói, chúng tôn thờ sức mạnh, chúng sẽ phục tùng cho sức mạnh lớn hơn chúng, vì vậy phải có một con đứng đầu trong bộ tộc Sói, đây là con sói mạnh mẽ nhất, được gọi là Chiến Thần Sói.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Miêu Vương" NID="716" MID="34" LINE="Tất cả kênh" Level="35" Description="Giới thiệu BOSS: Miêu Vương là một Tinh Linh thoắt ẩn thoắt hiện mà thiên nhiên ban cho Anh Vũ Cảnh, nó rất hiền lành và không xảo trá, khi bạn gặp nguy hiểm, nó sẽ âm thầm giúp đỡ bạn, nhưng khi tính trẻ con trỗi dậy thì nó cũng sẽ lén true chọc bạn đấy.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Nấm Yêu Huyết Hồng" NID="717" MID="27" LINE="Tất cả kênh" Level="40" Description="Giới thiệu BOSS: Đây là loại Nấm Yêu được tạo thành do hấp thụ khí tà ác, toàn thân có màu đỏ rực, độc của nó không có gì so sánh được, nó luôn sử dụng những màu sắc sặc sỡ, bắt mắt để cám dỗ người qua đường để họ trở thành miếng mồi ngon giúp nó tiến hóa.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Hấp Huyết Hoa Yêu" NID="719" MID="34" LINE="Tất cả kênh" Level="40" Description="Giới thiệu BOSS: Loại hoa khổng lồ này vốn không phải là yêu quái, nhưng thức ăn của nó là máu, nó luôn ẩn nấp trong rừng cây để săn bắt những loài động vật nhỏ để sinh sống, do sợ hãi nên con người đã gọi chúng là Hấp Huyết Hoa Yêu.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Gấu Đen" NID="715" MID="27" LINE="Tất cả kênh" Level="45" Description="Giới thiệu BOSS: Gấu Đen là một loại mạnh nhất trong họ Gấu, sức mạnh của nó cao hơn 5 lần so với Gấu Tuyết, nếu bạn không địch lại Gấu Tuyết mà muốn khiêu chiến với Gấu Đen thì chẳng khác nào tự tìm cái chết.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Dạ Xoa Vương" NID="718" MID="8" LINE="Tất cả kênh" Level="45" Description="Giới thiệu BOSS: Dạ Xoa là yêu quái bóng đêm, chúng thường đi loanh quanh khắp nơi trong đêm tối, mỗi khi ăn được thịt người thì chúng rất vui, Dạ Xoa Vương là kẻ duy nhất có hai cánh trong lũ Dạ Xoa, nó có thể bay lên trời cao.&#10;BOSSVật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Thủy Tinh Bào" NID="822" MID="5" LINE="Tất cả kênh" Level="55" Description="Giới thiệu BOSS: Tuy Thủy Tinh Bào sống ở Lê Dương Hồ, nhưng nó không hề lệ thuộc vào Bạch Tuộc Vương, nó là một loại sinh vật sống đan xen giữa động vật và thực vật, sở hữu một sức mạnh không thể tưởng tượng nổi.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Cự Nhân Ma" NID="823" MID="14" LINE="Tất cả kênh" Level="60" Description="Giới thiệu BOSS: Tộc Cự Nhân là Man tộc sinh sống trong sa mạc từ thời viễn cổ đến nay, Cự Nhân Ma là người đứng đầu tộc, chiến tranh và  thảo phạt chính là ý nghĩa cuộc sống của họ.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Hải Tinh Phệ Hồn" NID="824" MID="6" LINE="Tất cả kênh" Level="65" Description="Giới thiệu BOSS: Hải Tinh Phệ Hồn là đại phù thủy của bộ tộc Bạch Tuộc trong Lê Dương Thôn, ma lực phù phép của nó có thể giúp cho các chiến sĩ của đại quân Bạch Tuộc không biết mệt mỏi, không sợ mất mạng để chiến đấu tới cùng.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Ác Ma Thượng Cổ" NID="825" MID="42" LINE="Tất cả kênh" Level="70" Description="Giới thiệu BOSS: Vào thời viễn cổ, Thái Thản của tộc người khổng lồ gây ra tội nghiệt và bị đày đến địa ngục, hóa thân thành Ác Ma, nó sở hữu sức mạnh to lớn từ sự căm phẫn đủ để hủy diệt mọi thứ.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Ong Cửu Li Kịch Độc" NID="826" MID="16" LINE="Tất cả kênh" Level="75" Description="Giới thiệu BOSS: Ong Cửu Li Kịch Độc được đặt tên dựa vào độc tính của nó, tương truyền rằng chỉ cần bị gai độc của nó làm bị thương thì phải sau thời gian đủ để đi hết 9 dặm đường, độc tính của nó mới phát tác và gây tử vong, trong thời gian đó, cơ thể sẽ phải chịu nhiều giày vò, đau đớn.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Thần Cuồng Bạo" NID="827" MID="35" LINE="Tất cả kênh" Level="75" Description="Giới thiệu BOSS: Vị thần bị ác ma Abate nô dịch và điều khiển, Abate đã cải tạo hắn, giúp hắn có được sức mạnh to lớn, nhưng hắn phải mất đi tất cả lý trí và chỉ nghe lệnh của Abate mà thôi.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Ác Hổ Ma Giới" NID="828" MID="28" LINE="Tất cả kênh" Level="80" Description="Giới thiệu BOSS: Đây là nhóm binh sĩ mạnh mẽ dưới trướng của Tử Thần, có hình dạng như hổ nhưng thật ra không phải hổ, hình dạng hổ của chúng được tạo thành bằng cách tập hợp những linh hồn ai oán ở sâu dưới địa ngục, nhưng chúng rất hiếm khí xuất hiện ở thế giới loài người.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Băng Cung Chiến Thần" NID="829" MID="22" LINE="Tất cả kênh" Level="85" Description="Giới thiệu BOSS: Là chiến sĩ có sức chiến đấu mạnh mẽ nhất trong thế giới băng tuyết, toàn thân được bao bọc bởi một lớp băng cứng, tay cầm Búa khổng lồ, là totem tinh thần cho các sinh linh trong thế giới  băng tuyết.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Yêu Quái Ẩn Trúc" NID="1545" MID="7" LINE="Tất cả kênh" Level="90" Description="Giới thiệu BOSS: Là loại Trúc Yêu ẩn thân ở Quân Cổ Đạo, tuy nó có vẻ ốm yếu nhưng lại có sức mạnh tinh thần vô cùng to lớn, nếu không có sự kiên định mạnh mẽ thì sẽ dễ dàng bị nó khống chế.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Cự Ma Ảo Thạch" NID="1546" MID="18" LINE="Tất cả kênh" Level="95" Description="Giới thiệu BOSS: Là loại quái vật khổng lồ sở hữu sức mạnh của trái đất, nó là biểu tượng của thế lực ma quái, trên thế gian hiếm có ai chịu được một đòn tấn công của nó.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Ma Cát Chỉ Phong" NID="1547" MID="21" LINE="Tất cả kênh" Level="95" Description="Giới thiệu BOSS: Là loại quái vật kỳ dị sở hữu sức mạnh cuồng phong, nó không có hình dáng cụ thể, lúc ẩn lúc hiện, vì vậy sức phá hủy vật lý của nó không mạnh lắm, có điều sức mạnh ma pháp của nó đủ để làm cho người khác phải khiếp sợ.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Siêu Nhân Gấu Trúc" NID="1548" MID="19" LINE="Tất cả kênh" Level="100" Description="Giới thiệu BOSS: Không ai biết loài gấu trúc đáng yêu này đã đi đến Vô Ưu Đại Lục vào lúc nào, tuy có dáng vẻ ngây thơ, nhưng nó lại được kế thừa võ thuật thần bí của một quốc gia phương Đông nào đó.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Tư Tế Ma Cốc" NID="1549" MID="23" LINE="Tất cả kênh" Level="105" Description="Giới thiệu BOSS: Là Đại Tư Tế duy nhất trên thế gian của Ma Vương Abate, trấn thủ ở sâu bên trong Ma Cốc, hắn luôn nghĩ đủ cách để giải phong ấn cho Abate, vì vậy hắn đã đến trần gian một lần nữa.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="U Hồn Mê Quang" NID="1550" MID="29" LINE="Tất cả kênh" Level="110" Description="Giới thiệu BOSS: Được tạo ra từ năng lượng nguyên tố tích tụ trong Mê Quang Tự, nó có khả năng điều khiển 4 nguyên tố để tạo thành trận pháp bảo vệ bản thân.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Bóng Đen Thủ Hộ" NID="1551" MID="24" LINE="Tất cả kênh" Level="115" Description="Giới thiệu BOSS: Là linh hồn lưu lạc trong chiến trường cổ ở Thủ Hộ Địa, nó không có suy nghĩ và ý thức, chỉ mang đầy ý niệm thù hận và bảo vệ, sẽ tiêu diệt tất cả những ai có ý muốn tiếp cận với nó.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Lôi Nộ Chiến Ma" NID="1552" MID="61" LINE="Tất cả kênh" Level="115" Description="Giới thiệu BOSS: Lôi Nộ Chiến Ma vốn là con người, sau đó được các vị thần chọn làm người phán quyết, ban cho sức mạnh của sấm chớp, trở thành cỗ máy chuyên đi tiêu diệt những kẻ tà ác.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Đoạt Mộng Ma Linh" NID="1553" MID="36" LINE="Tất cả kênh" Level="120" Description="Giới thiệu BOSS: Là quái vật lạ lấy giấc mơ của con người làm thức ăn, chỉ cần đặt chân vào Thần Di Cảnh thì sẽ bị Ma Linh chiếm đoạt, nó chính là nguồn gốc của giấc mơ của con người.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Phệ Quang Dạ Ma" NID="1606" MID="67" LINE="Tất cả kênh" Level="121" Description="Giới thiệu BOSS: Là một loại ma xà xuất hiện ở Vĩnh Dạ Cảng, vô cùng hung ác, sống trong bóng tối, ma lực vô biên làm cho con người khiếp đảm trong bóng tối.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Phù Thủy Thánh Ước" NID="1554" MID="20" LINE="Tất cả kênh" Level="125" Description="Giới thiệu BOSS: Vốn là sứ giả lập khế ước với Thần, sau đó do khát khao sức mạnh ma pháp nên đã đi vào thế giới hắc ám, trở thành phù thủy, sự tồn tại của nó tượng trưng cho sự dung hợp giữa hai thế lực sáng và tối.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Ma Vương Cực Địa" NID="1555" MID="43" LINE="Tất cả kênh" Level="130" Description="Giới thiệu BOSS: Kẻ thống trị Đoạn Cốc, dã tâm của hắn rất lớn, huấn luyện Ma Binh ở Đoạn Cốc, tăng cường thực lực, mưu đồ lật đổ Abate để trở thành Ma Đế mới, thống lĩnh tam giới.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Yêu Quái Mị Hoặc" NID="1556" MID="56" LINE="Tất cả kênh" Level="140" Description="Giới thiệu BOSS: Mị Hoặc Lâm vốn là quê hương của Ảo Thuật Sư, trong một lần xảy ra kiếp nạn, các Ảo Thuật Sư ở trong rừng đã bị vong mạng, các vong hồn cứ lưu lại không chịu tan đi, rồi biến thành yêu quái cứ mãi ẩn dật trong rừng sâu.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Kỵ Sĩ Cơ Giáp" NID="1695" MID="44" LINE="Tất cả kênh" Level="145" Description="Giới thiệu BOSS: Đã từng là kỵ sĩ bảo vệ Vô Ưu nhưng trong đại chiến ác ma, đã bị nhiễm độc ma làm biến chất trái tim người dũng sĩ.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Phản Quân Cổ Thành" NID="1697" MID="37" LINE="Tất cả kênh" Level="150" Description="Giới thiệu BOSS: Mãnh tướng dưới trướng Thành Chủ, được xưng tụng là thần chết Cổ Thành, không biết bao nhiêu dũng sĩ đã chết dưới tay tên thủ ác này.&#10;Vật phẩm rớt: nguyên liệu, bảo thạch, thần khí phụ ..."></Boss><Boss Name="Chiến Thần" NID="182" MID="42" LINE="Kênh 1" Level="60" Description="Giới thiệu BOSS: 1 trong số ngũ đại yêu ma đối đầu với phe chính nghĩa, khi xuất hiện thì toàn thân tỏa ra ngọn lửa yêu ma quái dị, chân tướng thật sự đến nay vẫn chưa ai biết."></Boss><Boss Name="Ma Thần" NID="183" MID="35" LINE="Kênh 1" Level="70" Description="Giới thiệu BOSS: 1 trong số ngũ đại yêu ma đối đầu với phe chính nghĩa, khi xuất hiện thì toàn thân tỏa ra ngọn lửa yêu ma quái dị, chân tướng thật sự đến nay vẫn chưa ai biết."></Boss><Boss Name="Tà Thần" NID="184" MID="22" LINE="Kênh 1" Level="80" Description="Giới thiệu BOSS: 1 trong số ngũ đại yêu ma đối đầu với phe chính nghĩa, khi xuất hiện thì toàn thân tỏa ra ngọn lửa yêu ma quái dị, chân tướng thật sự đến nay vẫn chưa ai biết."></Boss><Boss Name="Tử Thần" NID="185" MID="23" LINE="Kênh 1" Level="90" Description="Giới thiệu BOSS: 1 trong số ngũ đại yêu ma đối đầu với phe chính nghĩa, khi xuất hiện thì toàn thân tỏa ra ngọn lửa yêu ma quái dị, chân tướng thật sự đến nay vẫn chưa ai biết."></Boss><Boss Name="Ác Thần" NID="920" MID="29" LINE="Kênh 1" Level="120" Description="Giới thiệu BOSS: 1 trong số ngũ đại yêu ma đối đầu với phe chính nghĩa, khi xuất hiện thì toàn thân tỏa ra ngọn lửa yêu ma quái dị, chân tướng thật sự đến nay vẫn chưa ai biết."></Boss><Boss Name="Thạch Yêu" NID="923" MID="18" LINE="Kênh 1" Level="90" Description="Giới thiệu BOSS: Quái vật cực mạnh hình thành nhờ hấp thu sức mạnh hắc ám của trời đất, có thân hình cứng như đá và cực kỳ hung hãn, tốt nhất đừng nên chọc giận hắn."></Boss><Boss Name="Bách Thảo Tinh" NID="169" MID="19" LINE="Kênh 1" Level="95" Description="Giới thiệu BOSS: Vua thực vật sinh sống tại Linh Lan, cực mạnh và đầy quyền lực, gần đây hắn đang triệu tập lực lượng để chống lại các gia tộc."></Boss><Boss Name="Phủ Ma" NID="170" MID="21" LINE="Kênh 1" Level="95" Description="Giới thiệu BOSS: Yêu thú hấp thụ sự hắc ám, vẻ ngoài cực kỳ hung ác khiến cho không ai dám đến gần, khi hắn vung chiếc rìu khổng lồ trên tay là lúc Vô Ưu Đại Lục đối diện với đạn nạn."></Boss><Boss Name="Ma Chiến" NID="171" MID="23" LINE="Kênh 1" Level="110" Description="Giới thiệu BOSS: Ma chiến sĩ có thể điều khiển được hiện thực và giấc mơ, tính cách kỳ dị, pháp thuật vô biên."></Boss><Boss Name="Quỷ Vương" NID="918" MID="24" LINE="Kênh 1" Level="120" Description="Giới thiệu BOSS: Yêu ma trong truyền thuyết đã từng hoành hành khắp Vô Ưu Đại Lục mấy trăm năm trước, sau đó bị các dũng sĩ Vô Ưu phong ấn lại. Thời gian trôi qua, phong ấn ngày càng yếu đi, với sức mạnh của mình, hắn đã phá vỡ phong ấn và quay lại quấy phá đại lục."></Boss><Boss Name="Avatar" NID="1132" MID="36" LINE="Kênh 1" Level="130" Description="Giới thiệu BOSS: Sứ giả thần bí từ một thế giới thần bí vượt không gian đến đây, có sức mạnh kỳ lạ và có ý thù địch với cư dân Vô Ưu Đại Lục."></Boss><Boss Name="Atula Vương" NID="1151" MID="20" LINE="Kênh 1" Level="135" Description="Giới thiệu BOSS: Hiếu chiến, khát máu, muốn nuốt chửng tất cả, Atula Vương đại diện cho bóng tối, cho sự độc ác."></Boss><Boss Name="Solomon" NID="1163" MID="56" LINE="Kênh 1" Level="140" Description="Giới thiệu BOSS: Vua ma thần vĩ đại, không chỉ cực mạnh mà còn là kẻ đứng đầu ma giới, lãnh đạo 72 ma thần."></Boss><Boss Name="Mehdi" NID="1747" MID="37" LINE="Kênh 1" Level="150" Description="Giới thiệu BOSS: Đây là con trai của thần Sấm Sét, vì bị thần Hắc Ám đầu độc nên cùng với đứa em trai của mình - thần Sức Mạnh liên kết giết chết cha ruột của mình và sai khiến Solomon hủy diệt Đại Lục Vô Ưu."></Boss><Boss Name="Gấu Siêu Mập" NID="1638" MID="6" LINE="Tất cả kênh" Level="65" Description="Giới thiệu BOSS： Là loại gấu xuất thân từ vùng thảo nguyên xa xôi, dưới trướng của Ma Tinh, có sức mạnh phi thường và khả năng bay lượn.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ...."></Boss><Boss Name="Thầy Tế Lễ" NID="1639" MID="42" LINE="Tất cả kênh" Level="70" Description="Giới thiệu BOSS： Sinh thời là thầy tế ở Vô Ưu, khi chết đi ma tâm oán hờn nhân gian nên thường lởn vởn trên không trung tấn công người khác.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ...."></Boss><Boss Name="Yêu Bướm Mộng Ma" NID="1640" MID="16" LINE="Tất cả kênh" Level="75" Description="Giới thiệu BOSS：Là thuộc hạ của Phong Điệp Cuồng Vũ. Tương truyền mấy ngàn năm trước, đây là biến thân của bươm bướm bị nguyền rủa. Vẻ bề ngoài xinh đẹp nhưng lại là một loại mộng ma đáng sợ.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Băng Thạch Tuyết Thần" NID="1641" MID="35" LINE="Tất cả kênh" Level="80" Description="Giới thiệu BOSS： Là quái vật có sức mạnh Băng Tuyết và Tuyết Nguyên lớn mạnh. Tính tình nóng nảy, thường xuyên tạo sấm sét.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Bá Chủ Bù Nhìn" NID="1642" MID="28" LINE="Tất cả kênh" Level="85" Description="Giới thiệu BOSS： Là bù nhìn được từ sức mạnh thần thánh, có thể cử động linh hoạt, có sức mạnh cực lớn.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Băng Xuyên Thủ Hộ" NID="1643" MID="22" LINE="Tất cả kênh" Level="90" Description="Giới thiệu BOSS： Là người canh giữ trung thành, không ngại khó, tính tình ôn hòa nhưng chỉ cần có người đột nhập vào Tuyết Lâm thì sẽ phải chịu sự trừng phạt khủng khiếp.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Thần Chết" NID="1644" MID="7" LINE="Tất cả kênh" Level="95" Description="Giới thiệu BOSS： Có khả năng làm cho người chết đi sống lại bằng các oán khí của linh hồn. Cho nên nơi đây phủ đầy ám khí.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Tên Tan Sương Mù" NID="1645" MID="18" LINE="Tất cả kênh" Level="97" Description="Giới thiệu BOSS： Là thủ hạ của Abate, cung pháp vượt trội. Những linh hồn trúng phải mũi tên này đều bị tiêu diệt.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Pháp Khí Apollo" NID="1646" MID="21" LINE="Tất cả kênh" Level="100" Description="Giới thiệu BOSS： Là pháp khí ánh sáng của Apollo. Khi rớt xuống trần bị vẩn đục ma khí, dẫn dắt ma linh tạo nên ma lực cực lớn.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Đại Sư Hổ Vô" NID="1647" MID="19" LINE="Tất cả kênh" Level="105" Description="Giới thiệu BOSS： Tồn tại trong không gian thần bí ở Linh Lan. Khi 2 khoảng không giao hòa sẽ xuất hiện không gian hư không.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Thanatos" NID="1648" MID="23" LINE="Tất cả kênh" Level="110" Description="Giới thiệu BOSS： Còn gọi là Vị thần bóng đêm, thích sự tối tăm, kỳ dị, thường hay lấy mạng người khác vào đêm khuya nên được gọi là Thần chết.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Ánh Sáng Thanh Khiết" NID="1649" MID="29" LINE="Tất cả kênh" Level="115" Description="Giới thiệu BOSS： Được biến thân từ vết nứt ánh sáng mê ảo và trở thành quái vật đáng sợ.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Vị Thần Sa Ngã" NID="1650" MID="24" LINE="Tất cả kênh" Level="117" Description="Giới thiệu BOSS： Là vị thần nắm giữ pháp luật tối cáo nhưng bị ma giới quyến rũ lầm đường lạc lối, trở thành sinh vật khát máu đáng sợ.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Thầy Mo Nghịch Pháp" NID="1651" MID="61" LINE="Tất cả kênh" Level="120" Description="Giới thiệu BOSS： Là người canh giữ cổ xưa nhất, do học những ma pháp kỳ quái nên bị đuổi khỏi sư môn. Từ đó hắn hút máu người mà sống, luôn ấp ủ mưu đồ tiêu diệt Vô Ưu。Giới thiệu BOSS： Là người canh giữ cổ xưa nhất, do học những ma pháp kỳ quái nên bị đuổi khỏi sư môn. Từ đó hắn hút máu người mà sống, luôn ấp ủ mưu đồ tiêu diệt Vô Ưu.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Diệt Thần Chi Thủ" NID="1652" MID="36" LINE="Tất cả kênh" Level="125" Description="Giới thiệu BOSS： Là vị thần bị vứt bỏ, oán hận chất chồng, luôn muốn phá hủy mọi thứ. Ngay cả Abate còn phải nể hắn 3 phần.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Nữ Vương Phá Hoại" NID="1656" MID="67" LINE="Tất cả kênh" Level="127" Description="Giới thiệu BOSS： Nữ Vương đã nguyền rủa Vĩnh Dạ Cảng mãi mãi chìm vào bóng tối, phá hoại là sở thích của ả. Thậm chí ả còn lập cả đội quân trên không mưu đồ thôn tính Vô Ưu.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Ma Linh Dị Thú" NID="1653" MID="20" LINE="Tất cả kênh" Level="130" Description="Giới thiệu BOSS： Là pet yêu quý nhất của Atula Vương. Theo truyền thuyết, có một thần thú kỳ dị xuất hiện đại diện cho tội ác, có khả năng chiến đấu trên không&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Ảo Mộng Nữ Yêu" NID="1654" MID="43" LINE="Tất cả kênh" Level="135" Description="Giới thiệu BOSS： Là nữ yêu được sinh ra trong băng tuyết, có năng lực làm người khác thần siêu phách lạc.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="harrell Omnic" NID="1655" MID="56" LINE="Tất cả kênh" Level="140" Description="Giới thiệu BOSS： Là thuộc hạ đắc lực của Solomon, có thể chinh phục được hết các vũ khí ở Vô Ưu Đại Lục.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Cự Ma Thạch Tượng" NID="1694" MID="44" LINE="Tất cả kênh" Level="145" Description="Giới thiệu BOSS: Solomon đã dùng tà khí của mình để truyền vào 1 tảng đá lớn, khiến nó trở nên cứng rắn, đao thương bất nhập. Tính cách của tên yêu quái này vô cùng tàn bạo và hiếu chiến.&#10;Vật phẩm rớt: nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss><Boss Name="Vong Linh Ma Thuẫn" NID="1696" MID="37" LINE="Tất cả kênh" Level="150" Description="Giới thiệu BOSS: Vốn là cánh tay đắc lực của Vua Cổ Thành, nhưng vì hút phải quá nhiều ma khí, cuối cùng sa ngã trở thành linh hồn ác quỷ, quái vật ác độc nhất ở Cổ Thành.&#10;Vật phẩm rớt:nguyên liệu, lông vũ, cánh, thần khí phụ ..."></Boss></Node><Node name="FB"><FB Name="Mê Huyễn Động" NID="200" NPC="Sứ Giả Mở Phụ Bản" MID="31" Level="50" resCode="3130090000026" Description="Người chơi có thể đến |map1| gặp |npc|để nhận. Lão yêu quái ở Mê Huyễn Động đã sinh ra nhiều biến dị yêu quái cực mạnh. Đánh bại chúng, Mê Huyễn Động sẽ trở về vẻ thanh bình vốn có."></FB><FB Name="Ảo Ma Tháp" NID="200" NPC="Sứ Giả Mở Phụ Bản" MID="31" Level="60" resCode="3130090000026" Description="Người chơi có thể đến |map1| gặp |npc| để nhận. Trong Ảo Ma Tháp có rất nhiều quái vật cực mạnh, những người có năng lực có thể vào đây để thử thách bản thân, từ đó nâng cao tài nghệ."></FB><FB Name="Kho Báu Đại Mạc" NID="200" NPC="Sứ Giả Mở Phụ Bản" MID="31" Level="60" resCode="3130090000026" Description="Người chơi có thể đến |map1| gặp |npc| để nhận. Trong kho báu ở Hư Không Mạc từ lâu đã ẩn chứa vô vàn báu vật cũng như các yêu ma nguy hiểm, trải qua nhiều năm, Pharaoh bị phong ấn tại đây cũng dần dần thức tỉnh, mưu đồ thống lĩnh yêu ma làm loạn. Các dũng sĩ hãy mau đến đó thám hiểm 1 phen."></FB><FB Name="Lục Tiên Cảnh" NID="200" NPC="Sứ Giả Mở Phụ Bản" MID="31" Level="80" resCode="3130090000026" Description="Người chơi có thể đến |map1| gặp |npc| để nhận. Ẩn sâu trong vùng đất băng giá là một ốc đảo xanh tươi rực rỡ! Đây chính là lời đồn thổi được lan truyền khắp đại lục, nơi đó rốt cuộc ẩn chứa bí mật gì, hãy mau đi tìm hiểu thôi nào."></FB><FB Name="Liệt Diễm Thâm Uyên" NID="200" NPC="Sứ Giả Mở Phụ Bản" MID="31" Level="90" resCode="3130090000026" Description="Người chơi có thể đến |map1| gặp |npc| để nhận. Sâu trong Liệt Diễm Thâm Uyên là thế lực ác ma bị phong ấn, gần đây một thế lực đặc biệt đã hóa giải phong ấn, giải thoát cho Ma Vương Abate. Người chơi cần phải vào trong hang, tiêu diệt Ma Vương, ngăn chặn âm mưu xâm chiếm thế giới của hắn."></FB><FB Name="Trở Về Lang Huyệt" NID="200" NPC="Sứ Giả Mở Phụ Bản" MID="31" Level="100" resCode="3130090000026" Description="Người chơi có thể đến |map1| gặp |npc| để nhận. Tương truyền sâu trong hang động ở Vân Lộc Sơn có 1 con Sói Phù Thủy và rất nhiều yêu ma tu luyện ngàn năm. Gần đây Sói Phù Thủy tập hợp thuộc hạ làm loạn ở Vân Lộc Sơn, khiến cho người dân lo lắng... Người chơi muốn dẹp loạn cần lập nhóm và hỗ trợ nhau để hoàn thành nhiệm vụ."></FB><FB Name="Quỷ Hút Máu" NID="200" NPC="Sứ Giả Mở Phụ Bản" MID="31" Level="120" resCode="3130090000026" Description="Người chơi có thể đến |map1| gặp |npc| nhận nhiệm vụ. Nơi thâm sâu, u tối nhất của Vĩnh Dạ Cảng là vùng đất ngự trị bởi lũ quỷ hút máu. Chúng không ngừng tìm cách xưng bá Đại Lục Vô Ưu, gieo rắc bện tật. Phải vất vả lắm những thợ săn muỗi dũng cảm mới có thể lần ra sào huyệt của chúng. Ông hy vọng rằng các chiến sĩ có thể giúp ông tiêu diệt tận gốc lũ quỷ độc ác này."></FB></Node><Node name="LevelUp"><LevelUp Name="Đố vui có thưởng" Level="10" NID="" Time="1,3,5|20:00-20:20" Exp="4" Money="0" Hard="2" ResCode="4130220000007" Description="Người chơi cấp 10 trở lên có thể đến gặp |npc1| để tham gia. Trả lời đúng sẽ nhận được điểm thưởng dùng để đổi kinh nghiệm."></LevelUp><LevelUp Name="Tiệm thuốc Đông Huyền" Level="50" NID="412" Time="-1|00:00-23:59" Exp="3" Money="0" Hard="3" ResCode="4130220000004" Description="Người chơi cấp 50 trở lên mỗi ngày có thể đến gặp |npc1| để nhận nhiệm vụ thu thập, sau khi hoàn thành sẽ nhận được điểm kinh nghiệm."></LevelUp><LevelUp Name="Hồ Đông Huyền" Level="50" NID="280" Time="-1|00:00-23:59" Exp="3" Money="0" Hard="3" ResCode="4130220000004" Description="Người chơi cấp 50 trở lên có thể đến gặp |npc1| để nhận nhiệm vụ. Hoàn thành nhiệm vụ sẽ nhận được kinh nghiệm."></LevelUp><LevelUp Name="Nông trường pháp thuật" Level="50" NID="1263" Time="-1|00:00-23:59" Exp="3" Money="0" Hard="3" ResCode="4130220000004" Description="Người chơi cấp 50 trở lên mỗi ngày có thể đến gặp |npc1| để nhận nhiệm vụ trồng trọt, sau khi hoàn thành sẽ nhận được điểm kinh nghiệm."></LevelUp><LevelUp Name="Nhiệm vụ treo thưởng" Level="10" NID="568,569" Time="-1|00:00-23:59" Exp="4" Money="0" Hard="2" ResCode="4130220000006" Description="Người chơi cấp 10 trở lên mỗi ngày có thể đến Đông Huyền Thành gặp|npc1| hoặc đến Tinh Linh Thành gặp |npc2|nhận nhiệm vụ, sau khi hoàn thành sẽ nhận được điểm kinh nghiệm."></LevelUp><LevelUp Name="Nhiệm vụ gia tộc" Level="20" NID="" Time="-1|00:00-23:59" Exp="3" Money="3" Hard="1" ResCode="4130220000004" Description="Người chơi cấp 20 trở lên có thể đến gặp đạo sư của gia tộc mình để nhận nhiệm vụ. Hoàn thành nhiệm vụ sẽ nhận được kinh nghiệm."></LevelUp><LevelUp Name="Truyền thuyết thủ hộ" Level="20" NID="936" Time="-1|00:00-23:59" Exp="3" Money="0" Hard="3" ResCode="4130220000003" Description="Người chơi cấp 20 trở lên mỗi ngày có thể đến gặp |npc1| để nhận nhiệm vụ giết yêu thú, sau khi hoàn thành sẽ nhận được điểm kinh nghiệm, Linh Hồn Thạch."></LevelUp><LevelUp Name="Nhiệm Vụ Trị An" Level="30" NID="277" Time="-1|00:00-23:59" Exp="3" Money="0" Hard="2" ResCode="4130220000009" Description="Người chơi cấp 30 trở lên, mỗi ngày, có thể đến gặp |npc1| để nhận nhiệm vu. Hoàn thành nhiệm vụ sẽ nhận được kinh nghiệm."></LevelUp><LevelUp Name="Nhiệm Vụ Trừ Ma" Level="50" NID="3" Time="-1|00:00-23:59" Exp="3" Money="0" Hard="2" ResCode="4130220000003" Description="Người chơi cấp 50 trở lên mỗi ngày có thể đến gặp |npc1| để nhận nhiệm vụ. Sau khi hoàn thành nhiệm vụ sẽ nhận được kinh nghiệm."></LevelUp><LevelUp Name="Nhiệm Vụ Thần Tu" Level="50" NID="929" Time="-1|00:00-23:59" Sx="5" Money="0" Hard="3" ResCode="4130220000001" Description="Người chơi cấp 50 trở lên mỗi ngày có thể đến gặp |npc1| để nhận nhiệm vụ. Sau khi hoàn thành nhiệm vụ sẽ nhận được điểm thần tu."></LevelUp><LevelUp Name="Luyện pet" Level="50" NID="280" Time="-1|00:00-23:59" Exp="5" Money="0" Hard="3" ResCode="4130220000012" Description="Người chơi cấp 50 trở lên mỗi ngày có thể đến gặp |npc1| nhận nhiệm vụ. sau khi hoàn thành sẽ nhận được điểm kinh nghiệm pet."></LevelUp><LevelUp Name="Nhiệm vụ tu hành" Level="70" NID="434" Time="-1|00:00-23:59" Exp="4" Money="0" Hard="3" ResCode="4130220000001" Description="Người chơi cấp 70 trở lên mỗi ngày có thể đến gặp |npc1| để nhận nhiệm vụ, sau khi hoàn thành sẽ nhận được điểm kinh nghiệm."></LevelUp><LevelUp Name="Nhiệm vụ 200 vòng" Level="70" NID="48" Time="-1|00:00-23:59" Exp="5" Money="0" Hard="5" ResCode="4130220000006" Description="Người chơi cấp 70 trở lên cứ cách 3 ngày có thể đến gặp |npc1| nhận nhiệm vụ liên tục, sau khi hoàn thành sẽ nhận được điểm kinh nghiệm."></LevelUp><LevelUp Name="Ảo Ma Tháp" Level="60" NID="1135" Time="-1|00:00-23:59" Exp="5" Money="0" Hard="4" ResCode="4130220000003" Description="Người chơi cấp 60 trở lên có thể đến gặp |npc1| nhận nhiệm vụ tiêu diệt Ma Ảnh Thủ Hộ, sau khi hoàn thành sẽ nhận được điểm kinh nghiệm."></LevelUp></Node><Node name="EarnMoney"><EarnMoney Name="Hái nấm và trái cây" Level="20" NID="376" MID="9" Time="0,2,4,6|15:00-15:30" Exp="4" Money="4" Hard="1" ResCode="4130220000008" Description="Sau khi sự kiện bắt đầu, người chơi cấp 20 trở lên có thể đến gặp |npc1| để nhận nhiệm vụ thu thập nấm và trái cây, sau khi hoàn thành sẽ nhận được ngân phiếu."></EarnMoney><EarnMoney Name="Nhiệm Vụ Trị An" Level="30" NID="277" MID="9" Time="-1|00:00-23:59" Exp="1" Money="4" Hard="2" ResCode="4130220000009" Description="Người chơi cấp 30 trở lên mỗi ngày có thể đến gặp |npc1| để nhận nhiệm vụ. Sau khi hoàn thành nhiệm vụ sẽ nhận được Ngân phiếu và Bạc."></EarnMoney><EarnMoney Name="Thi Câu Cá" Level="50" NID="1572" MID="9" Time="6|14:00-15:00" Exp="3" Money="3" Hard="1" ResCode="4130220000008" Description="Người chơi cấp 50 trong thời gian sự kiện ngoài việc câu cá bình thường có thể câu được những loại cá đặc biệt, sử dụng chúng sẽ nhận được ngân phiếu."></EarnMoney></Node><Node name="Treasure"><Treasure Name="Thương nhân đạo cụ" Level="10" NID="" MID="" Time="-1|00:00-23:59" Quality="4" Exp="0" Hard="3" ResCode="4130220000006" Description="Thương Nhân Đạo Cụ cứ cách một khoảng thời gian sẽ xuất hiện ở các bản đồ hoang dã, có thể gặp ông ấy để đổi bảo thạch cần thiết hoặc dùng bạc để mua 1 số vật phẩm vốn chỉ bán trên shop."></Treasure><Treasure Name="Cây Ước Nguyện" Level="10" NID="387" MID="34" Time="-1|00:00-23:59" Quality="5" Exp="0" Hard="1" ResCode="4130220000010" Description="Người chơi có thể đến chỗ |npc1| và dùng các hình thức ước nguyện để nhận được các thần khí chính cao cấp, Ma Thú Yếu Quyết, các công thức kỹ năng sinh hoạt..."></Treasure><Treasure Name="Bảo Vệ Vô Ưu" Level="30" NID="" MID="11,12,13,15,25,32,39" Time="0,1,2,3,4|19:00-20:00" Quality="4" Exp="3" Hard="4" ResCode="4130220000009" Description="Trong thời gian sự kiện，tại |map1|，|map2|，|map3|，|map4|，|map5|，|map6|，|map7| sẽ xuất hiện 1 đám hải tặc quấy phá. Tiêu diệt được chúng sẽ nhận được'Kinh nghiệm'và nhiều phần thưởng quý."></Treasure><Treasure Name="Nhiệm Vụ Trừ Ma" Level="50" NID="3" MID="10,31,38" Time="-1|00:00-23:59" Quality="4" Exp="2" Hard="4" ResCode="4130220000003" Description="Người chơi cấp 50 trở lên mỗi ngày có thể đến gặp |npc1| để nhận nhiệm vụ. Hoàn thành nhiệm vụ có cơ họi nhận Kết Tinh Trí Thạch dùng để đổi lấy trang bị pet."></Treasure><Treasure Name="Không Gian Đa Chiều" Level="50" NID="1166" MID="55" Time="-1|00:00-23:59" Quality="3" Exp="1" Hard="3" ResCode="4130220000005" Description="Người chơi có thể đến |map1| gặp |npc1| để nhận nhiệm vụ. Ở gần Điêu Linh Thôn có 1 hang động sâu hun hút, bên trong có rất nhiều quái vật bay lượn kỳ dị, đánh bại chúng sẽ nhận được các bảo thạch thần kỳ, chỉ cần mang theo 1 tấm bản đồ đặc biệt là có thể bay vào đó thám hiểm. Nhớ là phải có vật phẩm bay thì mới có thể đấu với các quái vật bay lượn."></Treasure><Treasure Name="Ác Linh Hiện Thế" Level="50" NID="" MID="14,42" Time="5|15:00-16:00#6|19:00-20:00" Quality="3" Exp="3" Hard="4" ResCode="4130220000001" Description="Khi sự kiện bắt đầu, người chơi cấp 50 trở lên có thể tìm tiêu diệt ác linh tại |map1| và |map2|, kênh 3 4 5. Sau khi hoàn thành nhiệm vụ sẽ nhận được nhiều phần thưởng."></Treasure><Treasure Name="Nhiệm Vụ 200 vòng" Level="70" NID="48" MID="" Time="-1|00:00-23:59" Quality="5" Exp="5" Hard="5" ResCode="4130220000006" Description="Người chơi cấp 70 trở lên, cứ cách 3 ngày thì có thể đến gặp |npc1| để nhận chuỗi nhiệm vụ, sau khi hoàn thành sẽ nhận được kinh nghiệm, có xác suất nhận được nguyên liệu cao cấp, bảo thạch và Ma Thú Yếu Quyết."></Treasure></Node><Node name="Sports"><Sports Name="Đấu Trường Pet" Level="35" NID="" MID="" Time="-1|00:00-23:59" Quality="0" Exp="0" Hard="3" ResCode="4130220000002" Description="Người chơi cấp 35, sau khi ấn nút [Đấu Pet] để tiến hành báo danh tham gia thi đấu trong tuần đó. Nếu pet của bạn thắng có thể đem điểm thưởng nhận được đến Đông Huyền Thành tọa độ(296,160)để đổi phần thưởng."></Sports><Sports Name="Bang Hội Chiến" Level="30" NID="211,211" MID="9,9" Time="4|20:00-21:00" Quality="0" Exp="0" Hard="3" ResCode="4130220000002" Description="Sau khi sự kiện bắt đầu, người chơi cấp 30 trở lên có thể đến kênh 2 tại |map1| và gặp |npc1| để vào."></Sports><Sports Name="Đoạt Bảo Kỳ Binh" Level="40" NID="47" MID="9" Time="5|19:00-20:10" Quality="0" Exp="0" Hard="4" ResCode="4130220000002" Description="Sau khi sự kiện bắt đầu, người chơi cấp 40 trở lên có thể đến |map1| và gặp |npc1| để đăng ký tham gia đấu trường đoạt bảo. Nếu thắng lợi sẽ có quyền đào kho báu trong đấu trường."></Sports><Sports Name="Giác Đấu Đông Huyền" Level="30" NID="1514" MID="9" Time="6|20:00-21:00" Quality="0" Exp="0" Hard="4" ResCode="4130220000002" Description="Sau khi sự kiện bắt đầu, người chơi cấp 30 trở lên có thể đến kênh 6 tại |map1| và gặp |npc1| để vào đấu trường. Sau khi thắng lợi sẽ được nhận điểm thưởng và huy chương, có thể đến Cửa hàng điểm thưởng đấu trường (296,160) ở Đông Huyền Thành để đổi phần thưởng."></Sports><Sports Name="Đấu Trường Achilles" Level="50" NID="1522" MID="30" Time="5|19:00-22:00" Quality="0" Exp="0" Hard="5" ResCode="4130220000002" Description="Sau khi sự kiện bắt đầu, người chơi cấp 50 trở lên có thể đến kênh 1 tại |map1| và gặp |npc1| để vào đấu trường liên server. Sau khi thắng lợi sẽ được nhận điểm thưởng và huy chương, có thể đến Shop điểm thưởng giác đấu (296,160) ở Đông Huyền Thành để đổi phần thưởng."></Sports><Sports Name="Chiến Trường Dũng Sĩ" Level="50" NID="" MID="" Time="4|21:00-22:00" Quality="0" Exp="0" Hard="5" ResCode="4130220000002" Description="Người chơi cấp 50 trở lên, sau khi sự kiện bắt đầu, đến kênh 1 và nhấp vào biểu tượng Chiến Trường Dũng Sĩ để vào chiến trường. Sau khi thi đấu thành công sẽ nhận được huy chương dùng để đổi phần thưởng ở Shop Điểm Thưởng Giác Đấu Đông Huyền Thành (296,160)."></Sports></Node></Panel>;
         xmlActivity = _loc1_;
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn5() : BasicGlowButton
      {
         return this._1554141554tabBtn5;
      }
      
      [Bindable(event="propertyChange")]
      public function get vs() : ViewStack
      {
         return this._3773vs;
      }
      
      public function __getGiftBtn_click(param1:MouseEvent) : void
      {
         getLoginGift();
      }
      
      private function _GameIntroPanel_DataGridColumn8_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn8 = _loc1_;
         _loc1_.width = 120;
         _loc1_.dataField = "map";
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn8",_GameIntroPanel_DataGridColumn8);
         return _loc1_;
      }
      
      private function _GameIntroPanel_ClassFactory8_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = RendererItemArray;
         return _loc1_;
      }
      
      private function set levelUpActiveList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._808640669levelUpActiveList;
         if(_loc2_ !== param1)
         {
            this._808640669levelUpActiveList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"levelUpActiveList",_loc2_,param1));
         }
      }
      
      public function onGetPoint(param1:Object) : void
      {
         var _loc5_:* = undefined;
         var _loc6_:SortField = null;
         var _loc7_:Sort = null;
         var _loc8_:Object = null;
         var _loc9_:Object = null;
         var _loc10_:String = null;
         var _loc11_:Object = null;
         var _loc2_:ArrayCollection = new ArrayCollection();
         var _loc3_:Date = new Date();
         var _loc4_:Number = _loc3_.getTime() / 1000;
         for(_loc5_ in param1)
         {
            _loc8_ = param1[_loc5_];
            if(_loc8_.itemId != undefined)
            {
               if(_loc5_ == "firstTime")
               {
                  _loc9_ = {
                     "id":0,
                     "key":"",
                     "value":"",
                     "type":"",
                     "itemId":"",
                     "timeRange":"",
                     "start":0,
                     "q":0,
                     "binded":1
                  };
                  _loc9_.id = 0;
                  if(_loc8_.j == 0)
                  {
                     _loc9_.key = Language.ACTIVEPANEL_S[32].toString().replace("{pointList_i}",_loc8_.i);
                  }
                  else
                  {
                     _loc10_ = Language.ACTIVEPANEL_S[33].toString();
                     _loc10_ = _loc10_.replace("{pointList_i}",_loc8_.i);
                     _loc10_ = _loc10_.replace("{pointList_j}",_loc8_.j);
                     _loc9_.key = _loc10_;
                  }
                  _loc9_.value = GameData.d[_loc8_.itemType][_loc8_.itemId].name;
                  _loc9_.type = _loc8_.itemType;
                  _loc9_.itemId = _loc8_.itemId;
                  if(_loc8_.start != undefined || _loc8_.start != 0)
                  {
                     _loc9_.start = _loc8_.start;
                     if(_loc8_.start != 0)
                     {
                        _loc9_.timeRange = Language.SYSTEMSHOPPANEL_U[53] + dateFormatter(_loc9_.start) + " " + Language.SYSTEMSHOPPANEL_U[51] + (_loc8_.end ? dateFormatter(_loc8_.end) : Language.SYSTEMSHOPPANEL_U[54]);
                     }
                  }
                  else
                  {
                     _loc9_.timeRange = Language.SYSTEMSHOPPANEL_U[52];
                  }
                  _loc9_.q = _loc8_.quality;
                  _loc2_.addItem(_loc9_);
               }
               else if(_loc8_.start == undefined || _loc8_.end == undefined || _loc8_.start == 0 && _loc8_.end == 0 || _loc4_ >= Number(_loc8_.start) && (_loc4_ <= Number(_loc8_.end) || _loc8_.end == 0))
               {
                  _loc11_ = {
                     "id":0,
                     "key":"",
                     "value":"",
                     "type":"",
                     "itemId":"",
                     "timeRange":"",
                     "start":0,
                     "q":0,
                     "binded":1,
                     "group":0
                  };
                  _loc11_.id = int(_loc5_);
                  _loc11_.key = _loc8_.i;
                  _loc11_.value = GameData.d[_loc8_.itemType][_loc8_.itemId].name;
                  _loc11_.type = _loc8_.itemType;
                  _loc11_.itemId = _loc8_.itemId;
                  _loc11_.binded = _loc8_.binded;
                  _loc11_.start = _loc8_.start;
                  if(_loc8_.group)
                  {
                     _loc11_.group = _loc8_.group;
                  }
                  if(_loc8_.start)
                  {
                     _loc11_.timeRange = Language.SYSTEMSHOPPANEL_U[53] + dateFormatter(_loc11_.start) + " " + Language.SYSTEMSHOPPANEL_U[51] + (_loc8_.end ? dateFormatter(_loc8_.end) : Language.SYSTEMSHOPPANEL_U[54]);
                  }
                  else
                  {
                     _loc11_.timeRange = Language.SYSTEMSHOPPANEL_U[52];
                  }
                  _loc11_.q = _loc8_.quality;
                  _loc2_.addItem(_loc11_);
               }
            }
         }
         points = _loc2_;
         _loc6_ = new SortField();
         _loc6_.name = "id";
         _loc7_ = new Sort();
         _loc7_.fields = [_loc6_];
         _loc6_.numeric = true;
         points.sort = _loc7_;
         points.refresh();
         itemShow();
      }
      
      private function openShopTrolley() : void
      {
         var _loc1_:Object = null;
         _loc1_ = _core.view.getUI(ViewManager.PANEL_SYSTEM_SHOP_TROLLEY);
         _loc1_.getAcDetailText();
         if(_loc1_.visible == false)
         {
            _loc1_.show();
         }
         else
         {
            _loc1_.hide();
         }
      }
      
      public function __List_fl_change(param1:ListEvent) : void
      {
         flTabBtnClick(List_fl.selectedIndex);
      }
      
      public function ___GameIntroPanel_Canvas23_show(param1:FlexEvent) : void
      {
         initCash();
      }
      
      public function __selectB_click(param1:MouseEvent) : void
      {
         itemShow(1);
      }
      
      public function __actBtn3_click(param1:MouseEvent) : void
      {
         getActAward(param1);
      }
      
      private function set fbList(param1:ArrayCollection) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1281920134fbList;
         if(_loc2_ !== param1)
         {
            this._1281920134fbList = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fbList",_loc2_,param1));
         }
      }
      
      public function set systemInfo(param1:LinkTextArea) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642554749systemInfo;
         if(_loc2_ !== param1)
         {
            this._642554749systemInfo = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"systemInfo",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get DiscountSlot() : ItemSlot
      {
         return this._713858815DiscountSlot;
      }
      
      [Bindable(event="propertyChange")]
      private function get diaryList() : ArrayCollection
      {
         return this._1521020673diaryList;
      }
      
      public function onGetConsume(param1:Object) : *
      {
         var _loc2_:Date = new Date();
         var _loc3_:Number = _loc2_.getTime() / 1000;
         var _loc4_:String = "";
         if(param1)
         {
            if(Boolean(param1.startTime) && Boolean(param1.endTime))
            {
               if(_loc3_ < param1.startTime)
               {
                  _loc4_ = Language.SYSTEMSHOPPANEL_U[57];
               }
               else if(_loc3_ > param1.endTime)
               {
                  _loc4_ = Language.SYSTEMSHOPPANEL_U[58];
               }
               else
               {
                  _loc4_ = Language.ACTIVEPANEL_S[60].replace("{start}",dateFormatter2(param1.startTime));
                  _loc4_ = _loc4_.replace("{end}",dateFormatter2(param1.endTime));
                  _loc4_ = _loc4_.replace("{money}",Math.abs(Number(param1.gold)));
               }
            }
         }
      }
      
      public function ___GameIntroPanel_Canvas37_hide(param1:FlexEvent) : void
      {
         closeTimer();
      }
      
      public function set ti_ll(param1:TextInput) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._110351242ti_ll;
         if(_loc2_ !== param1)
         {
            this._110351242ti_ll = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ti_ll",_loc2_,param1));
         }
      }
      
      public function __getConsumeAwardBtn2_click(param1:MouseEvent) : void
      {
         getStageConsumeAward(2);
      }
      
      [Bindable(event="propertyChange")]
      public function get elementImg() : Image
      {
         return this._575917863elementImg;
      }
      
      [Bindable(event="propertyChange")]
      public function get consumeActivity() : DataGrid
      {
         return this._804284629consumeActivity;
      }
      
      [Bindable(event="propertyChange")]
      public function get selectBCar() : RoundedButton
      {
         return this._1656529106selectBCar;
      }
      
      [Bindable(event="propertyChange")]
      public function get currentFestTxt() : DescriptionLabel
      {
         return this._1742477111currentFestTxt;
      }
      
      public function __DG_boss_itemClick(param1:ListEvent) : void
      {
         onBossItemClickHandler(param1);
      }
      
      public function tabBtnClick(param1:int) : void
      {
         vs.selectedIndex = param1;
         var _loc2_:int = 0;
         while(_loc2_ < 11)
         {
            this["tabBtn" + _loc2_].selected = false;
            _loc2_++;
         }
         this["tabBtn" + param1].selected = true;
         initVBox(param1);
      }
      
      public function updateDiaryData(param1:String, param2:int, param3:int) : void
      {
         var _loc4_:Object = null;
         var _loc5_:Boolean = false;
         if(!initialized)
         {
            return;
         }
         if(param1)
         {
            _loc4_ = _core.data.gameData[GamePredef.TBL_DIARY];
            _loc5_ = false;
            if(Boolean(_loc4_[param1]) && Boolean(_loc4_[param1].hasOwnProperty("_num")) && _loc4_[param1]._num != param2)
            {
               _loc4_[param1]._num = param2;
               if(_loc4_[param1].max > 0)
               {
                  _loc4_[param1]._numStr = _loc4_[param1]._num + "/" + _loc4_[param1].max;
               }
               else
               {
                  _loc4_[param1]._numStr = _loc4_[param1]._num + "/" + Language.GAMEINTROPANEL_U[41];
               }
               if(_loc4_[param1]._num == _loc4_[param1].max)
               {
                  _loc4_[param1]._st = 1;
                  _loc5_ = true;
               }
            }
            if(_loc5_)
            {
               diaryList.sort = _sortForDiary;
               diaryList.refresh();
            }
            DG_diary.dataProvider = diaryList;
         }
         if(ToolKit.isBigOrEqual(param3,0))
         {
            totalAct.text = param3.toString();
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get idTimerText() : BasicTxtButton
      {
         return this._115591369idTimerText;
      }
      
      private function _GameIntroPanel_DataGridColumn6_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn6 = _loc1_;
         _loc1_.width = 70;
         _loc1_.dataField = "name";
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn6",_GameIntroPanel_DataGridColumn6);
         return _loc1_;
      }
      
      public function set ta_festDesc(param1:IntroText) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._438810531ta_festDesc;
         if(_loc2_ !== param1)
         {
            this._438810531ta_festDesc = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ta_festDesc",_loc2_,param1));
         }
      }
      
      public function set ti_mj(param1:TextInput) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._110351271ti_mj;
         if(_loc2_ !== param1)
         {
            this._110351271ti_mj = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ti_mj",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = Language.GAMEINTROPANEL_U[0];
         _loc1_ = Language.GAMEINTROPANEL_U[1];
         _loc1_ = Language.GAMEINTROPANEL_U[2];
         _loc1_ = Language.GAMEINTROPANEL_U[3];
         _loc1_ = Language.GAMEINTROPANEL_U[4];
         _loc1_ = Language.GAMEINTROPANEL_U[24];
         _loc1_ = Language.GAMEINTROPANEL_U[28];
         _loc1_ = Language.GAMEINTROPANEL_U[5];
         _loc1_ = Language.GAMEINTROPANEL_U[6];
         _loc1_ = Language.GAMEINTROPANEL_U[8];
         _loc1_ = Language.GAMEINTROPANEL_U[31];
         _loc1_ = Language.GAMEINTROPANEL_U[42];
         _loc1_ = Language.GAMEINTROPANEL_U[9];
         _loc1_ = Language.GAMEINTROPANEL_U[10];
         _loc1_ = Language.ACTIVEPANEL_S[27];
         _loc1_ = Language.ACTIVEPANEL_S[28];
         _loc1_ = Language.ACTIVEPANEL_S[29];
         _loc1_ = Language.ACTIVEPANEL_S[52];
         _loc1_ = Language.ACTIVEPANEL_S[30];
         _loc1_ = activityDescription;
         _loc1_ = petItemList;
         _loc1_ = Language.PETPANEL_U[12];
         _loc1_ = Language.PETPANEL_U[13];
         _loc1_ = Language.PETPANEL_U[14];
         _loc1_ = Language.PETPANEL_U[15];
         _loc1_ = Language.PETPANEL_U[16];
         _loc1_ = ResManager.PET_PENTAGON;
         _loc1_ = Language.CHARSELECTCANVAS_U[17];
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT4];
         _loc1_ = Language.CHARSELECTCANVAS_U[18];
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT4];
         _loc1_ = Language.CHARSELECTCANVAS_U[19];
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT4];
         _loc1_ = Language.CHARSELECTCANVAS_U[20];
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT4];
         _loc1_ = Language.CHARSELECTCANVAS_U[21];
         _loc1_ = [GamePredef.FILTER_ROUNDED_TEXT4];
         _loc1_ = Language.GAMEINTROPANEL_U[25];
         _loc1_ = Language.GAMEINTROPANEL_S[0];
         _loc1_ = Language.ACTIVEPANEL_U[1];
         _loc1_ = Language.ACTIVEPANEL_U[2];
         _loc1_ = Language.GAMEINTROPANEL_U[11];
         _loc1_ = Language.GAMEINTROPANEL_U[12];
         _loc1_ = Language.GAMEINTROPANEL_U[14];
         _loc1_ = Language.GAMEINTROPANEL_U[15];
         _loc1_ = Language.GAMEINTROPANEL_U[11];
         _loc1_ = Language.GAMEINTROPANEL_U[12];
         _loc1_ = Language.GAMEINTROPANEL_U[13];
         _loc1_ = Language.GAMEINTROPANEL_U[14];
         _loc1_ = Language.GAMEINTROPANEL_U[29];
         _loc1_ = Language.GAMEINTROPANEL_U[30];
         _loc1_ = flListItemArr;
         _loc1_ = Language.ACTIVEPANEL_U[3];
         _loc1_ = Language.ACTIVEPANEL_U[4];
         _loc1_ = Language.ACTIVEPANEL_U[4];
         _loc1_ = Language.ACTIVEPANEL_U[3];
         _loc1_ = Language.ACTIVEPANEL_S[9];
         _loc1_ = Language.ACTIVEPANEL_S[10];
         _loc1_ = GamePredef.TBL_ITEM_TEMPLATE;
         _loc1_ = GamePredef.TBL_ITEM_TEMPLATE;
         _loc1_ = Language.ACTIVEPANEL_S[11];
         _loc1_ = Language.ACTIVEPANEL_S[12];
         _loc1_ = Language.ACTIVEPANEL_S[13].toString().replace("{continueDay}",continueDay);
         _loc1_ = Language.ACTIVEPANEL_S[14].toString().replace("{nextConti}",nextConti);
         _loc1_ = Language.ACTIVEPANEL_S[15];
         _loc1_ = Language.ACTIVEPANEL_U[16];
         _loc1_ = Language.ACTIVEPANEL_U[17];
         _loc1_ = Language.ACTIVEPANEL_U[18];
         _loc1_ = Language.ACTIVEPANEL_U[19];
         _loc1_ = Language.AWARDALL_S[3];
         _loc1_ = Language.AWARDALL_S[3];
         _loc1_ = Language.SYSTEMSHOPPANEL_S[14];
         _loc1_ = Language.AWARDALL_S[3];
         _loc1_ = Language.AWARDALL_S[0];
         _loc1_ = Language.AWARDALL_S[1];
         _loc1_ = Language.AWARDALL_S[2];
         _loc1_ = Language.ACTIVEPANEL_S[34];
         _loc1_ = Language.ACTIVEPANEL_S[35];
         _loc1_ = Language.ACTIVEPANEL_S[55];
         _loc1_ = Language.ACTIVEPANEL_S[36];
         _loc1_ = Language.ACTIVEPANEL_S[59];
         _loc1_ = Language.ACTIVEPANEL_S[69];
         _loc1_ = Language.ACTIVEPANEL_S[58];
         _loc1_ = Language.ACTIVEPANEL_S[78];
         _loc1_ = Language.ACTIVEPANEL_S[79];
         _loc1_ = Language.ACTIVEPANEL_S[37];
         _loc1_ = Language.ACTIVEPANEL_S[39];
         _loc1_ = Language.ACTIVEPANEL_S[55];
         _loc1_ = Language.ACTIVEPANEL_S[36];
         _loc1_ = Language.ACTIVEPANEL_S[59];
         _loc1_ = Language.ACTIVEPANEL_S[78];
         _loc1_ = Language.ACTIVEPANEL_S[79];
         _loc1_ = Language.SYSTEMSHOPPANEL_U[25];
         _loc1_ = Language.ACTIVEPANEL_S[70];
         _loc1_ = Language.ACTIVEPANEL_S[58];
         _loc1_ = Language.ACTIVEPANEL_S[61];
         _loc1_ = Language.ACTIVEPANEL_S[36];
         _loc1_ = consumeAcMsg;
         _loc1_ = Language.ACTIVEPANEL_U[3];
         _loc1_ = Language.ACTIVEPANEL_U[48];
         _loc1_ = Language.ACTIVEPANEL_U[49];
         _loc1_ = Language.ACTIVEPANEL_U[50];
         _loc1_ = Language.ACTIVEPANEL_U[51];
         _loc1_ = Language.ACTIVEPANEL_U[52];
         _loc1_ = Language.ACTIVEPANEL_U[53];
         _loc1_ = Language.ACTIVEPANEL_S[61];
         _loc1_ = Language.ACTIVEPANEL_S[36];
         _loc1_ = consumeAcMsg0;
         _loc1_ = Language.ACTIVEPANEL_U[3];
         _loc1_ = Language.ACTIVEPANEL_S[61];
         _loc1_ = Language.ACTIVEPANEL_S[36];
         _loc1_ = consumeAcMsg1;
         _loc1_ = Language.ACTIVEPANEL_U[3];
         _loc1_ = Language.ACTIVEPANEL_S[61];
         _loc1_ = Language.ACTIVEPANEL_S[36];
         _loc1_ = consumeAcMsg2;
         _loc1_ = Language.ACTIVEPANEL_U[3];
         _loc1_ = Language.ACTIVEPANEL_S[61];
         _loc1_ = Language.ACTIVEPANEL_S[36];
         _loc1_ = consumeAcMsg3;
         _loc1_ = Language.ACTIVEPANEL_U[3];
         _loc1_ = Language.ACTIVEPANEL_S[61];
         _loc1_ = Language.ACTIVEPANEL_S[36];
         _loc1_ = consumeAcMsg4;
         _loc1_ = Language.ACTIVEPANEL_U[3];
         _loc1_ = Language.ACTIVEPANEL_S[36];
         _loc1_ = consumeAcMsg5;
         _loc1_ = Language.ACTIVEPANEL_U[3];
         _loc1_ = diaryList;
         _loc1_ = Language.GAMEINTROPANEL_U[32];
         _loc1_ = Language.GAMEINTROPANEL_U[34];
         _loc1_ = Language.GAMEINTROPANEL_U[33];
         _loc1_ = Language.GAMEINTROPANEL_U[39];
         _loc1_ = Language.GAMEINTROPANEL_U[36];
         _loc1_ = Language.GAMEINTROPANEL_U[43];
         _loc1_ = Language.GAMEINTROPANEL_U[37].replace("{num}",30);
         _loc1_ = Language.GAMEINTROPANEL_U[38];
         _loc1_ = _haveDiaryAwarded ? false : Number(totalAct.text) >= 30;
         _loc1_ = Language.GAMEINTROPANEL_U[37].replace("{num}",60);
         _loc1_ = Language.GAMEINTROPANEL_U[38];
         _loc1_ = _haveDiaryAwarded ? false : Number(totalAct.text) >= 60;
         _loc1_ = Language.GAMEINTROPANEL_U[37].replace("{num}",120);
         _loc1_ = Language.GAMEINTROPANEL_U[38];
         _loc1_ = _haveDiaryAwarded ? false : Number(totalAct.text) >= 120;
         _loc1_ = Language.GAMEINTROPANEL_U[37].replace("{num}",210);
         _loc1_ = Language.GAMEINTROPANEL_U[38];
         _loc1_ = _haveDiaryAwarded ? false : Number(totalAct.text) >= 210;
         _loc1_ = Language.GAMEINTROPANEL_U[37].replace("{num}",360);
         _loc1_ = Language.GAMEINTROPANEL_U[38];
         _loc1_ = _haveDiaryAwarded ? false : Number(totalAct.text) >= 360;
         _loc1_ = Language.GAMEINTROPANEL_U[40];
         _loc1_ = Language.GAMEINTROPANEL_U[46];
         _loc1_ = Language.GAMEINTROPANEL_U[47];
      }
      
      private function _GameIntroPanel_ClassFactory15_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = GameIntroPanel_inlineComponent6;
         _loc1_.properties = {"outerDocument":this};
         return _loc1_;
      }
      
      private function _GameIntroPanel_ClassFactory6_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = RendererItemSlot;
         return _loc1_;
      }
      
      private function levelSortCompareFunction2(param1:Object, param2:Object) : int
      {
         var _loc3_:RegExp = /\d+/;
         var _loc4_:Number = Number(_loc3_.exec(param1.level)[0]);
         var _loc5_:Number = Number(_loc3_.exec(param2.level)[0]);
         if(_loc4_ > _loc5_)
         {
            return -1;
         }
         if(_loc4_ == _loc5_)
         {
            return 0;
         }
         return 1;
      }
      
      public function __getAwardsByCode_click(param1:MouseEvent) : void
      {
         take();
      }
      
      [Bindable(event="propertyChange")]
      private function get levelUpActiveList() : ArrayCollection
      {
         return this._808640669levelUpActiveList;
      }
      
      public function set dailySlot(param1:ItemSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1198028873dailySlot;
         if(_loc2_ !== param1)
         {
            this._1198028873dailySlot = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"dailySlot",_loc2_,param1));
         }
      }
      
      public function getConsumeAwardList(param1:Object, param2:int) : *
      {
         var _loc4_:* = undefined;
         var _loc5_:Object = null;
         var _loc6_:Object = null;
         var _loc7_:String = null;
         var _loc3_:ArrayCollection = new ArrayCollection();
         if(Boolean(param1) && Boolean(param1[0]) && Boolean(param1[0].start))
         {
            for(_loc4_ in param1)
            {
               _loc5_ = param1[_loc4_];
               _loc6_ = new Object();
               _loc6_.id = int(_loc4_);
               if(_loc5_.j <= 0)
               {
                  _loc6_.key = Language.SYSTEMSHOPPANEL_U[56] + _loc5_.i;
               }
               else
               {
                  _loc6_.key = _loc5_.i + "<=" + Language.SYSTEMSHOPPANEL_U[55] + "<=" + _loc5_.j;
               }
               _loc6_.start = Number(_loc5_.start);
               _loc6_.end = Number(_loc5_.end);
               _loc6_.array = _loc5_.award;
               _loc6_.point = _loc5_.point;
               _loc6_.i = int(_loc5_.i);
               _loc3_.addItem(_loc6_);
            }
            if(Boolean(param1[0].start) && Boolean(param1[0].end))
            {
               _loc7_ = Language.ACTIVEPANEL_S[60].replace("{start}",dateFormatter2(param1[0].start));
               _loc7_ = _loc7_.replace("{end}",dateFormatter2(param1[0].end));
               _loc7_ = _loc7_.replace("{money}",param2);
               _loc7_ = _loc7_ + Language.ACTIVEPANEL_S[62];
               consumeAcMsg = _loc7_;
               consumeActDate.text = consumeAcMsg;
            }
            else
            {
               consumeActDate.text = Language.SYSTEMSHOPPANEL_U[52] + Language.ACTIVEPANEL_S[62];
            }
         }
         consumeActivity.dataProvider = _loc3_;
      }
      
      public function set consumeActDate(param1:IntroText) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._719803452consumeActDate;
         if(_loc2_ !== param1)
         {
            this._719803452consumeActDate = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"consumeActDate",_loc2_,param1));
         }
      }
      
      private function onBuyConti(param1:Boolean) : void
      {
         if(param1)
         {
            contiSlot.giid = 0;
            getContiBtn.enabled = false;
         }
      }
      
      public function set TA_fb(param1:LinkTextArea) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._79606734TA_fb;
         if(_loc2_ !== param1)
         {
            this._79606734TA_fb = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"TA_fb",_loc2_,param1));
         }
      }
      
      public function ___GameIntroPanel_Canvas39_creationComplete(param1:FlexEvent) : void
      {
         setAwardSlotColr();
      }
      
      public function __Btn_AllFest_click(param1:MouseEvent) : void
      {
         navigateToURL(new URLRequest(GamePredef.SERVER_ADD_FESTIVAL),"_blank");
      }
      
      private function doBuyDiscountGift(param1:Boolean) : void
      {
         var bagpanel:Object = null;
         var shopSlot:Object = null;
         var i:int = 0;
         var func:Function = null;
         var item:Object = null;
         var showString:String = null;
         var result:Boolean = param1;
         if(result)
         {
            bagpanel = _core.view.getUI(ViewManager.PANEL_BAG);
            if(Boolean(bagpanel) && Boolean(bagpanel.goldSelected))
            {
               bagpanel.goldLockFlag = false;
            }
            shopSlot = new Object();
            i = 0;
            while(i <= GameData.d[GamePredef.TBL_SHOP_SLOT].length)
            {
               if(Boolean(GameData.d[GamePredef.TBL_SHOP_SLOT][i] && GameData.d[GamePredef.TBL_SHOP_SLOT][i].type == DiscountSlot.type && GameData.d[GamePredef.TBL_SHOP_SLOT][i].itemId == DiscountSlot.giid && GameData.d[GamePredef.TBL_SHOP_SLOT][i].st != 5) && Boolean(GameData.d[GamePredef.TBL_SHOP_SLOT][i].gold > 0) && GameData.d[GamePredef.TBL_SHOP_SLOT][i].sid != GamePredef.VIP_SHOP_ID)
               {
                  shopSlot = GameData.d[GamePredef.TBL_SHOP_SLOT][i];
                  break;
               }
               i++;
            }
            if(shopSlot.id)
            {
               func = function(param1:CloseEvent):void
               {
                  if(param1.detail == Alert.YES)
                  {
                     _core.remote.call("buyDiscountGift",new Responder(onBuyDisc),shopSlot.id);
                  }
               };
               item = GameData.d[DiscountSlot.type][DiscountSlot.giid];
               if(item)
               {
                  showString = Language.ACTIVEPANEL_S[6].toString();
                  if(shopSlot.gold > 0)
                  {
                     showString = showString.replace("{shopSlot.gold}",shopSlot.gold);
                     showString = showString.replace("{item.name}",item.name);
                  }
                  else
                  {
                     showString = showString.replace("{shopSlot.gold}",item.gold);
                     showString = showString.replace("{item.name}",item.name);
                  }
                  Alert.show(showString,"",Alert.YES | Alert.NO,this,func);
               }
            }
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get ta_festDesc() : IntroText
      {
         return this._438810531ta_festDesc;
      }
      
      public function __tabBtn1_click(param1:MouseEvent) : void
      {
         tabBtnClick(1);
      }
      
      [Bindable(event="propertyChange")]
      public function get dailySlot() : ItemSlot
      {
         return this._1198028873dailySlot;
      }
      
      public function __noticeBtn0_click(param1:MouseEvent) : void
      {
         clickNotice(0);
      }
      
      private function _GameIntroPanel_DataGridColumn4_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = null;
         _loc1_ = new DataGridColumn();
         _GameIntroPanel_DataGridColumn4 = _loc1_;
         _loc1_.width = 50;
         _loc1_.dataField = "Line";
         BindingManager.executeBindings(this,"_GameIntroPanel_DataGridColumn4",_GameIntroPanel_DataGridColumn4);
         return _loc1_;
      }
      
      public function set List_fl(param1:List) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1846619111List_fl;
         if(_loc2_ !== param1)
         {
            this._1846619111List_fl = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"List_fl",_loc2_,param1));
         }
      }
      
      private function _GameIntroPanel_ClassFactory13_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = RendererItemArray;
         return _loc1_;
      }
      
      private function _GameIntroPanel_ClassFactory4_c() : ClassFactory
      {
         var _loc1_:ClassFactory = null;
         _loc1_ = new ClassFactory();
         _loc1_.generator = RendererItemSlot;
         return _loc1_;
      }
      
      public function __StageConsumeBtn1_click(param1:MouseEvent) : void
      {
         showStagePlatform(1);
      }
      
      public function set simplecanvas1(param1:SimpleCanvas) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1002706919simplecanvas1;
         if(_loc2_ !== param1)
         {
            this._1002706919simplecanvas1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"simplecanvas1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get simplecanvas1() : SimpleCanvas
      {
         return this._1002706919simplecanvas1;
      }
      
      private function onGetTodayAward(param1:Object) : void
      {
         if(param1)
         {
            if(param1["dailyAward"])
            {
               onGetFlagAward(param1["dailyAward"]);
            }
            if(param1["dailyDisc"])
            {
               onGetFlagDisc(param1["dailyDisc"]);
            }
            if(param1["contiLoginDay"])
            {
               onGetContiDay(param1["contiLoginDay"]);
            }
         }
      }
      
      public function __tabBtn6_click(param1:MouseEvent) : void
      {
         tabBtnClick(6);
      }
   }
}

