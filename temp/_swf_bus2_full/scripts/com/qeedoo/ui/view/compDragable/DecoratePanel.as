package com.qeedoo.ui.view.compDragable
{
   import com.adobe.serialization.json.JSON;
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.data.DataManager;
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.game.utils.JSONUtil;
   import com.qeedoo.game.utils.TimeUtil;
   import com.qeedoo.game.view.ViewManager;
   import com.qeedoo.ui.event.DecoEvent;
   import com.qeedoo.ui.resource.ResManager;
   import com.qeedoo.ui.utils.ToolKit;
   import com.qeedoo.ui.view.comp.BackgroundLabel;
   import com.qeedoo.ui.view.comp.BasicDelayButton;
   import com.qeedoo.ui.view.comp.BasicGlowButton;
   import com.qeedoo.ui.view.comp.BasicTitleCanvas;
   import com.qeedoo.ui.view.comp.DragableCanvas;
   import com.qeedoo.ui.view.comp.HButtonTab;
   import com.qeedoo.ui.view.comp.MysTreBag;
   import com.qeedoo.ui.view.comp.MysTreShow;
   import com.qeedoo.ui.view.comp.Property;
   import com.qeedoo.ui.view.comp.RuneBag;
   import com.qeedoo.ui.view.comp.RuneBagComb;
   import com.qeedoo.ui.view.comp.RuneBagUpLvl;
   import com.qeedoo.ui.view.comp.RuneChipBag;
   import com.qeedoo.ui.view.comp.RuneClickBag;
   import com.qeedoo.ui.view.comp.RuneItemRenderer;
   import com.qeedoo.ui.view.comp.RuneSlot;
   import com.qeedoo.ui.view.comp.Slot;
   import com.qeedoo.ui.view.compGameStage.CreatureShowView;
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
   import mx.collections.ICollectionView;
   import mx.collections.Sort;
   import mx.collections.SortField;
   import mx.containers.Canvas;
   import mx.containers.VBox;
   import mx.containers.ViewStack;
   import mx.controls.Alert;
   import mx.controls.Button;
   import mx.controls.CheckBox;
   import mx.controls.ComboBox;
   import mx.controls.HRule;
   import mx.controls.Image;
   import mx.controls.Label;
   import mx.controls.Tree;
   import mx.core.ClassFactory;
   import mx.core.UIComponent;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.CloseEvent;
   import mx.events.FlexEvent;
   import mx.events.IndexChangedEvent;
   import mx.events.ListEvent;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   import mx.utils.ObjectUtil;
   
   use namespace mx_internal;
   
   public class DecoratePanel extends DragableCanvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      public static const MAX_MYS_KIND:int = 11;
      
      public static const MYS_TRE_NEED_SKIPT:* = {
         1:100,
         2:250,
         3:700,
         4:1000,
         5:2000
      };
      
      public static const DECO_SUIT_PROP_NAME:* = {
         1:"HP",
         4:"Công",
         5:"Công",
         11:"Tốc"
      };
      
      private var _1584105757viewStack:ViewStack;
      
      public var _DecoratePanel_Label50:Label;
      
      public var _DecoratePanel_Label51:Label;
      
      public var _DecoratePanel_Label52:Label;
      
      public var _DecoratePanel_Label53:Label;
      
      public var _DecoratePanel_Label54:Label;
      
      public var _DecoratePanel_Label55:Label;
      
      public var _DecoratePanel_Label57:Label;
      
      public var _DecoratePanel_Label59:Label;
      
      public var _DecoratePanel_Label58:Label;
      
      public var _DecoratePanel_Label60:Label;
      
      private var _1139840415HoleSlot12:RuneSlot;
      
      public var _DecoratePanel_Label63:Label;
      
      private var _223261862putMatSlot5:Slot;
      
      public var _DecoratePanel_Label65:Label;
      
      public var _DecoratePanel_Label66:Label;
      
      public var _DecoratePanel_Label67:Label;
      
      public var _DecoratePanel_Label68:Label;
      
      public var _DecoratePanel_Label69:Label;
      
      private var _926039372property10:Property;
      
      public var _DecoratePanel_Label61:Label;
      
      private var _1703430709makeListContainer:VBox;
      
      private var _1071609613HoleSlot1:RuneSlot;
      
      private var _1851478495suitProp1:Label;
      
      public var _DecoratePanel_Label70:Label;
      
      public var _DecoratePanel_Label71:Label;
      
      public var _DecoratePanel_Label73:Label;
      
      public var _DecoratePanel_Label74:Label;
      
      public var _DecoratePanel_Label75:Label;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      private var _1115807463headSel3:ComboBox;
      
      private var _1206094728hunqi1:Image;
      
      private var _95595307ditu1:Image;
      
      private var _1350446268mysTreButton6:Button;
      
      private var _1139840418HoleSlot15:RuneSlot;
      
      private var _core:Core = Core.getInstance();
      
      private var _104584967name2:Image;
      
      private var _1297726958pageTabPos:HButtonTab;
      
      private var _722608893property8:Property;
      
      private var _loadCid:Number = 0;
      
      private var _1815441400mysTreBag:MysTreBag;
      
      private var _1071609606HoleSlot8:RuneSlot;
      
      private var _1350446272mysTreButton2:Button;
      
      private var _1574895328pageTabRune:HButtonTab;
      
      private var _866543397mysTreShow8:MysTreShow;
      
      private var _95595308ditu2:Image;
      
      private var _104584968name3:Image;
      
      private var _dm:DataManager = DataManager.getInstance();
      
      private var _282560953hasSilver:Label;
      
      private var _1115807462headSel4:ComboBox;
      
      private var _1827803948needMatSlot4:Slot;
      
      private var _869016272mysTreProp3:VBox;
      
      private var _1851478496suitProp0:Label;
      
      private var _912007309curLvlProp2:Label;
      
      private var _527458580pageTabRuneResolve:HButtonTab;
      
      private var _95595309ditu3:Image;
      
      private var _1955000865decoHoleProp1:Label;
      
      private var _2113119409viewHolder:UIComponent;
      
      private var _1085838546mysTreButton11:Button;
      
      private var _104584969name4:Image;
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _1124646448viewStackDeco:ViewStack;
      
      private var _1268862611footCb:CheckBox;
      
      private var _722608894property7:Property;
      
      private var _1206094726hunqi3:Image;
      
      private var _223261858putMatSlot1:Slot;
      
      private var _722608900property1:Property;
      
      private var _654621974upLvlExp:Label;
      
      private var _1125079229viewStackRune:ViewStack;
      
      private var _1071609607HoleSlot7:RuneSlot;
      
      private var _1350446269mysTreButton5:Button;
      
      private var _1720350188maxLvlInfo:Label;
      
      private var _1917234124showProp4:Label;
      
      private var _39561037makeLabel3:BackgroundLabel;
      
      private var _785164560nexLvlProp4:Label;
      
      private var _785164563nexLvlProp1:Label;
      
      public var runeBag:*;
      
      private var _380408707limitMakeTimes:int = 0;
      
      private var _866543400mysTreShow5:MysTreShow;
      
      private var _439996389resolveMysSil:Number = 0;
      
      private var _1181149659upLvlSlot:RuneSlot;
      
      private var _1350446273mysTreButton1:Button;
      
      private var _866543403mysTreShow2:MysTreShow;
      
      private var _1139840413HoleSlot10:RuneSlot;
      
      private var _223261861putMatSlot4:Slot;
      
      private var _2002617733mysDisplay:ViewStack;
      
      private var _1827803947needMatSlot3:Slot;
      
      private var _2048271806succRate:Label;
      
      private var _1318419427pageTwoCvs:Canvas;
      
      private var _1139840416HoleSlot13:RuneSlot;
      
      private var _722608895property6:Property;
      
      private var _1343160509needSilver:Label;
      
      private var _722608901property0:Property;
      
      private var _889670173needBindSil:Label;
      
      private var _569860019decoDis4:DecorateDisplay;
      
      private var _1071609608HoleSlot6:RuneSlot;
      
      private var _1322604301eTitle:BasicTitleCanvas;
      
      private var _1139840419HoleSlot16:RuneSlot;
      
      private var _1915647682listShowCbx:CheckBox;
      
      private var _1917234125showProp3:Label;
      
      private var _1955000866decoHoleProp2:Label;
      
      private var _2010376780runeBagPetUp:RuneBagUpLvl;
      
      private var _selectRecipe:int = 0;
      
      private var _1221271969headCb:CheckBox;
      
      private var _1350446265mysTreButton9:Button;
      
      private var suitRefreshFlag:Boolean = false;
      
      private var _866543396mysTreShow9:MysTreShow;
      
      private var _1852161545mysSilNum:Label;
      
      private var _866543399mysTreShow6:MysTreShow;
      
      public var _DecoratePanel_BasicDelayButton1:BasicDelayButton;
      
      public var _DecoratePanel_BasicDelayButton2:BasicDelayButton;
      
      public var _DecoratePanel_BasicDelayButton4:BasicDelayButton;
      
      public var _DecoratePanel_BasicDelayButton5:BasicDelayButton;
      
      public var _DecoratePanel_BasicDelayButton6:BasicDelayButton;
      
      private var _1860916424suitName:Label;
      
      private const LEVEL_ICONCODE_1:Array = [4130220000532,4130220000533,4130220000534,4130220000535,4130220000536,4130220000537];
      
      private const LEVEL_ICONCODE_2:Array = [4130220000545,4130220000546,4130220000547,4130220000548,4130220000549,4130220000550];
      
      private const LEVEL_ICONCODE_3:Array = [4130220000538,4130220000539,4130220000540,4130220000541,4130220000542,4130220000543];
      
      private const LEVEL_ICONCODE_4:Array = [4130220000551,4130220000552,4130220000553,4130220000554,4130220000555,4130220000556];
      
      mx_internal var _bindings:Array = [];
      
      private var _569860018decoDis3:DecorateDisplay;
      
      private var _722608896property5:Property;
      
      private var _869016274mysTreProp1:VBox;
      
      private var _1350446274mysTreButton0:Button;
      
      private var _912007308curLvlProp1:Label;
      
      private var _1071609609HoleSlot5:RuneSlot;
      
      private var _39561040makeLabel6:BackgroundLabel;
      
      private var _1827803946needMatSlot2:Slot;
      
      private var _1558202844mysItemDic:Object;
      
      private var _1917234126showProp2:Label;
      
      private var _395995255limitMakeTimesLabel:Label;
      
      private var _11953281decoTitleLb:Label;
      
      private var _1115800578headSlot:Slot;
      
      public var _DecoratePanel_BasicGlowButton2:BasicGlowButton;
      
      public var _DecoratePanel_BasicGlowButton3:BasicGlowButton;
      
      public var _DecoratePanel_BasicGlowButton4:BasicGlowButton;
      
      public var _DecoratePanel_BasicGlowButton5:BasicGlowButton;
      
      public var _DecoratePanel_BasicGlowButton6:BasicGlowButton;
      
      private var _2085068978runeBagCha:RuneClickBag;
      
      private var _1356668029hasMysSilNum:Label;
      
      private var _showView:CreatureShowView;
      
      private var _39561035makeLabel1:BackgroundLabel;
      
      private var _1093041699mysTreShow11:MysTreShow;
      
      private var _878430082runeChipBag:RuneChipBag;
      
      private var _1071609610HoleSlot4:RuneSlot;
      
      private var _1955000867decoHoleProp3:Label;
      
      private var _919815307runeUp:Image;
      
      private var _367345007buttonContainer:VBox;
      
      private var _39561038makeLabel4:BackgroundLabel;
      
      private var _394232716footSlot:Slot;
      
      private var _569860017decoDis2:DecorateDisplay;
      
      private var _785164562nexLvlProp2:Label;
      
      private var _1206094727hunqi2:Image;
      
      private var _runeBagAdded:Boolean = false;
      
      private var _912007311curLvlProp4:Label;
      
      public var _DecoratePanel_Label1:Label;
      
      private var _selectedDecoHole:int = 1;
      
      public var _DecoratePanel_Label8:Label;
      
      private var _1350446266mysTreButton8:Button;
      
      private var _722608897property4:Property;
      
      private const LEVEL_COLOR_CODE:Array = [4130220000566,4130220000567,4130220000568,4130220000569,4130220000570];
      
      private var _738577227propTitle:Label;
      
      private var _866543402mysTreShow3:MysTreShow;
      
      private const MYS_TRE_ADD_TIMES_GOLD:Array = [[5,20],[10,30],[15,40],[20,50],[25,60],[40,70]];
      
      private var _1139840414HoleSlot11:RuneSlot;
      
      private var _926039371property11:Property;
      
      private var _223261860putMatSlot3:Slot;
      
      private var _1917234127showProp1:Label;
      
      private var _1682576695bottomSlot:Slot;
      
      private var _223261863putMatSlot6:Slot;
      
      private var _2147320885skillPt:Label;
      
      private var _2085056559runeBagPet:RuneClickBag;
      
      private var _515959406pageTabRuneAct:HButtonTab;
      
      private var _1139840417HoleSlot14:RuneSlot;
      
      private var _2127905646chaRunePropBox:VBox;
      
      private var _1350446270mysTreButton4:Button;
      
      private var _1072419793petRunePropBox:VBox;
      
      public var _selectedLvl:int = 1;
      
      private var _297514627guangquan:Image;
      
      private var _1827803945needMatSlot1:Slot;
      
      private var _1093041700mysTreShow10:MysTreShow;
      
      private var _1071609611HoleSlot3:RuneSlot;
      
      private var _569860016decoDis1:DecorateDisplay;
      
      private var _1041132382nameImage2:Image;
      
      private var _1194080893linkProp:Label;
      
      private var _722608898property3:Property;
      
      private var _1115807465headSel1:ComboBox;
      
      private var _866543398mysTreShow7:MysTreShow;
      
      private var _mysMakeData:Object;
      
      private var _170545173lightCb:CheckBox;
      
      private var _1031721051makeOutputLabel:Label;
      
      private var _1506606598pageTabMysTre:HButtonTab;
      
      private var _1206094725hunqi4:Image;
      
      private var _1955000868decoHoleProp4:Label;
      
      private var _869016273mysTreProp2:VBox;
      
      private var _1350446267mysTreButton7:Button;
      
      private var _1813919509illustrateTree:Tree;
      
      private var _1827803950needMatSlot6:Slot;
      
      private var _569860015decoDis0:DecorateDisplay;
      
      private var _712098679hasRuneExp:Label;
      
      private var _1071609612HoleSlot2:RuneSlot;
      
      private var _689401195viewStackRuneAct:ViewStack;
      
      private var _223261859putMatSlot2:Slot;
      
      private var _1896896345pageTabRuneUplvl:HButtonTab;
      
      private var _1115807464headSel2:ComboBox;
      
      private var _1350446271mysTreButton3:Button;
      
      private var _95595310ditu4:Image;
      
      private var _2138061846bottomCb:CheckBox;
      
      private var _2067262411showBag:BasicGlowButton;
      
      private var _722608899property2:Property;
      
      private var _1998442121runeBagChaUp:RuneBagUpLvl;
      
      private var _39561036makeLabel2:BackgroundLabel;
      
      private var _1085838545mysTreButton10:Button;
      
      private var _dueObj:Object;
      
      public var _DecoratePanel_Label11:Label;
      
      public var _DecoratePanel_Label18:Label;
      
      mx_internal var _watchers:Array = [];
      
      private var _722608892property9:Property;
      
      public var _DecoratePanel_ViewStack6:ViewStack;
      
      public var _DecoratePanel_ViewStack7:ViewStack;
      
      public var _DecoratePanel_Label19:Label;
      
      public var _DecoratePanel_Image3:Image;
      
      public var _DecoratePanel_ViewStack5:ViewStack;
      
      public var _DecoratePanel_Image5:Image;
      
      public var _DecoratePanel_Image2:Image;
      
      public var _DecoratePanel_Image4:Image;
      
      private var _785164561nexLvlProp3:Label;
      
      public var _DecoratePanel_Label20:Label;
      
      private var _1565679562pageTabFirst:HButtonTab;
      
      private var _685643828lightSlot:Slot;
      
      private var _912007310curLvlProp3:Label;
      
      private var _39561039makeLabel5:BackgroundLabel;
      
      private var _2116585646runeSetDitu:Image;
      
      private var _1071609605HoleSlot9:RuneSlot;
      
      public var _DecoratePanel_Label35:Label;
      
      public var _DecoratePanel_Label39:Label;
      
      public var _DecoratePanel_Label34:Label;
      
      public var _DecoratePanel_Label36:Label;
      
      private var _866543401mysTreShow4:MysTreShow;
      
      private var _1827803949needMatSlot5:Slot;
      
      private var updateDecoTimer:Timer;
      
      private var _104584966name1:Image;
      
      public var _DecoratePanel_Label41:Label;
      
      public var _DecoratePanel_Label42:Label;
      
      public var _DecoratePanel_Label43:Label;
      
      public var _DecoratePanel_Label44:Label;
      
      public var _DecoratePanel_Label45:Label;
      
      public var _DecoratePanel_Label46:Label;
      
      public var _DecoratePanel_Label40:Label;
      
      public var _DecoratePanel_Label48:Label;
      
      public var _DecoratePanel_Label49:Label;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":DragableCanvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":600,
               "height":440,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":BasicTitleCanvas,
                  "id":"eTitle"
               }),new UIComponentDescriptor({
                  "type":HButtonTab,
                  "id":"pageTabFirst",
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":24,
                        "y":39,
                        "selectedIndex":0
                     };
                  }
               }),new UIComponentDescriptor({
                  "type":ViewStack,
                  "id":"viewStack",
                  "events":{
                     "creationComplete":"__viewStack_creationComplete",
                     "change":"__viewStack_change"
                  },
                  "propertiesFactory":function():Object
                  {
                     return {
                        "x":15,
                        "y":60,
                        "width":570,
                        "height":355,
                        "childDescriptors":[new UIComponentDescriptor({
                           "type":Canvas,
                           "stylesFactory":function():void
                           {
                              this.left = "0";
                              this.right = "0";
                              this.top = "0";
                              this.bottom = "0";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "verticalScrollPolicy":"off",
                                 "horizontalScrollPolicy":"off",
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":Image,
                                    "id":"ditu1"
                                 }),new UIComponentDescriptor({
                                    "type":Canvas,
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":114,
                                          "y":24,
                                          "width":150,
                                          "height":180,
                                          "verticalScrollPolicy":"off",
                                          "horizontalScrollPolicy":"off",
                                          "clipContent":false,
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"_DecoratePanel_Label1",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 16776960;
                                                this.textAlign = "center";
                                                this.horizontalCenter = "0";
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {"y":5};
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":UIComponent,
                                             "id":"viewHolder",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":80,
                                                   "y":210,
                                                   "mouseEnabled":false,
                                                   "mouseChildren":false
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "events":{"click":"___DecoratePanel_Button1_click"},
                                             "stylesFactory":function():void
                                             {
                                                this.horizontalCenter = "-40";
                                                this.bottom = "10";
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "buttonMode":true,
                                                   "styleName":"BtnLoginTurnLeft"
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "events":{"click":"___DecoratePanel_Button2_click"},
                                             "stylesFactory":function():void
                                             {
                                                this.horizontalCenter = "40";
                                                this.bottom = "10";
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "buttonMode":true,
                                                   "styleName":"BtnLoginTurnRight"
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
                                          "x":10,
                                          "y":215,
                                          "width":352,
                                          "height":130,
                                          "verticalScrollPolicy":"auto",
                                          "horizontalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"propTitle",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 16776960;
                                                this.horizontalCenter = "0";
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {"y":1};
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"_DecoratePanel_Image2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":97,
                                                   "y":16,
                                                   "width":35,
                                                   "height":35
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"_DecoratePanel_Image3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":159,
                                                   "y":16,
                                                   "width":35,
                                                   "height":35
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"_DecoratePanel_Image4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":222,
                                                   "y":16,
                                                   "width":35,
                                                   "height":35
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"_DecoratePanel_Image5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":285,
                                                   "y":16,
                                                   "width":35,
                                                   "height":35
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"suitName",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 16776960;
                                                this.fontSize = 12;
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":12,
                                                   "y":58
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"showProp1",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 10066329;
                                                this.fontSize = 12;
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":90,
                                                   "y":58
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"showProp2",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 10066329;
                                                this.fontSize = 12;
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":153,
                                                   "y":58
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"showProp3",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 10066329;
                                                this.fontSize = 12;
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":216,
                                                   "y":58
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"showProp4",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 10066329;
                                                this.fontSize = 12;
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":279,
                                                   "y":58
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"_DecoratePanel_Label8",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 16776960;
                                                this.fontSize = 12;
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":12,
                                                   "y":78,
                                                   "text":"HQuả Toàn Bộ："
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"suitProp0",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 10066329;
                                                this.fontSize = 12;
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":92,
                                                   "y":78
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"suitProp1",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 10066329;
                                                this.fontSize = 12;
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":153,
                                                   "y":78
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"_DecoratePanel_Label11",
                                             "stylesFactory":function():void
                                             {
                                                this.color = 16776960;
                                                this.fontSize = 12;
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":12,
                                                   "y":100,
                                                   "text":"Th.tính l.kết linh hồn："
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Label,
                                             "id":"linkProp",
                                             "stylesFactory":function():void
                                             {
                                                this.fontSize = 12;
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":92,
                                                   "y":100
                                                };
                                             }
                                          })]
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":HButtonTab,
                                    "id":"pageTabPos",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":374,
                                          "y":6,
                                          "selectedIndex":0,
                                          "tabWidth":37
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":HRule,
                                    "stylesFactory":function():void
                                    {
                                       this.horizontalCenter = "178";
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "width":180,
                                          "y":48
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":ViewStack,
                                    "id":"viewStackDeco",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":370,
                                          "y":25,
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":DecorateDisplay,
                                             "id":"decoDis0",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":0,
                                                   "y":0,
                                                   "position":0,
                                                   "decoCall":updateDecoShow
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":DecorateDisplay,
                                             "id":"decoDis1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":0,
                                                   "y":0,
                                                   "position":1,
                                                   "decoCall":updateDecoShow
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":DecorateDisplay,
                                             "id":"decoDis2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":0,
                                                   "y":0,
                                                   "position":2,
                                                   "decoCall":updateDecoShow
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":DecorateDisplay,
                                             "id":"decoDis3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":0,
                                                   "y":0,
                                                   "position":3,
                                                   "decoCall":updateDecoShow
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":DecorateDisplay,
                                             "id":"decoDis4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":0,
                                                   "y":0,
                                                   "position":4,
                                                   "decoCall":updateDecoShow
                                                };
                                             }
                                          })]
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Image,
                                    "id":"name2",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":278,
                                          "y":10
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Image,
                                    "id":"nameImage2",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":278,
                                          "y":10
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Slot,
                                    "id":"lightSlot",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "styleName":"TransparentSlot",
                                          "movable":false,
                                          "acceptable":false,
                                          "stackNum":1,
                                          "x":299,
                                          "y":36,
                                          "width":34,
                                          "height":34
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":CheckBox,
                                    "id":"lightCb",
                                    "events":{"click":"__lightCb_click"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "width":13.5,
                                          "height":13.5,
                                          "x":281,
                                          "y":56.5
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Image,
                                    "id":"name4",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":281,
                                          "y":126
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Slot,
                                    "id":"bottomSlot",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "styleName":"TransparentSlot",
                                          "movable":false,
                                          "acceptable":false,
                                          "stackNum":1,
                                          "x":300,
                                          "y":152,
                                          "width":34,
                                          "height":34
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":CheckBox,
                                    "id":"bottomCb",
                                    "events":{"click":"__bottomCb_click"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "width":13.5,
                                          "height":13.5,
                                          "x":281,
                                          "y":172.5
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Image,
                                    "id":"name1",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":29,
                                          "y":10
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Slot,
                                    "id":"headSlot",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "styleName":"TransparentSlot",
                                          "movable":false,
                                          "acceptable":false,
                                          "stackNum":1,
                                          "x":46,
                                          "y":36,
                                          "width":34,
                                          "height":34
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":CheckBox,
                                    "id":"headCb",
                                    "events":{"click":"__headCb_click"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "width":13.5,
                                          "height":13.5,
                                          "x":85,
                                          "y":56.5
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Image,
                                    "id":"name3",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":29,
                                          "y":126
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Slot,
                                    "id":"footSlot",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "styleName":"TransparentSlot",
                                          "movable":false,
                                          "acceptable":false,
                                          "stackNum":1,
                                          "x":47,
                                          "y":152,
                                          "width":34,
                                          "height":34
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":CheckBox,
                                    "id":"footCb",
                                    "events":{"click":"__footCb_click"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "width":13.5,
                                          "height":13.5,
                                          "x":86,
                                          "y":172.5
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":ComboBox,
                                    "id":"headSel1",
                                    "events":{"change":"__headSel1_change"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":40,
                                          "y":72.5,
                                          "height":20
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":ComboBox,
                                    "id":"headSel2",
                                    "events":{"change":"__headSel2_change"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":281,
                                          "y":71.5,
                                          "height":20
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":ComboBox,
                                    "id":"headSel3",
                                    "events":{"change":"__headSel3_change"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":40,
                                          "y":187,
                                          "height":20
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":ComboBox,
                                    "id":"headSel4",
                                    "events":{"change":"__headSel4_change"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":281,
                                          "y":187,
                                          "height":20
                                       };
                                    }
                                 })]
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Canvas,
                           "id":"pageTwoCvs",
                           "stylesFactory":function():void
                           {
                              this.left = "0";
                              this.right = "0";
                              this.top = "0";
                              this.bottom = "0";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "verticalScrollPolicy":"off",
                                 "horizontalScrollPolicy":"off",
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":Image,
                                    "id":"ditu2"
                                 }),new UIComponentDescriptor({
                                    "type":Canvas,
                                    "events":{"click":"___DecoratePanel_Canvas5_click"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "width":80,
                                          "height":80,
                                          "x":9,
                                          "y":8,
                                          "verticalScrollPolicy":"off",
                                          "horizontalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"hunqi1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "width":80,
                                                   "height":80
                                                };
                                             }
                                          })]
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Canvas,
                                    "events":{"click":"___DecoratePanel_Canvas6_click"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "width":80,
                                          "height":80,
                                          "x":9,
                                          "y":95,
                                          "verticalScrollPolicy":"off",
                                          "horizontalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"hunqi2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "width":80,
                                                   "height":80
                                                };
                                             }
                                          })]
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Canvas,
                                    "events":{"click":"___DecoratePanel_Canvas7_click"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "width":80,
                                          "height":80,
                                          "x":9,
                                          "y":181,
                                          "verticalScrollPolicy":"off",
                                          "horizontalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"hunqi3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "width":80,
                                                   "height":80
                                                };
                                             }
                                          })]
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Canvas,
                                    "events":{"click":"___DecoratePanel_Canvas8_click"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "width":80,
                                          "height":80,
                                          "x":9,
                                          "y":267,
                                          "verticalScrollPolicy":"off",
                                          "horizontalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"hunqi4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "width":80,
                                                   "height":80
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
                                          "width":465,
                                          "height":340,
                                          "styleName":"CanvasBorder",
                                          "verticalScrollPolicy":"off",
                                          "horizontalScrollPolicy":"off",
                                          "x":96,
                                          "y":8,
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Canvas,
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "width":200,
                                                   "height":80,
                                                   "styleName":"CanvasBorder",
                                                   "verticalScrollPolicy":"off",
                                                   "horizontalScrollPolicy":"off",
                                                   "x":10,
                                                   "y":8,
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"decoTitleLb",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16776960;
                                                         this.fontSize = 14;
                                                         this.horizontalCenter = "0";
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {"y":4};
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"decoHoleProp1",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":5,
                                                            "y":28
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"decoHoleProp2",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":105,
                                                            "y":28
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"decoHoleProp3",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":5,
                                                            "y":54
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"decoHoleProp4",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":105,
                                                            "y":53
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
                                                   "width":200,
                                                   "height":235,
                                                   "styleName":"CanvasBorder",
                                                   "verticalScrollPolicy":"off",
                                                   "horizontalScrollPolicy":"off",
                                                   "x":10,
                                                   "y":96,
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":Canvas,
                                                      "stylesFactory":function():void
                                                      {
                                                         this.horizontalCenter = "0";
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "styleName":"StandardTitle",
                                                            "mouseEnabled":false,
                                                            "y":4,
                                                            "width":160,
                                                            "height":15,
                                                            "mouseChildren":false,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label18",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 16776960;
                                                                  this.textAlign = "center";
                                                                  this.horizontalCenter = "0";
                                                               }
                                                            })]
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":HRule,
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "width":200,
                                                            "y":25,
                                                            "x":0
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"_DecoratePanel_Label19",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16776960;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":30,
                                                            "y":28
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"_DecoratePanel_Label20",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16776960;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":119,
                                                            "y":28
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"curLvlProp1",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":5,
                                                            "y":52
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"curLvlProp2",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":5,
                                                            "y":67
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"curLvlProp3",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":5,
                                                            "y":82
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"curLvlProp4",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":5,
                                                            "y":97
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"nexLvlProp1",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":105,
                                                            "y":52
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"nexLvlProp2",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":105,
                                                            "y":67
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"nexLvlProp3",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":105,
                                                            "y":82
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"nexLvlProp4",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":105,
                                                            "y":97
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"maxLvlInfo",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16776960;
                                                         this.fontSize = 15;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":121,
                                                            "y":72
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"needSilver",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.horizontalCenter = "0";
                                                         this.color = 65535;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {"y":119};
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"needBindSil",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.horizontalCenter = "0";
                                                         this.color = 65535;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {"y":134};
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"succRate",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.horizontalCenter = "0";
                                                         this.color = 65535;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {"y":149};
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":BasicDelayButton,
                                                      "id":"_DecoratePanel_BasicDelayButton1",
                                                      "events":{"click":"___DecoratePanel_BasicDelayButton1_click"},
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "height":24,
                                                            "styleName":"BtnStdGreen",
                                                            "x":6.5,
                                                            "y":177
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":BasicDelayButton,
                                                      "id":"_DecoratePanel_BasicDelayButton2",
                                                      "events":{"click":"___DecoratePanel_BasicDelayButton2_click"},
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "height":24,
                                                            "styleName":"BtnStdGreen",
                                                            "x":95.5,
                                                            "y":177
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":HRule,
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "width":200,
                                                            "y":204,
                                                            "x":0
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"hasSilver",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.horizontalCenter = "0";
                                                         this.color = 16776960;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {"y":210};
                                                      }
                                                   })]
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HButtonTab,
                                             "id":"pageTabRune",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":222.5,
                                                   "y":10,
                                                   "selectedIndex":0
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"runeSetDitu",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":217,
                                                   "y":30,
                                                   "width":238,
                                                   "height":300
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"guangquan",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":217,
                                                   "y":30,
                                                   "width":238,
                                                   "height":300
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":ViewStack,
                                             "id":"viewStackRune",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":217,
                                                   "y":30,
                                                   "width":238,
                                                   "height":300,
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":Canvas,
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "width":238,
                                                            "height":300,
                                                            "styleName":"CanvasBorder",
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "x":0,
                                                            "y":0,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot1",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":94,
                                                                     "y":10,
                                                                     "runeChaHolePos":1,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot3",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":169,
                                                                     "y":51,
                                                                     "runeChaHolePos":3,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot5",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":178,
                                                                     "y":131,
                                                                     "runeChaHolePos":5,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot7",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":169,
                                                                     "y":197,
                                                                     "runeChaHolePos":7,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot9",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":94,
                                                                     "y":240,
                                                                     "runeChaHolePos":9,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot11",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":23,
                                                                     "y":197,
                                                                     "runeChaHolePos":11,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot13",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":10,
                                                                     "y":131,
                                                                     "runeChaHolePos":13,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot15",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":23,
                                                                     "y":51,
                                                                     "runeChaHolePos":15,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label34",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.horizontalCenter = "0";
                                                                  this.color = 16776960;
                                                                  this.fontSize = 12;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"y":68};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":VBox,
                                                               "id":"chaRunePropBox",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.horizontalCenter = "0";
                                                                  this.verticalGap = 1;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"y":85};
                                                               }
                                                            })]
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Canvas,
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "width":238,
                                                            "height":300,
                                                            "styleName":"CanvasBorder",
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "x":0,
                                                            "y":0,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot2",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":94,
                                                                     "y":10,
                                                                     "runePetHolePos":2,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot4",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":169,
                                                                     "y":51,
                                                                     "runePetHolePos":4,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot6",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":178,
                                                                     "y":131,
                                                                     "runePetHolePos":6,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot8",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":169,
                                                                     "y":197,
                                                                     "runePetHolePos":8,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot10",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":94,
                                                                     "y":240,
                                                                     "runePetHolePos":10,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot12",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":23,
                                                                     "y":197,
                                                                     "runePetHolePos":12,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot14",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":10,
                                                                     "y":131,
                                                                     "runePetHolePos":14,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneSlot,
                                                               "id":"HoleSlot16",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":23,
                                                                     "y":51,
                                                                     "runePetHolePos":16,
                                                                     "width":50,
                                                                     "height":50,
                                                                     "styleName":"SoulSlotClose"
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label35",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.horizontalCenter = "0";
                                                                  this.color = 16776960;
                                                                  this.fontSize = 12;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"y":68};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":VBox,
                                                               "id":"petRunePropBox",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.horizontalCenter = "0";
                                                                  this.verticalGap = 1;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"y":85};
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
                                    "type":BasicGlowButton,
                                    "id":"showBag",
                                    "events":{"click":"__showBag_click"},
                                    "stylesFactory":function():void
                                    {
                                       this.verticalCenter = "0";
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":558,
                                          "height":200,
                                          "width":12,
                                          "styleName":"EquipBagRight"
                                       };
                                    }
                                 })]
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Canvas,
                           "stylesFactory":function():void
                           {
                              this.left = "0";
                              this.right = "0";
                              this.top = "0";
                              this.bottom = "0";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "verticalScrollPolicy":"off",
                                 "horizontalScrollPolicy":"off",
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":Image,
                                    "id":"ditu3"
                                 }),new UIComponentDescriptor({
                                    "type":HButtonTab,
                                    "id":"pageTabRuneAct",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":9,
                                          "y":5,
                                          "selectedIndex":0
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":ViewStack,
                                    "id":"viewStackRuneAct",
                                    "events":{"change":"__viewStackRuneAct_change"},
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":5,
                                          "y":23,
                                          "width":560,
                                          "height":330,
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Canvas,
                                             "stylesFactory":function():void
                                             {
                                                this.left = "0";
                                                this.right = "0";
                                                this.top = "0";
                                                this.bottom = "0";
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"CanvasBorder",
                                                   "verticalScrollPolicy":"off",
                                                   "horizontalScrollPolicy":"off",
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":Image,
                                                      "id":"runeUp",
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {"y":-20};
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":RuneSlot,
                                                      "id":"upLvlSlot",
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "width":63,
                                                            "height":63,
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "styleName":"SoulSlotOpen",
                                                            "x":74,
                                                            "y":76
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"_DecoratePanel_Label36",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16776960;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":61,
                                                            "y":143
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"hasRuneExp",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 16777215;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":50,
                                                            "y":171
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":Label,
                                                      "id":"upLvlExp",
                                                      "stylesFactory":function():void
                                                      {
                                                         this.color = 65535;
                                                         this.fontSize = 12;
                                                      },
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":49,
                                                            "y":190
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":BasicGlowButton,
                                                      "id":"_DecoratePanel_BasicGlowButton2",
                                                      "events":{"click":"___DecoratePanel_BasicGlowButton2_click"},
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "styleName":"BtnStdGreen",
                                                            "x":72,
                                                            "y":218
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":HButtonTab,
                                                      "id":"pageTabRuneUplvl",
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":207,
                                                            "y":6,
                                                            "selectedIndex":0
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":ViewStack,
                                                      "id":"_DecoratePanel_ViewStack5",
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":197,
                                                            "y":25,
                                                            "width":360,
                                                            "height":300,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":RuneBagUpLvl,
                                                               "id":"runeBagChaUp"
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneBagUpLvl,
                                                               "id":"runeBagPetUp"
                                                            })]
                                                         };
                                                      }
                                                   })]
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Canvas,
                                             "stylesFactory":function():void
                                             {
                                                this.left = "0";
                                                this.right = "0";
                                                this.top = "0";
                                                this.bottom = "0";
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"CanvasBorder",
                                                   "verticalScrollPolicy":"off",
                                                   "horizontalScrollPolicy":"off",
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":HButtonTab,
                                                      "id":"pageTabRuneResolve",
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":11,
                                                            "y":9,
                                                            "selectedIndex":0
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":ViewStack,
                                                      "id":"_DecoratePanel_ViewStack6",
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":10,
                                                            "y":28,
                                                            "width":550,
                                                            "height":295,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":RuneClickBag,
                                                               "id":"runeBagCha"
                                                            }),new UIComponentDescriptor({
                                                               "type":RuneClickBag,
                                                               "id":"runeBagPet"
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
                           "type":Canvas,
                           "stylesFactory":function():void
                           {
                              this.left = "0";
                              this.right = "0";
                              this.top = "0";
                              this.bottom = "0";
                           },
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "verticalScrollPolicy":"off",
                                 "horizontalScrollPolicy":"off",
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":Image,
                                    "id":"ditu4"
                                 }),new UIComponentDescriptor({
                                    "type":HButtonTab,
                                    "id":"pageTabMysTre",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":9,
                                          "y":5,
                                          "selectedIndex":0
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":ViewStack,
                                    "id":"_DecoratePanel_ViewStack7",
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":10,
                                          "y":28,
                                          "width":555,
                                          "height":325,
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Canvas,
                                             "stylesFactory":function():void
                                             {
                                                this.left = "0";
                                                this.right = "0";
                                                this.top = "0";
                                                this.bottom = "0";
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"CanvasBorder",
                                                   "verticalScrollPolicy":"off",
                                                   "horizontalScrollPolicy":"off",
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":Canvas,
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "styleName":"CanvasBorder",
                                                            "x":3,
                                                            "y":3,
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "width":160,
                                                            "height":315,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.horizontalCenter = "0";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"StandardTitle",
                                                                     "mouseEnabled":false,
                                                                     "y":10,
                                                                     "width":140,
                                                                     "height":19,
                                                                     "mouseChildren":false,
                                                                     "childDescriptors":[new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label39",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 14;
                                                                           this.color = 16776960;
                                                                           this.textAlign = "center";
                                                                           this.horizontalCenter = "0";
                                                                        }
                                                                     })]
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":HRule,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":140,
                                                                     "y":33,
                                                                     "x":10
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":VBox,
                                                               "id":"buttonContainer",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.verticalGap = 1;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":40,
                                                                     "x":3,
                                                                     "verticalScrollPolicy":"auto",
                                                                     "horizontalScrollPolicy":"off",
                                                                     "width":150,
                                                                     "height":250,
                                                                     "childDescriptors":[new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton0",
                                                                        "events":{"click":"__mysTreButton0_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasureSelected",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton1",
                                                                        "events":{"click":"__mysTreButton1_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton2",
                                                                        "events":{"click":"__mysTreButton2_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton3",
                                                                        "events":{"click":"__mysTreButton3_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton4",
                                                                        "events":{"click":"__mysTreButton4_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton5",
                                                                        "events":{"click":"__mysTreButton5_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton6",
                                                                        "events":{"click":"__mysTreButton6_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton7",
                                                                        "events":{"click":"__mysTreButton7_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton8",
                                                                        "events":{"click":"__mysTreButton8_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton9",
                                                                        "events":{"click":"__mysTreButton9_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton10",
                                                                        "events":{"click":"__mysTreButton10_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Button,
                                                                        "id":"mysTreButton11",
                                                                        "events":{"click":"__mysTreButton11_click"},
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"BtnMysTreasure",
                                                                              "width":145,
                                                                              "height":29
                                                                           };
                                                                        }
                                                                     })]
                                                                  };
                                                               }
                                                            })]
                                                         };
                                                      }
                                                   }),new UIComponentDescriptor({
                                                      "type":ViewStack,
                                                      "id":"mysDisplay",
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "x":168,
                                                            "y":4,
                                                            "width":380,
                                                            "height":315,
                                                            "selectedIndex":0,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.left = "0";
                                                                  this.right = "0";
                                                                  this.top = "0";
                                                                  this.bottom = "0";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"CanvasBorder",
                                                                     "verticalScrollPolicy":"off",
                                                                     "horizontalScrollPolicy":"off",
                                                                     "childDescriptors":[new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label40",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 14;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":7,
                                                                              "x":9
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":HRule,
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "width":350,
                                                                              "height":3,
                                                                              "y":33,
                                                                              "x":10
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label41",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":38,
                                                                              "x":9
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property0",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "96";
                                                                           this.top = "43";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":305,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label42",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":59,
                                                                              "x":10
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property1",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "96";
                                                                           this.top = "62";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label43",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":77,
                                                                              "x":10
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property2",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "96";
                                                                           this.top = "82";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label44",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":98,
                                                                              "x":10
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property3",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "96";
                                                                           this.top = "102";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label45",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":120,
                                                                              "x":10
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property4",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "96";
                                                                           this.top = "123";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label46",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":139,
                                                                              "x":10
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property5",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "96";
                                                                           this.top = "143";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label47",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":159,
                                                                              "x":10
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property6",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "96";
                                                                           this.top = "163";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label48",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":59,
                                                                              "x":194
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property7",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "280";
                                                                           this.top = "62";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label49",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":79,
                                                                              "x":194
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property8",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "280";
                                                                           this.top = "82";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property9",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "280";
                                                                           this.top = "102";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property10",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "280";
                                                                           this.top = "123";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Property,
                                                                        "id":"property11",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.left = "280";
                                                                           this.top = "143";
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "height":13,
                                                                              "width":90,
                                                                              "styleName":"ProgressExp",
                                                                              "color":0
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Canvas,
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "styleName":"CanvasBorder",
                                                                              "width":360,
                                                                              "height":120,
                                                                              "verticalScrollPolicy":"off",
                                                                              "horizontalScrollPolicy":"off",
                                                                              "x":11,
                                                                              "y":186,
                                                                              "childDescriptors":[new UIComponentDescriptor({
                                                                                 "type":Label,
                                                                                 "id":"_DecoratePanel_Label50",
                                                                                 "stylesFactory":function():void
                                                                                 {
                                                                                    this.fontSize = 12;
                                                                                    this.color = 16776960;
                                                                                 },
                                                                                 "propertiesFactory":function():Object
                                                                                 {
                                                                                    return {
                                                                                       "y":4,
                                                                                       "x":7
                                                                                    };
                                                                                 }
                                                                              }),new UIComponentDescriptor({
                                                                                 "type":VBox,
                                                                                 "id":"mysTreProp1",
                                                                                 "stylesFactory":function():void
                                                                                 {
                                                                                    this.verticalGap = 1;
                                                                                 },
                                                                                 "propertiesFactory":function():Object
                                                                                 {
                                                                                    return {
                                                                                       "x":30,
                                                                                       "y":25
                                                                                    };
                                                                                 }
                                                                              }),new UIComponentDescriptor({
                                                                                 "type":VBox,
                                                                                 "id":"mysTreProp2",
                                                                                 "stylesFactory":function():void
                                                                                 {
                                                                                    this.verticalGap = 1;
                                                                                 },
                                                                                 "propertiesFactory":function():Object
                                                                                 {
                                                                                    return {
                                                                                       "x":132,
                                                                                       "y":25
                                                                                    };
                                                                                 }
                                                                              }),new UIComponentDescriptor({
                                                                                 "type":VBox,
                                                                                 "id":"mysTreProp3",
                                                                                 "stylesFactory":function():void
                                                                                 {
                                                                                    this.verticalGap = 1;
                                                                                 },
                                                                                 "propertiesFactory":function():Object
                                                                                 {
                                                                                    return {
                                                                                       "x":235,
                                                                                       "y":25
                                                                                    };
                                                                                 }
                                                                              })]
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label51",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":98,
                                                                              "x":194
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label52",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":120,
                                                                              "x":194
                                                                           };
                                                                        }
                                                                     }),new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label53",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                        },
                                                                        "propertiesFactory":function():Object
                                                                        {
                                                                           return {
                                                                              "y":139,
                                                                              "x":194
                                                                           };
                                                                        }
                                                                     })]
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow1",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":1};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow2",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":2};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow3",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":3};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow4",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":4};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow5",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":5};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow6",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":6};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow7",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":7};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow8",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":8};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow9",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":9};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow10",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":10};
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreShow,
                                                               "id":"mysTreShow11",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {"kind":11};
                                                               }
                                                            })]
                                                         };
                                                      }
                                                   })]
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Canvas,
                                             "stylesFactory":function():void
                                             {
                                                this.left = "0";
                                                this.right = "0";
                                                this.top = "0";
                                                this.bottom = "0";
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"CanvasBorder",
                                                   "verticalScrollPolicy":"off",
                                                   "horizontalScrollPolicy":"off",
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":Canvas,
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "styleName":"CanvasBorder",
                                                            "width":125,
                                                            "height":310,
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "y":9,
                                                            "x":5,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.horizontalCenter = "0";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"StandardTitle",
                                                                     "mouseEnabled":false,
                                                                     "y":10,
                                                                     "width":140,
                                                                     "height":19,
                                                                     "mouseChildren":false,
                                                                     "childDescriptors":[new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label54",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                           this.textAlign = "center";
                                                                           this.horizontalCenter = "0";
                                                                        }
                                                                     })]
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":HRule,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":125,
                                                                     "y":32,
                                                                     "x":0
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BackgroundLabel,
                                                               "id":"makeLabel1",
                                                               "events":{"click":"__makeLabel1_click"},
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16777215;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":40,
                                                                     "labelWidth":115
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BackgroundLabel,
                                                               "id":"makeLabel2",
                                                               "events":{"click":"__makeLabel2_click"},
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16777215;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":65,
                                                                     "labelWidth":115
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BackgroundLabel,
                                                               "id":"makeLabel3",
                                                               "events":{"click":"__makeLabel3_click"},
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16777215;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":90,
                                                                     "labelWidth":115
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BackgroundLabel,
                                                               "id":"makeLabel4",
                                                               "events":{"click":"__makeLabel4_click"},
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16777215;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":115,
                                                                     "labelWidth":115
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BackgroundLabel,
                                                               "id":"makeLabel5",
                                                               "events":{"click":"__makeLabel5_click"},
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16777215;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":140,
                                                                     "labelWidth":115
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BackgroundLabel,
                                                               "id":"makeLabel6",
                                                               "events":{"click":"__makeLabel6_click"},
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16777215;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":165,
                                                                     "labelWidth":115
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label55",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16777215;
                                                                  this.fontSize = 12;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":24,
                                                                     "y":253
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"skillPt",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 65535;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":53,
                                                                     "y":272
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
                                                            "width":150,
                                                            "height":310,
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "y":9,
                                                            "x":137,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.horizontalCenter = "0";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"StandardTitle",
                                                                     "mouseEnabled":false,
                                                                     "y":10,
                                                                     "width":140,
                                                                     "height":19,
                                                                     "mouseChildren":false,
                                                                     "childDescriptors":[new UIComponentDescriptor({
                                                                        "type":Label,
                                                                        "id":"_DecoratePanel_Label57",
                                                                        "stylesFactory":function():void
                                                                        {
                                                                           this.fontSize = 12;
                                                                           this.color = 16776960;
                                                                           this.textAlign = "center";
                                                                           this.horizontalCenter = "0";
                                                                        }
                                                                     })]
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":HRule,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":150,
                                                                     "y":32,
                                                                     "x":0,
                                                                     "height":1
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":VBox,
                                                               "id":"makeListContainer",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.verticalGap = 1;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "verticalScrollPolicy":"auto",
                                                                     "horizontalScrollPolicy":"off",
                                                                     "width":135,
                                                                     "height":230,
                                                                     "x":8,
                                                                     "y":42
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":HRule,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":150,
                                                                     "y":283,
                                                                     "x":0,
                                                                     "height":1
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":CheckBox,
                                                               "id":"listShowCbx",
                                                               "events":{"click":"__listShowCbx_click"},
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":19,
                                                                     "y":286.5,
                                                                     "selected":false
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label58",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16777215;
                                                                  this.fontSize = 12;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":32.5,
                                                                     "y":284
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
                                                            "width":250,
                                                            "height":310,
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "y":9,
                                                            "x":294,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label59",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16776960;
                                                                  this.fontSize = 12;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":10,
                                                                     "x":10
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":HRule,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":100,
                                                                     "y":31,
                                                                     "x":10,
                                                                     "height":1
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"needMatSlot1",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":38,
                                                                     "x":10
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"needMatSlot2",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":38,
                                                                     "x":48
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"needMatSlot3",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":38,
                                                                     "x":86
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"needMatSlot4",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":38,
                                                                     "x":124
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"needMatSlot5",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":38,
                                                                     "x":162
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"needMatSlot6",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":38,
                                                                     "x":200
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label60",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16776960;
                                                                  this.fontSize = 12;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":85,
                                                                     "x":10
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":HRule,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":100,
                                                                     "y":106,
                                                                     "x":10,
                                                                     "height":1
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"putMatSlot1",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":113,
                                                                     "x":10
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"putMatSlot2",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":113,
                                                                     "x":48
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"putMatSlot3",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":113,
                                                                     "x":86
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"putMatSlot4",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":113,
                                                                     "x":124
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"putMatSlot5",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":113,
                                                                     "x":162
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Slot,
                                                               "id":"putMatSlot6",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "acceptable":false,
                                                                     "movable":false,
                                                                     "styleName":"TransparentSlot",
                                                                     "width":34,
                                                                     "height":34,
                                                                     "y":113,
                                                                     "x":200
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BasicGlowButton,
                                                               "id":"_DecoratePanel_BasicGlowButton3",
                                                               "events":{"click":"___DecoratePanel_BasicGlowButton3_click"},
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"BtnStdGreen",
                                                                     "x":84,
                                                                     "y":155
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label61",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16776960;
                                                                  this.fontSize = 12;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":194,
                                                                     "x":10
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"makeOutputLabel",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 16777215;
                                                                  this.fontSize = 12;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":10,
                                                                     "y":222
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label63",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 65535;
                                                                  this.fontSize = 12;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":245,
                                                                     "x":48
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"limitMakeTimesLabel",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.color = 65535;
                                                                  this.fontSize = 12;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "y":245,
                                                                     "x":153
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":HRule,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":100,
                                                                     "y":215,
                                                                     "x":10,
                                                                     "height":1
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BasicDelayButton,
                                                               "events":{"click":"___DecoratePanel_BasicDelayButton3_click"},
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"BtnAdd",
                                                                     "x":169,
                                                                     "y":248,
                                                                     "width":15,
                                                                     "height":15
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BasicDelayButton,
                                                               "id":"_DecoratePanel_BasicDelayButton4",
                                                               "events":{"click":"___DecoratePanel_BasicDelayButton4_click"},
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"BtnStdGreen",
                                                                     "x":38,
                                                                     "y":277
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BasicDelayButton,
                                                               "id":"_DecoratePanel_BasicDelayButton5",
                                                               "events":{"click":"___DecoratePanel_BasicDelayButton5_click"},
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"BtnStdGreen",
                                                                     "x":151,
                                                                     "y":277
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
                                             "stylesFactory":function():void
                                             {
                                                this.left = "0";
                                                this.right = "0";
                                                this.top = "0";
                                                this.bottom = "0";
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"CanvasBorder",
                                                   "verticalScrollPolicy":"off",
                                                   "horizontalScrollPolicy":"off",
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":Canvas,
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "styleName":"CanvasBorder",
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "width":265,
                                                            "height":310,
                                                            "y":6,
                                                            "x":5,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label65",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 14;
                                                                  this.color = 16776960;
                                                                  this.textAlign = "center";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":105.5,
                                                                     "y":13
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.horizontalCenter = "0";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"StandardTitle",
                                                                     "mouseEnabled":false,
                                                                     "y":15,
                                                                     "width":128,
                                                                     "mouseChildren":false,
                                                                     "height":16
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":HRule,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":220,
                                                                     "y":34,
                                                                     "x":22.5,
                                                                     "height":2
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label66",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 16777215;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":43.5,
                                                                     "y":39
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label67",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 65535;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":154,
                                                                     "y":39
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":MysTreBag,
                                                               "id":"mysTreBag",
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":21,
                                                                     "y":59,
                                                                     "clickCall":updateResolveSil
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
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "width":270,
                                                            "height":310,
                                                            "x":278,
                                                            "y":5,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label68",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 14;
                                                                  this.color = 16776960;
                                                                  this.textAlign = "center";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":105.5,
                                                                     "y":13
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Canvas,
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.horizontalCenter = "0";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"StandardTitle",
                                                                     "mouseEnabled":false,
                                                                     "y":15,
                                                                     "width":128,
                                                                     "mouseChildren":false,
                                                                     "height":16
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":HRule,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":220,
                                                                     "y":34,
                                                                     "x":22.5,
                                                                     "height":2
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label69",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 16777215;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":43.5,
                                                                     "y":39
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label70",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 16776960;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":22.5,
                                                                     "y":67
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label71",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 65280;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":43.5,
                                                                     "y":98
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"mysSilNum",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 65535;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":116.5,
                                                                     "y":98
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label73",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 16777215;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":43.5,
                                                                     "y":118
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label74",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 16777215;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":43.5,
                                                                     "y":138
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BasicDelayButton,
                                                               "id":"_DecoratePanel_BasicDelayButton6",
                                                               "events":{"click":"___DecoratePanel_BasicDelayButton6_click"},
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.horizontalCenter = "0";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"BtnStdGreen",
                                                                     "y":166,
                                                                     "width":60
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":HRule,
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":220,
                                                                     "y":198,
                                                                     "x":22.5,
                                                                     "height":1
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"_DecoratePanel_Label75",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 16776960;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":43.5,
                                                                     "y":207
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":Label,
                                                               "id":"hasMysSilNum",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.fontSize = 12;
                                                                  this.color = 65535;
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "x":143.5,
                                                                     "y":207
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BasicGlowButton,
                                                               "id":"_DecoratePanel_BasicGlowButton4",
                                                               "events":{"click":"___DecoratePanel_BasicGlowButton4_click"},
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"BtnStdGreen",
                                                                     "x":43.5,
                                                                     "y":257
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BasicGlowButton,
                                                               "id":"_DecoratePanel_BasicGlowButton5",
                                                               "events":{"click":"___DecoratePanel_BasicGlowButton5_click"},
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"BtnStdGreen",
                                                                     "x":114.5,
                                                                     "y":257
                                                                  };
                                                               }
                                                            }),new UIComponentDescriptor({
                                                               "type":BasicGlowButton,
                                                               "id":"_DecoratePanel_BasicGlowButton6",
                                                               "events":{"click":"___DecoratePanel_BasicGlowButton6_click"},
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "styleName":"BtnStdGreen",
                                                                     "x":184.5,
                                                                     "y":257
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
                                             "stylesFactory":function():void
                                             {
                                                this.left = "0";
                                                this.right = "0";
                                                this.top = "0";
                                                this.bottom = "0";
                                             },
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"CanvasBorder",
                                                   "verticalScrollPolicy":"off",
                                                   "horizontalScrollPolicy":"off",
                                                   "childDescriptors":[new UIComponentDescriptor({
                                                      "type":Canvas,
                                                      "propertiesFactory":function():Object
                                                      {
                                                         return {
                                                            "styleName":"CanvasBorder",
                                                            "width":320,
                                                            "height":310,
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "y":8,
                                                            "x":5,
                                                            "clipContent":false,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":Tree,
                                                               "id":"illustrateTree",
                                                               "stylesFactory":function():void
                                                               {
                                                                  this.backgroundAlpha = 0;
                                                                  this.horizontalCenter = "0";
                                                                  this.borderStyle = "none";
                                                               },
                                                               "propertiesFactory":function():Object
                                                               {
                                                                  return {
                                                                     "width":299,
                                                                     "height":288,
                                                                     "y":10,
                                                                     "styleName":"TreeGeneral",
                                                                     "itemRenderer":_DecoratePanel_ClassFactory1_c()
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
                                                            "width":215,
                                                            "height":310,
                                                            "x":331,
                                                            "verticalScrollPolicy":"off",
                                                            "horizontalScrollPolicy":"off",
                                                            "y":8,
                                                            "clipContent":false,
                                                            "childDescriptors":[new UIComponentDescriptor({
                                                               "type":RuneChipBag,
                                                               "id":"runeChipBag"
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
      });
      
      public var _DecoratePanel_Label47:Label;
      
      private var _866543404mysTreShow1:MysTreShow;
      
      public function DecoratePanel()
      {
         super();
         mx_internal::_document = this;
         this.width = 600;
         this.height = 440;
         this.styleName = "StandardContent";
         this.addEventListener("creationComplete",___DecoratePanel_DragableCanvas1_creationComplete);
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         DecoratePanel._watcherSetupUtil = param1;
      }
      
      [Bindable(event="propertyChange")]
      public function get lightCb() : CheckBox
      {
         return this._170545173lightCb;
      }
      
      [Bindable(event="propertyChange")]
      public function get resolveMysSil() : Number
      {
         return this._439996389resolveMysSil;
      }
      
      private function turnHandler(param1:Boolean) : void
      {
         if(!_showView || !_showView.gameObject)
         {
            return;
         }
         var _loc2_:* = _showView.gameObject;
         if(param1)
         {
            ++_loc2_.dir;
         }
         else
         {
            --_loc2_.dir;
         }
         _loc2_.dir = (_loc2_.dir + 8) % 8;
         _loc2_.posDir = _loc2_.dir;
         _showView && _showView.faceTo(_loc2_.dir);
      }
      
      public function __footCb_click(param1:MouseEvent) : void
      {
         hideDecoShow(3);
      }
      
      public function set mysTreBag(param1:MysTreBag) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1815441400mysTreBag;
         if(_loc2_ !== param1)
         {
            this._1815441400mysTreBag = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreBag",_loc2_,param1));
         }
      }
      
      public function __showBag_click(param1:MouseEvent) : void
      {
         changeBagVis();
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreBag() : MysTreBag
      {
         return this._1815441400mysTreBag;
      }
      
      public function set resolveMysSil(param1:Number) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._439996389resolveMysSil;
         if(_loc2_ !== param1)
         {
            this._439996389resolveMysSil = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"resolveMysSil",_loc2_,param1));
         }
      }
      
      public function set lightCb(param1:CheckBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._170545173lightCb;
         if(_loc2_ !== param1)
         {
            this._170545173lightCb = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"lightCb",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get lightSlot() : Slot
      {
         return this._685643828lightSlot;
      }
      
      public function updatePageFour() : void
      {
         ditu4.source = ditu3.source = ResManager.getIconUrl(4130220000562);
         _core.remote.call("onGetMysBookData",new Responder(updateMysTreBook));
         _core.remote.call("onGetMysMakeData",new Responder(updateMysMakeCan));
         _core.remote.call("onGetMakeLimitTimes",new Responder(updateLimitMakeTimes));
         _core.remote.call("onGetMysBagData",new Responder(updateMysBagPanel));
         _core.remote.call("onGetChipBagData",new Responder(updateMysChipBagPanel));
      }
      
      public function updatePageOne() : void
      {
         var _loc1_:Object = null;
         var _loc2_:Object = null;
         var _loc3_:Object = null;
         var _loc4_:int = 0;
         var _loc6_:Object = null;
         var _loc7_:int = 0;
         var _loc8_:int = 0;
         ditu1.source = ResManager.getIconUrl(4130220000561);
         name1.source = ResManager.getIconUrl(4130220000557);
         name2.source = ResManager.getIconUrl(4130220000558);
         name3.source = ResManager.getIconUrl(4130220000559);
         name4.source = ResManager.getIconUrl(4130220000560);
         _loc1_ = _core.player.decoInfo;
         for(_loc2_ in _loc1_)
         {
            updateDecoShow(Number(_loc1_[_loc2_]["did"]));
         }
         _loc1_ = _core.player.decoInfo;
         for(_loc3_ in _loc1_)
         {
            switch(Number(_loc1_[_loc3_]["position"]))
            {
               case 1:
                  headSlot.clean();
                  headSlot.slotData = _loc1_[_loc3_];
                  headSlot.type = GamePredef.TBL_DECO_SHOW;
                  headSlot.giid = _loc1_[_loc3_].did;
                  headCb.selected = Number(_loc1_[_loc3_]["isShow"]) ? true : false;
                  break;
               case 2:
                  lightSlot.clean();
                  lightSlot.slotData = _loc1_[_loc3_];
                  lightSlot.type = GamePredef.TBL_DECO_SHOW;
                  lightSlot.giid = _loc1_[_loc3_].did;
                  lightCb.selected = Number(_loc1_[_loc3_]["isShow"]) ? true : false;
                  break;
               case 3:
                  footSlot.clean();
                  footSlot.slotData = _loc1_[_loc3_];
                  footSlot.type = GamePredef.TBL_DECO_SHOW;
                  footSlot.giid = _loc1_[_loc3_].did;
                  footCb.selected = Number(_loc1_[_loc3_]["isShow"]) ? true : false;
                  break;
               case 4:
                  bottomSlot.clean();
                  bottomSlot.slotData = _loc1_[_loc3_];
                  bottomSlot.type = GamePredef.TBL_DECO_SHOW;
                  bottomSlot.giid = _loc1_[_loc3_].did;
                  bottomCb.selected = Number(_loc1_[_loc3_]["isShow"]) ? true : false;
            }
         }
         _loc4_ = 1;
         while(_loc4_ <= 4)
         {
            _loc6_ = _core.player.decoInfo[_loc4_];
            _loc7_ = int(_loc6_["hid"]);
            _loc8_ = int(GameData.d[GamePredef.TBL_DECO_HOLE][_loc7_]["level"]);
            if(_loc8_ < 30)
            {
               (this["headSel" + _loc4_] as ComboBox).dataProvider = new ArrayCollection([{"label":"Lv1"}]);
            }
            else if(_loc8_ >= 30 && _loc8_ < 50)
            {
               (this["headSel" + _loc4_] as ComboBox).dataProvider = new ArrayCollection([{"label":"Lv1"},{"label":"Lv2"}]);
            }
            else if(_loc8_ >= 50)
            {
               (this["headSel" + _loc4_] as ComboBox).dataProvider = new ArrayCollection([{"label":"Lv1"},{"label":"Lv2"},{"label":"Lv3"}]);
            }
            _loc4_++;
         }
         headSel1.selectedIndex = Number(_loc1_[1]["showLvl"]) - 1;
         headSel2.selectedIndex = Number(_loc1_[2]["showLvl"]) - 1;
         headSel3.selectedIndex = Number(_loc1_[3]["showLvl"]) - 1;
         headSel4.selectedIndex = Number(_loc1_[4]["showLvl"]) - 1;
         if(!suitRefreshFlag)
         {
            _core.remote.call("getDecoSuitProp",new Responder(onUpdateSuitProp),2,1,1);
         }
         var _loc5_:int = 0;
         while(_loc5_ < 5)
         {
            (this["decoDis" + _loc5_] as DecorateDisplay).updateView();
            _loc5_++;
         }
      }
      
      public function set showProp1(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1917234127showProp1;
         if(_loc2_ !== param1)
         {
            this._1917234127showProp1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"showProp1",_loc2_,param1));
         }
      }
      
      public function set showProp2(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1917234126showProp2;
         if(_loc2_ !== param1)
         {
            this._1917234126showProp2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"showProp2",_loc2_,param1));
         }
      }
      
      public function set petRunePropBox(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1072419793petRunePropBox;
         if(_loc2_ !== param1)
         {
            this._1072419793petRunePropBox = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"petRunePropBox",_loc2_,param1));
         }
      }
      
      public function set showProp3(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1917234125showProp3;
         if(_loc2_ !== param1)
         {
            this._1917234125showProp3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"showProp3",_loc2_,param1));
         }
      }
      
      public function set lightSlot(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._685643828lightSlot;
         if(_loc2_ !== param1)
         {
            this._685643828lightSlot = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"lightSlot",_loc2_,param1));
         }
      }
      
      public function __viewStack_change(param1:IndexChangedEvent) : void
      {
         indexChange();
      }
      
      public function set showProp4(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1917234124showProp4;
         if(_loc2_ !== param1)
         {
            this._1917234124showProp4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"showProp4",_loc2_,param1));
         }
      }
      
      public function set skillPt(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2147320885skillPt;
         if(_loc2_ !== param1)
         {
            this._2147320885skillPt = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"skillPt",_loc2_,param1));
         }
      }
      
      public function ___DecoratePanel_BasicDelayButton3_click(param1:MouseEvent) : void
      {
         addLimitMakeTimes();
      }
      
      [Bindable(event="propertyChange")]
      public function get limitMakeTimesLabel() : Label
      {
         return this._395995255limitMakeTimesLabel;
      }
      
      public function __mysTreButton10_click(param1:MouseEvent) : void
      {
         btnClickHandler(10);
      }
      
      [Bindable(event="propertyChange")]
      public function get curLvlProp4() : Label
      {
         return this._912007311curLvlProp4;
      }
      
      [Bindable(event="propertyChange")]
      public function get curLvlProp1() : Label
      {
         return this._912007308curLvlProp1;
      }
      
      [Bindable(event="propertyChange")]
      public function get curLvlProp3() : Label
      {
         return this._912007310curLvlProp3;
      }
      
      private function viewStackComp() : void
      {
         viewStack.parent.setChildIndex(viewStack,0);
      }
      
      [Bindable(event="propertyChange")]
      public function get curLvlProp2() : Label
      {
         return this._912007309curLvlProp2;
      }
      
      [Bindable(event="propertyChange")]
      public function get pageTabRuneUplvl() : HButtonTab
      {
         return this._1896896345pageTabRuneUplvl;
      }
      
      public function __mysTreButton1_click(param1:MouseEvent) : void
      {
         btnClickHandler(1);
      }
      
      [Bindable(event="propertyChange")]
      public function get runeSetDitu() : Image
      {
         return this._2116585646runeSetDitu;
      }
      
      [Bindable(event="propertyChange")]
      public function get viewStackRune() : ViewStack
      {
         return this._1125079229viewStackRune;
      }
      
      public function __bottomCb_click(param1:MouseEvent) : void
      {
         hideDecoShow(4);
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow2() : MysTreShow
      {
         return this._866543403mysTreShow2;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow3() : MysTreShow
      {
         return this._866543402mysTreShow3;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow4() : MysTreShow
      {
         return this._866543401mysTreShow4;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow5() : MysTreShow
      {
         return this._866543400mysTreShow5;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow6() : MysTreShow
      {
         return this._866543399mysTreShow6;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow7() : MysTreShow
      {
         return this._866543398mysTreShow7;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow8() : MysTreShow
      {
         return this._866543397mysTreShow8;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow9() : MysTreShow
      {
         return this._866543396mysTreShow9;
      }
      
      public function set limitMakeTimesLabel(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._395995255limitMakeTimesLabel;
         if(_loc2_ !== param1)
         {
            this._395995255limitMakeTimesLabel = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"limitMakeTimesLabel",_loc2_,param1));
         }
      }
      
      public function set hunqi1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1206094728hunqi1;
         if(_loc2_ !== param1)
         {
            this._1206094728hunqi1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"hunqi1",_loc2_,param1));
         }
      }
      
      public function set hunqi2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1206094727hunqi2;
         if(_loc2_ !== param1)
         {
            this._1206094727hunqi2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"hunqi2",_loc2_,param1));
         }
      }
      
      public function updateResolveSil() : void
      {
         var _loc1_:* = undefined;
         var _loc2_:Object = null;
         var _loc3_:int = 0;
         var _loc4_:int = 0;
         var _loc5_:Object = null;
         var _loc6_:int = 0;
         mysItemDic = mysTreBag.itemDic;
         resolveMysSil = 0;
         if(!ToolKit.isEmptyObject(mysItemDic))
         {
            for(_loc1_ in mysItemDic)
            {
               _loc2_ = mysItemDic[_loc1_];
               _loc3_ = int(_loc2_["mid"]);
               _loc4_ = int(_loc2_["num"]);
               _loc5_ = GameData.d[GamePredef.TBL_MYSTRE][_loc3_];
               _loc6_ = int(_loc5_["mysSil"]);
               resolveMysSil += _loc6_ * _loc4_;
            }
         }
         else
         {
            resolveMysSil = 0;
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot2() : RuneSlot
      {
         return this._1071609612HoleSlot2;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot3() : RuneSlot
      {
         return this._1071609611HoleSlot3;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot4() : RuneSlot
      {
         return this._1071609610HoleSlot4;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot5() : RuneSlot
      {
         return this._1071609609HoleSlot5;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot6() : RuneSlot
      {
         return this._1071609608HoleSlot6;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot7() : RuneSlot
      {
         return this._1071609607HoleSlot7;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot8() : RuneSlot
      {
         return this._1071609606HoleSlot8;
      }
      
      public function set hunqi4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1206094725hunqi4;
         if(_loc2_ !== param1)
         {
            this._1206094725hunqi4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"hunqi4",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow1() : MysTreShow
      {
         return this._866543404mysTreShow1;
      }
      
      public function set decoTitleLb(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._11953281decoTitleLb;
         if(_loc2_ !== param1)
         {
            this._11953281decoTitleLb = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoTitleLb",_loc2_,param1));
         }
      }
      
      public function set hunqi3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1206094726hunqi3;
         if(_loc2_ !== param1)
         {
            this._1206094726hunqi3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"hunqi3",_loc2_,param1));
         }
      }
      
      public function set hasMysSilNum(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1356668029hasMysSilNum;
         if(_loc2_ !== param1)
         {
            this._1356668029hasMysSilNum = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"hasMysSilNum",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot9() : RuneSlot
      {
         return this._1071609605HoleSlot9;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot1() : RuneSlot
      {
         return this._1071609613HoleSlot1;
      }
      
      [Bindable(event="propertyChange")]
      public function get illustrateTree() : Tree
      {
         return this._1813919509illustrateTree;
      }
      
      public function __mysTreButton6_click(param1:MouseEvent) : void
      {
         btnClickHandler(6);
      }
      
      public function set hasRuneExp(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._712098679hasRuneExp;
         if(_loc2_ !== param1)
         {
            this._712098679hasRuneExp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"hasRuneExp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get eTitle() : BasicTitleCanvas
      {
         return this._1322604301eTitle;
      }
      
      [Bindable(event="propertyChange")]
      public function get headSel1() : ComboBox
      {
         return this._1115807465headSel1;
      }
      
      [Bindable(event="propertyChange")]
      public function get headSel3() : ComboBox
      {
         return this._1115807463headSel3;
      }
      
      public function putMaterialIn() : void
      {
         var _loc3_:Slot = null;
         var _loc4_:Object = null;
         var _loc5_:Slot = null;
         var _loc6_:Object = null;
         var _loc7_:Number = NaN;
         var _loc8_:Object = null;
         if(!_dm.sInited)
         {
            return;
         }
         var _loc1_:Object = _dm.sList;
         var _loc2_:int = 1;
         while(_loc2_ <= 6)
         {
            _loc3_ = this["needMatSlot" + _loc2_] as Slot;
            _loc4_ = GameData.d[GamePredef.TBL_MYSTRE_RECIPE][_selectRecipe];
            _loc5_ = this["putMatSlot" + _loc2_] as Slot;
            _loc5_.clean();
            for each(_loc6_ in _loc1_)
            {
               if(Boolean(_loc6_) && Boolean(ToolKit.isBigThan(_loc6_.sid,GamePredef.SLOT_SID_BAG[0])) && ToolKit.isSmallOrEqual(_loc6_.sid,GamePredef.SLOT_SID_BAG[7]))
               {
                  if(ToolKit.isEqual(_loc6_.type,GamePredef.TBL_ITEM_INSTANCE))
                  {
                     _loc7_ = Number(_loc6_.itemId);
                     _loc8_ = GameData.d[GamePredef.TBL_ITEM_INSTANCE][_loc7_];
                     if(_loc8_["tid"] == _loc3_.giid && _loc8_["color"] == _loc3_.quality && ToolKit.isBigOrEqual(_loc6_.stackNum,_loc3_.stackNum))
                     {
                        _loc5_.slotData = _loc6_;
                        _loc5_.type = GamePredef.TBL_ITEM_TEMPLATE;
                        _loc5_.quality = _loc3_.quality;
                        _loc5_.giid = _loc3_.giid;
                        _loc5_.stackNum = _loc3_.stackNum;
                     }
                  }
               }
            }
            _loc2_++;
         }
      }
      
      public function set curLvlProp1(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._912007308curLvlProp1;
         if(_loc2_ !== param1)
         {
            this._912007308curLvlProp1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"curLvlProp1",_loc2_,param1));
         }
      }
      
      public function set curLvlProp3(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._912007310curLvlProp3;
         if(_loc2_ !== param1)
         {
            this._912007310curLvlProp3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"curLvlProp3",_loc2_,param1));
         }
      }
      
      public function set chaRunePropBox(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2127905646chaRunePropBox;
         if(_loc2_ !== param1)
         {
            this._2127905646chaRunePropBox = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"chaRunePropBox",_loc2_,param1));
         }
      }
      
      private function btnClickHandler(param1:int) : void
      {
         (mysDisplay as ViewStack).selectedIndex = param1;
         var _loc2_:int = 0;
         while(_loc2_ <= MAX_MYS_KIND)
         {
            if(_loc2_ == param1)
            {
               this["mysTreButton" + _loc2_].styleName = "BtnMysTreasureSelected";
            }
            else if(this["mysTreButton" + _loc2_].styleName == "BtnMysTreasureSelected")
            {
               this["mysTreButton" + _loc2_].styleName = "BtnMysTreasure";
            }
            _loc2_++;
         }
      }
      
      public function set curLvlProp2(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._912007309curLvlProp2;
         if(_loc2_ !== param1)
         {
            this._912007309curLvlProp2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"curLvlProp2",_loc2_,param1));
         }
      }
      
      public function set curLvlProp4(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._912007311curLvlProp4;
         if(_loc2_ !== param1)
         {
            this._912007311curLvlProp4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"curLvlProp4",_loc2_,param1));
         }
      }
      
      public function ___DecoratePanel_Button1_click(param1:MouseEvent) : void
      {
         turnHandler(false);
      }
      
      private function updateDecoShow(param1:Number) : void
      {
         var _loc3_:Object = null;
         var _loc7_:Object = null;
         var _loc8_:int = 0;
         if(!_showView)
         {
            _showView = new CreatureShowView();
            _showView.y = -80;
            _showView.decoFlag = true;
            _loc7_ = ObjectUtil.copy(_core.player);
            _loc7_.wp = -1;
            _loc7_.name = "";
            _loc7_.wingResCode = -1;
            _loc7_.doubleFly = false;
            _loc7_.dir = 0;
            _loc7_.posDir = 0;
            _loc7_.flyingState = GamePredef.FLYING_STATE_ON_GROUND;
            _loc7_.mountState = GamePredef.MOUNT_STATE_OFF;
            _showView.gameObject = _loc7_;
            viewHolder.addChild(_showView);
         }
         if(param1 == 0)
         {
            return;
         }
         var _loc2_:* = GameData.d[GamePredef.TBL_DECO_SHOW][param1];
         _loc3_ = _core.player.decoInfo;
         switch(Number(_loc2_["position"]))
         {
            case 1:
               _loc8_ = int(_loc3_[1]["showLvl"]);
               _showView.setDecoHeadRes(_loc2_["resCode" + (2 * _loc8_ - 1)]);
               break;
            case 2:
               _loc8_ = int(_loc3_[2]["showLvl"]);
               _showView.setDecoLightRes(_loc2_["resCode" + (2 * _loc8_ - 1)]);
               _showView.setDecoLightMaskRes(_loc2_["resCode" + 2 * _loc8_]);
               break;
            case 4:
               _loc8_ = int(_loc3_[4]["showLvl"]);
               _showView.setDecoBottomRes(_loc2_["resCode" + (2 * _loc8_ - 1)]);
         }
         var _loc4_:int = int(_loc2_["suitId"]);
         var _loc5_:int = int(_loc2_["linkSuitId"]);
         var _loc6_:int = int(_loc2_["linkId"]);
         _core.remote.call("getDecoSuitProp",new Responder(onUpdateSuitProp),_loc4_,_loc5_,_loc6_);
      }
      
      public function __makeLabel4_click(param1:MouseEvent) : void
      {
         mysTreMakeClickHandler(4);
      }
      
      public function onRuneBagUpdate(param1:Object = null) : void
      {
         var _loc4_:Object = null;
         ditu3.source = ResManager.getIconUrl(4130220000562);
         runeUp.source = ResManager.getIconUrl(4130220000565);
         if(!param1)
         {
            return;
         }
         if(runeBag)
         {
            (runeBag as RuneBagComb).update();
         }
         (runeBagCha as RuneClickBag).update();
         (runeBagPet as RuneClickBag).update();
         (runeBagChaUp as RuneBagUpLvl).update();
         (runeBagPetUp as RuneBagUpLvl).update();
         upLvlSlot.clean();
         var _loc2_:Number = Number(param1["upLvlHole"]);
         if(_loc2_)
         {
            _loc4_ = GameData.d[GamePredef.TBL_DECO_RUNE][_loc2_];
            upLvlSlot.slotData = _loc4_;
            upLvlSlot.type = GamePredef.TBL_DECO_RUNE;
            upLvlSlot.giid = _loc2_;
         }
         var _loc3_:Number = _loc2_ ? Number(_loc4_["upExp"]) : 0;
         upLvlExp.text = Language.DECORATE_PANEL[45].toString().replace("{num}",_loc3_);
      }
      
      public function getNewDelay() : Number
      {
         var _loc4_:* = undefined;
         var _loc5_:Number = NaN;
         var _loc1_:Number = Number.MAX_VALUE;
         var _loc2_:Number = new Date().getTime();
         var _loc3_:Number = _loc2_ + _core.timeLag;
         if(_dueObj)
         {
            for(_loc4_ in _dueObj)
            {
               _loc5_ = Number(_dueObj[_loc4_]);
               if(_loc5_ > _loc3_)
               {
                  if(_loc5_ < _loc1_)
                  {
                     _loc1_ = _loc5_;
                  }
               }
            }
         }
         if(_loc1_ - _loc3_ > 60 * 60 * 1000)
         {
            return 60 * 60 * 1000;
         }
         return _loc1_ - _loc3_;
      }
      
      [Bindable(event="propertyChange")]
      public function get headSel2() : ComboBox
      {
         return this._1115807464headSel2;
      }
      
      [Bindable(event="propertyChange")]
      public function get listShowCbx() : CheckBox
      {
         return this._1915647682listShowCbx;
      }
      
      public function ___DecoratePanel_Canvas5_click(param1:MouseEvent) : void
      {
         setSelectedPosition(1);
      }
      
      public function ___DecoratePanel_BasicGlowButton6_click(param1:MouseEvent) : void
      {
         changToOtherTab(2);
      }
      
      public function set nameImage2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1041132382nameImage2;
         if(_loc2_ !== param1)
         {
            this._1041132382nameImage2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nameImage2",_loc2_,param1));
         }
      }
      
      private function refreshDecoShow(param1:Event) : void
      {
         var _loc4_:Object = null;
         var _loc5_:* = undefined;
         var _loc6_:Number = NaN;
         var _loc7_:int = 0;
         var _loc8_:Object = null;
         var _loc9_:int = 0;
         var _loc2_:Number = new Date().getTime();
         var _loc3_:Number = _loc2_ + _core.timeLag;
         if(_dueObj)
         {
            _loc4_ = {};
            for(_loc5_ in _dueObj)
            {
               _loc6_ = Number(_dueObj[_loc5_]);
               if(_loc6_ > 1)
               {
                  if(_loc6_ < _loc3_)
                  {
                     _loc7_ = int(_loc5_);
                     trace("到期的形象id>>>>>>>>>>" + _loc7_);
                     _loc8_ = GameData.d[GamePredef.TBL_DECO_SHOW][_loc7_];
                     _loc9_ = int(_loc8_["position"]);
                     if(!_loc4_[_loc9_])
                     {
                        _loc4_[_loc9_] = {};
                     }
                     _loc4_[_loc9_][_loc7_] = _loc7_;
                  }
               }
            }
            _core.remote.call("updateActiveDecoShow",new Responder(updateDecoInfo),_loc4_);
         }
         resetDecoTimer();
      }
      
      public function set putMatSlot2(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._223261859putMatSlot2;
         if(_loc2_ !== param1)
         {
            this._223261859putMatSlot2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"putMatSlot2",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get headSel4() : ComboBox
      {
         return this._1115807462headSel4;
      }
      
      public function set putMatSlot3(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._223261860putMatSlot3;
         if(_loc2_ !== param1)
         {
            this._223261860putMatSlot3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"putMatSlot3",_loc2_,param1));
         }
      }
      
      public function set putMatSlot4(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._223261861putMatSlot4;
         if(_loc2_ !== param1)
         {
            this._223261861putMatSlot4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"putMatSlot4",_loc2_,param1));
         }
      }
      
      public function set putMatSlot1(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._223261858putMatSlot1;
         if(_loc2_ !== param1)
         {
            this._223261858putMatSlot1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"putMatSlot1",_loc2_,param1));
         }
      }
      
      public function set putMatSlot5(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._223261862putMatSlot5;
         if(_loc2_ !== param1)
         {
            this._223261862putMatSlot5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"putMatSlot5",_loc2_,param1));
         }
      }
      
      public function set pageTabRuneUplvl(param1:HButtonTab) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1896896345pageTabRuneUplvl;
         if(_loc2_ !== param1)
         {
            this._1896896345pageTabRuneUplvl = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageTabRuneUplvl",_loc2_,param1));
         }
      }
      
      public function set putMatSlot6(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._223261863putMatSlot6;
         if(_loc2_ !== param1)
         {
            this._223261863putMatSlot6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"putMatSlot6",_loc2_,param1));
         }
      }
      
      public function set runeSetDitu(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2116585646runeSetDitu;
         if(_loc2_ !== param1)
         {
            this._2116585646runeSetDitu = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"runeSetDitu",_loc2_,param1));
         }
      }
      
      private function setSelectedPosition(param1:int) : void
      {
         var _loc9_:* = undefined;
         var _loc10_:int = 0;
         var _loc11_:Object = null;
         var _loc12_:RuneSlot = null;
         var _loc13_:int = 0;
         var _loc14_:int = 0;
         var _loc15_:int = 0;
         var _loc16_:int = 0;
         _selectedDecoHole = param1;
         var _loc2_:Object = _core.player.decoInfo;
         var _loc3_:Object = _loc2_[param1];
         var _loc4_:Object = GameData.d[GamePredef.TBL_DECO_HOLE][Number(_loc3_["hid"])];
         var _loc5_:Number = Number(_loc4_["level"]);
         if(_loc5_ >= 10)
         {
            guangquan.source = ResManager.getIconUrl(LEVEL_COLOR_CODE[Math.floor(_loc5_ / 10) - 1]);
         }
         else
         {
            guangquan.source = null;
         }
         decoTitleLb.text = Language.DECORATE_PANEL[6][param1 - 1] + "(Lv" + _loc4_["level"] + ")";
         decoHoleProp1.text = Language.DECORATE_PANEL[22] + "+" + _loc4_["propNum1"];
         decoHoleProp2.text = Language.DECORATE_PANEL[24] + "+" + _loc4_["propNum2"];
         decoHoleProp3.text = Language.DECORATE_PANEL[25] + "+" + _loc4_["propNum3"];
         decoHoleProp4.text = Language.DECORATE_PANEL[23] + "+" + _loc4_["propNum4"];
         curLvlProp1.text = Language.DECORATE_PANEL[22] + "+" + _loc4_["propNum1"];
         curLvlProp2.text = Language.DECORATE_PANEL[24] + "+" + _loc4_["propNum2"];
         curLvlProp3.text = Language.DECORATE_PANEL[25] + "+" + _loc4_["propNum3"];
         curLvlProp4.text = Language.DECORATE_PANEL[23] + "+" + _loc4_["propNum4"];
         if(ToolKit.isBigOrEqual(_loc4_["level"],50))
         {
            maxLvlInfo.visible = true;
            nexLvlProp1.visible = false;
            nexLvlProp2.visible = false;
            nexLvlProp3.visible = false;
            nexLvlProp4.visible = false;
         }
         else
         {
            maxLvlInfo.visible = false;
            _loc10_ = int(_loc4_["nextId"]);
            _loc11_ = GameData.d[GamePredef.TBL_DECO_HOLE][_loc10_];
            nexLvlProp1.text = Language.DECORATE_PANEL[22] + "+" + _loc11_["propNum1"];
            nexLvlProp2.text = Language.DECORATE_PANEL[24] + "+" + _loc11_["propNum2"];
            nexLvlProp3.text = Language.DECORATE_PANEL[25] + "+" + _loc11_["propNum3"];
            nexLvlProp4.text = Language.DECORATE_PANEL[23] + "+" + _loc11_["propNum4"];
            nexLvlProp1.visible = true;
            nexLvlProp2.visible = true;
            nexLvlProp3.visible = true;
            nexLvlProp4.visible = true;
         }
         needSilver.text = Language.DECORATE_PANEL[27] + _loc4_["costNum"];
         needBindSil.text = Language.DECORATE_PANEL[28] + _loc4_["costSil"];
         succRate.text = Language.DECORATE_PANEL[29] + _loc4_["rate"] + "%";
         var _loc6_:Object = _core.view.getUI(ViewManager.MAIN_LONGBUFF);
         if((Boolean(_loc6_)) && Boolean(_loc6_.isBuffOn(3264)))
         {
            succRate.text += " +10%";
         }
         else if(_core.MC_BIRTH_FLAG[22])
         {
            succRate.text += " +" + GamePredef.MC_BIRTH_CONFIG[22] + "%";
         }
         updateDecoRuneProp(1);
         updateDecoRuneProp(2);
         var _loc7_:Object = com.adobe.serialization.json.JSON.decode(JSONUtil.JSONfy(_loc3_.activeFlag));
         var _loc8_:Object = _loc7_["r"];
         for(_loc9_ in _loc8_)
         {
            this["HoleSlot" + (_loc9_ + 1)].clean();
            this["HoleSlot" + (_loc9_ + 1)].decoPosition = _selectedDecoHole;
            if(Number(_loc8_[_loc9_]))
            {
               _loc12_ = this["HoleSlot" + (_loc9_ + 1)] as RuneSlot;
               _loc12_.toolTip = null;
               _loc12_.styleName = "SoulSlotOpen";
               if(_loc12_.slotType == Slot.SLOT_RUNE_CHA_HOLE)
               {
                  _loc13_ = _loc12_.runeChaHolePos;
                  _loc14_ = int(_loc3_["r" + _loc13_]);
                  _loc12_.slotData = GameData.d[GamePredef.TBL_DECO_RUNE][_loc14_];
                  _loc12_.type = GamePredef.TBL_DECO_RUNE;
                  _loc12_.giid = _loc14_;
               }
               else
               {
                  _loc15_ = _loc12_.runePetHolePos;
                  _loc16_ = int(_loc3_["r" + _loc15_]);
                  _loc12_.slotData = GameData.d[GamePredef.TBL_DECO_RUNE][_loc16_];
                  _loc12_.type = GamePredef.TBL_DECO_RUNE;
                  _loc12_.giid = _loc16_;
               }
               continue;
            }
            this["HoleSlot" + (_loc9_ + 1)].styleName = "SoulSlotClose";
            switch(_loc9_ + 1)
            {
               case 1:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[66];
                  break;
               case 2:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[66];
                  break;
               case 3:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[67];
                  break;
               case 4:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[67];
                  break;
               case 5:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[68];
                  break;
               case 6:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[68];
                  break;
               case 7:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[69];
                  break;
               case 8:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[69];
                  break;
               case 9:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[70];
                  break;
               case 10:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[70];
                  break;
               case 11:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[71];
                  break;
               case 12:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[71];
                  break;
               case 13:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[72];
                  break;
               case 14:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[72];
                  break;
               case 15:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[73];
                  break;
               case 16:
                  this["HoleSlot" + (_loc9_ + 1)].toolTip = Language.DECORATE_PANEL[73];
            }
         }
      }
      
      private function _DecoratePanel_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DECORATE_PANEL[0];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            eTitle.text = param1;
         },"eTitle.text");
         result[0] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            pageTabFirst.filters = param1;
         },"pageTabFirst.filters");
         result[1] = binding;
         binding = new Binding(this,function():Array
         {
            return Language.DECORATE_PANEL[1];
         },function(param1:Array):void
         {
            pageTabFirst.dataArray = param1;
         },"pageTabFirst.dataArray");
         result[2] = binding;
         binding = new Binding(this,function():int
         {
            return pageTabFirst.selectedIndex;
         },function(param1:int):void
         {
            viewStack.selectedIndex = param1;
         },"viewStack.selectedIndex");
         result[3] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DECORATE_PANEL[2];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label1.text = param1;
         },"_DecoratePanel_Label1.text");
         result[4] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label1.filters = param1;
         },"_DecoratePanel_Label1.filters");
         result[5] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DECORATE_PANEL[18];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            propTitle.text = param1;
         },"propTitle.text");
         result[6] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            propTitle.filters = param1;
         },"propTitle.filters");
         result[7] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(LEVEL_ICONCODE_1[0]);
         },function(param1:Object):void
         {
            _DecoratePanel_Image2.source = param1;
         },"_DecoratePanel_Image2.source");
         result[8] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(LEVEL_ICONCODE_2[0]);
         },function(param1:Object):void
         {
            _DecoratePanel_Image3.source = param1;
         },"_DecoratePanel_Image3.source");
         result[9] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(LEVEL_ICONCODE_3[0]);
         },function(param1:Object):void
         {
            _DecoratePanel_Image4.source = param1;
         },"_DecoratePanel_Image4.source");
         result[10] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(LEVEL_ICONCODE_4[0]);
         },function(param1:Object):void
         {
            _DecoratePanel_Image5.source = param1;
         },"_DecoratePanel_Image5.source");
         result[11] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            suitName.filters = param1;
         },"suitName.filters");
         result[12] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            showProp1.filters = param1;
         },"showProp1.filters");
         result[13] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            showProp2.filters = param1;
         },"showProp2.filters");
         result[14] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            showProp3.filters = param1;
         },"showProp3.filters");
         result[15] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            showProp4.filters = param1;
         },"showProp4.filters");
         result[16] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label8.filters = param1;
         },"_DecoratePanel_Label8.filters");
         result[17] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            suitProp0.filters = param1;
         },"suitProp0.filters");
         result[18] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            suitProp1.filters = param1;
         },"suitProp1.filters");
         result[19] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label11.filters = param1;
         },"_DecoratePanel_Label11.filters");
         result[20] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            linkProp.filters = param1;
         },"linkProp.filters");
         result[21] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            pageTabPos.filters = param1;
         },"pageTabPos.filters");
         result[22] = binding;
         binding = new Binding(this,function():Array
         {
            return Language.DECORATE_PANEL[3];
         },function(param1:Array):void
         {
            pageTabPos.dataArray = param1;
         },"pageTabPos.dataArray");
         result[23] = binding;
         binding = new Binding(this,function():int
         {
            return pageTabPos.selectedIndex;
         },function(param1:int):void
         {
            viewStackDeco.selectedIndex = param1;
         },"viewStackDeco.selectedIndex");
         result[24] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            decoTitleLb.filters = param1;
         },"decoTitleLb.filters");
         result[25] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            decoHoleProp1.filters = param1;
         },"decoHoleProp1.filters");
         result[26] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            decoHoleProp2.filters = param1;
         },"decoHoleProp2.filters");
         result[27] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            decoHoleProp3.filters = param1;
         },"decoHoleProp3.filters");
         result[28] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            decoHoleProp4.filters = param1;
         },"decoHoleProp4.filters");
         result[29] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DECORATE_PANEL[19];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label18.text = param1;
         },"_DecoratePanel_Label18.text");
         result[30] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label18.filters = param1;
         },"_DecoratePanel_Label18.filters");
         result[31] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DECORATE_PANEL[37];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label19.text = param1;
         },"_DecoratePanel_Label19.text");
         result[32] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label19.filters = param1;
         },"_DecoratePanel_Label19.filters");
         result[33] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DECORATE_PANEL[38];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label20.text = param1;
         },"_DecoratePanel_Label20.text");
         result[34] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label20.filters = param1;
         },"_DecoratePanel_Label20.filters");
         result[35] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            curLvlProp1.filters = param1;
         },"curLvlProp1.filters");
         result[36] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            curLvlProp2.filters = param1;
         },"curLvlProp2.filters");
         result[37] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            curLvlProp3.filters = param1;
         },"curLvlProp3.filters");
         result[38] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            curLvlProp4.filters = param1;
         },"curLvlProp4.filters");
         result[39] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            nexLvlProp1.filters = param1;
         },"nexLvlProp1.filters");
         result[40] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            nexLvlProp2.filters = param1;
         },"nexLvlProp2.filters");
         result[41] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            nexLvlProp3.filters = param1;
         },"nexLvlProp3.filters");
         result[42] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            nexLvlProp4.filters = param1;
         },"nexLvlProp4.filters");
         result[43] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DECORATE_PANEL[26];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            maxLvlInfo.text = param1;
         },"maxLvlInfo.text");
         result[44] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            maxLvlInfo.filters = param1;
         },"maxLvlInfo.filters");
         result[45] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            needSilver.filters = param1;
         },"needSilver.filters");
         result[46] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            needBindSil.filters = param1;
         },"needBindSil.filters");
         result[47] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            succRate.filters = param1;
         },"succRate.filters");
         result[48] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DECORATE_PANEL[35];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_BasicDelayButton1.label = param1;
         },"_DecoratePanel_BasicDelayButton1.label");
         result[49] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DECORATE_PANEL[36];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_BasicDelayButton2.label = param1;
         },"_DecoratePanel_BasicDelayButton2.label");
         result[50] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.DECORATE_PANEL[30] + _core.player.decoSilver;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            hasSilver.text = param1;
         },"hasSilver.text");
         result[51] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            hasSilver.filters = param1;
         },"hasSilver.filters");
         result[52] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            pageTabRune.filters = param1;
         },"pageTabRune.filters");
         result[53] = binding;
         binding = new Binding(this,function():Array
         {
            return Language.DECORATE_PANEL[21];
         },function(param1:Array):void
         {
            pageTabRune.dataArray = param1;
         },"pageTabRune.dataArray");
         result[54] = binding;
         binding = new Binding(this,function():int
         {
            return pageTabRune.selectedIndex;
         },function(param1:int):void
         {
            viewStackRune.selectedIndex = param1;
         },"viewStackRune.selectedIndex");
         result[55] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_CHA_HOLE;
         },function(param1:int):void
         {
            HoleSlot1.slotType = param1;
         },"HoleSlot1.slotType");
         result[56] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_CHA_HOLE;
         },function(param1:int):void
         {
            HoleSlot3.slotType = param1;
         },"HoleSlot3.slotType");
         result[57] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_CHA_HOLE;
         },function(param1:int):void
         {
            HoleSlot5.slotType = param1;
         },"HoleSlot5.slotType");
         result[58] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_CHA_HOLE;
         },function(param1:int):void
         {
            HoleSlot7.slotType = param1;
         },"HoleSlot7.slotType");
         result[59] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_CHA_HOLE;
         },function(param1:int):void
         {
            HoleSlot9.slotType = param1;
         },"HoleSlot9.slotType");
         result[60] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_CHA_HOLE;
         },function(param1:int):void
         {
            HoleSlot11.slotType = param1;
         },"HoleSlot11.slotType");
         result[61] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_CHA_HOLE;
         },function(param1:int):void
         {
            HoleSlot13.slotType = param1;
         },"HoleSlot13.slotType");
         result[62] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_CHA_HOLE;
         },function(param1:int):void
         {
            HoleSlot15.slotType = param1;
         },"HoleSlot15.slotType");
         result[63] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[34];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label34.text = param1;
         },"_DecoratePanel_Label34.text");
         result[64] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_PET_HOLE;
         },function(param1:int):void
         {
            HoleSlot2.slotType = param1;
         },"HoleSlot2.slotType");
         result[65] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_PET_HOLE;
         },function(param1:int):void
         {
            HoleSlot4.slotType = param1;
         },"HoleSlot4.slotType");
         result[66] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_PET_HOLE;
         },function(param1:int):void
         {
            HoleSlot6.slotType = param1;
         },"HoleSlot6.slotType");
         result[67] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_PET_HOLE;
         },function(param1:int):void
         {
            HoleSlot8.slotType = param1;
         },"HoleSlot8.slotType");
         result[68] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_PET_HOLE;
         },function(param1:int):void
         {
            HoleSlot10.slotType = param1;
         },"HoleSlot10.slotType");
         result[69] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_PET_HOLE;
         },function(param1:int):void
         {
            HoleSlot12.slotType = param1;
         },"HoleSlot12.slotType");
         result[70] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_PET_HOLE;
         },function(param1:int):void
         {
            HoleSlot14.slotType = param1;
         },"HoleSlot14.slotType");
         result[71] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_PET_HOLE;
         },function(param1:int):void
         {
            HoleSlot16.slotType = param1;
         },"HoleSlot16.slotType");
         result[72] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[34];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label35.text = param1;
         },"_DecoratePanel_Label35.text");
         result[73] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            pageTabRuneAct.filters = param1;
         },"pageTabRuneAct.filters");
         result[74] = binding;
         binding = new Binding(this,function():Array
         {
            return Language.DECORATE_PANEL[47];
         },function(param1:Array):void
         {
            pageTabRuneAct.dataArray = param1;
         },"pageTabRuneAct.dataArray");
         result[75] = binding;
         binding = new Binding(this,function():int
         {
            return pageTabRuneAct.selectedIndex;
         },function(param1:int):void
         {
            viewStackRuneAct.selectedIndex = param1;
         },"viewStackRuneAct.selectedIndex");
         result[76] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_RUNE_UP;
         },function(param1:int):void
         {
            upLvlSlot.slotType = param1;
         },"upLvlSlot.slotType");
         result[77] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[43];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label36.text = param1;
         },"_DecoratePanel_Label36.text");
         result[78] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label36.filters = param1;
         },"_DecoratePanel_Label36.filters");
         result[79] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[44].toString().replace("{num}",_core.player.runeExp);
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            hasRuneExp.htmlText = param1;
         },"hasRuneExp.htmlText");
         result[80] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            hasRuneExp.filters = param1;
         },"hasRuneExp.filters");
         result[81] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            upLvlExp.filters = param1;
         },"upLvlExp.filters");
         result[82] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[46];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_BasicGlowButton2.label = param1;
         },"_DecoratePanel_BasicGlowButton2.label");
         result[83] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            pageTabRuneUplvl.filters = param1;
         },"pageTabRuneUplvl.filters");
         result[84] = binding;
         binding = new Binding(this,function():Array
         {
            return Language.DECORATE_PANEL[33];
         },function(param1:Array):void
         {
            pageTabRuneUplvl.dataArray = param1;
         },"pageTabRuneUplvl.dataArray");
         result[85] = binding;
         binding = new Binding(this,function():int
         {
            return pageTabRuneUplvl.selectedIndex;
         },function(param1:int):void
         {
            _DecoratePanel_ViewStack5.selectedIndex = param1;
         },"_DecoratePanel_ViewStack5.selectedIndex");
         result[86] = binding;
         binding = new Binding(this,function():uint
         {
            return RuneBag.RUNE_CHAR_BAG;
         },function(param1:uint):void
         {
            runeBagChaUp.runeBagType = param1;
         },"runeBagChaUp.runeBagType");
         result[87] = binding;
         binding = new Binding(this,function():uint
         {
            return RuneBag.RUNE_PET_BAG;
         },function(param1:uint):void
         {
            runeBagPetUp.runeBagType = param1;
         },"runeBagPetUp.runeBagType");
         result[88] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            pageTabRuneResolve.filters = param1;
         },"pageTabRuneResolve.filters");
         result[89] = binding;
         binding = new Binding(this,function():Array
         {
            return Language.DECORATE_PANEL[33];
         },function(param1:Array):void
         {
            pageTabRuneResolve.dataArray = param1;
         },"pageTabRuneResolve.dataArray");
         result[90] = binding;
         binding = new Binding(this,function():int
         {
            return pageTabRuneResolve.selectedIndex;
         },function(param1:int):void
         {
            _DecoratePanel_ViewStack6.selectedIndex = param1;
         },"_DecoratePanel_ViewStack6.selectedIndex");
         result[91] = binding;
         binding = new Binding(this,function():uint
         {
            return RuneBag.RUNE_CHAR_BAG;
         },function(param1:uint):void
         {
            runeBagCha.runeBagType = param1;
         },"runeBagCha.runeBagType");
         result[92] = binding;
         binding = new Binding(this,function():uint
         {
            return RuneBag.RUNE_PET_BAG;
         },function(param1:uint):void
         {
            runeBagPet.runeBagType = param1;
         },"runeBagPet.runeBagType");
         result[93] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            pageTabMysTre.filters = param1;
         },"pageTabMysTre.filters");
         result[94] = binding;
         binding = new Binding(this,function():Array
         {
            return Language.DECORATE_PANEL[59];
         },function(param1:Array):void
         {
            pageTabMysTre.dataArray = param1;
         },"pageTabMysTre.dataArray");
         result[95] = binding;
         binding = new Binding(this,function():int
         {
            return pageTabMysTre.selectedIndex;
         },function(param1:int):void
         {
            _DecoratePanel_ViewStack7.selectedIndex = param1;
         },"_DecoratePanel_ViewStack7.selectedIndex");
         result[96] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[83];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label39.text = param1;
         },"_DecoratePanel_Label39.text");
         result[97] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label39.filters = param1;
         },"_DecoratePanel_Label39.filters");
         result[98] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][0];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton0.label = param1;
         },"mysTreButton0.label");
         result[99] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][1];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton1.label = param1;
         },"mysTreButton1.label");
         result[100] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][2];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton2.label = param1;
         },"mysTreButton2.label");
         result[101] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton3.label = param1;
         },"mysTreButton3.label");
         result[102] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][4];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton4.label = param1;
         },"mysTreButton4.label");
         result[103] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][5];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton5.label = param1;
         },"mysTreButton5.label");
         result[104] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][6];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton6.label = param1;
         },"mysTreButton6.label");
         result[105] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][7];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton7.label = param1;
         },"mysTreButton7.label");
         result[106] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][8];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton8.label = param1;
         },"mysTreButton8.label");
         result[107] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][9];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton9.label = param1;
         },"mysTreButton9.label");
         result[108] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][10];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton10.label = param1;
         },"mysTreButton10.label");
         result[109] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][11];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysTreButton11.label = param1;
         },"mysTreButton11.label");
         result[110] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][0];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label40.text = param1;
         },"_DecoratePanel_Label40.text");
         result[111] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[85];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label41.text = param1;
         },"_DecoratePanel_Label41.text");
         result[112] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][1];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label42.text = param1;
         },"_DecoratePanel_Label42.text");
         result[113] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][2];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label43.text = param1;
         },"_DecoratePanel_Label43.text");
         result[114] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label44.text = param1;
         },"_DecoratePanel_Label44.text");
         result[115] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][4];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label45.text = param1;
         },"_DecoratePanel_Label45.text");
         result[116] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][5];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label46.text = param1;
         },"_DecoratePanel_Label46.text");
         result[117] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][6];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label47.text = param1;
         },"_DecoratePanel_Label47.text");
         result[118] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][7];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label48.text = param1;
         },"_DecoratePanel_Label48.text");
         result[119] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][8];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label49.text = param1;
         },"_DecoratePanel_Label49.text");
         result[120] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[86];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label50.text = param1;
         },"_DecoratePanel_Label50.text");
         result[121] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][9];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label51.text = param1;
         },"_DecoratePanel_Label51.text");
         result[122] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][10];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label52.text = param1;
         },"_DecoratePanel_Label52.text");
         result[123] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[84][11];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label53.text = param1;
         },"_DecoratePanel_Label53.text");
         result[124] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[88];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label54.text = param1;
         },"_DecoratePanel_Label54.text");
         result[125] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label54.filters = param1;
         },"_DecoratePanel_Label54.filters");
         result[126] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[87][0];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            makeLabel1.labelText = param1;
         },"makeLabel1.labelText");
         result[127] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[87][1];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            makeLabel2.labelText = param1;
         },"makeLabel2.labelText");
         result[128] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[87][2];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            makeLabel3.labelText = param1;
         },"makeLabel3.labelText");
         result[129] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[87][3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            makeLabel4.labelText = param1;
         },"makeLabel4.labelText");
         result[130] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[87][4];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            makeLabel5.labelText = param1;
         },"makeLabel5.labelText");
         result[131] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[87][5];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            makeLabel6.labelText = param1;
         },"makeLabel6.labelText");
         result[132] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[89];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label55.text = param1;
         },"_DecoratePanel_Label55.text");
         result[133] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[90];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label57.text = param1;
         },"_DecoratePanel_Label57.text");
         result[134] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label57.filters = param1;
         },"_DecoratePanel_Label57.filters");
         result[135] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[91];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label58.text = param1;
         },"_DecoratePanel_Label58.text");
         result[136] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[92];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label59.text = param1;
         },"_DecoratePanel_Label59.text");
         result[137] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[92];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label60.text = param1;
         },"_DecoratePanel_Label60.text");
         result[138] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_MYSTRE;
         },function(param1:int):void
         {
            putMatSlot1.slotType = param1;
         },"putMatSlot1.slotType");
         result[139] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_MYSTRE;
         },function(param1:int):void
         {
            putMatSlot2.slotType = param1;
         },"putMatSlot2.slotType");
         result[140] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_MYSTRE;
         },function(param1:int):void
         {
            putMatSlot3.slotType = param1;
         },"putMatSlot3.slotType");
         result[141] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_MYSTRE;
         },function(param1:int):void
         {
            putMatSlot4.slotType = param1;
         },"putMatSlot4.slotType");
         result[142] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_MYSTRE;
         },function(param1:int):void
         {
            putMatSlot5.slotType = param1;
         },"putMatSlot5.slotType");
         result[143] = binding;
         binding = new Binding(this,function():int
         {
            return Slot.SLOT_MYSTRE;
         },function(param1:int):void
         {
            putMatSlot6.slotType = param1;
         },"putMatSlot6.slotType");
         result[144] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[93];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_BasicGlowButton3.label = param1;
         },"_DecoratePanel_BasicGlowButton3.label");
         result[145] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[94];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label61.text = param1;
         },"_DecoratePanel_Label61.text");
         result[146] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[95];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label63.text = param1;
         },"_DecoratePanel_Label63.text");
         result[147] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = limitMakeTimes;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            limitMakeTimesLabel.text = param1;
         },"limitMakeTimesLabel.text");
         result[148] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[96];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_BasicDelayButton4.label = param1;
         },"_DecoratePanel_BasicDelayButton4.label");
         result[149] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[97];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_BasicDelayButton5.label = param1;
         },"_DecoratePanel_BasicDelayButton5.label");
         result[150] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[97];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label65.text = param1;
         },"_DecoratePanel_Label65.text");
         result[151] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label65.filters = param1;
         },"_DecoratePanel_Label65.filters");
         result[152] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[98];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label66.text = param1;
         },"_DecoratePanel_Label66.text");
         result[153] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[99];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label67.text = param1;
         },"_DecoratePanel_Label67.text");
         result[154] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[100];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label68.text = param1;
         },"_DecoratePanel_Label68.text");
         result[155] = binding;
         binding = new Binding(this,function():Array
         {
            return [GamePredef.FILTER_GLOW_LOWBLACK];
         },function(param1:Array):void
         {
            _DecoratePanel_Label68.filters = param1;
         },"_DecoratePanel_Label68.filters");
         result[156] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[101];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label69.text = param1;
         },"_DecoratePanel_Label69.text");
         result[157] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[102];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label70.text = param1;
         },"_DecoratePanel_Label70.text");
         result[158] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[103];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label71.text = param1;
         },"_DecoratePanel_Label71.text");
         result[159] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = resolveMysSil;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            mysSilNum.text = param1;
         },"mysSilNum.text");
         result[160] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[104];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label73.text = param1;
         },"_DecoratePanel_Label73.text");
         result[161] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[105];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label74.text = param1;
         },"_DecoratePanel_Label74.text");
         result[162] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[106];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_BasicDelayButton6.label = param1;
         },"_DecoratePanel_BasicDelayButton6.label");
         result[163] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[107];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_Label75.text = param1;
         },"_DecoratePanel_Label75.text");
         result[164] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = _core.player.decoSilver;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            hasMysSilNum.text = param1;
         },"hasMysSilNum.text");
         result[165] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[108];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_BasicGlowButton4.label = param1;
         },"_DecoratePanel_BasicGlowButton4.label");
         result[166] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[109];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_BasicGlowButton5.label = param1;
         },"_DecoratePanel_BasicGlowButton5.label");
         result[167] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = undefined;
            var _loc2_:* = undefined;
            _loc1_ = Language.DECORATE_PANEL[110];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _DecoratePanel_BasicGlowButton6.label = param1;
         },"_DecoratePanel_BasicGlowButton6.label");
         result[168] = binding;
         return result;
      }
      
      public function set viewHolder(param1:UIComponent) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2113119409viewHolder;
         if(_loc2_ !== param1)
         {
            this._2113119409viewHolder = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"viewHolder",_loc2_,param1));
         }
      }
      
      public function set propTitle(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._738577227propTitle;
         if(_loc2_ !== param1)
         {
            this._738577227propTitle = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"propTitle",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get footCb() : CheckBox
      {
         return this._1268862611footCb;
      }
      
      public function set viewStackRune(param1:ViewStack) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1125079229viewStackRune;
         if(_loc2_ !== param1)
         {
            this._1125079229viewStackRune = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"viewStackRune",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get guangquan() : Image
      {
         return this._297514627guangquan;
      }
      
      public function set limitMakeTimes(param1:int) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._380408707limitMakeTimes;
         if(_loc2_ !== param1)
         {
            this._380408707limitMakeTimes = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"limitMakeTimes",_loc2_,param1));
         }
      }
      
      private function _DecoratePanel_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = Language.DECORATE_PANEL[0];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[1];
         _loc1_ = pageTabFirst.selectedIndex;
         _loc1_ = Language.DECORATE_PANEL[2];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[18];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = ResManager.getIconUrl(LEVEL_ICONCODE_1[0]);
         _loc1_ = ResManager.getIconUrl(LEVEL_ICONCODE_2[0]);
         _loc1_ = ResManager.getIconUrl(LEVEL_ICONCODE_3[0]);
         _loc1_ = ResManager.getIconUrl(LEVEL_ICONCODE_4[0]);
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[3];
         _loc1_ = pageTabPos.selectedIndex;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[19];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[37];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[38];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[26];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[35];
         _loc1_ = Language.DECORATE_PANEL[36];
         _loc1_ = Language.DECORATE_PANEL[30] + _core.player.decoSilver;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[21];
         _loc1_ = pageTabRune.selectedIndex;
         _loc1_ = Slot.SLOT_RUNE_CHA_HOLE;
         _loc1_ = Slot.SLOT_RUNE_CHA_HOLE;
         _loc1_ = Slot.SLOT_RUNE_CHA_HOLE;
         _loc1_ = Slot.SLOT_RUNE_CHA_HOLE;
         _loc1_ = Slot.SLOT_RUNE_CHA_HOLE;
         _loc1_ = Slot.SLOT_RUNE_CHA_HOLE;
         _loc1_ = Slot.SLOT_RUNE_CHA_HOLE;
         _loc1_ = Slot.SLOT_RUNE_CHA_HOLE;
         _loc1_ = Language.DECORATE_PANEL[34];
         _loc1_ = Slot.SLOT_RUNE_PET_HOLE;
         _loc1_ = Slot.SLOT_RUNE_PET_HOLE;
         _loc1_ = Slot.SLOT_RUNE_PET_HOLE;
         _loc1_ = Slot.SLOT_RUNE_PET_HOLE;
         _loc1_ = Slot.SLOT_RUNE_PET_HOLE;
         _loc1_ = Slot.SLOT_RUNE_PET_HOLE;
         _loc1_ = Slot.SLOT_RUNE_PET_HOLE;
         _loc1_ = Slot.SLOT_RUNE_PET_HOLE;
         _loc1_ = Language.DECORATE_PANEL[34];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[47];
         _loc1_ = pageTabRuneAct.selectedIndex;
         _loc1_ = Slot.SLOT_RUNE_UP;
         _loc1_ = Language.DECORATE_PANEL[43];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[44].toString().replace("{num}",_core.player.runeExp);
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[46];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[33];
         _loc1_ = pageTabRuneUplvl.selectedIndex;
         _loc1_ = RuneBag.RUNE_CHAR_BAG;
         _loc1_ = RuneBag.RUNE_PET_BAG;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[33];
         _loc1_ = pageTabRuneResolve.selectedIndex;
         _loc1_ = RuneBag.RUNE_CHAR_BAG;
         _loc1_ = RuneBag.RUNE_PET_BAG;
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[59];
         _loc1_ = pageTabMysTre.selectedIndex;
         _loc1_ = Language.DECORATE_PANEL[83];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[84][0];
         _loc1_ = Language.DECORATE_PANEL[84][1];
         _loc1_ = Language.DECORATE_PANEL[84][2];
         _loc1_ = Language.DECORATE_PANEL[84][3];
         _loc1_ = Language.DECORATE_PANEL[84][4];
         _loc1_ = Language.DECORATE_PANEL[84][5];
         _loc1_ = Language.DECORATE_PANEL[84][6];
         _loc1_ = Language.DECORATE_PANEL[84][7];
         _loc1_ = Language.DECORATE_PANEL[84][8];
         _loc1_ = Language.DECORATE_PANEL[84][9];
         _loc1_ = Language.DECORATE_PANEL[84][10];
         _loc1_ = Language.DECORATE_PANEL[84][11];
         _loc1_ = Language.DECORATE_PANEL[84][0];
         _loc1_ = Language.DECORATE_PANEL[85];
         _loc1_ = Language.DECORATE_PANEL[84][1];
         _loc1_ = Language.DECORATE_PANEL[84][2];
         _loc1_ = Language.DECORATE_PANEL[84][3];
         _loc1_ = Language.DECORATE_PANEL[84][4];
         _loc1_ = Language.DECORATE_PANEL[84][5];
         _loc1_ = Language.DECORATE_PANEL[84][6];
         _loc1_ = Language.DECORATE_PANEL[84][7];
         _loc1_ = Language.DECORATE_PANEL[84][8];
         _loc1_ = Language.DECORATE_PANEL[86];
         _loc1_ = Language.DECORATE_PANEL[84][9];
         _loc1_ = Language.DECORATE_PANEL[84][10];
         _loc1_ = Language.DECORATE_PANEL[84][11];
         _loc1_ = Language.DECORATE_PANEL[88];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[87][0];
         _loc1_ = Language.DECORATE_PANEL[87][1];
         _loc1_ = Language.DECORATE_PANEL[87][2];
         _loc1_ = Language.DECORATE_PANEL[87][3];
         _loc1_ = Language.DECORATE_PANEL[87][4];
         _loc1_ = Language.DECORATE_PANEL[87][5];
         _loc1_ = Language.DECORATE_PANEL[89];
         _loc1_ = Language.DECORATE_PANEL[90];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[91];
         _loc1_ = Language.DECORATE_PANEL[92];
         _loc1_ = Language.DECORATE_PANEL[92];
         _loc1_ = Slot.SLOT_MYSTRE;
         _loc1_ = Slot.SLOT_MYSTRE;
         _loc1_ = Slot.SLOT_MYSTRE;
         _loc1_ = Slot.SLOT_MYSTRE;
         _loc1_ = Slot.SLOT_MYSTRE;
         _loc1_ = Slot.SLOT_MYSTRE;
         _loc1_ = Language.DECORATE_PANEL[93];
         _loc1_ = Language.DECORATE_PANEL[94];
         _loc1_ = Language.DECORATE_PANEL[95];
         _loc1_ = limitMakeTimes;
         _loc1_ = Language.DECORATE_PANEL[96];
         _loc1_ = Language.DECORATE_PANEL[97];
         _loc1_ = Language.DECORATE_PANEL[97];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[98];
         _loc1_ = Language.DECORATE_PANEL[99];
         _loc1_ = Language.DECORATE_PANEL[100];
         _loc1_ = [GamePredef.FILTER_GLOW_LOWBLACK];
         _loc1_ = Language.DECORATE_PANEL[101];
         _loc1_ = Language.DECORATE_PANEL[102];
         _loc1_ = Language.DECORATE_PANEL[103];
         _loc1_ = resolveMysSil;
         _loc1_ = Language.DECORATE_PANEL[104];
         _loc1_ = Language.DECORATE_PANEL[105];
         _loc1_ = Language.DECORATE_PANEL[106];
         _loc1_ = Language.DECORATE_PANEL[107];
         _loc1_ = _core.player.decoSilver;
         _loc1_ = Language.DECORATE_PANEL[108];
         _loc1_ = Language.DECORATE_PANEL[109];
         _loc1_ = Language.DECORATE_PANEL[110];
      }
      
      public function set mysTreButton10(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1085838545mysTreButton10;
         if(_loc2_ !== param1)
         {
            this._1085838545mysTreButton10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton10",_loc2_,param1));
         }
      }
      
      public function set mysTreButton11(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1085838546mysTreButton11;
         if(_loc2_ !== param1)
         {
            this._1085838546mysTreButton11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton11",_loc2_,param1));
         }
      }
      
      public function set mysTreShow1(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._866543404mysTreShow1;
         if(_loc2_ !== param1)
         {
            this._866543404mysTreShow1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow1",_loc2_,param1));
         }
      }
      
      public function set mysTreShow2(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._866543403mysTreShow2;
         if(_loc2_ !== param1)
         {
            this._866543403mysTreShow2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow2",_loc2_,param1));
         }
      }
      
      public function set mysTreShow3(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._866543402mysTreShow3;
         if(_loc2_ !== param1)
         {
            this._866543402mysTreShow3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow3",_loc2_,param1));
         }
      }
      
      public function set mysTreShow4(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._866543401mysTreShow4;
         if(_loc2_ !== param1)
         {
            this._866543401mysTreShow4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow4",_loc2_,param1));
         }
      }
      
      private function mysTreMakeClickHandler(param1:int) : void
      {
         _selectedLvl = param1;
         var _loc2_:int = 1;
         while(_loc2_ <= 6)
         {
            if(this["makeLabel" + _loc2_].labelSelected)
            {
               this["makeLabel" + _loc2_].labelSelected = false;
            }
            _loc2_++;
         }
         this["makeLabel" + param1].labelSelected = true;
         updateMakeList(param1);
      }
      
      public function set mysTreShow6(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._866543399mysTreShow6;
         if(_loc2_ !== param1)
         {
            this._866543399mysTreShow6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow6",_loc2_,param1));
         }
      }
      
      public function set mysTreShow7(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._866543398mysTreShow7;
         if(_loc2_ !== param1)
         {
            this._866543398mysTreShow7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow7",_loc2_,param1));
         }
      }
      
      public function set mysTreShow5(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._866543400mysTreShow5;
         if(_loc2_ !== param1)
         {
            this._866543400mysTreShow5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow5",_loc2_,param1));
         }
      }
      
      public function set mysTreShow9(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._866543396mysTreShow9;
         if(_loc2_ !== param1)
         {
            this._866543396mysTreShow9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow9",_loc2_,param1));
         }
      }
      
      public function __headSel3_change(param1:ListEvent) : void
      {
         changeShowLvl(3);
      }
      
      public function set mysTreShow8(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._866543397mysTreShow8;
         if(_loc2_ !== param1)
         {
            this._866543397mysTreShow8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow8",_loc2_,param1));
         }
      }
      
      private function decoChangeHandler(param1:Event) : void
      {
         this.updateViewDeco();
      }
      
      public function set illustrateTree(param1:Tree) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1813919509illustrateTree;
         if(_loc2_ !== param1)
         {
            this._1813919509illustrateTree = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"illustrateTree",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow10() : MysTreShow
      {
         return this._1093041700mysTreShow10;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreShow11() : MysTreShow
      {
         return this._1093041699mysTreShow11;
      }
      
      public function canMake() : Boolean
      {
         var _loc1_:int = 1;
         while(_loc1_ <= 6)
         {
            if(this["putMatSlot" + _loc1_].type != GamePredef.TBL_ITEM_TEMPLATE)
            {
               return false;
            }
            _loc1_++;
         }
         return true;
      }
      
      public function set HoleSlot2(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1071609612HoleSlot2;
         if(_loc2_ !== param1)
         {
            this._1071609612HoleSlot2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot2",_loc2_,param1));
         }
      }
      
      public function ___DecoratePanel_BasicDelayButton1_click(param1:MouseEvent) : void
      {
         addDecoHoleLvl();
      }
      
      public function set HoleSlot3(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1071609611HoleSlot3;
         if(_loc2_ !== param1)
         {
            this._1071609611HoleSlot3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot3",_loc2_,param1));
         }
      }
      
      public function set HoleSlot7(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1071609607HoleSlot7;
         if(_loc2_ !== param1)
         {
            this._1071609607HoleSlot7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot7",_loc2_,param1));
         }
      }
      
      public function set HoleSlot4(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1071609610HoleSlot4;
         if(_loc2_ !== param1)
         {
            this._1071609610HoleSlot4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot4",_loc2_,param1));
         }
      }
      
      public function set HoleSlot6(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1071609608HoleSlot6;
         if(_loc2_ !== param1)
         {
            this._1071609608HoleSlot6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot6",_loc2_,param1));
         }
      }
      
      public function set property1(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._722608900property1;
         if(_loc2_ !== param1)
         {
            this._722608900property1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property1",_loc2_,param1));
         }
      }
      
      public function set property2(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._722608899property2;
         if(_loc2_ !== param1)
         {
            this._722608899property2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property2",_loc2_,param1));
         }
      }
      
      public function set HoleSlot8(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1071609606HoleSlot8;
         if(_loc2_ !== param1)
         {
            this._1071609606HoleSlot8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot8",_loc2_,param1));
         }
      }
      
      public function updateMysTreBuff(param1:Object) : void
      {
         var _loc2_:String = null;
         var _loc3_:Label = null;
         if(mysTreProp1.numChildren > 0)
         {
            mysTreProp1.removeAllChildren();
         }
         if(mysTreProp2.numChildren > 0)
         {
            mysTreProp2.removeAllChildren();
         }
         if(mysTreProp3.numChildren > 0)
         {
            mysTreProp3.removeAllChildren();
         }
         for(_loc2_ in param1)
         {
            _loc3_ = new Label();
            switch(_loc2_)
            {
               case "hp":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[0] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "attack":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[4] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "mAttack":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[5] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "speed":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[10] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "hit":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[7] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "dodge":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[6] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "resiDizzy2":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[13] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "debuffSuccRate":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[14] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "critical":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[8] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "resiCritical":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[9] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "enhPhyHurtPer":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[17] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "enhMagicHurtPer":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[18] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "praDef":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[15] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
                  break;
               case "praMagDef":
                  _loc3_.htmlText = "<font color=\'#FFFFFF\'/>" + Language.TALENT_PANEL_INFOU[16] + "</font>" + "<font color=\'#00FFFF\'/>" + "+" + param1[_loc2_] + "</font>";
            }
            if(Boolean(Number(param1[_loc2_]) && _loc2_ != "resiFire2" && _loc2_ != "resiIce2" && _loc2_ != "resiLight2" && _loc2_ != "resiPoison2" && _loc2_ != "resiRage2") && Boolean(_loc2_ != "resiSleep2") && _loc2_ != "resiConfusion2")
            {
               if(mysTreProp1.numChildren < 5)
               {
                  mysTreProp1.addChild(_loc3_);
               }
               else if(mysTreProp2.numChildren < 5)
               {
                  mysTreProp2.addChild(_loc3_);
               }
               else if(mysTreProp3.numChildren < 5)
               {
                  mysTreProp3.addChild(_loc3_);
               }
            }
         }
      }
      
      public function set HoleSlot9(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1071609605HoleSlot9;
         if(_loc2_ !== param1)
         {
            this._1071609605HoleSlot9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot9",_loc2_,param1));
         }
      }
      
      public function set HoleSlot1(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1071609613HoleSlot1;
         if(_loc2_ !== param1)
         {
            this._1071609613HoleSlot1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot1",_loc2_,param1));
         }
      }
      
      public function set property5(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._722608896property5;
         if(_loc2_ !== param1)
         {
            this._722608896property5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property5",_loc2_,param1));
         }
      }
      
      public function set property6(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._722608895property6;
         if(_loc2_ !== param1)
         {
            this._722608895property6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property6",_loc2_,param1));
         }
      }
      
      public function set property7(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._722608894property7;
         if(_loc2_ !== param1)
         {
            this._722608894property7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property7",_loc2_,param1));
         }
      }
      
      public function set property0(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._722608901property0;
         if(_loc2_ !== param1)
         {
            this._722608901property0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property0",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get mysSilNum() : Label
      {
         return this._1852161545mysSilNum;
      }
      
      public function resetDecoTimer() : void
      {
         var _loc1_:Number = NaN;
         if(!updateDecoTimer)
         {
            addDecoTimer();
         }
         else
         {
            _loc1_ = getNewDelay();
            updateDecoTimer.delay = _loc1_;
         }
      }
      
      public function set property3(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._722608898property3;
         if(_loc2_ !== param1)
         {
            this._722608898property3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property3",_loc2_,param1));
         }
      }
      
      public function set property4(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._722608897property4;
         if(_loc2_ !== param1)
         {
            this._722608897property4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property4",_loc2_,param1));
         }
      }
      
      public function set property9(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._722608892property9;
         if(_loc2_ !== param1)
         {
            this._722608892property9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property9",_loc2_,param1));
         }
      }
      
      public function set HoleSlot5(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1071609609HoleSlot5;
         if(_loc2_ !== param1)
         {
            this._1071609609HoleSlot5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot5",_loc2_,param1));
         }
      }
      
      public function changeToMysMake() : void
      {
         pageTabMysTre.selectedIndex = 1;
      }
      
      public function set eTitle(param1:BasicTitleCanvas) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1322604301eTitle;
         if(_loc2_ !== param1)
         {
            this._1322604301eTitle = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eTitle",_loc2_,param1));
         }
      }
      
      private function changeShowLvl(param1:int) : *
      {
         var _loc2_:int = (this["headSel" + param1] as ComboBox).selectedIndex + 1;
         _core.remote.call("changeShowLvl",new Responder(updateDecoInfo),_loc2_,param1);
      }
      
      public function set property8(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._722608893property8;
         if(_loc2_ !== param1)
         {
            this._722608893property8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property8",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get decoHoleProp1() : Label
      {
         return this._1955000865decoHoleProp1;
      }
      
      [Bindable(event="propertyChange")]
      public function get decoHoleProp3() : Label
      {
         return this._1955000867decoHoleProp3;
      }
      
      [Bindable(event="propertyChange")]
      public function get decoHoleProp4() : Label
      {
         return this._1955000868decoHoleProp4;
      }
      
      [Bindable(event="propertyChange")]
      public function get decoHoleProp2() : Label
      {
         return this._1955000866decoHoleProp2;
      }
      
      public function set upLvlExp(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._654621974upLvlExp;
         if(_loc2_ !== param1)
         {
            this._654621974upLvlExp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"upLvlExp",_loc2_,param1));
         }
      }
      
      public function set headSel1(param1:ComboBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1115807465headSel1;
         if(_loc2_ !== param1)
         {
            this._1115807465headSel1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"headSel1",_loc2_,param1));
         }
      }
      
      public function ___DecoratePanel_BasicDelayButton6_click(param1:MouseEvent) : void
      {
         resolveMysTre();
      }
      
      public function set headSel3(param1:ComboBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1115807463headSel3;
         if(_loc2_ !== param1)
         {
            this._1115807463headSel3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"headSel3",_loc2_,param1));
         }
      }
      
      public function set headSel4(param1:ComboBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1115807462headSel4;
         if(_loc2_ !== param1)
         {
            this._1115807462headSel4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"headSel4",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get makeListContainer() : VBox
      {
         return this._1703430709makeListContainer;
      }
      
      public function set headSel2(param1:ComboBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1115807464headSel2;
         if(_loc2_ !== param1)
         {
            this._1115807464headSel2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"headSel2",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get succRate() : Label
      {
         return this._2048271806succRate;
      }
      
      [Bindable(event="propertyChange")]
      public function get runeBagPetUp() : RuneBagUpLvl
      {
         return this._2010376780runeBagPetUp;
      }
      
      public function set mysTreProp3(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._869016272mysTreProp3;
         if(_loc2_ !== param1)
         {
            this._869016272mysTreProp3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreProp3",_loc2_,param1));
         }
      }
      
      public function set mysTreProp1(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._869016274mysTreProp1;
         if(_loc2_ !== param1)
         {
            this._869016274mysTreProp1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreProp1",_loc2_,param1));
         }
      }
      
      public function set mysTreProp2(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._869016273mysTreProp2;
         if(_loc2_ !== param1)
         {
            this._869016273mysTreProp2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreProp2",_loc2_,param1));
         }
      }
      
      public function updateMysMakeCan(param1:Object) : void
      {
         _mysMakeData = param1;
         var _loc2_:int = int(param1["skiLvl"]);
         var _loc3_:int = int(param1["skiPt"]);
         skillPt.text = _loc3_ + "/" + (MYS_TRE_NEED_SKIPT[_loc2_] ? MYS_TRE_NEED_SKIPT[_loc2_] : "--");
         makeLabel1.labelSelected = true;
         var _loc4_:int = 1;
         while(_loc4_ <= 6)
         {
            if(_loc4_ > _loc2_)
            {
               this["makeLabel" + _loc4_].setLabelColor(16711680);
            }
            else
            {
               this["makeLabel" + _loc4_].setLabelColor(16777215);
            }
            _loc4_++;
         }
         mysTreMakeClickHandler(_selectedLvl);
      }
      
      public function __mysTreButton4_click(param1:MouseEvent) : void
      {
         btnClickHandler(4);
      }
      
      [Bindable(event="propertyChange")]
      public function get mysDisplay() : ViewStack
      {
         return this._2002617733mysDisplay;
      }
      
      public function set listShowCbx(param1:CheckBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1915647682listShowCbx;
         if(_loc2_ !== param1)
         {
            this._1915647682listShowCbx = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"listShowCbx",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get linkProp() : Label
      {
         return this._1194080893linkProp;
      }
      
      [Bindable(event="propertyChange")]
      public function get viewStackRuneAct() : ViewStack
      {
         return this._689401195viewStackRuneAct;
      }
      
      public function __mysTreButton9_click(param1:MouseEvent) : void
      {
         btnClickHandler(9);
      }
      
      [Bindable(event="propertyChange")]
      public function get property10() : Property
      {
         return this._926039372property10;
      }
      
      public function __makeLabel2_click(param1:MouseEvent) : void
      {
         mysTreMakeClickHandler(2);
      }
      
      public function ___DecoratePanel_BasicGlowButton4_click(param1:MouseEvent) : void
      {
         changeToMysMake();
      }
      
      [Bindable(event="propertyChange")]
      public function get property11() : Property
      {
         return this._926039371property11;
      }
      
      private function changeBagVis() : void
      {
         if(!_runeBagAdded)
         {
            runeBag = null;
            runeBag = new RuneBagComb();
            runeBag.x = 560;
            runeBag.y = 7;
            width = 800;
            viewStack.width = 775;
            (pageTwoCvs as UIComponent).width = 775;
            (pageTwoCvs as UIComponent).addChild(runeBag);
            _runeBagAdded = true;
            showBag.styleName = "EquipBagLeft";
            ditu2.source = ResManager.getIconUrl(4130220000563);
         }
         else if(runeBag.visible)
         {
            runeBag.visible = false;
            showBag.styleName = "EquipBagRight";
            width = 600;
            viewStack.width = 570;
            (pageTwoCvs as UIComponent).width = 570;
            ditu2.source = ResManager.getIconUrl(4130220000562);
         }
         else
         {
            runeBag.visible = true;
            width = 800;
            viewStack.width = 775;
            (pageTwoCvs as UIComponent).width = 775;
            showBag.styleName = "EquipBagLeft";
            ditu2.source = ResManager.getIconUrl(4130220000563);
         }
         eTitle.text = eTitle.text;
      }
      
      [Bindable(event="propertyChange")]
      public function get bottomSlot() : Slot
      {
         return this._1682576695bottomSlot;
      }
      
      public function set footCb(param1:CheckBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1268862611footCb;
         if(_loc2_ !== param1)
         {
            this._1268862611footCb = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"footCb",_loc2_,param1));
         }
      }
      
      public function set buttonContainer(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._367345007buttonContainer;
         if(_loc2_ !== param1)
         {
            this._367345007buttonContainer = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buttonContainer",_loc2_,param1));
         }
      }
      
      public function updateDecoInfo(param1:Object) : void
      {
         DecorateLogic.updateDecoInfo(param1);
      }
      
      public function addDecoTimer() : void
      {
         var _loc1_:* = undefined;
         if(!updateDecoTimer && Boolean(_dueObj))
         {
            _loc1_ = getNewDelay();
            updateDecoTimer = new Timer(_loc1_,0);
            updateDecoTimer.addEventListener(TimerEvent.TIMER,refreshDecoShow);
            updateDecoTimer.start();
         }
      }
      
      public function set guangquan(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._297514627guangquan;
         if(_loc2_ !== param1)
         {
            this._297514627guangquan = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"guangquan",_loc2_,param1));
         }
      }
      
      override public function show() : void
      {
         var _loc1_:int = 0;
         if(!ToolKit.isEqual(_loadCid,_core.cid))
         {
            _loadCid = _core.cid;
            if(Boolean(viewHolder) && viewHolder.numChildren > 0)
            {
               viewHolder.removeChild(_showView);
            }
            _showView = null;
            runeBag = null;
            _runeBagAdded = false;
            _loc1_ = 1;
            while(_loc1_ <= 6)
            {
               this["needMatSlot" + _loc1_] && (this["needMatSlot" + _loc1_] as Slot).clean();
               this["putMatSlot" + _loc1_] && (this["putMatSlot" + _loc1_] as Slot).clean();
               _loc1_++;
            }
            this.initialized && this.updateView();
         }
         this.initialized && this.updatePageOne();
         _core.remote.call("onGetMakeLimitTimes",new Responder(updateLimitMakeTimes));
         super.show();
      }
      
      public function ___DecoratePanel_Canvas8_click(param1:MouseEvent) : void
      {
         setSelectedPosition(4);
      }
      
      public function updateView() : void
      {
         this.updateViewDeco();
         this.updatePageThree();
         this.updatePageFour();
      }
      
      private function indexChange() : void
      {
         if(viewStack.selectedIndex != 1)
         {
            this.width = 600;
            viewStack.width = 570;
            ditu2.source = ResManager.getIconUrl(4130220000562);
         }
         else if(_runeBagAdded && Boolean(runeBag.visible))
         {
            this.width = 800;
            viewStack.width = 775;
            ditu2.source = ResManager.getIconUrl(4130220000563);
         }
         eTitle.text = eTitle.text;
         if(viewStack.selectedIndex == 2)
         {
            runeBagCha.clean();
            runeBagPet.clean();
         }
      }
      
      public function set pageTabRuneAct(param1:HButtonTab) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._515959406pageTabRuneAct;
         if(_loc2_ !== param1)
         {
            this._515959406pageTabRuneAct = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageTabRuneAct",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get needMatSlot1() : Slot
      {
         return this._1827803945needMatSlot1;
      }
      
      [Bindable(event="propertyChange")]
      public function get needMatSlot2() : Slot
      {
         return this._1827803946needMatSlot2;
      }
      
      [Bindable(event="propertyChange")]
      public function get ditu1() : Image
      {
         return this._95595307ditu1;
      }
      
      [Bindable(event="propertyChange")]
      public function get ditu2() : Image
      {
         return this._95595308ditu2;
      }
      
      [Bindable(event="propertyChange")]
      public function get ditu3() : Image
      {
         return this._95595309ditu3;
      }
      
      [Bindable(event="propertyChange")]
      public function get needMatSlot3() : Slot
      {
         return this._1827803947needMatSlot3;
      }
      
      [Bindable(event="propertyChange")]
      public function get needMatSlot4() : Slot
      {
         return this._1827803948needMatSlot4;
      }
      
      [Bindable(event="propertyChange")]
      public function get needMatSlot5() : Slot
      {
         return this._1827803949needMatSlot5;
      }
      
      public function changToOtherTab(param1:int) : void
      {
         pageTabFirst.selectedIndex = param1;
      }
      
      [Bindable(event="propertyChange")]
      public function get suitName() : Label
      {
         return this._1860916424suitName;
      }
      
      [Bindable(event="propertyChange")]
      public function get ditu4() : Image
      {
         return this._95595310ditu4;
      }
      
      public function set HoleSlot12(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1139840415HoleSlot12;
         if(_loc2_ !== param1)
         {
            this._1139840415HoleSlot12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot12",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton1() : Button
      {
         return this._1350446273mysTreButton1;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton2() : Button
      {
         return this._1350446272mysTreButton2;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton3() : Button
      {
         return this._1350446271mysTreButton3;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton4() : Button
      {
         return this._1350446270mysTreButton4;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton5() : Button
      {
         return this._1350446269mysTreButton5;
      }
      
      public function set HoleSlot15(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1139840418HoleSlot15;
         if(_loc2_ !== param1)
         {
            this._1139840418HoleSlot15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot15",_loc2_,param1));
         }
      }
      
      public function set HoleSlot16(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1139840419HoleSlot16;
         if(_loc2_ !== param1)
         {
            this._1139840419HoleSlot16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot16",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton9() : Button
      {
         return this._1350446265mysTreButton9;
      }
      
      public function updateTotalProgress(param1:Object) : void
      {
         var _loc5_:Object = null;
         var _loc6_:Number = NaN;
         var _loc7_:Object = null;
         var _loc8_:Object = null;
         var _loc9_:Number = NaN;
         var _loc10_:Object = null;
         var _loc2_:Number = 0;
         var _loc3_:Number = 0;
         var _loc4_:int = 1;
         while(_loc4_ <= MAX_MYS_KIND)
         {
            _loc5_ = _dm.gameDataIndex[GamePredef.TBL_MYSTRE][_loc4_];
            _loc6_ = 0;
            for each(_loc7_ in _loc5_)
            {
               if(_loc7_)
               {
                  _loc6_++;
               }
            }
            _loc8_ = param1[_loc4_];
            _loc9_ = 0;
            for each(_loc10_ in _loc8_)
            {
               if(_loc10_)
               {
                  _loc9_++;
               }
            }
            (this["property" + _loc4_] as Property).v = _loc9_;
            (this["property" + _loc4_] as Property).m = _loc6_;
            (this["property" + _loc4_] as Property).label = _loc9_ + "/" + _loc6_;
            _loc2_ += _loc6_;
            _loc3_ += _loc9_;
            _loc4_++;
         }
         property0.v = _loc3_;
         property0.m = _loc2_;
         property0.label = _loc3_ + "/" + _loc2_;
         _core.remote.call("getMysTreBuffSimpleData",new Responder(updateMysTreBuff));
      }
      
      public function set HoleSlot14(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1139840417HoleSlot14;
         if(_loc2_ !== param1)
         {
            this._1139840417HoleSlot14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot14",_loc2_,param1));
         }
      }
      
      public function set HoleSlot11(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1139840414HoleSlot11;
         if(_loc2_ !== param1)
         {
            this._1139840414HoleSlot11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot11",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton7() : Button
      {
         return this._1350446267mysTreButton7;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton8() : Button
      {
         return this._1350446266mysTreButton8;
      }
      
      public function set HoleSlot13(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1139840416HoleSlot13;
         if(_loc2_ !== param1)
         {
            this._1139840416HoleSlot13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot13",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get needMatSlot6() : Slot
      {
         return this._1827803950needMatSlot6;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton0() : Button
      {
         return this._1350446274mysTreButton0;
      }
      
      public function set HoleSlot10(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1139840413HoleSlot10;
         if(_loc2_ !== param1)
         {
            this._1139840413HoleSlot10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"HoleSlot10",_loc2_,param1));
         }
      }
      
      public function __listShowCbx_click(param1:MouseEvent) : void
      {
         listShowCbxHandler();
      }
      
      public function initDecoTimer(param1:Object) : void
      {
         _dueObj = param1;
         resetDecoTimer();
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton6() : Button
      {
         return this._1350446268mysTreButton6;
      }
      
      [Bindable(event="propertyChange")]
      public function get runeUp() : Image
      {
         return this._919815307runeUp;
      }
      
      public function addLimitMakeTimes() : void
      {
         _core.remote.call("onGetMysAddTimes",new Responder(onAddLimitMakeTimes));
      }
      
      private function runeIndexChange() : void
      {
         if(viewStackRuneAct.selectedIndex == 1)
         {
            runeBagCha.clean();
            runeBagPet.clean();
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get footSlot() : Slot
      {
         return this._394232716footSlot;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:DecoratePanel = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _DecoratePanel_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_DecoratePanelWatcherSetupUtil");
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
      
      public function ___DecoratePanel_BasicDelayButton4_click(param1:MouseEvent) : void
      {
         makeMysTre();
      }
      
      public function set mysTreShow10(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1093041700mysTreShow10;
         if(_loc2_ !== param1)
         {
            this._1093041700mysTreShow10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow10",_loc2_,param1));
         }
      }
      
      public function set mysTreShow11(param1:MysTreShow) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1093041699mysTreShow11;
         if(_loc2_ !== param1)
         {
            this._1093041699mysTreShow11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreShow11",_loc2_,param1));
         }
      }
      
      public function __mysTreButton11_click(param1:MouseEvent) : void
      {
         btnClickHandler(11);
      }
      
      [Bindable(event="propertyChange")]
      public function get showBag() : BasicGlowButton
      {
         return this._2067262411showBag;
      }
      
      public function set needBindSil(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._889670173needBindSil;
         if(_loc2_ !== param1)
         {
            this._889670173needBindSil = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"needBindSil",_loc2_,param1));
         }
      }
      
      public function set maxLvlInfo(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1720350188maxLvlInfo;
         if(_loc2_ !== param1)
         {
            this._1720350188maxLvlInfo = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"maxLvlInfo",_loc2_,param1));
         }
      }
      
      public function set pageTabPos(param1:HButtonTab) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1297726958pageTabPos;
         if(_loc2_ !== param1)
         {
            this._1297726958pageTabPos = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageTabPos",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get pageTwoCvs() : Canvas
      {
         return this._1318419427pageTwoCvs;
      }
      
      public function __mysTreButton2_click(param1:MouseEvent) : void
      {
         btnClickHandler(2);
      }
      
      [Bindable(event="propertyChange")]
      public function get bottomCb() : CheckBox
      {
         return this._2138061846bottomCb;
      }
      
      public function set mysSilNum(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1852161545mysSilNum;
         if(_loc2_ !== param1)
         {
            this._1852161545mysSilNum = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysSilNum",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get headSlot() : Slot
      {
         return this._1115800578headSlot;
      }
      
      public function set pageTabMysTre(param1:HButtonTab) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1506606598pageTabMysTre;
         if(_loc2_ !== param1)
         {
            this._1506606598pageTabMysTre = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageTabMysTre",_loc2_,param1));
         }
      }
      
      public function listShowCbxHandler() : void
      {
         updateMakeList(_selectedLvl);
      }
      
      public function __mysTreButton7_click(param1:MouseEvent) : void
      {
         btnClickHandler(7);
      }
      
      [Bindable(event="propertyChange")]
      public function get petRunePropBox() : VBox
      {
         return this._1072419793petRunePropBox;
      }
      
      [Bindable(event="propertyChange")]
      public function get showProp1() : Label
      {
         return this._1917234127showProp1;
      }
      
      [Bindable(event="propertyChange")]
      public function get showProp2() : Label
      {
         return this._1917234126showProp2;
      }
      
      private function updatePageTwo() : void
      {
         var _loc1_:Object = _core.player.decoInfo;
         var _loc2_:Number = Number(_loc1_[1]["hid"]);
         var _loc3_:Number = Number(_loc1_[2]["hid"]);
         var _loc4_:Number = Number(_loc1_[3]["hid"]);
         var _loc5_:Number = Number(_loc1_[4]["hid"]);
         var _loc6_:Number = Number(GameData.d[GamePredef.TBL_DECO_HOLE][_loc2_]["level"]);
         var _loc7_:Number = Number(GameData.d[GamePredef.TBL_DECO_HOLE][_loc3_]["level"]);
         var _loc8_:Number = Number(GameData.d[GamePredef.TBL_DECO_HOLE][_loc4_]["level"]);
         var _loc9_:Number = Number(GameData.d[GamePredef.TBL_DECO_HOLE][_loc5_]["level"]);
         hunqi1.source = ResManager.getIconUrl(LEVEL_ICONCODE_1[Math.floor(_loc6_ / 10)]);
         hunqi2.source = ResManager.getIconUrl(LEVEL_ICONCODE_2[Math.floor(_loc7_ / 10)]);
         hunqi3.source = ResManager.getIconUrl(LEVEL_ICONCODE_3[Math.floor(_loc8_ / 10)]);
         hunqi4.source = ResManager.getIconUrl(LEVEL_ICONCODE_4[Math.floor(_loc9_ / 10)]);
         ditu2.source = ResManager.getIconUrl(4130220000562);
         runeSetDitu.source = ResManager.getIconUrl(4130220000564);
         setSelectedPosition(_selectedDecoHole);
         if(runeBag)
         {
            (runeBag as RuneBagComb).update();
         }
      }
      
      public function ___DecoratePanel_BasicGlowButton2_click(param1:MouseEvent) : void
      {
         upRuneLvl();
      }
      
      [Bindable(event="propertyChange")]
      public function get showProp3() : Label
      {
         return this._1917234125showProp3;
      }
      
      [Bindable(event="propertyChange")]
      public function get showProp4() : Label
      {
         return this._1917234124showProp4;
      }
      
      [Bindable(event="propertyChange")]
      public function get skillPt() : Label
      {
         return this._2147320885skillPt;
      }
      
      public function set suitProp0(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1851478496suitProp0;
         if(_loc2_ !== param1)
         {
            this._1851478496suitProp0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"suitProp0",_loc2_,param1));
         }
      }
      
      public function set decoHoleProp1(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1955000865decoHoleProp1;
         if(_loc2_ !== param1)
         {
            this._1955000865decoHoleProp1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoHoleProp1",_loc2_,param1));
         }
      }
      
      public function set decoHoleProp2(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1955000866decoHoleProp2;
         if(_loc2_ !== param1)
         {
            this._1955000866decoHoleProp2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoHoleProp2",_loc2_,param1));
         }
      }
      
      public function set decoHoleProp3(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1955000867decoHoleProp3;
         if(_loc2_ !== param1)
         {
            this._1955000867decoHoleProp3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoHoleProp3",_loc2_,param1));
         }
      }
      
      public function set decoHoleProp4(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1955000868decoHoleProp4;
         if(_loc2_ !== param1)
         {
            this._1955000868decoHoleProp4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoHoleProp4",_loc2_,param1));
         }
      }
      
      public function set suitProp1(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1851478495suitProp1;
         if(_loc2_ !== param1)
         {
            this._1851478495suitProp1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"suitProp1",_loc2_,param1));
         }
      }
      
      public function set upLvlSlot(param1:RuneSlot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1181149659upLvlSlot;
         if(_loc2_ !== param1)
         {
            this._1181149659upLvlSlot = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"upLvlSlot",_loc2_,param1));
         }
      }
      
      public function set mysItemDic(param1:Object) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1558202844mysItemDic;
         if(_loc2_ !== param1)
         {
            this._1558202844mysItemDic = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysItemDic",_loc2_,param1));
         }
      }
      
      public function ___DecoratePanel_DragableCanvas1_creationComplete(param1:FlexEvent) : void
      {
         init();
      }
      
      public function set viewStackDeco(param1:ViewStack) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1124646448viewStackDeco;
         if(_loc2_ !== param1)
         {
            this._1124646448viewStackDeco = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"viewStackDeco",_loc2_,param1));
         }
      }
      
      public function ___DecoratePanel_Button2_click(param1:MouseEvent) : void
      {
         turnHandler(true);
      }
      
      public function set makeListContainer(param1:VBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1703430709makeListContainer;
         if(_loc2_ !== param1)
         {
            this._1703430709makeListContainer = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"makeListContainer",_loc2_,param1));
         }
      }
      
      public function changeToMysBag() : void
      {
         pageTabMysTre.selectedIndex = 2;
      }
      
      public function __makeLabel5_click(param1:MouseEvent) : void
      {
         mysTreMakeClickHandler(5);
      }
      
      [Bindable(event="propertyChange")]
      public function get hunqi2() : Image
      {
         return this._1206094727hunqi2;
      }
      
      [Bindable(event="propertyChange")]
      public function get hunqi3() : Image
      {
         return this._1206094726hunqi3;
      }
      
      [Bindable(event="propertyChange")]
      public function get hunqi4() : Image
      {
         return this._1206094725hunqi4;
      }
      
      [Bindable(event="propertyChange")]
      public function get hasMysSilNum() : Label
      {
         return this._1356668029hasMysSilNum;
      }
      
      public function ___DecoratePanel_Canvas6_click(param1:MouseEvent) : void
      {
         setSelectedPosition(2);
      }
      
      [Bindable(event="propertyChange")]
      public function get decoTitleLb() : Label
      {
         return this._11953281decoTitleLb;
      }
      
      public function set succRate(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2048271806succRate;
         if(_loc2_ !== param1)
         {
            this._2048271806succRate = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"succRate",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get hunqi1() : Image
      {
         return this._1206094728hunqi1;
      }
      
      [Bindable(event="propertyChange")]
      public function get hasRuneExp() : Label
      {
         return this._712098679hasRuneExp;
      }
      
      public function updateMysTreBook(param1:Object) : void
      {
         var _loc2_:int = 1;
         while(_loc2_ <= MAX_MYS_KIND)
         {
            (this["mysTreShow" + _loc2_] as MysTreShow).updateView(param1);
            _loc2_++;
         }
         updateTotalProgress(param1);
      }
      
      public function set hasSilver(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._282560953hasSilver;
         if(_loc2_ !== param1)
         {
            this._282560953hasSilver = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"hasSilver",_loc2_,param1));
         }
      }
      
      public function set runeBagPetUp(param1:RuneBagUpLvl) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2010376780runeBagPetUp;
         if(_loc2_ !== param1)
         {
            this._2010376780runeBagPetUp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"runeBagPetUp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get chaRunePropBox() : VBox
      {
         return this._2127905646chaRunePropBox;
      }
      
      [Bindable(event="propertyChange")]
      public function get limitMakeTimes() : int
      {
         return this._380408707limitMakeTimes;
      }
      
      [Bindable(event="propertyChange")]
      public function get nameImage2() : Image
      {
         return this._1041132382nameImage2;
      }
      
      private function _DecoratePanel_ClassFactory1_c() : ClassFactory
      {
         var _loc1_:ClassFactory = new ClassFactory();
         _loc1_.generator = RuneItemRenderer;
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get putMatSlot3() : Slot
      {
         return this._223261860putMatSlot3;
      }
      
      [Bindable(event="propertyChange")]
      public function get putMatSlot4() : Slot
      {
         return this._223261861putMatSlot4;
      }
      
      public function updateMysTreShow(param1:Number, param2:Object) : void
      {
         (this["mysTreShow" + param1] as MysTreShow).updateView(param2);
      }
      
      [Bindable(event="propertyChange")]
      public function get putMatSlot6() : Slot
      {
         return this._223261863putMatSlot6;
      }
      
      [Bindable(event="propertyChange")]
      public function get putMatSlot1() : Slot
      {
         return this._223261858putMatSlot1;
      }
      
      private function hideDecoShow(param1:int) : void
      {
         var _loc2_:Object = _core.player.decoInfo;
         if(Number(_loc2_[param1]["isShow"]))
         {
            trace("隐藏形象");
            _core.remote.call("hideDecoShow",new Responder(updateDecoInfo),param1);
         }
         else
         {
            trace("显示形象");
            _core.remote.call("showDecoShow",new Responder(updateDecoInfo),param1);
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get putMatSlot5() : Slot
      {
         return this._223261862putMatSlot5;
      }
      
      [Bindable(event="propertyChange")]
      public function get viewHolder() : UIComponent
      {
         return this._2113119409viewHolder;
      }
      
      [Bindable(event="propertyChange")]
      public function get propTitle() : Label
      {
         return this._738577227propTitle;
      }
      
      public function __viewStackRuneAct_change(param1:IndexChangedEvent) : void
      {
         runeIndexChange();
      }
      
      [Bindable(event="propertyChange")]
      public function get putMatSlot2() : Slot
      {
         return this._223261859putMatSlot2;
      }
      
      public function set headCb(param1:CheckBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1221271969headCb;
         if(_loc2_ !== param1)
         {
            this._1221271969headCb = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"headCb",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton10() : Button
      {
         return this._1085838545mysTreButton10;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreButton11() : Button
      {
         return this._1085838546mysTreButton11;
      }
      
      public function __headSel2_change(param1:ListEvent) : void
      {
         changeShowLvl(2);
      }
      
      public function updateViewDeco() : void
      {
         this.updatePageOne();
         this.updatePageTwo();
      }
      
      public function resolveMysTre() : void
      {
         if(!ToolKit.isEmptyObject(mysItemDic))
         {
            _core.remote.call("mysTreObjResolve",null,mysItemDic);
         }
      }
      
      public function set mysDisplay(param1:ViewStack) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2002617733mysDisplay;
         if(_loc2_ !== param1)
         {
            this._2002617733mysDisplay = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysDisplay",_loc2_,param1));
         }
      }
      
      private function updateDecoRuneProp(param1:int) : void
      {
         var _loc6_:Number = NaN;
         var _loc7_:Object = null;
         var _loc8_:Number = NaN;
         var _loc9_:Object = null;
         var _loc10_:* = undefined;
         var _loc11_:Label = null;
         var _loc2_:Object = _core.player.decoInfo;
         var _loc3_:Object = {};
         var _loc4_:Object = _loc2_[_selectedDecoHole];
         var _loc5_:int = 1;
         while(_loc5_ <= 8)
         {
            if(param1 == 1)
            {
               _loc6_ = Number(_loc4_["r" + (2 * _loc5_ - 1)]);
               _loc7_ = GameData.d[GamePredef.TBL_DECO_RUNE][_loc6_];
               if(_loc7_)
               {
                  _loc3_[Number(_loc7_["propType"])] = Number(_loc7_["propNum"]);
               }
            }
            else
            {
               _loc8_ = Number(_loc4_["r" + 2 * _loc5_]);
               _loc9_ = GameData.d[GamePredef.TBL_DECO_RUNE][_loc8_];
               if(_loc9_)
               {
                  _loc3_[Number(_loc9_["propType"])] = Number(_loc9_["propNum"]);
               }
            }
            _loc5_++;
         }
         if(param1 == 1)
         {
            if(chaRunePropBox.numChildren)
            {
               chaRunePropBox.removeAllChildren();
            }
            for(_loc10_ in _loc3_)
            {
               _loc11_ = new Label();
               _loc11_.setStyle("color",16777215);
               switch(_loc10_)
               {
                  case 1:
                  case 4:
                  case 5:
                  case 6:
                  case 7:
                  case 11:
                     _loc11_.text = Language.TIPPROP_S[_loc10_] + _loc3_[_loc10_];
                     break;
                  case 8:
                  case 9:
                  case 13:
                  case 14:
                  case 31:
                  case 32:
                  case 58:
                  case 61:
                     _loc11_.text = Language.TIPPROP_S[_loc10_] + _loc3_[_loc10_] / 10000;
                     break;
                  case 34:
                  case 59:
                  case 60:
                  case 62:
                  case 63:
                  case 71:
                     _loc11_.text = Language.TIPPROP_S[_loc10_] + _loc3_[_loc10_] / 100 + "%";
               }
               chaRunePropBox.addChild(_loc11_);
            }
         }
         else
         {
            if(petRunePropBox.numChildren)
            {
               petRunePropBox.removeAllChildren();
            }
            for(_loc10_ in _loc3_)
            {
               _loc11_ = new Label();
               _loc11_.setStyle("color",16777215);
               switch(_loc10_)
               {
                  case 1:
                  case 4:
                  case 5:
                  case 6:
                  case 7:
                  case 11:
                     _loc11_.text = Language.TIPPROP_S[_loc10_] + _loc3_[_loc10_];
                     break;
                  case 8:
                  case 9:
                  case 13:
                  case 14:
                  case 31:
                  case 32:
                  case 58:
                  case 61:
                     _loc11_.text = Language.TIPPROP_S[_loc10_] + _loc3_[_loc10_] / 10000;
                     break;
                  case 34:
                  case 59:
                  case 60:
                  case 62:
                  case 63:
                  case 71:
                     _loc11_.text = Language.TIPPROP_S[_loc10_] + _loc3_[_loc10_] / 100 + "%";
               }
               petRunePropBox.addChild(_loc11_);
            }
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get property0() : Property
      {
         return this._722608901property0;
      }
      
      [Bindable(event="propertyChange")]
      public function get property1() : Property
      {
         return this._722608900property1;
      }
      
      [Bindable(event="propertyChange")]
      public function get property2() : Property
      {
         return this._722608899property2;
      }
      
      [Bindable(event="propertyChange")]
      public function get property4() : Property
      {
         return this._722608897property4;
      }
      
      [Bindable(event="propertyChange")]
      public function get property5() : Property
      {
         return this._722608896property5;
      }
      
      public function set linkProp(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1194080893linkProp;
         if(_loc2_ !== param1)
         {
            this._1194080893linkProp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"linkProp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get property7() : Property
      {
         return this._722608894property7;
      }
      
      [Bindable(event="propertyChange")]
      public function get property8() : Property
      {
         return this._722608893property8;
      }
      
      public function __lightCb_click(param1:MouseEvent) : void
      {
         hideDecoShow(2);
      }
      
      [Bindable(event="propertyChange")]
      public function get property6() : Property
      {
         return this._722608895property6;
      }
      
      [Bindable(event="propertyChange")]
      public function get property9() : Property
      {
         return this._722608892property9;
      }
      
      [Bindable(event="propertyChange")]
      public function get property3() : Property
      {
         return this._722608898property3;
      }
      
      public function init() : void
      {
         trace("魂器主面板创建完毕----------");
         updateView();
         _loadCid = _core.cid;
         DecorateLogic.decoProxy.addEventListener(DecoEvent.DECO_CHANGE,decoChangeHandler);
      }
      
      public function set runeBagChaUp(param1:RuneBagUpLvl) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1998442121runeBagChaUp;
         if(_loc2_ !== param1)
         {
            this._1998442121runeBagChaUp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"runeBagChaUp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get upLvlExp() : Label
      {
         return this._654621974upLvlExp;
      }
      
      public function set viewStackRuneAct(param1:ViewStack) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._689401195viewStackRuneAct;
         if(_loc2_ !== param1)
         {
            this._689401195viewStackRuneAct = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"viewStackRuneAct",_loc2_,param1));
         }
      }
      
      public function updateMysChipBagPanel(param1:Object) : void
      {
         var _loc3_:Object = null;
         var _loc4_:int = 0;
         var _loc5_:Object = null;
         var _loc6_:ArrayCollection = null;
         var _loc7_:Object = null;
         var _loc8_:Sort = null;
         var _loc9_:Sort = null;
         var _loc10_:Number = NaN;
         var _loc11_:Object = null;
         var _loc12_:Object = null;
         var _loc13_:Sort = null;
         var _loc14_:int = 0;
         var _loc15_:Object = null;
         var _loc16_:Object = null;
         var _loc17_:int = 0;
         var _loc18_:Object = null;
         var _loc19_:Object = null;
         var _loc20_:Number = NaN;
         var _loc21_:Number = NaN;
         var _loc22_:Object = null;
         var _loc23_:Object = null;
         var _loc24_:Object = null;
         var _loc2_:Object = {};
         for each(_loc3_ in param1)
         {
            _loc2_[int(_loc3_["chipId"])] = int(_loc3_["num"]);
         }
         _loc4_ = 1;
         _loc5_ = {};
         _loc6_ = new ArrayCollection();
         _loc7_ = _dm.gameDataIndex[GamePredef.TBL_DECO_RUNE][_loc4_];
         _loc8_ = new Sort();
         _loc8_.fields = [new SortField("quality",false,false,true)];
         _loc9_ = new Sort();
         _loc9_.fields = [new SortField("type",false,false,true)];
         _loc10_ = 0;
         for each(_loc11_ in _loc7_)
         {
            _loc14_ = int(_loc11_["kind"]);
            _loc15_ = _loc11_["chipId"];
            if(_loc2_[_loc15_])
            {
               _loc19_ = GameData.d[GamePredef.TBL_RUNE_CHIP][_loc15_];
               _loc20_ = Number(_loc19_["num"]);
               _loc21_ = Number(_loc2_[_loc15_]);
               _loc10_ = Math.floor(_loc21_ / _loc20_);
            }
            else
            {
               _loc10_ = 0;
            }
            if(!_loc5_[_loc14_])
            {
               _loc22_ = {};
               _loc22_.kindNum = 0;
               _loc22_.kind = _loc14_;
               _loc22_.name = Language.DECORATE_PANEL[21][_loc14_ - 1];
               _loc22_.children = new ArrayCollection();
               (_loc22_.children as ArrayCollection).sort = _loc8_;
               _loc6_.addItem(_loc22_);
               _loc5_[_loc14_] = _loc22_;
            }
            _loc16_ = _loc5_[_loc14_];
            _loc16_.kindNum = Number(_loc16_.kindNum) + _loc10_;
            _loc17_ = int(_loc11_["qulity"]);
            if(!_loc5_[_loc14_][_loc17_])
            {
               _loc23_ = {};
               _loc23_.qualityNum = 0;
               _loc23_.quality = _loc17_;
               _loc23_.name = Language.DECORATE_PANEL[60][_loc17_ - 1];
               _loc23_.children = new ArrayCollection();
               (_loc23_.children as ArrayCollection).sort = _loc9_;
               (_loc16_.children as ArrayCollection).addItem(_loc23_);
               _loc5_[_loc14_][_loc17_] = _loc23_;
            }
            _loc18_ = _loc5_[_loc14_][_loc17_];
            _loc18_.qualityNum = Number(_loc18_.qualityNum) + _loc10_;
            _loc11_.itemNum = _loc10_;
            (_loc18_.children as ArrayCollection).addItem(_loc11_);
         }
         for each(_loc12_ in _loc6_)
         {
            if(Boolean(_loc12_) && _loc12_.hasOwnProperty("children"))
            {
               _loc24_ = _loc12_.children;
               if((Boolean(_loc24_)) && _loc24_ is ICollectionView)
               {
                  (_loc24_ as ICollectionView).refresh();
               }
            }
         }
         _loc13_ = new Sort();
         _loc13_.fields = [new SortField("kind",false,false,true)];
         _loc6_.sort = _loc9_;
         _loc6_.refresh();
         illustrateTree.dataProvider = _loc6_;
         _loc8_ = null;
         _loc9_ = null;
         _loc13_ = null;
         runeChipBag.chipBagData = param1;
         runeChipBag.updateView();
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreProp3() : VBox
      {
         return this._869016272mysTreProp3;
      }
      
      public function ___DecoratePanel_BasicDelayButton2_click(param1:MouseEvent) : void
      {
         addDecoHoleLvlTenTimes();
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreProp1() : VBox
      {
         return this._869016274mysTreProp1;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysTreProp2() : VBox
      {
         return this._869016273mysTreProp2;
      }
      
      public function recipeClickHandler(param1:int) : void
      {
         var _loc3_:* = undefined;
         var _loc4_:Object = null;
         var _loc5_:Array = null;
         var _loc6_:int = 0;
         var _loc7_:* = undefined;
         var _loc8_:int = 0;
         var _loc9_:int = 0;
         var _loc10_:int = 0;
         var _loc11_:Object = null;
         var _loc12_:Slot = null;
         _selectRecipe = param1;
         var _loc2_:Array = makeListContainer.getChildren();
         for each(_loc3_ in _loc2_)
         {
            if(_loc3_.name == "bgLabel" + param1)
            {
               _loc3_.labelSelected = true;
            }
            else
            {
               _loc3_.labelSelected = false;
            }
         }
         _loc4_ = GameData.d[GamePredef.TBL_MYSTRE_RECIPE][param1];
         _loc5_ = [];
         _loc6_ = 1;
         while(_loc6_ <= 6)
         {
            _loc8_ = int(_loc4_["t" + _loc6_]);
            _loc9_ = int(_loc4_["n" + _loc6_]);
            _loc10_ = int(_loc4_["q" + _loc6_]);
            if(_loc8_)
            {
               _loc11_ = {
                  "t":_loc8_,
                  "n":_loc9_,
                  "q":_loc10_
               };
               _loc5_.push(_loc11_);
            }
            _loc6_++;
         }
         for(_loc7_ in _loc5_)
         {
            _loc12_ = this["needMatSlot" + (int(_loc7_) + 1)] as Slot;
            _loc12_.clean();
            _loc12_.slotType = Slot.SLOT_MYSTRE;
            _loc12_.type = GamePredef.TBL_ITEM_TEMPLATE;
            _loc12_.quality = _loc5_[_loc7_]["q"];
            _loc12_.giid = _loc5_[_loc7_]["t"];
            _loc12_.stackNum = _loc5_[_loc7_]["n"];
         }
         makeOutputLabel.htmlText = "<font color=\'#00FF00\'>" + _loc4_["name"] + "</font>" + Language.DECORATE_PANEL[81];
         putMaterialIn();
      }
      
      public function __mysTreButton0_click(param1:MouseEvent) : void
      {
         btnClickHandler(0);
      }
      
      public function set property10(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._926039372property10;
         if(_loc2_ !== param1)
         {
            this._926039372property10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property10",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get buttonContainer() : VBox
      {
         return this._367345007buttonContainer;
      }
      
      public function set property11(param1:Property) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._926039371property11;
         if(_loc2_ !== param1)
         {
            this._926039371property11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"property11",_loc2_,param1));
         }
      }
      
      private function updatePageThree() : void
      {
         _core.remote.call("getRuneBagData",new Responder(onRuneBagUpdate),_core.cid);
      }
      
      public function set bottomSlot(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1682576695bottomSlot;
         if(_loc2_ !== param1)
         {
            this._1682576695bottomSlot = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"bottomSlot",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get pageTabRuneAct() : HButtonTab
      {
         return this._515959406pageTabRuneAct;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot10() : RuneSlot
      {
         return this._1139840413HoleSlot10;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot11() : RuneSlot
      {
         return this._1139840414HoleSlot11;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot12() : RuneSlot
      {
         return this._1139840415HoleSlot12;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot14() : RuneSlot
      {
         return this._1139840417HoleSlot14;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot15() : RuneSlot
      {
         return this._1139840418HoleSlot15;
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot16() : RuneSlot
      {
         return this._1139840419HoleSlot16;
      }
      
      public function updateLimitMakeTimes(param1:Object) : *
      {
         if(param1)
         {
            limitMakeTimes = param1["n"];
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get HoleSlot13() : RuneSlot
      {
         return this._1139840416HoleSlot13;
      }
      
      public function __mysTreButton5_click(param1:MouseEvent) : void
      {
         btnClickHandler(5);
      }
      
      public function set pageTabRune(param1:HButtonTab) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1574895328pageTabRune;
         if(_loc2_ !== param1)
         {
            this._1574895328pageTabRune = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageTabRune",_loc2_,param1));
         }
      }
      
      public function set viewStack(param1:ViewStack) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1584105757viewStack;
         if(_loc2_ !== param1)
         {
            this._1584105757viewStack = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"viewStack",_loc2_,param1));
         }
      }
      
      public function set pageTabRuneResolve(param1:HButtonTab) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._527458580pageTabRuneResolve;
         if(_loc2_ !== param1)
         {
            this._527458580pageTabRuneResolve = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageTabRuneResolve",_loc2_,param1));
         }
      }
      
      public function set nexLvlProp1(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._785164563nexLvlProp1;
         if(_loc2_ !== param1)
         {
            this._785164563nexLvlProp1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nexLvlProp1",_loc2_,param1));
         }
      }
      
      public function set nexLvlProp2(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._785164562nexLvlProp2;
         if(_loc2_ !== param1)
         {
            this._785164562nexLvlProp2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nexLvlProp2",_loc2_,param1));
         }
      }
      
      public function set nexLvlProp4(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._785164560nexLvlProp4;
         if(_loc2_ !== param1)
         {
            this._785164560nexLvlProp4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nexLvlProp4",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get needBindSil() : Label
      {
         return this._889670173needBindSil;
      }
      
      public function set nexLvlProp3(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._785164561nexLvlProp3;
         if(_loc2_ !== param1)
         {
            this._785164561nexLvlProp3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nexLvlProp3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get pageTabPos() : HButtonTab
      {
         return this._1297726958pageTabPos;
      }
      
      [Bindable(event="propertyChange")]
      public function get maxLvlInfo() : Label
      {
         return this._1720350188maxLvlInfo;
      }
      
      public function __makeLabel3_click(param1:MouseEvent) : void
      {
         mysTreMakeClickHandler(3);
      }
      
      public function ___DecoratePanel_BasicGlowButton5_click(param1:MouseEvent) : void
      {
         changToOtherTab(1);
      }
      
      [Bindable(event="propertyChange")]
      public function get pageTabMysTre() : HButtonTab
      {
         return this._1506606598pageTabMysTre;
      }
      
      public function set name3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._104584968name3;
         if(_loc2_ !== param1)
         {
            this._104584968name3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"name3",_loc2_,param1));
         }
      }
      
      public function set name4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._104584969name4;
         if(_loc2_ !== param1)
         {
            this._104584969name4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"name4",_loc2_,param1));
         }
      }
      
      public function set name1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._104584966name1;
         if(_loc2_ !== param1)
         {
            this._104584966name1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"name1",_loc2_,param1));
         }
      }
      
      public function set name2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._104584967name2;
         if(_loc2_ !== param1)
         {
            this._104584967name2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"name2",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get suitProp0() : Label
      {
         return this._1851478496suitProp0;
      }
      
      [Bindable(event="propertyChange")]
      public function get suitProp1() : Label
      {
         return this._1851478495suitProp1;
      }
      
      [Bindable(event="propertyChange")]
      public function get upLvlSlot() : RuneSlot
      {
         return this._1181149659upLvlSlot;
      }
      
      [Bindable(event="propertyChange")]
      public function get mysItemDic() : Object
      {
         return this._1558202844mysItemDic;
      }
      
      [Bindable(event="propertyChange")]
      public function get viewStackDeco() : ViewStack
      {
         return this._1124646448viewStackDeco;
      }
      
      [Bindable(event="propertyChange")]
      public function get hasSilver() : Label
      {
         return this._282560953hasSilver;
      }
      
      public function set needMatSlot1(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1827803945needMatSlot1;
         if(_loc2_ !== param1)
         {
            this._1827803945needMatSlot1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"needMatSlot1",_loc2_,param1));
         }
      }
      
      public function set needMatSlot2(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1827803946needMatSlot2;
         if(_loc2_ !== param1)
         {
            this._1827803946needMatSlot2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"needMatSlot2",_loc2_,param1));
         }
      }
      
      public function set ditu1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._95595307ditu1;
         if(_loc2_ !== param1)
         {
            this._95595307ditu1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ditu1",_loc2_,param1));
         }
      }
      
      public function set ditu2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._95595308ditu2;
         if(_loc2_ !== param1)
         {
            this._95595308ditu2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ditu2",_loc2_,param1));
         }
      }
      
      public function set ditu3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._95595309ditu3;
         if(_loc2_ !== param1)
         {
            this._95595309ditu3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ditu3",_loc2_,param1));
         }
      }
      
      public function set needMatSlot3(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1827803947needMatSlot3;
         if(_loc2_ !== param1)
         {
            this._1827803947needMatSlot3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"needMatSlot3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get headCb() : CheckBox
      {
         return this._1221271969headCb;
      }
      
      public function set needMatSlot5(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1827803949needMatSlot5;
         if(_loc2_ !== param1)
         {
            this._1827803949needMatSlot5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"needMatSlot5",_loc2_,param1));
         }
      }
      
      public function set ditu4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._95595310ditu4;
         if(_loc2_ !== param1)
         {
            this._95595310ditu4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ditu4",_loc2_,param1));
         }
      }
      
      public function set needMatSlot4(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1827803948needMatSlot4;
         if(_loc2_ !== param1)
         {
            this._1827803948needMatSlot4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"needMatSlot4",_loc2_,param1));
         }
      }
      
      private function addDecoHoleLvl() : void
      {
         _core.remote.call("addDecoHoleLevel",new Responder(updateDecoInfo),_selectedDecoHole);
      }
      
      public function set suitName(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1860916424suitName;
         if(_loc2_ !== param1)
         {
            this._1860916424suitName = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"suitName",_loc2_,param1));
         }
      }
      
      public function set mysTreButton0(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1350446274mysTreButton0;
         if(_loc2_ !== param1)
         {
            this._1350446274mysTreButton0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton0",_loc2_,param1));
         }
      }
      
      public function set mysTreButton1(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1350446273mysTreButton1;
         if(_loc2_ !== param1)
         {
            this._1350446273mysTreButton1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton1",_loc2_,param1));
         }
      }
      
      public function set mysTreButton3(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1350446271mysTreButton3;
         if(_loc2_ !== param1)
         {
            this._1350446271mysTreButton3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton3",_loc2_,param1));
         }
      }
      
      public function set mysTreButton4(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1350446270mysTreButton4;
         if(_loc2_ !== param1)
         {
            this._1350446270mysTreButton4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton4",_loc2_,param1));
         }
      }
      
      public function set mysTreButton5(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1350446269mysTreButton5;
         if(_loc2_ !== param1)
         {
            this._1350446269mysTreButton5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton5",_loc2_,param1));
         }
      }
      
      public function set mysTreButton2(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1350446272mysTreButton2;
         if(_loc2_ !== param1)
         {
            this._1350446272mysTreButton2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton2",_loc2_,param1));
         }
      }
      
      public function set mysTreButton6(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1350446268mysTreButton6;
         if(_loc2_ !== param1)
         {
            this._1350446268mysTreButton6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton6",_loc2_,param1));
         }
      }
      
      public function set needMatSlot6(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1827803950needMatSlot6;
         if(_loc2_ !== param1)
         {
            this._1827803950needMatSlot6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"needMatSlot6",_loc2_,param1));
         }
      }
      
      public function set mysTreButton8(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1350446266mysTreButton8;
         if(_loc2_ !== param1)
         {
            this._1350446266mysTreButton8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton8",_loc2_,param1));
         }
      }
      
      public function set needSilver(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1343160509needSilver;
         if(_loc2_ !== param1)
         {
            this._1343160509needSilver = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"needSilver",_loc2_,param1));
         }
      }
      
      public function __headSel4_change(param1:ListEvent) : void
      {
         changeShowLvl(4);
      }
      
      public function set makeLabel1(param1:BackgroundLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._39561035makeLabel1;
         if(_loc2_ !== param1)
         {
            this._39561035makeLabel1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"makeLabel1",_loc2_,param1));
         }
      }
      
      public function set makeLabel2(param1:BackgroundLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._39561036makeLabel2;
         if(_loc2_ !== param1)
         {
            this._39561036makeLabel2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"makeLabel2",_loc2_,param1));
         }
      }
      
      public function set mysTreButton7(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1350446267mysTreButton7;
         if(_loc2_ !== param1)
         {
            this._1350446267mysTreButton7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton7",_loc2_,param1));
         }
      }
      
      public function set makeLabel3(param1:BackgroundLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._39561037makeLabel3;
         if(_loc2_ !== param1)
         {
            this._39561037makeLabel3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"makeLabel3",_loc2_,param1));
         }
      }
      
      public function set mysTreButton9(param1:Button) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1350446265mysTreButton9;
         if(_loc2_ !== param1)
         {
            this._1350446265mysTreButton9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"mysTreButton9",_loc2_,param1));
         }
      }
      
      public function set makeLabel6(param1:BackgroundLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._39561040makeLabel6;
         if(_loc2_ !== param1)
         {
            this._39561040makeLabel6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"makeLabel6",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get runeBagChaUp() : RuneBagUpLvl
      {
         return this._1998442121runeBagChaUp;
      }
      
      public function set makeLabel4(param1:BackgroundLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._39561038makeLabel4;
         if(_loc2_ !== param1)
         {
            this._39561038makeLabel4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"makeLabel4",_loc2_,param1));
         }
      }
      
      public function set makeLabel5(param1:BackgroundLabel) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._39561039makeLabel5;
         if(_loc2_ !== param1)
         {
            this._39561039makeLabel5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"makeLabel5",_loc2_,param1));
         }
      }
      
      public function set runeBagCha(param1:RuneClickBag) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2085068978runeBagCha;
         if(_loc2_ !== param1)
         {
            this._2085068978runeBagCha = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"runeBagCha",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get pageTabRune() : HButtonTab
      {
         return this._1574895328pageTabRune;
      }
      
      [Bindable(event="propertyChange")]
      public function get viewStack() : ViewStack
      {
         return this._1584105757viewStack;
      }
      
      public function set runeUp(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._919815307runeUp;
         if(_loc2_ !== param1)
         {
            this._919815307runeUp = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"runeUp",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get pageTabRuneResolve() : HButtonTab
      {
         return this._527458580pageTabRuneResolve;
      }
      
      [Bindable(event="propertyChange")]
      public function get nexLvlProp1() : Label
      {
         return this._785164563nexLvlProp1;
      }
      
      [Bindable(event="propertyChange")]
      public function get nexLvlProp2() : Label
      {
         return this._785164562nexLvlProp2;
      }
      
      [Bindable(event="propertyChange")]
      public function get nexLvlProp3() : Label
      {
         return this._785164561nexLvlProp3;
      }
      
      public function ___DecoratePanel_BasicDelayButton5_click(param1:MouseEvent) : void
      {
         changeToMysBag();
      }
      
      public function __viewStack_creationComplete(param1:FlexEvent) : void
      {
         viewStackComp();
      }
      
      [Bindable(event="propertyChange")]
      public function get nexLvlProp4() : Label
      {
         return this._785164560nexLvlProp4;
      }
      
      [Bindable(event="propertyChange")]
      public function get name1() : Image
      {
         return this._104584966name1;
      }
      
      [Bindable(event="propertyChange")]
      public function get name2() : Image
      {
         return this._104584967name2;
      }
      
      [Bindable(event="propertyChange")]
      public function get name3() : Image
      {
         return this._104584968name3;
      }
      
      [Bindable(event="propertyChange")]
      public function get name4() : Image
      {
         return this._104584969name4;
      }
      
      public function set runeChipBag(param1:RuneChipBag) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._878430082runeChipBag;
         if(_loc2_ !== param1)
         {
            this._878430082runeChipBag = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"runeChipBag",_loc2_,param1));
         }
      }
      
      public function set footSlot(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._394232716footSlot;
         if(_loc2_ !== param1)
         {
            this._394232716footSlot = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"footSlot",_loc2_,param1));
         }
      }
      
      public function __mysTreButton3_click(param1:MouseEvent) : void
      {
         btnClickHandler(3);
      }
      
      [Bindable(event="propertyChange")]
      public function get needSilver() : Label
      {
         return this._1343160509needSilver;
      }
      
      [Bindable(event="propertyChange")]
      public function get makeLabel1() : BackgroundLabel
      {
         return this._39561035makeLabel1;
      }
      
      [Bindable(event="propertyChange")]
      public function get makeLabel2() : BackgroundLabel
      {
         return this._39561036makeLabel2;
      }
      
      [Bindable(event="propertyChange")]
      public function get makeLabel3() : BackgroundLabel
      {
         return this._39561037makeLabel3;
      }
      
      [Bindable(event="propertyChange")]
      public function get makeLabel6() : BackgroundLabel
      {
         return this._39561040makeLabel6;
      }
      
      public function set makeOutputLabel(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1031721051makeOutputLabel;
         if(_loc2_ !== param1)
         {
            this._1031721051makeOutputLabel = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"makeOutputLabel",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get makeLabel4() : BackgroundLabel
      {
         return this._39561038makeLabel4;
      }
      
      [Bindable(event="propertyChange")]
      public function get makeLabel5() : BackgroundLabel
      {
         return this._39561039makeLabel5;
      }
      
      public function set decoDis1(param1:DecorateDisplay) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._569860016decoDis1;
         if(_loc2_ !== param1)
         {
            this._569860016decoDis1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoDis1",_loc2_,param1));
         }
      }
      
      public function set decoDis2(param1:DecorateDisplay) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._569860017decoDis2;
         if(_loc2_ !== param1)
         {
            this._569860017decoDis2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoDis2",_loc2_,param1));
         }
      }
      
      public function set decoDis3(param1:DecorateDisplay) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._569860018decoDis3;
         if(_loc2_ !== param1)
         {
            this._569860018decoDis3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoDis3",_loc2_,param1));
         }
      }
      
      public function set decoDis0(param1:DecorateDisplay) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._569860015decoDis0;
         if(_loc2_ !== param1)
         {
            this._569860015decoDis0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoDis0",_loc2_,param1));
         }
      }
      
      public function onAddLimitMakeTimes(param1:Object) : void
      {
         var i:int;
         var needMoney:Number;
         var obj:Object = param1;
         var func:Function = function(param1:CloseEvent):void
         {
            if(param1.detail == Alert.YES)
            {
               _core.remote.call("addLimitMakeTimes",new Responder(updateLimitMakeTimes));
            }
         };
         var addTimes:Number = Number(obj["n"]);
         var lastAddTime:String = obj["t"];
         var nowTimemillis:Number = new Date().getTime() + _core.timeLag + TimeUtil.timeOSOffSet;
         var now:Date = new Date(nowTimemillis);
         var nDate:Number = now.getDate();
         var nMonth:Number = now.getMonth();
         var nowStr:String = nMonth + "|" + nDate;
         if(nowStr != lastAddTime)
         {
            addTimes = 0;
         }
         needMoney = 0;
         i = 0;
         while(i < 6)
         {
            if(addTimes < MYS_TRE_ADD_TIMES_GOLD[i][0])
            {
               needMoney = Number(MYS_TRE_ADD_TIMES_GOLD[i][1]);
               break;
            }
            i++;
         }
         if(needMoney)
         {
            Alert.show(Language.DECORATE_PANEL[64].toString().replace("{num}",needMoney),"",Alert.YES | Alert.NO,null,func);
         }
         else
         {
            Alert.show(Language.DECORATE_PANEL[65]);
         }
      }
      
      public function __mysTreButton8_click(param1:MouseEvent) : void
      {
         btnClickHandler(8);
      }
      
      public function makeMysTre() : void
      {
         var _loc2_:Object = null;
         var _loc3_:Object = null;
         var _loc4_:int = 0;
         var _loc5_:Object = null;
         var _loc1_:Object = GameData.d[GamePredef.TBL_MYSTRE_RECIPE][_selectRecipe];
         if(_loc1_)
         {
            if(canMake())
            {
               _loc2_ = {};
               _loc3_ = {};
               _loc4_ = 1;
               while(_loc4_ <= 6)
               {
                  if(this["putMatSlot" + _loc4_].slotData)
                  {
                     _loc5_ = {};
                     _loc5_.idx = this["putMatSlot" + _loc4_].slotData.id;
                     _loc2_[_loc4_] = _loc5_;
                     _loc3_[_loc4_] = this["putMatSlot" + _loc4_].stackNum;
                  }
                  _loc4_++;
               }
               _core.remote.call("makeMysTre",null,_selectRecipe,_loc2_,_loc3_);
            }
            else
            {
               Alert.show(Language.DECORATE_PANEL[82]);
            }
         }
      }
      
      public function ___DecoratePanel_BasicGlowButton3_click(param1:MouseEvent) : void
      {
         putMaterialIn();
      }
      
      private function upRuneLvl() : void
      {
         _core.remote.call("runeUpLvl",new Responder(onRuneBagUpdate));
      }
      
      public function set decoDis4(param1:DecorateDisplay) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._569860019decoDis4;
         if(_loc2_ !== param1)
         {
            this._569860019decoDis4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"decoDis4",_loc2_,param1));
         }
      }
      
      public function __makeLabel1_click(param1:MouseEvent) : void
      {
         mysTreMakeClickHandler(1);
      }
      
      [Bindable(event="propertyChange")]
      public function get runeBagCha() : RuneClickBag
      {
         return this._2085068978runeBagCha;
      }
      
      public function __headCb_click(param1:MouseEvent) : void
      {
         hideDecoShow(1);
      }
      
      [Bindable(event="propertyChange")]
      public function get runeChipBag() : RuneChipBag
      {
         return this._878430082runeChipBag;
      }
      
      public function set showBag(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2067262411showBag;
         if(_loc2_ !== param1)
         {
            this._2067262411showBag = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"showBag",_loc2_,param1));
         }
      }
      
      public function set runeBagPet(param1:RuneClickBag) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2085056559runeBagPet;
         if(_loc2_ !== param1)
         {
            this._2085056559runeBagPet = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"runeBagPet",_loc2_,param1));
         }
      }
      
      public function updateMakeList(param1:int) : void
      {
         var _loc4_:* = undefined;
         var _loc5_:int = 0;
         var _loc6_:BackgroundLabel = null;
         var _loc2_:Object = _mysMakeData["learnedRec"];
         if(makeListContainer.numChildren > 0)
         {
            makeListContainer.removeAllChildren();
         }
         var _loc3_:Object = _dm.gameDataIndex[GamePredef.TBL_MYSTRE_RECIPE][param1];
         for each(_loc4_ in _loc3_)
         {
            _loc5_ = int(_loc4_["id"]);
            if(listShowCbx.selected)
            {
               if(_loc2_[_loc5_])
               {
                  _loc6_ = new BackgroundLabel();
                  _loc6_.labelWidth = 115;
                  _loc6_.labelText = _loc4_["name"];
                  makeListContainer.addChild(_loc6_);
                  _loc6_.setLabelColor(16777215);
                  _loc6_.recipeId = _loc5_;
                  _loc6_.name = "bgLabel" + _loc5_;
                  _loc6_.clickCall = recipeClickHandler;
               }
            }
            else if(_loc2_[_loc5_])
            {
               _loc6_ = new BackgroundLabel();
               _loc6_.labelWidth = 115;
               _loc6_.labelText = _loc4_["name"];
               makeListContainer.addChild(_loc6_);
               _loc6_.setLabelColor(16777215);
               _loc6_.recipeId = _loc5_;
               _loc6_.name = "bgLabel" + _loc5_;
               _loc6_.clickCall = recipeClickHandler;
            }
            else
            {
               _loc6_ = new BackgroundLabel();
               _loc6_.labelWidth = 115;
               _loc6_.labelText = _loc4_["name"];
               makeListContainer.addChild(_loc6_);
               _loc6_.setLabelColor(16711680);
               _loc6_.recipeId = _loc5_;
               _loc6_.name = "bgLabel" + _loc5_;
               _loc6_.clickCall = recipeClickHandler;
            }
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get decoDis0() : DecorateDisplay
      {
         return this._569860015decoDis0;
      }
      
      [Bindable(event="propertyChange")]
      public function get decoDis1() : DecorateDisplay
      {
         return this._569860016decoDis1;
      }
      
      [Bindable(event="propertyChange")]
      public function get decoDis2() : DecorateDisplay
      {
         return this._569860017decoDis2;
      }
      
      [Bindable(event="propertyChange")]
      public function get decoDis3() : DecorateDisplay
      {
         return this._569860018decoDis3;
      }
      
      [Bindable(event="propertyChange")]
      public function get decoDis4() : DecorateDisplay
      {
         return this._569860019decoDis4;
      }
      
      [Bindable(event="propertyChange")]
      public function get makeOutputLabel() : Label
      {
         return this._1031721051makeOutputLabel;
      }
      
      public function __makeLabel6_click(param1:MouseEvent) : void
      {
         mysTreMakeClickHandler(6);
      }
      
      public function updateMysBagPanel(param1:Object) : void
      {
         mysTreBag.mysTreBagData = param1;
         mysTreBag.clean();
         mysTreBag.updateView();
         mysItemDic = mysTreBag.itemDic;
         if(!mysItemDic)
         {
            resolveMysSil = 0;
         }
      }
      
      private function addDecoHoleLvlTenTimes() : void
      {
         _core.remote.call("addDecoHoleLevelTenTimes",new Responder(updateDecoInfo),_selectedDecoHole);
      }
      
      public function set pageTwoCvs(param1:Canvas) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1318419427pageTwoCvs;
         if(_loc2_ !== param1)
         {
            this._1318419427pageTwoCvs = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageTwoCvs",_loc2_,param1));
         }
      }
      
      public function onUpdateSuitProp(param1:Object) : void
      {
         var _loc2_:Label = null;
         var _loc3_:Object = null;
         var _loc4_:Object = null;
         var _loc5_:int = 0;
         var _loc6_:Object = null;
         var _loc7_:int = 0;
         var _loc8_:Label = null;
         var _loc9_:int = 0;
         var _loc10_:Object = null;
         var _loc11_:* = undefined;
         var _loc12_:Array = null;
         var _loc13_:int = 0;
         var _loc14_:Object = null;
         var _loc15_:int = 0;
         var _loc16_:Array = null;
         var _loc17_:int = 0;
         var _loc18_:Object = null;
         suitRefreshFlag = true;
         if(param1)
         {
            suitName.text = param1["actName"] + "：";
            if(param1["suitIdObj"])
            {
               _loc3_ = param1["suitIdObj"];
               for(_loc4_ in _loc3_)
               {
                  _loc5_ = int(_loc4_);
                  _loc6_ = GameData.d[GamePredef.TBL_DECO_SHOW][_loc5_];
                  _loc7_ = int(_loc6_["position"]);
                  _loc8_ = this["showProp" + _loc7_] as Label;
                  _loc9_ = int(_loc6_["propType1"]);
                  _loc8_.text = "+" + _loc6_["propNum1"] + DECO_SUIT_PROP_NAME[_loc9_];
                  _loc10_ = param1["actArr"];
                  _loc8_.setStyle("color",10066329);
                  for(_loc11_ in _loc10_)
                  {
                     if(Number(_loc10_[_loc11_]) == _loc5_)
                     {
                        _loc8_.setStyle("color",65535);
                     }
                  }
               }
            }
            if(param1["suitProp"])
            {
               _loc12_ = param1["suitProp"];
               _loc13_ = 0;
               while(_loc13_ < _loc12_.length)
               {
                  _loc14_ = _loc12_[_loc13_];
                  _loc9_ = int(_loc14_["t"]);
                  if(_loc9_ != 5)
                  {
                     _loc15_ = int(_loc14_["propVal"]);
                     (this["suitProp" + _loc13_] as Label).text = "+" + _loc15_ + DECO_SUIT_PROP_NAME[_loc9_];
                     (this["suitProp" + _loc13_] as Label).setStyle("color",10066329);
                     if(param1["actFlag"])
                     {
                        (this["suitProp" + _loc13_] as Label).setStyle("color",65535);
                     }
                  }
                  _loc13_++;
               }
            }
            _loc2_ = this["linkProp"] as Label;
            if(param1["linkProp"] == "null")
            {
               _loc2_.htmlText = "<font color=\'#999999\'>None</font>";
            }
            else if(param1["linkProp"])
            {
               _loc16_ = param1["linkProp"];
               _loc2_.htmlText = "";
               _loc17_ = 0;
               while(_loc17_ < _loc16_.length)
               {
                  _loc18_ = _loc16_[_loc17_];
                  _loc9_ = int(_loc18_["t"]);
                  if(_loc9_ != 5)
                  {
                     _loc15_ = int(_loc18_["propVal"]);
                     if(param1["linkFlag"])
                     {
                        _loc2_.htmlText += "<font color=\'#00FFFF\'>" + "+" + _loc15_ + DECO_SUIT_PROP_NAME[_loc9_] + "</font>";
                     }
                     else
                     {
                        _loc2_.htmlText += "<font color=\'#999999\'>" + "+" + _loc15_ + DECO_SUIT_PROP_NAME[_loc9_] + "</font>";
                     }
                  }
                  _loc17_++;
               }
               if(param1["actFlag"])
               {
                  _loc2_.htmlText += "<font color=\'#FFFF00\'>" + "(" + param1["actName"] + "</font>";
               }
               else
               {
                  _loc2_.htmlText += "<font color=\'#999999\'>" + "(" + param1["actName"] + "</font>";
               }
               _loc2_.htmlText += "<font color=\'#FFFFFF\'>" + "∞" + "</font>";
               if(param1["actLinkSuitFlag"])
               {
                  _loc2_.htmlText += "<font color=\'#FFFF00\'>" + param1["actLinkSuitName"] + ")" + "</font>";
               }
               else
               {
                  _loc2_.htmlText += "<font color=\'#999999\'>" + param1["actLinkSuitName"] + ")" + "</font>";
               }
            }
         }
      }
      
      public function ___DecoratePanel_Canvas7_click(param1:MouseEvent) : void
      {
         setSelectedPosition(3);
      }
      
      [Bindable(event="propertyChange")]
      public function get pageTabFirst() : HButtonTab
      {
         return this._1565679562pageTabFirst;
      }
      
      public function set pageTabFirst(param1:HButtonTab) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1565679562pageTabFirst;
         if(_loc2_ !== param1)
         {
            this._1565679562pageTabFirst = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"pageTabFirst",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get runeBagPet() : RuneClickBag
      {
         return this._2085056559runeBagPet;
      }
      
      public function set bottomCb(param1:CheckBox) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._2138061846bottomCb;
         if(_loc2_ !== param1)
         {
            this._2138061846bottomCb = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"bottomCb",_loc2_,param1));
         }
      }
      
      public function __headSel1_change(param1:ListEvent) : void
      {
         changeShowLvl(1);
      }
      
      public function set headSlot(param1:Slot) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1115800578headSlot;
         if(_loc2_ !== param1)
         {
            this._1115800578headSlot = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"headSlot",_loc2_,param1));
         }
      }
   }
}

