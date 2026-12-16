package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.game.view.ViewManager;
   import com.qeedoo.ui.resource.ResManager;
   import com.qeedoo.ui.view.comp.BasicGlowButton;
   import com.qeedoo.ui.view.comp.BasicTitleCanvas;
   import com.qeedoo.ui.view.comp.DragableCanvas;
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
   import mx.containers.Canvas;
   import mx.containers.ViewStack;
   import mx.controls.Alert;
   import mx.controls.Button;
   import mx.controls.HRule;
   import mx.controls.Image;
   import mx.controls.Label;
   import mx.controls.LinkButton;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.FlexEvent;
   import mx.events.PropertyChangeEvent;
   import mx.managers.PopUpManager;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class HeiYaoShiPanel extends DragableCanvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      private var _490026296fivelight15:HeiYaoShiPoint;
      
      private var _2114775250eightlight5:HeiYaoShiPoint;
      
      private var _1238325708fivelightArea14:Image;
      
      private var _165045302sixlightArea7:Image;
      
      private var _2114775253eightlight2:HeiYaoShiPoint;
      
      private var _583884033tenlight17:HeiYaoShiPoint;
      
      private var _265466240twoLine11:Image;
      
      private var _1750432266sevenlightArea11:Image;
      
      private var _1326241628tenLine5:Image;
      
      private var _757084024fourlightArea5:Image;
      
      private var _120761073sevenlight17:HeiYaoShiPoint;
      
      private var _490026299fivelight12:HeiYaoShiPoint;
      
      private var _1836182418tenLine12:Image;
      
      private var _1984921415sixLine25:Image;
      
      private var _1745468510eightlightArea6:Image;
      
      private var _1149161328eightLine3:Image;
      
      private var _273199152sevenlight9:HeiYaoShiPoint;
      
      private var _1220980371sixlight10:HeiYaoShiPoint;
      
      private var _650463018twolight4:HeiYaoShiPoint;
      
      private var _767254274sixLine8:Image;
      
      private var _1539827948fivelight8:HeiYaoShiPoint;
      
      private var _1133523385eightlight11:HeiYaoShiPoint;
      
      private var _1836182485tenLine37:Image;
      
      private var _1068992187sixlight9:HeiYaoShiPoint;
      
      private var _1542855624tenlight1:HeiYaoShiPoint;
      
      private var _1984921387sixLine32:Image;
      
      private var _1129111885sevenLine4:Image;
      
      private var _583884039tenlight11:HeiYaoShiPoint;
      
      private var _583884009tenlight20:HeiYaoShiPoint;
      
      private var _198663141tenlightArea10:Image;
      
      private var _669068673AllButton2:Button;
      
      private var _120761078sevenlight12:HeiYaoShiPoint;
      
      private var _302553404fourLine6:Image;
      
      private var _790478743nineLine14:Image;
      
      private var _790478713nineLine23:Image;
      
      private var _671493404twolightArea3:Image;
      
      private var _1133523379eightlight17:HeiYaoShiPoint;
      
      private var _1220980377sixlight16:HeiYaoShiPoint;
      
      private var _1068992195sixlight1:HeiYaoShiPoint;
      
      private var _1836182478tenLine30:Image;
      
      private var _406001467ninelight12:HeiYaoShiPoint;
      
      private var _1994768192fourlightArea14:Image;
      
      private var _1606102434sevenlightArea8:Image;
      
      private var _1326241627tenLine6:Image;
      
      private var _1542855617tenlight8:HeiYaoShiPoint;
      
      private var FigureNumArr:Array = ["one","two","three","four","five","six","seven","eight","nine","ten"];
      
      private var _1745468508eightlightArea8:Image;
      
      private var _102601018smallFigure1:Image;
      
      private var _1091990586threeLine8:Image;
      
      private var _265466241twoLine10:Image;
      
      private var _821436929sixlightArea11:Image;
      
      private var _757084021fourlightArea2:Image;
      
      private var _1984921416sixLine24:Image;
      
      private var _767254273sixLine7:Image;
      
      private var _1836182419tenLine13:Image;
      
      private var _237148678fivelightArea7:Image;
      
      private var _1839210094fiveLine19:Image;
      
      private var _650463019twolight5:HeiYaoShiPoint;
      
      private var _1068992188sixlight8:HeiYaoShiPoint;
      
      private var _1836182486tenLine38:Image;
      
      private var _1839210086fiveLine11:Image;
      
      private var _1984921388sixLine31:Image;
      
      private var _821436933sixlightArea15:Image;
      
      private var _1378120115buff60:Label;
      
      private var _642730072sevenLine29:Image;
      
      private var _302553405fourLine7:Image;
      
      private var _165045299sixlightArea4:Image;
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _642730075sevenLine26:Image;
      
      private var _1378120137buff59:Label;
      
      private var _1763283436threelightArea1:Image;
      
      private var _125450511ninelight3:HeiYaoShiPoint;
      
      private var _1705150085fourlight5:HeiYaoShiPoint;
      
      private var _642730078sevenLine23:Image;
      
      private var _1792551889twoLine1:Image;
      
      private var _789220834fourLine19:Image;
      
      private var _1264262849eightLine31:Image;
      
      private var _1750432265sevenlightArea12:Image;
      
      private var _1326241626tenLine7:Image;
      
      private var _1836182479tenLine31:Image;
      
      private var _1264262786eightLine10:Image;
      
      private var _789220826fourLine11:Image;
      
      private var _1238325707fivelightArea15:Image;
      
      private var _1542855618tenlight7:HeiYaoShiPoint;
      
      private var _1264262789eightLine13:Image;
      
      private var _789220864fourLine28:Image;
      
      private var _184742967smallFigurezi1:Image;
      
      private var _767254272sixLine6:Image;
      
      private var _789220856fourLine20:Image;
      
      private var _1149161331eightLine6:Image;
      
      private var _1836182450tenLine23:Image;
      
      private var AllPointNumArr:Array = [4,8,10,16,20,19,21,17,13,20];
      
      private var _1539827951fivelight5:HeiYaoShiPoint;
      
      private var _1133877970nineLine4:Image;
      
      private var _125450517ninelight9:HeiYaoShiPoint;
      
      private var _1984921417sixLine23:Image;
      
      private var _1839210124fiveLine28:Image;
      
      private var _125450509ninelight1:HeiYaoShiPoint;
      
      private var _1839210116fiveLine20:Image;
      
      private var _237148675fivelightArea4:Image;
      
      private var _94091842buff5:Label;
      
      private var _198663149tenlightArea18:Image;
      
      private var _1068992189sixlight7:HeiYaoShiPoint;
      
      private var _1984921389sixLine30:Image;
      
      private var _1839210154fiveLine37:Image;
      
      private var _1129111880sevenLine9:Image;
      
      private var _583884034tenlight16:HeiYaoShiPoint;
      
      private var _1987692604onelight4:HeiYaoShiPoint;
      
      private var _642730081sevenLine20:Image;
      
      private var _821436930sixlightArea12:Image;
      
      private var _490026270fivelight20:HeiYaoShiPoint;
      
      private var _302553406fourLine8:Image;
      
      private var _545014779ninelightArea6:Image;
      
      private var _1220980380sixlight19:HeiYaoShiPoint;
      
      private var _1149161329eightLine4:Image;
      
      private var _1220980372sixlight11:HeiYaoShiPoint;
      
      private var _642730103sevenLine19:Image;
      
      private var _1326241625tenLine8:Image;
      
      private var _120761071sevenlight19:HeiYaoShiPoint;
      
      private var _1539827949fivelight7:HeiYaoShiPoint;
      
      private var _144955824tenlightArea6:Image;
      
      private var _1264262792eightLine16:Image;
      
      private var _1994768191fourlightArea13:Image;
      
      private var _642730106sevenLine16:Image;
      
      private var _1606102433sevenlightArea7:Image;
      
      private var _545014783ninelightArea2:Image;
      
      private var _1129111886sevenLine3:Image;
      
      private var _165045304sixlightArea9:Image;
      
      private var _1264262795eightLine19:Image;
      
      private var _642730109sevenLine13:Image;
      
      private var _767254271sixLine5:Image;
      
      private var _1542855619tenlight6:HeiYaoShiPoint;
      
      private var _669068674AllButton1:Button;
      
      public var _HeiYaoShiPanel_BasicTitleCanvas1:BasicTitleCanvas;
      
      private var _1984544763oneLine5:Image;
      
      private var _1133523383eightlight13:HeiYaoShiPoint;
      
      private var _1745468507eightlightArea9:Image;
      
      private var _790478744nineLine13:Image;
      
      private var _790478714nineLine22:Image;
      
      private var _669068666AllButton9:Button;
      
      private var _1836182451tenLine24:Image;
      
      private var _1984921418sixLine22:Image;
      
      private var _1133877971nineLine3:Image;
      
      private var _1193065047threelight10:HeiYaoShiPoint;
      
      private var _120761076sevenlight14:HeiYaoShiPoint;
      
      private var _1220980378sixlight17:HeiYaoShiPoint;
      
      private var _1423959291threelight3:HeiYaoShiPoint;
      
      private var _1264262817eightLine20:Image;
      
      private var _1423959294threelight6:HeiYaoShiPoint;
      
      private var _642730046sevenLine34:Image;
      
      private var _237148672fivelightArea1:Image;
      
      private var _94091844buff7:Label;
      
      private var _198663146tenlightArea15:Image;
      
      private var _120761048sevenlight21:HeiYaoShiPoint;
      
      private var _642730049sevenLine31:Image;
      
      private var _1423959297threelight9:HeiYaoShiPoint;
      
      mx_internal var _bindings:Array = [];
      
      private var _1987692605onelight3:HeiYaoShiPoint;
      
      private var _284410929ninelightArea11:Image;
      
      private var _1091990587threeLine7:Image;
      
      private var _302553407fourLine9:Image;
      
      private var _1320045009fourlight12:HeiYaoShiPoint;
      
      private var _671493406twolightArea5:Image;
      
      private var _1750432264sevenlightArea13:Image;
      
      private var _1326241624tenLine9:Image;
      
      private var _1994768189fourlightArea11:Image;
      
      private var _545014776ninelightArea9:Image;
      
      private var _1763283444threelightArea9:Image;
      
      private var _642730112sevenLine10:Image;
      
      private var _490026301fivelight10:HeiYaoShiPoint;
      
      private var _102601016smallFigure3:Image;
      
      private var _1238325706fivelightArea16:Image;
      
      private var _1839210087fiveLine12:Image;
      
      private var _767254270sixLine4:Image;
      
      private var _1984544762oneLine4:Image;
      
      private var _2114775248eightlight7:HeiYaoShiPoint;
      
      private var _545014780ninelightArea5:Image;
      
      private var _273199144sevenlight1:HeiYaoShiPoint;
      
      private var _508030034threeLine11:Image;
      
      private var _508030037threeLine14:Image;
      
      private var _273199147sevenlight4:HeiYaoShiPoint;
      
      private var _757084026fourlightArea7:Image;
      
      private var _1264262820eightLine23:Image;
      
      private var _1836182452tenLine25:Image;
      
      private var _125450512ninelight4:HeiYaoShiPoint;
      
      private var _1984921419sixLine21:Image;
      
      private var _1133877972nineLine2:Image;
      
      private var _1705150086fourlight6:HeiYaoShiPoint;
      
      private var _1264262823eightLine26:Image;
      
      private var _1264262826eightLine29:Image;
      
      private var _789220827fourLine12:Image;
      
      private var _165045296sixlightArea1:Image;
      
      private var _1320045012fourlight15:HeiYaoShiPoint;
      
      private var _1049049293fiveLine9:Image;
      
      private var _789220865fourLine29:Image;
      
      private var _1984921442sixLine19:Image;
      
      private var _1987692606onelight2:HeiYaoShiPoint;
      
      private var _198663143tenlightArea12:Image;
      
      private var _789220857fourLine21:Image;
      
      private var _1149161332eightLine7:Image;
      
      private var _284410930ninelightArea12:Image;
      
      private var _1792551897twoLine9:Image;
      
      private var _helpAlert:Alert;
      
      private var _1539827952fivelight4:HeiYaoShiPoint;
      
      private var _1839210125fiveLine29:Image;
      
      private var _490026294fivelight17:HeiYaoShiPoint;
      
      private var _1994768190fourlightArea12:Image;
      
      private var _2114775251eightlight4:HeiYaoShiPoint;
      
      private var _1133877965nineLine9:Image;
      
      private var _1606102432sevenlightArea6:Image;
      
      private var _1839210117fiveLine21:Image;
      
      private var _1984544761oneLine3:Image;
      
      private var _490026297fivelight14:HeiYaoShiPoint;
      
      private var _2114775254eightlight1:HeiYaoShiPoint;
      
      private var _1839210155fiveLine38:Image;
      
      private var _508030040threeLine17:Image;
      
      private var _1984921450sixLine11:Image;
      
      private var _1129111881sevenLine8:Image;
      
      private var _273199150sevenlight7:HeiYaoShiPoint;
      
      private var _1839210147fiveLine30:Image;
      
      private var _583884035tenlight15:HeiYaoShiPoint;
      
      private var _1745468515eightlightArea1:Image;
      
      private var _1725050936eightlightArea15:Image;
      
      private var _1836182453tenLine26:Image;
      
      private var _1133877973nineLine1:Image;
      
      private var _1220980373sixlight12:HeiYaoShiPoint;
      
      private var _757084023fourlightArea4:Image;
      
      private var _1129111887sevenLine2:Image;
      
      private var _1091990590threeLine4:Image;
      
      private var _284410928ninelightArea10:Image;
      
      private var _1049049294fiveLine8:Image;
      
      private var _1792551896twoLine8:Image;
      
      private var _1750432263sevenlightArea14:Image;
      
      private var _1984921443sixLine18:Image;
      
      private var _1987692607onelight1:HeiYaoShiPoint;
      
      private var _120761080sevenlight10:HeiYaoShiPoint;
      
      private var _144955821tenlightArea3:Image;
      
      private var _790478745nineLine12:Image;
      
      private var _790478715nineLine21:Image;
      
      private var _1994768188fourlightArea10:Image;
      
      private var heiyaoshiData:Object = {};
      
      private var _669068667AllButton8:Button;
      
      private var _265466238twoLine13:Image;
      
      private var _1763283443threelightArea8:Image;
      
      private var _1984544760oneLine2:Image;
      
      private var _1220980379sixlight18:HeiYaoShiPoint;
      
      private var _1133523381eightlight15:HeiYaoShiPoint;
      
      private var _165045301sixlightArea6:Image;
      
      private var _406001468ninelight11:HeiYaoShiPoint;
      
      private var _1839210090fiveLine15:Image;
      
      private var _1238325705fivelightArea17:Image;
      
      private var _1378120114buff61:Label;
      
      private var _1133877966nineLine8:Image;
      
      private var _144955826tenlightArea8:Image;
      
      private var _120761074sevenlight16:HeiYaoShiPoint;
      
      private var _1984921451sixLine10:Image;
      
      private var _1091990588threeLine6:Image;
      
      private var _1863324756bangBtn0:BasicGlowButton;
      
      private var _184742969smallFigurezi3:Image;
      
      private var _1133523386eightlight10:HeiYaoShiPoint;
      
      private var _733707634AllButton10:Button;
      
      private var _1836182454tenLine27:Image;
      
      private var _1705150081fourlight1:HeiYaoShiPoint;
      
      private var _1378120267buff13:Label;
      
      private var _789220830fourLine15:Image;
      
      private var _821436928sixlightArea10:Image;
      
      private var _757084020fourlightArea1:Image;
      
      private var _1839210088fiveLine13:Image;
      
      private var _1792551895twoLine7:Image;
      
      private var _120761079sevenlight11:HeiYaoShiPoint;
      
      private var _642730073sevenLine28:Image;
      
      private var _237148677fivelightArea6:Image;
      
      private var _671493403twolightArea2:Image;
      
      private var _1326241632tenLine1:Image;
      
      private var _642730076sevenLine25:Image;
      
      private var _1049049295fiveLine7:Image;
      
      private var _789220860fourLine24:Image;
      
      private var _1984921444sixLine17:Image;
      
      private var _642730079sevenLine22:Image;
      
      private var _821436932sixlightArea14:Image;
      
      public var _HeiYaoShiPanel_Image1:Image;
      
      private var _125450513ninelight5:HeiYaoShiPoint;
      
      private var _1839210120fiveLine24:Image;
      
      private var _1705150087fourlight7:HeiYaoShiPoint;
      
      private var _1836182447tenLine20:Image;
      
      private var _1264262787eightLine11:Image;
      
      private var _265466239twoLine12:Image;
      
      private var _1606102431sevenlightArea5:Image;
      
      private var _1133877967nineLine7:Image;
      
      private var _1766408373onelightArea2:Image;
      
      private var _789220828fourLine13:Image;
      
      private var _1839210150fiveLine33:Image;
      
      private var _1725050935eightlightArea14:Image;
      
      private var _1863324755bangBtn1:BasicGlowButton;
      
      private var _1745468514eightlightArea2:Image;
      
      private var _102601019smallFigure0:Image;
      
      private var _789220858fourLine22:Image;
      
      private var _1149161333eightLine8:Image;
      
      private var _1539827953fivelight3:HeiYaoShiPoint;
      
      private var _1836182455tenLine28:Image;
      
      private var _184742966smallFigurezi0:Image;
      
      private var _1792551894twoLine6:Image;
      
      private var _1839210118fiveLine22:Image;
      
      private var _1423959289threelight1:HeiYaoShiPoint;
      
      private var _165045298sixlightArea3:Image;
      
      private var _1326241631tenLine2:Image;
      
      private var _1839210156fiveLine39:Image;
      
      private var _1378120204buff34:Label;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      private var _1129111882sevenLine7:Image;
      
      private var _1049049296fiveLine6:Image;
      
      private var _1839210148fiveLine31:Image;
      
      private var _237148674fivelightArea3:Image;
      
      private var _669068670AllButton5:Button;
      
      private var _1984921445sixLine16:Image;
      
      private var _198663148tenlightArea17:Image;
      
      private var _946505330viewstack1:ViewStack;
      
      private var _583884036tenlight14:HeiYaoShiPoint;
      
      private var _184742970smallFigurezi4:Image;
      
      private var _1264262790eightLine14:Image;
      
      private var _1606102429sevenlightArea3:Image;
      
      private var _642730104sevenLine18:Image;
      
      private var _790478740nineLine17:Image;
      
      private var _1763283442threelightArea7:Image;
      
      private var _core:Core = Core.getInstance();
      
      private var _1264262793eightLine17:Image;
      
      private var _642730107sevenLine15:Image;
      
      private var _1238325704fivelightArea18:Image;
      
      private var _1839210178fiveLine40:Image;
      
      private var _1220980374sixlight13:HeiYaoShiPoint;
      
      private var _1836182448tenLine21:Image;
      
      private var _545014778ninelightArea7:Image;
      
      private var _1133877968nineLine6:Image;
      
      private var _1863324754bangBtn2:BasicGlowButton;
      
      private var _1129111888sevenLine1:Image;
      
      private var _1091990591threeLine3:Image;
      
      private var _545014782ninelightArea3:Image;
      
      private var _790478746nineLine11:Image;
      
      private var _790478716nineLine20:Image;
      
      private var TRIANGLE_FIGURE:Object = {};
      
      private var _144955819tenlightArea1:Image;
      
      private var _669068668AllButton7:Button;
      
      private var _1423959292threelight4:HeiYaoShiPoint;
      
      private var _1264262818eightLine21:Image;
      
      private var _1792551893twoLine5:Image;
      
      private var _642730044sevenLine36:Image;
      
      private var _757084028fourlightArea9:Image;
      
      private var _790478738nineLine19:Image;
      
      private var _1836182456tenLine29:Image;
      
      private var _642730047sevenLine33:Image;
      
      private var _1839210091fiveLine16:Image;
      
      private var _1326241630tenLine3:Image;
      
      private var _1423959295threelight7:HeiYaoShiPoint;
      
      private var _1320045007fourlight10:HeiYaoShiPoint;
      
      private var _1049049297fiveLine5:Image;
      
      private var _642730110sevenLine12:Image;
      
      private var _1984921446sixLine15:Image;
      
      private var _144955823tenlightArea5:Image;
      
      private var _1091990589threeLine5:Image;
      
      private var _1606102430sevenlightArea4:Image;
      
      private var _120761072sevenlight18:HeiYaoShiPoint;
      
      private var _198663145tenlightArea14:Image;
      
      private var _302553399fourLine1:Image;
      
      private var _165045303sixlightArea8:Image;
      
      private var _1705150082fourlight2:HeiYaoShiPoint;
      
      private var _1725050934eightlightArea13:Image;
      
      private var _2114775246eightlight9:HeiYaoShiPoint;
      
      private var _1863324753bangBtn3:BasicGlowButton;
      
      private var _789220831fourLine16:Image;
      
      private var _1836182449tenLine22:Image;
      
      private var _2114775249eightlight6:HeiYaoShiPoint;
      
      private var _508030035threeLine12:Image;
      
      private var _1133877969nineLine5:Image;
      
      private var _1839210089fiveLine14:Image;
      
      private var _1745468513eightlightArea3:Image;
      
      private var _273199145sevenlight2:HeiYaoShiPoint;
      
      private var _1133523384eightlight12:HeiYaoShiPoint;
      
      private var _508030038threeLine15:Image;
      
      private var _789220861fourLine25:Image;
      
      private var _94091841buff4:Label;
      
      private var _1378120207buff31:Label;
      
      private var _1264262821eightLine24:Image;
      
      private var _273199148sevenlight5:HeiYaoShiPoint;
      
      private var _1836182420tenLine14:Image;
      
      private var _642730050sevenLine30:Image;
      
      private var _120761077sevenlight13:HeiYaoShiPoint;
      
      private var _650463020twolight6:HeiYaoShiPoint;
      
      private var _1264262824eightLine27:Image;
      
      private var _1792551892twoLine4:Image;
      
      private var _708226053heiyaoshiNum2:Label;
      
      private var _125450514ninelight6:HeiYaoShiPoint;
      
      private var _1839210121fiveLine25:Image;
      
      private var _1320045010fourlight13:HeiYaoShiPoint;
      
      private var _1705150088fourlight8:HeiYaoShiPoint;
      
      private var _767254269sixLine3:Image;
      
      private var _1320045013fourlight16:HeiYaoShiPoint;
      
      private var _757084025fourlightArea6:Image;
      
      private var _671493405twolightArea4:Image;
      
      private var _789220829fourLine14:Image;
      
      private var _120761049sevenlight20:HeiYaoShiPoint;
      
      private var _1839210151fiveLine34:Image;
      
      private var _490026292fivelight19:HeiYaoShiPoint;
      
      private var _1606102428sevenlightArea2:Image;
      
      private var _583884031tenlight19:HeiYaoShiPoint;
      
      private var _1049049298fiveLine4:Image;
      
      private var _1763283441threelightArea6:Image;
      
      private var _1984921447sixLine14:Image;
      
      private var _789220859fourLine23:Image;
      
      private var _1149161334eightLine9:Image;
      
      private var _490026295fivelight16:HeiYaoShiPoint;
      
      private var _1238325703fivelightArea19:Image;
      
      private var _2114775252eightlight3:HeiYaoShiPoint;
      
      private var _1863324752bangBtn4:BasicGlowButton;
      
      private var _1539827954fivelight2:HeiYaoShiPoint;
      
      private var _102601017smallFigure2:Image;
      
      private var _1149161326eightLine1:Image;
      
      private var _490026298fivelight13:HeiYaoShiPoint;
      
      private var _1836182480tenLine32:Image;
      
      private var _1238325712fivelightArea10:Image;
      
      private var _198663142tenlightArea11:Image;
      
      private var _1839210119fiveLine23:Image;
      
      private var _508030041threeLine18:Image;
      
      private var _273199151sevenlight8:HeiYaoShiPoint;
      
      private var _1129111883sevenLine6:Image;
      
      private var _583884037tenlight13:HeiYaoShiPoint;
      
      private var _94091838buff1:Label;
      
      private var _1839210149fiveLine32:Image;
      
      private var _1792551891twoLine3:Image;
      
      private var _669068671AllButton4:Button;
      
      private var _1836182421tenLine15:Image;
      
      private var _1378120113buff62:Label;
      
      private var _767254268sixLine2:Image;
      
      private var _790478741nineLine16:Image;
      
      private var _94091843buff6:Label;
      
      private var _650463021twolight7:HeiYaoShiPoint;
      
      private var _1068992190sixlight6:HeiYaoShiPoint;
      
      private var _1220980375sixlight14:HeiYaoShiPoint;
      
      private var _1763283439threelightArea4:Image;
      
      private var _757084022fourlightArea3:Image;
      
      private var _1091990592threeLine2:Image;
      
      private var _237148679fivelightArea8:Image;
      
      private var _406001466ninelight13:HeiYaoShiPoint;
      
      private var _1725050933eightlightArea12:Image;
      
      private var _1049049299fiveLine3:Image;
      
      private var _1984921448sixLine13:Image;
      
      private var SmallFigureArr:Array = [4130220000588,4130220000589,4130220000590,4130220000591,4130220000592,4130220000593,4130220000594,4130220000595,4130220000596,4130220000598];
      
      private var _1378120266buff14:Label;
      
      private var _1984921411sixLine29:Image;
      
      private var _790478747nineLine10:Image;
      
      private var _406001469ninelight10:HeiYaoShiPoint;
      
      private var _669068669AllButton6:Button;
      
      private var tempFigure:Number = 0;
      
      private var _790478739nineLine18:Image;
      
      private var _1836182481tenLine33:Image;
      
      private var _1839210092fiveLine17:Image;
      
      private var _1542855620tenlight5:HeiYaoShiPoint;
      
      private var _1984921383sixLine36:Image;
      
      private var _1745468512eightlightArea4:Image;
      
      private var _1792551890twoLine2:Image;
      
      private var _302553400fourLine2:Image;
      
      private var _767254267sixLine1:Image;
      
      private var _1984544759oneLine1:Image;
      
      private var _1836182422tenLine16:Image;
      
      private var _650463022twolight8:HeiYaoShiPoint;
      
      private var _1068992191sixlight5:HeiYaoShiPoint;
      
      private var _1705150083fourlight3:HeiYaoShiPoint;
      
      private var _642730074sevenLine27:Image;
      
      private var _789220832fourLine17:Image;
      
      private var _184742968smallFigurezi2:Image;
      
      private var _642730077sevenLine24:Image;
      
      private var _144955820tenlightArea2:Image;
      
      private var _1606102427sevenlightArea1:Image;
      
      private var _1763283440threelightArea5:Image;
      
      private var _1264262848eightLine30:Image;
      
      private var _789220862fourLine26:Image;
      
      private var _144955825tenlightArea7:Image;
      
      private var _165045300sixlightArea5:Image;
      
      private var _1984921449sixLine12:Image;
      
      private var _237148676fivelightArea5:Image;
      
      private var _1984921412sixLine28:Image;
      
      private var _1264262788eightLine12:Image;
      
      private var _1133523382eightlight14:HeiYaoShiPoint;
      
      private var _1238325711fivelightArea11:Image;
      
      private var _1238325681fivelightArea20:Image;
      
      private var _125450515ninelight7:HeiYaoShiPoint;
      
      private var _1839210122fiveLine26:Image;
      
      private var _1705150089fourlight9:HeiYaoShiPoint;
      
      private var _650463015twolight1:HeiYaoShiPoint;
      
      private var _1836182482tenLine34:Image;
      
      private var _120761075sevenlight15:HeiYaoShiPoint;
      
      private var _821436931sixlightArea13:Image;
      
      private var _1542855621tenlight4:HeiYaoShiPoint;
      
      private var _1984921384sixLine35:Image;
      
      private var _583884040tenlight10:HeiYaoShiPoint;
      
      private var _1839210152fiveLine35:Image;
      
      private var _237148680fivelightArea9:Image;
      
      private var _302553401fourLine3:Image;
      
      private var _583884032tenlight18:HeiYaoShiPoint;
      
      private var _1984921420sixLine20:Image;
      
      private var _1539827955fivelight1:HeiYaoShiPoint;
      
      private var _1836182423tenLine17:Image;
      
      private var LineType:Object = {
         1:[1,2,0,2,1],
         2:[1,2,0,1,2,1,2,0,0,2,1,2,1],
         3:[0,1,2,1,2,0,0,2,1,2,1,0,1,2,1,2,0,0],
         4:[0,0,2,1,2,1,2,1,0,0,2,1,2,1,0,1,2,1,2,0,0,1,2,1,2,1,2,0,0],
         5:[0,1,2,1,2,0,0,1,2,1,2,1,2,0,0,1,2,1,2,1,2,0,0,0,0,1,2,1,2,1,2,1,2,1,2,0,0,0,0,0],
         6:[1,2,1,2,1,2,0,0,0,2,1,2,1,2,1,0,0,2,1,2,1,0,0,0,1,2,1,2,1,2,1,2,0,0,0,0],
         7:[1,2,0,0,0,2,1,2,1,2,1,1,2,1,2,1,2,1,2,1,2,0,0,0,0,0,2,1,2,1,2,1,2,1,2,1],
         8:[0,2,1,2,0,1,2,1,0,0,2,1,2,1,2,1,2,0,0,0,0,2,1,2,1,2,1,2,1,0,0],
         9:[1,2,0,0,0,2,1,2,1,2,1,0,0,1,2,1,2,1,2,0,0,0,2,1],
         10:[0,0,0,0,2,1,2,1,2,1,2,1,0,0,0,2,1,2,1,1,2,1,2,0,0,0,1,2,1,2,1,2,1,2,0,0,0,0]
      };
      
      private var _545014784ninelightArea1:Image;
      
      private var _1378120269buff11:Label;
      
      private var _1149161327eightLine2:Image;
      
      private var _671493402twolightArea1:Image;
      
      private var _642730080sevenLine21:Image;
      
      private var _1068992192sixlight4:HeiYaoShiPoint;
      
      private var _1539827947fivelight9:HeiYaoShiPoint;
      
      private var _1763283438threelightArea3:Image;
      
      private var _671493407twolightArea6:Image;
      
      private var _1725050932eightlightArea11:Image;
      
      private var _102601015smallFigure4:Image;
      
      private var _1129111884sevenLine5:Image;
      
      private var _1264262791eightLine15:Image;
      
      private var _583884038tenlight12:HeiYaoShiPoint;
      
      public var _HeiYaoShiPanel_LinkButton1:LinkButton;
      
      private var _669068672AllButton3:Button;
      
      private var _642730105sevenLine17:Image;
      
      private var _1238325709fivelightArea13:Image;
      
      private var _1264262794eightLine18:Image;
      
      private var _642730108sevenLine14:Image;
      
      private var _790478742nineLine15:Image;
      
      private var _790478712nineLine24:Image;
      
      private var _1766408372onelightArea1:Image;
      
      private var _1984921413sixLine27:Image;
      
      private var _1836182416tenLine10:Image;
      
      private var _650463016twolight2:HeiYaoShiPoint;
      
      private var _237148673fivelightArea2:Image;
      
      private var _1220980376sixlight15:HeiYaoShiPoint;
      
      private var _1745468511eightlightArea5:Image;
      
      private var _198663147tenlightArea16:Image;
      
      private var _1750432267sevenlightArea10:Image;
      
      private var _1049049300fiveLine2:Image;
      
      private var _1836182483tenLine35:Image;
      
      private var _1542855622tenlight3:HeiYaoShiPoint;
      
      private var _1984921385sixLine34:Image;
      
      private var _1423959290threelight2:HeiYaoShiPoint;
      
      private var _1091990593threeLine1:Image;
      
      private var _302553402fourLine4:Image;
      
      private var _545014777ninelightArea8:Image;
      
      private var _1423959293threelight5:HeiYaoShiPoint;
      
      private var _642730045sevenLine35:Image;
      
      private var _1264262819eightLine22:Image;
      
      private var _1091990585threeLine9:Image;
      
      private var _165045297sixlightArea2:Image;
      
      private var _642730048sevenLine32:Image;
      
      private var _1836182424tenLine18:Image;
      
      private var _1423959296threelight8:HeiYaoShiPoint;
      
      private var _1068992193sixlight3:HeiYaoShiPoint;
      
      private var _1320045008fourlight11:HeiYaoShiPoint;
      
      private var _545014781ninelightArea4:Image;
      
      private var _1839210093fiveLine18:Image;
      
      private var _1839210085fiveLine10:Image;
      
      private var _642730111sevenLine11:Image;
      
      private var _490026300fivelight11:HeiYaoShiPoint;
      
      private var _757084027fourlightArea8:Image;
      
      private var _1606102435sevenlightArea9:Image;
      
      private var _1238325710fivelightArea12:Image;
      
      private var _2114775247eightlight8:HeiYaoShiPoint;
      
      private var _1745468509eightlightArea7:Image;
      
      private var _1326241629tenLine4:Image;
      
      private var _508030033threeLine10:Image;
      
      private var _1984921414sixLine26:Image;
      
      private var _1836182417tenLine11:Image;
      
      private var _125450510ninelight2:HeiYaoShiPoint;
      
      private var _1705150084fourlight4:HeiYaoShiPoint;
      
      private var _508030036threeLine13:Image;
      
      private var _650463017twolight3:HeiYaoShiPoint;
      
      private var _273199146sevenlight3:HeiYaoShiPoint;
      
      private var _789220833fourLine18:Image;
      
      private var _1049049301fiveLine1:Image;
      
      private var _1836182484tenLine36:Image;
      
      private var _508030039threeLine16:Image;
      
      private var _198663144tenlightArea13:Image;
      
      private var _273199149sevenlight6:HeiYaoShiPoint;
      
      private var _767254275sixLine9:Image;
      
      private var _789220825fourLine10:Image;
      
      private var _1264262822eightLine25:Image;
      
      private var _1542855623tenlight2:HeiYaoShiPoint;
      
      private var _1984921386sixLine33:Image;
      
      private var _789220863fourLine27:Image;
      
      private var _1264262825eightLine28:Image;
      
      private var _302553403fourLine5:Image;
      
      private var mapArr:Array = [0,1,2,3,4];
      
      private var _1320045011fourlight14:HeiYaoShiPoint;
      
      mx_internal var _watchers:Array = [];
      
      private var _1149161330eightLine5:Image;
      
      private var _1836182425tenLine19:Image;
      
      private var _1725050931eightlightArea10:Image;
      
      private var _1539827950fivelight6:HeiYaoShiPoint;
      
      private var _125450516ninelight8:HeiYaoShiPoint;
      
      private var _1839210123fiveLine27:Image;
      
      private var _1068992194sixlight2:HeiYaoShiPoint;
      
      private var _992677325heiyaoshiNum:Label;
      
      private var _1763283437threelightArea2:Image;
      
      private var _144955822tenlightArea4:Image;
      
      private var _1133523380eightlight16:HeiYaoShiPoint;
      
      private var _490026293fivelight18:HeiYaoShiPoint;
      
      private var _1839210153fiveLine36:Image;
      
      private var _1378120112buff63:Label;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":DragableCanvas,
         "propertiesFactory":function():Object
         {
            return {
               "width":750,
               "height":530,
               "childDescriptors":[new UIComponentDescriptor({
                  "type":BasicTitleCanvas,
                  "id":"_HeiYaoShiPanel_BasicTitleCanvas1",
                  "stylesFactory":function():void
                  {
                     this.fontSize = 14;
                  }
               }),new UIComponentDescriptor({
                  "type":Canvas,
                  "propertiesFactory":function():Object
                  {
                     return {
                        "styleName":"RoundedGradientBorder",
                        "label":"Hornor",
                        "y":40,
                        "width":730,
                        "height":470,
                        "x":10,
                        "horizontalScrollPolicy":"off",
                        "verticalScrollPolicy":"off",
                        "childDescriptors":[new UIComponentDescriptor({
                           "type":Image,
                           "id":"_HeiYaoShiPanel_Image1",
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":0,
                                 "y":0,
                                 "width":738,
                                 "height":478
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Canvas,
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":525,
                                 "y":5,
                                 "width":200,
                                 "height":460,
                                 "styleName":"CanvasBorder",
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.color = 16766720;
                                       this.fontSize = 12;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":15,
                                          "text":"Hắc Diệu Thạch",
                                          "width":87
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.color = 16766720;
                                       this.fontSize = 12;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":32,
                                          "text":"T.Hoa H.Diệu Thạch"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"heiyaoshiNum",
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":17,
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"heiyaoshiNum2",
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":118,
                                          "y":32,
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":HRule,
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":55,
                                          "width":150
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":90,
                                          "text":"HP"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":108,
                                          "text":"Công VL"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":126,
                                          "text":"Công MP"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":144,
                                          "text":"Phòng VL"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":162,
                                          "text":"Phòng MP"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":180,
                                          "text":"Tốc"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":198,
                                          "text":"Bạo"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":216,
                                          "text":"XPN"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":234,
                                          "text":"Kháng Bạo"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":252,
                                          "text":"Miễn Tử"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":270,
                                          "text":"Kháng XPN"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":288,
                                          "text":"Giảm STVL Cuối"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":306,
                                          "text":"Giảm STMP Cuối"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":324,
                                          "text":"Tăng STVL Cuối"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 12;
                                       this.color = 16777215;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":25,
                                          "y":342,
                                          "text":"Tăng STMP Cuối"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "stylesFactory":function():void
                                    {
                                       this.fontSize = 14;
                                       this.color = 16766720;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":70,
                                          "y":60,
                                          "text":"Thuộc tính tăng"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":LinkButton,
                                    "id":"_HeiYaoShiPanel_LinkButton1",
                                    "events":{"click":"___HeiYaoShiPanel_LinkButton1_click"},
                                    "stylesFactory":function():void
                                    {
                                       this.textAlign = "right";
                                       this.color = 16766720;
                                       this.textDecoration = "underline";
                                       this.fontSize = 12;
                                       this.fontWeight = "normal";
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "width":75,
                                          "height":20,
                                          "x":115,
                                          "y":430,
                                          "label":"Cách Chơi"
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff1",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":92,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff4",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":110,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff5",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":128,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff6",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":146,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff7",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":164,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff11",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":182,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff13",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":200,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff14",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":218,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff31",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":236,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff34",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":254,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff61",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":272,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff59",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":290,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff60",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":308,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff62",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":326,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 }),new UIComponentDescriptor({
                                    "type":Label,
                                    "id":"buff63",
                                    "stylesFactory":function():void
                                    {
                                       this.color = 65535;
                                    },
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "x":108,
                                          "y":344,
                                          "text":"0",
                                          "width":82
                                       };
                                    }
                                 })]
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":ViewStack,
                           "id":"viewstack1",
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":0,
                                 "y":0,
                                 "width":525,
                                 "height":350,
                                 "childDescriptors":[new UIComponentDescriptor({
                                    "type":Canvas,
                                    "propertiesFactory":function():Object
                                    {
                                       return {
                                          "styleName":"CanvasBorder",
                                          "label":"Hornor",
                                          "y":60,
                                          "width":679.95,
                                          "height":420,
                                          "x":10,
                                          "horizontalScrollPolicy":"off",
                                          "verticalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"oneLine1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":207,
                                                   "y":82,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"oneLine2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":254,
                                                   "y":84,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"oneLine3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":208,
                                                   "y":160,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"oneLine4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":209,
                                                   "y":160,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"oneLine5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":253,
                                                   "y":160,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "id":"AllButton1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"BtnHeiyaoshiNotActive",
                                                   "x":439,
                                                   "y":24,
                                                   "height":63,
                                                   "width":63
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"onelightArea1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":224,
                                                   "y":101,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"onelightArea2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":224,
                                                   "y":168,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"onelight1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":1,
                                                   "pointId":1,
                                                   "x":237,
                                                   "y":65,
                                                   "activated":true
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"onelight2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":1,
                                                   "pointId":2,
                                                   "x":191,
                                                   "y":143
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"onelight3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":1,
                                                   "pointId":3,
                                                   "x":282,
                                                   "y":142
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"onelight4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":1,
                                                   "pointId":4,
                                                   "x":237,
                                                   "y":220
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
                                          "label":"Hornor",
                                          "y":60,
                                          "width":679.95,
                                          "height":420,
                                          "x":10,
                                          "horizontalScrollPolicy":"off",
                                          "verticalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":207,
                                                   "y":55,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":256,
                                                   "y":56,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":210,
                                                   "y":133,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":160,
                                                   "y":135,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":209,
                                                   "y":136,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":252,
                                                   "y":133,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":301,
                                                   "y":134,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":163,
                                                   "y":211,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":255,
                                                   "y":211,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":163,
                                                   "y":213,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":206,
                                                   "y":212,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":256,
                                                   "y":215,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twoLine13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":299,
                                                   "y":211,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twolightArea1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":224,
                                                   "y":73,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twolightArea2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":178,
                                                   "y":152,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twolightArea3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":224,
                                                   "y":141,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twolightArea4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":269,
                                                   "y":152,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twolightArea5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":178,
                                                   "y":219,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"twolightArea6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":270,
                                                   "y":219,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"twolight1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":2,
                                                   "pointId":1,
                                                   "x":236,
                                                   "y":38,
                                                   "activated":true
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"twolight2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":2,
                                                   "pointId":2,
                                                   "x":192,
                                                   "y":114
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"twolight3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":2,
                                                   "pointId":3,
                                                   "x":283,
                                                   "y":114
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"twolight4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":2,
                                                   "pointId":4,
                                                   "x":146,
                                                   "y":193
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"twolight5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":2,
                                                   "pointId":5,
                                                   "x":236,
                                                   "y":193
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"twolight6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":2,
                                                   "pointId":6,
                                                   "x":326,
                                                   "y":193
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"twolight7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":2,
                                                   "pointId":7,
                                                   "x":191,
                                                   "y":272
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"twolight8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":2,
                                                   "pointId":8,
                                                   "x":282,
                                                   "y":272
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "id":"AllButton2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"BtnHeiyaoshiNotActive",
                                                   "x":439,
                                                   "y":24,
                                                   "height":63,
                                                   "width":63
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
                                          "label":"Hornor",
                                          "y":60,
                                          "width":679.95,
                                          "height":420,
                                          "x":10,
                                          "horizontalScrollPolicy":"off",
                                          "verticalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":210,
                                                   "y":55,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":161,
                                                   "y":54,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":210,
                                                   "y":55,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":255,
                                                   "y":54,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":300,
                                                   "y":55,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":163,
                                                   "y":133,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":258,
                                                   "y":133,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":162,
                                                   "y":134,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":208,
                                                   "y":133,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":256,
                                                   "y":134,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":300,
                                                   "y":133,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":210,
                                                   "y":213,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":161,
                                                   "y":213,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":209,
                                                   "y":214,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":255,
                                                   "y":213,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":301,
                                                   "y":213,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":165,
                                                   "y":290,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threeLine18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":258,
                                                   "y":290,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threelightArea7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":178,
                                                   "y":73,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threelightArea9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":225,
                                                   "y":63,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threelightArea8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":271,
                                                   "y":73,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threelightArea5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":178,
                                                   "y":142,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threelightArea4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":225,
                                                   "y":152,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threelightArea6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":271,
                                                   "y":141,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threelightArea1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":178,
                                                   "y":231,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threelightArea3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":225,
                                                   "y":222,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"threelightArea2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":270,
                                                   "y":231,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"threelight1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":3,
                                                   "pointId":1,
                                                   "x":238,
                                                   "y":275,
                                                   "activated":true
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"threelight2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":3,
                                                   "pointId":2,
                                                   "x":145,
                                                   "y":275
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"threelight3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":3,
                                                   "pointId":3,
                                                   "x":329,
                                                   "y":275
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"threelight4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":3,
                                                   "pointId":4,
                                                   "x":191,
                                                   "y":197
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"threelight5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":3,
                                                   "pointId":5,
                                                   "x":284,
                                                   "y":197
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"threelight6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":3,
                                                   "pointId":6,
                                                   "x":144,
                                                   "y":117
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"threelight7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":3,
                                                   "pointId":7,
                                                   "x":237,
                                                   "y":117
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"threelight8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":3,
                                                   "pointId":8,
                                                   "x":328,
                                                   "y":117
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"threelight9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":3,
                                                   "pointId":9,
                                                   "x":193,
                                                   "y":36
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"threelight10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":3,
                                                   "pointId":10,
                                                   "x":281,
                                                   "y":36
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "id":"AllButton3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"BtnHeiyaoshiNotActive",
                                                   "x":439,
                                                   "y":24,
                                                   "height":63,
                                                   "width":63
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
                                          "label":"Hornor",
                                          "y":60,
                                          "width":679.95,
                                          "height":420,
                                          "x":10,
                                          "horizontalScrollPolicy":"off",
                                          "verticalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":128,
                                                   "y":19,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":311,
                                                   "y":19,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":130,
                                                   "y":19,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":174,
                                                   "y":18,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":219,
                                                   "y":18,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":262,
                                                   "y":18,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":309,
                                                   "y":20,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":353,
                                                   "y":19,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":174,
                                                   "y":97,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":264,
                                                   "y":97,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":178,
                                                   "y":98,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":218,
                                                   "y":95,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":264,
                                                   "y":98,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":309,
                                                   "y":95,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":219,
                                                   "y":175,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":172,
                                                   "y":173,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":219,
                                                   "y":175,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":263,
                                                   "y":173,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":311,
                                                   "y":175,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":177,
                                                   "y":250,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine21",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":264,
                                                   "y":250,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine22",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":127,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine23",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":174,
                                                   "y":252,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine24",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":218,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine25",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":264,
                                                   "y":251,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine26",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":308,
                                                   "y":249,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine27",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":355,
                                                   "y":251,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine28",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":128,
                                                   "y":328,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourLine29",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":310,
                                                   "y":327,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":145,
                                                   "y":27,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":189,
                                                   "y":38,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":278,
                                                   "y":38,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":324,
                                                   "y":27,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":189,
                                                   "y":105,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":234,
                                                   "y":115,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":279,
                                                   "y":106,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":187,
                                                   "y":191,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":234,
                                                   "y":183,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":280,
                                                   "y":191,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":143,
                                                   "y":269,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":189,
                                                   "y":259,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":279,
                                                   "y":259,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fourlightArea14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":324,
                                                   "y":268,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":1,
                                                   "x":247,
                                                   "y":80,
                                                   "activated":true
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":2,
                                                   "x":115,
                                                   "y":3
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":3,
                                                   "x":201,
                                                   "y":3
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":4,
                                                   "x":291,
                                                   "y":3
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":5,
                                                   "x":379,
                                                   "y":3
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":6,
                                                   "x":158,
                                                   "y":80
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":7,
                                                   "x":336,
                                                   "y":80
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":8,
                                                   "x":201,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":9,
                                                   "x":291,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":10,
                                                   "x":158,
                                                   "y":234
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":11,
                                                   "x":247,
                                                   "y":234
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":12,
                                                   "x":336,
                                                   "y":234
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":13,
                                                   "x":113,
                                                   "y":311
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":14,
                                                   "x":203,
                                                   "y":311
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":15,
                                                   "x":293,
                                                   "y":311
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fourlight16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":4,
                                                   "pointId":16,
                                                   "x":381,
                                                   "y":311
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "id":"AllButton4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"BtnHeiyaoshiNotActive",
                                                   "x":439,
                                                   "y":24,
                                                   "height":63,
                                                   "width":63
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
                                          "label":"Hornor",
                                          "y":60,
                                          "width":679.95,
                                          "height":420,
                                          "x":10,
                                          "horizontalScrollPolicy":"off",
                                          "verticalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":212,
                                                   "y":19,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":166,
                                                   "y":20,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":213,
                                                   "y":22,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":257,
                                                   "y":19,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":304,
                                                   "y":21,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":169,
                                                   "y":98,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":258,
                                                   "y":98,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":121,
                                                   "y":97,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":169,
                                                   "y":99,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":211,
                                                   "y":96,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":258,
                                                   "y":97,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":302,
                                                   "y":95,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":349,
                                                   "y":97,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":124,
                                                   "y":176,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":303,
                                                   "y":173,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":76,
                                                   "y":174,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":124,
                                                   "y":176,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":167,
                                                   "y":173,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":304,
                                                   "y":173,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":348,
                                                   "y":172,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine21",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":395,
                                                   "y":173,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine22",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":80,
                                                   "y":250,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine23",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":169,
                                                   "y":250,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine24",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":262,
                                                   "y":250,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine25",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":351,
                                                   "y":250,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine26",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":32,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine27",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":79,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine28",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":122,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine29",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":169,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine30",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":213,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine31",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":260,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine32",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":302,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine33",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":349,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine34",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":394,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine35",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":441,
                                                   "y":250,
                                                   "height":83,
                                                   "width":51
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine36",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":33,
                                                   "y":328,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine37",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":123,
                                                   "y":328,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine38",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":214,
                                                   "y":328,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine39",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":303,
                                                   "y":328,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fiveLine40",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":395,
                                                   "y":328,
                                                   "height":6,
                                                   "width":93
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":182,
                                                   "y":38,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":228,
                                                   "y":28,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":274,
                                                   "y":38,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":138,
                                                   "y":115,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":183,
                                                   "y":106,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":273,
                                                   "y":106,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":319,
                                                   "y":114,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":93,
                                                   "y":191,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":138,
                                                   "y":183,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":319,
                                                   "y":183,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":364,
                                                   "y":192,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":48,
                                                   "y":269,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":94,
                                                   "y":259,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":138,
                                                   "y":268,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":184,
                                                   "y":260,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":229,
                                                   "y":268,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":274,
                                                   "y":259,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":318,
                                                   "y":268,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":364,
                                                   "y":260,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"fivelightArea20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":410,
                                                   "y":268,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":1,
                                                   "x":239,
                                                   "y":84,
                                                   "activated":true
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":2,
                                                   "x":194,
                                                   "y":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":3,
                                                   "x":286,
                                                   "y":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":4,
                                                   "x":148,
                                                   "y":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":5,
                                                   "x":331,
                                                   "y":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":6,
                                                   "x":105,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":7,
                                                   "x":194,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":8,
                                                   "x":285,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":9,
                                                   "x":376,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":10,
                                                   "x":59,
                                                   "y":234
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":11,
                                                   "x":150,
                                                   "y":234
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":12,
                                                   "x":240,
                                                   "y":234
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":13,
                                                   "x":331,
                                                   "y":234
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":14,
                                                   "x":424,
                                                   "y":234
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":15,
                                                   "x":19,
                                                   "y":311
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":16,
                                                   "x":105,
                                                   "y":311
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":17,
                                                   "x":194,
                                                   "y":311
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":18,
                                                   "x":286,
                                                   "y":311
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":19,
                                                   "x":378,
                                                   "y":311
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"fivelight20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":5,
                                                   "pointId":20,
                                                   "x":469,
                                                   "y":311
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "id":"AllButton5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"BtnHeiyaoshiNotActive",
                                                   "x":439,
                                                   "y":24,
                                                   "height":63,
                                                   "width":63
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
                                          "label":"Hornor",
                                          "y":60,
                                          "width":679.95,
                                          "height":420,
                                          "x":10,
                                          "horizontalScrollPolicy":"off",
                                          "verticalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":125,
                                                   "y":21,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":171,
                                                   "y":21,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":216,
                                                   "y":21,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":262,
                                                   "y":21,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":305,
                                                   "y":21,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":351,
                                                   "y":21,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":126,
                                                   "y":99,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":217,
                                                   "y":99,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":306,
                                                   "y":99,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":127,
                                                   "y":99,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":170,
                                                   "y":99,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":218,
                                                   "y":99,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":261,
                                                   "y":99,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":307,
                                                   "y":99,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":350,
                                                   "y":99,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":171,
                                                   "y":175,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":263,
                                                   "y":175,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":172,
                                                   "y":175,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":215,
                                                   "y":175,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":263,
                                                   "y":175,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine21",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":306,
                                                   "y":175,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine22",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":129,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine23",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":223,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine24",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":310,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine25",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":80,
                                                   "y":253,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine26",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":127,
                                                   "y":253,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine27",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":169,
                                                   "y":253,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine28",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":219,
                                                   "y":253,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine29",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":260,
                                                   "y":253,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine30",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":309,
                                                   "y":253,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine31",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":351,
                                                   "y":253,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine32",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":397,
                                                   "y":253,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine33",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":82,
                                                   "y":330,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine34",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":173,
                                                   "y":330,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine35",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":262,
                                                   "y":330,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixLine36",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":353,
                                                   "y":330,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":1,
                                                   "x":247,
                                                   "y":312,
                                                   "activated":true
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":2,
                                                   "x":65,
                                                   "y":312
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":3,
                                                   "x":156,
                                                   "y":312
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":4,
                                                   "x":335,
                                                   "y":312
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":5,
                                                   "x":426,
                                                   "y":312
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":6,
                                                   "x":111,
                                                   "y":235
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":7,
                                                   "x":201,
                                                   "y":235
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":8,
                                                   "x":290,
                                                   "y":235
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":9,
                                                   "x":380,
                                                   "y":235
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":10,
                                                   "x":154,
                                                   "y":157
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":11,
                                                   "x":245,
                                                   "y":157
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":12,
                                                   "x":336,
                                                   "y":157
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":13,
                                                   "x":109,
                                                   "y":82
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":14,
                                                   "x":200,
                                                   "y":82
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":15,
                                                   "x":291,
                                                   "y":82
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":16,
                                                   "x":380,
                                                   "y":82
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":17,
                                                   "x":154,
                                                   "y":5
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":18,
                                                   "x":246,
                                                   "y":5
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sixlight19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":6,
                                                   "pointId":19,
                                                   "x":335,
                                                   "y":5
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":141,
                                                   "y":40,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":232,
                                                   "y":40,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":321,
                                                   "y":40,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":142,
                                                   "y":107,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":233,
                                                   "y":107,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":322,
                                                   "y":107,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":187,
                                                   "y":183,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":278,
                                                   "y":183,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":143,
                                                   "y":262,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":234,
                                                   "y":262,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":323,
                                                   "y":262,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":97,
                                                   "y":270,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":188,
                                                   "y":270,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":277,
                                                   "y":270,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sixlightArea7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":367,
                                                   "y":270,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "id":"AllButton6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"BtnHeiyaoshiNotActive",
                                                   "x":439,
                                                   "y":24,
                                                   "height":63,
                                                   "width":63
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
                                          "label":"Hornor",
                                          "y":60,
                                          "width":679.95,
                                          "height":420,
                                          "x":10,
                                          "horizontalScrollPolicy":"off",
                                          "verticalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":214,
                                                   "y":22,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":263,
                                                   "y":22,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":127,
                                                   "y":99,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":216,
                                                   "y":99,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":309,
                                                   "y":99,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":127,
                                                   "y":99,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":170,
                                                   "y":99,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":216,
                                                   "y":99,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":259,
                                                   "y":99,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":309,
                                                   "y":99,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":351,
                                                   "y":99,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":36,
                                                   "y":176,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":82,
                                                   "y":176,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":125,
                                                   "y":176,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":171,
                                                   "y":176,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":215,
                                                   "y":176,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":261,
                                                   "y":176,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":306,
                                                   "y":176,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":352,
                                                   "y":176,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":395,
                                                   "y":176,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine21",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":444,
                                                   "y":176,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine22",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":37,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine23",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":126,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine24",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":215,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine25",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":306,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine26",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":396,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine27",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":37,
                                                   "y":252,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine28",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":83,
                                                   "y":252,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine29",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":127,
                                                   "y":252,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine30",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":170,
                                                   "y":252,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine31",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":215,
                                                   "y":252,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine32",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":259,
                                                   "y":252,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine33",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":307,
                                                   "y":252,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine34",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":350,
                                                   "y":252,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine35",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":397,
                                                   "y":252,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenLine36",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":442,
                                                   "y":252,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":1,
                                                   "x":244,
                                                   "y":314,
                                                   "activated":true
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":2,
                                                   "x":66,
                                                   "y":314
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":3,
                                                   "x":155,
                                                   "y":314
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":4,
                                                   "x":335,
                                                   "y":314
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":5,
                                                   "x":425,
                                                   "y":314
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":6,
                                                   "x":21,
                                                   "y":236
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":7,
                                                   "x":112,
                                                   "y":236
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":8,
                                                   "x":199,
                                                   "y":236
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":9,
                                                   "x":290,
                                                   "y":236
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":10,
                                                   "x":381,
                                                   "y":236
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":11,
                                                   "x":471,
                                                   "y":236
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":12,
                                                   "x":65,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":13,
                                                   "x":155,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":14,
                                                   "x":244,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":15,
                                                   "x":336,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":16,
                                                   "x":426,
                                                   "y":160
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":17,
                                                   "x":109,
                                                   "y":82
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":18,
                                                   "x":200,
                                                   "y":82
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":19,
                                                   "x":291,
                                                   "y":82
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":20,
                                                   "x":382,
                                                   "y":82
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"sevenlight21",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":7,
                                                   "pointId":21,
                                                   "x":244,
                                                   "y":5
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":231,
                                                   "y":39,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":142,
                                                   "y":107,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":231,
                                                   "y":107,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":324,
                                                   "y":107,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":52,
                                                   "y":194,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":142,
                                                   "y":194,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":231,
                                                   "y":194,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":322,
                                                   "y":194,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":412,
                                                   "y":194,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":53,
                                                   "y":262,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":142,
                                                   "y":262,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":231,
                                                   "y":262,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":322,
                                                   "y":262,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"sevenlightArea5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":413,
                                                   "y":262,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "id":"AllButton7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"BtnHeiyaoshiNotActive",
                                                   "x":439,
                                                   "y":24,
                                                   "height":63,
                                                   "width":63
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
                                          "label":"Hornor",
                                          "y":60,
                                          "width":679.95,
                                          "height":420,
                                          "x":10,
                                          "horizontalScrollPolicy":"off",
                                          "verticalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":56,
                                                   "y":20,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":55,
                                                   "y":20,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":100,
                                                   "y":20,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":149,
                                                   "y":20,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":102,
                                                   "y":98,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":54,
                                                   "y":98,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":103,
                                                   "y":98,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":145,
                                                   "y":98,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":57,
                                                   "y":175,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":242,
                                                   "y":175,
                                                   "width":93,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":58,
                                                   "y":178,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":99,
                                                   "y":178,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":149,
                                                   "y":178,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":192,
                                                   "y":178,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":241,
                                                   "y":178,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":283,
                                                   "y":178,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":334,
                                                   "y":178,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":102,
                                                   "y":254,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":195,
                                                   "y":254,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":286,
                                                   "y":254,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine21",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":378,
                                                   "y":254,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine22",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":102,
                                                   "y":254,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine23",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":146,
                                                   "y":254,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine24",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":194,
                                                   "y":254,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine25",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":238,
                                                   "y":254,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine26",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":285,
                                                   "y":254,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine27",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":331,
                                                   "y":254,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine28",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":378,
                                                   "y":254,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine29",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":422,
                                                   "y":254,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine30",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":148,
                                                   "y":332,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightLine31",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":333,
                                                   "y":332,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":71,
                                                   "y":29,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":117,
                                                   "y":38,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":117,
                                                   "y":105,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":71,
                                                   "y":115,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":72,
                                                   "y":184,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":256,
                                                   "y":184,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":117,
                                                   "y":194,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":210,
                                                   "y":194,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":302,
                                                   "y":194,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":117,
                                                   "y":263,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":209,
                                                   "y":263,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":301,
                                                   "y":263,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":393,
                                                   "y":263,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":163,
                                                   "y":271,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"eightlightArea5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":348,
                                                   "y":271,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":1,
                                                   "x":451,
                                                   "y":237,
                                                   "activated":true
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":2,
                                                   "x":130,
                                                   "y":315
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":3,
                                                   "x":221,
                                                   "y":315
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":4,
                                                   "x":314,
                                                   "y":315
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":5,
                                                   "x":406,
                                                   "y":315
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":6,
                                                   "x":84,
                                                   "y":237
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":7,
                                                   "x":176,
                                                   "y":237
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":8,
                                                   "x":269,
                                                   "y":237
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":9,
                                                   "x":360,
                                                   "y":237
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":10,
                                                   "x":38,
                                                   "y":158
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":11,
                                                   "x":130,
                                                   "y":158
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":12,
                                                   "x":223,
                                                   "y":158
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":13,
                                                   "x":314,
                                                   "y":158
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":14,
                                                   "x":84,
                                                   "y":80
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":15,
                                                   "x":175,
                                                   "y":80
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":16,
                                                   "x":37,
                                                   "y":4
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"eightlight17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":8,
                                                   "pointId":17,
                                                   "x":130,
                                                   "y":4
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "id":"AllButton8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"BtnHeiyaoshiNotActive",
                                                   "x":439,
                                                   "y":24,
                                                   "height":63,
                                                   "width":63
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
                                          "label":"Hornor",
                                          "y":60,
                                          "width":679.95,
                                          "height":420,
                                          "x":10,
                                          "horizontalScrollPolicy":"off",
                                          "verticalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":212,
                                                   "y":20,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":261,
                                                   "y":20,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":123,
                                                   "y":96,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":216,
                                                   "y":96,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":303,
                                                   "y":96,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":124,
                                                   "y":96,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":167,
                                                   "y":96,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":215,
                                                   "y":96,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":257,
                                                   "y":96,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":304,
                                                   "y":96,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":347,
                                                   "y":96,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":168,
                                                   "y":175,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":260,
                                                   "y":175,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":120,
                                                   "y":175,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":167,
                                                   "y":175,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":211,
                                                   "y":175,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":260,
                                                   "y":175,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":302,
                                                   "y":175,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":351,
                                                   "y":175,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":121,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine21",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":212,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine22",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":307,
                                                   "y":253,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine23",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":213,
                                                   "y":254,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"nineLine24",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":257,
                                                   "y":254,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":1,
                                                   "x":241,
                                                   "y":158,
                                                   "activated":true
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":2,
                                                   "x":242,
                                                   "y":3
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":3,
                                                   "x":106,
                                                   "y":78
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":4,
                                                   "x":197,
                                                   "y":78
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":5,
                                                   "x":286,
                                                   "y":78
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":6,
                                                   "x":377,
                                                   "y":78
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":7,
                                                   "x":152,
                                                   "y":158
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":8,
                                                   "x":332,
                                                   "y":158
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":9,
                                                   "x":106,
                                                   "y":235
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":10,
                                                   "x":196,
                                                   "y":235
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":11,
                                                   "x":286,
                                                   "y":235
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":12,
                                                   "x":377,
                                                   "y":235
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"ninelight13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":9,
                                                   "pointId":13,
                                                   "x":240,
                                                   "y":312
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":229,
                                                   "y":37,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":139,
                                                   "y":104,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":228,
                                                   "y":104,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":319,
                                                   "y":104,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":183,
                                                   "y":115,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":274,
                                                   "y":115,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":183,
                                                   "y":183,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":274,
                                                   "y":183,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":137,
                                                   "y":193,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":227,
                                                   "y":193,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":319,
                                                   "y":193,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"ninelightArea12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":229,
                                                   "y":262,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "id":"AllButton9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"BtnHeiyaoshiNotActive",
                                                   "x":439,
                                                   "y":24,
                                                   "height":63,
                                                   "width":63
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
                                          "label":"Hornor",
                                          "y":60,
                                          "width":679.95,
                                          "height":420,
                                          "x":10,
                                          "horizontalScrollPolicy":"off",
                                          "verticalScrollPolicy":"off",
                                          "childDescriptors":[new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":85,
                                                   "y":19,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":175,
                                                   "y":19,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":267,
                                                   "y":19,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":355,
                                                   "y":19,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":86,
                                                   "y":18,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":129,
                                                   "y":18,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":176,
                                                   "y":18,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":219,
                                                   "y":18,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":268,
                                                   "y":18,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":311,
                                                   "y":18,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":356,
                                                   "y":18,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":399,
                                                   "y":18,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":130,
                                                   "y":97,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":219,
                                                   "y":97,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":310,
                                                   "y":97,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":132,
                                                   "y":95,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":175,
                                                   "y":95,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":311,
                                                   "y":95,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":352,
                                                   "y":95,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":130,
                                                   "y":173,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine21",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":179,
                                                   "y":173,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine22",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":309,
                                                   "y":173,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine23",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":358,
                                                   "y":173,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine24",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":130,
                                                   "y":248,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine25",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":220,
                                                   "y":248,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine26",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":309,
                                                   "y":248,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine27",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":85,
                                                   "y":249,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine28",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":134,
                                                   "y":249,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine29",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":175,
                                                   "y":249,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine30",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":224,
                                                   "y":249,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine31",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":264,
                                                   "y":249,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine32",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":313,
                                                   "y":249,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine33",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":355,
                                                   "y":249,
                                                   "width":51,
                                                   "height":84
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine34",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":404,
                                                   "y":249,
                                                   "width":51,
                                                   "height":83
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine35",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":86,
                                                   "y":326,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine36",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":176,
                                                   "y":326,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine37",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":265,
                                                   "y":326,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenLine38",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":356,
                                                   "y":326,
                                                   "width":93,
                                                   "height":6
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":1,
                                                   "x":250,
                                                   "y":309,
                                                   "activated":true
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":2,
                                                   "x":69,
                                                   "y":309
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":3,
                                                   "x":160,
                                                   "y":309
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":4,
                                                   "x":339,
                                                   "y":309
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":5,
                                                   "x":430,
                                                   "y":309
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":6,
                                                   "x":116,
                                                   "y":231
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":7,
                                                   "x":205,
                                                   "y":231
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":8,
                                                   "x":294,
                                                   "y":231
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":9,
                                                   "x":385,
                                                   "y":231
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":10,
                                                   "x":160,
                                                   "y":154
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":11,
                                                   "x":339,
                                                   "y":154
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":12,
                                                   "x":114,
                                                   "y":80
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":13,
                                                   "x":204,
                                                   "y":80
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":14,
                                                   "x":296,
                                                   "y":80
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":15,
                                                   "x":384,
                                                   "y":80
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":16,
                                                   "x":69,
                                                   "y":4
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":17,
                                                   "x":158,
                                                   "y":4
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":18,
                                                   "x":250,
                                                   "y":4
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight19",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":19,
                                                   "x":341,
                                                   "y":4
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":HeiYaoShiPoint,
                                             "id":"tenlight20",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "pIndex":10,
                                                   "pointId":20,
                                                   "x":429,
                                                   "y":4
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea12",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":101,
                                                   "y":27,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea14",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":191,
                                                   "y":27,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea16",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":283,
                                                   "y":27,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea18",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":371,
                                                   "y":27,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea13",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":145,
                                                   "y":37,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea15",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":236,
                                                   "y":37,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea17",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":327,
                                                   "y":37,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":147,
                                                   "y":105,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea11",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":326,
                                                   "y":105,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea8",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":147,
                                                   "y":188,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea9",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":326,
                                                   "y":188,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea2",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":148,
                                                   "y":255,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea4",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":237,
                                                   "y":255,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea6",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":327,
                                                   "y":255,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea1",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":102,
                                                   "y":269,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea3",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":191,
                                                   "y":269,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea5",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":281,
                                                   "y":269,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Image,
                                             "id":"tenlightArea7",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "x":372,
                                                   "y":269,
                                                   "width":65,
                                                   "height":57
                                                };
                                             }
                                          }),new UIComponentDescriptor({
                                             "type":Button,
                                             "id":"AllButton10",
                                             "propertiesFactory":function():Object
                                             {
                                                return {
                                                   "styleName":"BtnHeiyaoshiNotActive",
                                                   "x":439,
                                                   "y":50,
                                                   "height":63,
                                                   "width":63
                                                };
                                             }
                                          })]
                                       };
                                    }
                                 })]
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Button,
                           "events":{"click":"___HeiYaoShiPanel_Button11_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"BtnShowButtons",
                                 "x":0,
                                 "y":395,
                                 "height":41,
                                 "width":15
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Button,
                           "events":{"click":"___HeiYaoShiPanel_Button12_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"BtnHideButtons",
                                 "x":512,
                                 "y":395,
                                 "height":41,
                                 "width":15
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"smallFigure0",
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":23,
                                 "y":363,
                                 "width":97,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"smallFigure1",
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":120,
                                 "y":363,
                                 "width":97,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"smallFigure2",
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":217,
                                 "y":363,
                                 "width":97,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"smallFigure3",
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":314,
                                 "y":363,
                                 "width":97,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"smallFigure4",
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":411,
                                 "y":363,
                                 "width":97,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"smallFigurezi0",
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":23,
                                 "y":363,
                                 "width":97,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"smallFigurezi1",
                           "events":{"click":"__smallFigurezi1_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":120,
                                 "y":363,
                                 "width":97,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"smallFigurezi2",
                           "events":{"click":"__smallFigurezi2_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":217,
                                 "y":363,
                                 "width":97,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"smallFigurezi3",
                           "events":{"click":"__smallFigurezi3_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":314,
                                 "y":363,
                                 "width":97,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":Image,
                           "id":"smallFigurezi4",
                           "events":{"click":"__smallFigurezi4_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "x":411,
                                 "y":363,
                                 "width":97,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":BasicGlowButton,
                           "id":"bangBtn0",
                           "events":{"click":"__bangBtn0_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"BtnHeiyaoshiSmall",
                                 "selected":true,
                                 "labelPlacement":"bottom",
                                 "width":97,
                                 "x":23,
                                 "y":363,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":BasicGlowButton,
                           "id":"bangBtn1",
                           "events":{"click":"__bangBtn1_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"BtnHeiyaoshiSmall",
                                 "width":97,
                                 "x":120,
                                 "y":363,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":BasicGlowButton,
                           "id":"bangBtn2",
                           "events":{"click":"__bangBtn2_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"BtnHeiyaoshiSmall",
                                 "width":97,
                                 "x":217,
                                 "y":363,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":BasicGlowButton,
                           "id":"bangBtn3",
                           "events":{"click":"__bangBtn3_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"BtnHeiyaoshiSmall",
                                 "width":97,
                                 "x":314,
                                 "y":363,
                                 "height":97
                              };
                           }
                        }),new UIComponentDescriptor({
                           "type":BasicGlowButton,
                           "id":"bangBtn4",
                           "events":{"click":"__bangBtn4_click"},
                           "propertiesFactory":function():Object
                           {
                              return {
                                 "styleName":"BtnHeiyaoshiSmall",
                                 "width":97,
                                 "x":411,
                                 "y":363,
                                 "height":97
                              };
                           }
                        })]
                     };
                  }
               })]
            };
         }
      });
      
      private var _1542855616tenlight9:HeiYaoShiPoint;
      
      private var _144955827tenlightArea9:Image;
      
      public function HeiYaoShiPanel()
      {
         super();
         mx_internal::_document = this;
         this.width = 750;
         this.height = 530;
         this.styleName = "StandardContent";
         this.cacheAsBitmap = true;
         this.x = 103;
         this.y = 102;
         this.addEventListener("creationComplete",___HeiYaoShiPanel_DragableCanvas1_creationComplete);
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         HeiYaoShiPanel._watcherSetupUtil = param1;
      }
      
      public function set oneLine5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984544763oneLine5;
         if(_loc2_ !== param1)
         {
            this._1984544763oneLine5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"oneLine5",_loc2_,param1));
         }
      }
      
      public function set oneLine2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984544760oneLine2;
         if(_loc2_ !== param1)
         {
            this._1984544760oneLine2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"oneLine2",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get oneLine4() : Image
      {
         return this._1984544762oneLine4;
      }
      
      private function bigPicOperation(param1:Boolean, param2:int) : void
      {
         var _loc7_:Boolean = false;
         var _loc8_:Boolean = false;
         var _loc9_:Number = NaN;
         var _loc10_:Number = NaN;
         var _loc11_:Number = NaN;
         var _loc12_:* = undefined;
         var _loc13_:int = 0;
         var _loc15_:String = null;
         var _loc16_:String = null;
         var _loc18_:Array = null;
         var _loc19_:* = undefined;
         var _loc20_:int = 0;
         var _loc21_:Object = null;
         var _loc22_:Object = null;
         var _loc23_:Number = NaN;
         var _loc24_:String = null;
         if(param2 <= 0)
         {
            return;
         }
         var _loc3_:String = FigureNumArr[tempFigure];
         var _loc4_:Object = null;
         var _loc5_:Object = null;
         var _loc6_:int = -1;
         if(param2 < 4)
         {
            _loc6_ = tempFigure + 1;
         }
         else
         {
            _loc6_ = tempFigure + 1 + 10;
         }
         if(param1 && (param2 == 1 || param2 == 4))
         {
            _loc4_ = heiyaoshiData.actLine;
            _loc5_ = heiyaoshiData.actArea;
            _loc7_ = _loc8_ = true;
         }
         else
         {
            _loc4_ = LineType[tempFigure + 1];
            _loc5_ = TRIANGLE_FIGURE[_loc6_];
         }
         if(param1 && (param2 != 3 && param2 != 6))
         {
            if(param2 < 4)
            {
               _loc9_ = 2080130103000;
               _loc10_ = 2080130103002;
               _loc11_ = 2080130103001;
            }
            else
            {
               _loc9_ = 2080130103023;
               _loc10_ = 2080130103025;
               _loc11_ = 2080130103024;
            }
         }
         else if(param2 < 4)
         {
            _loc9_ = 2080130104000;
            _loc10_ = 2080130104002;
            _loc11_ = 2080130104001;
         }
         else if(param2 == 6)
         {
            _loc9_ = 2080130103000;
            _loc10_ = 2080130103002;
            _loc11_ = 2080130103001;
         }
         else
         {
            _loc9_ = 2080130104023;
            _loc10_ = 2080130104025;
            _loc11_ = 2080130104024;
         }
         if(_loc8_)
         {
            _loc18_ = LineType[tempFigure + 1];
            for(_loc19_ in _loc4_)
            {
               if(_loc18_[_loc19_ - 1] == 0)
               {
                  this[_loc3_ + "Line" + _loc19_].source = ResManager.getResUrl(_loc9_);
               }
               if(_loc18_[_loc19_ - 1] == 1)
               {
                  this[_loc3_ + "Line" + _loc19_].source = ResManager.getResUrl(_loc10_);
               }
               if(_loc18_[_loc19_ - 1] == 2)
               {
                  this[_loc3_ + "Line" + _loc19_].source = ResManager.getResUrl(_loc11_);
               }
            }
         }
         else
         {
            _loc20_ = 0;
            while(_loc20_ < _loc4_.length)
            {
               if(_loc4_[_loc20_] == 0)
               {
                  this[_loc3_ + "Line" + (_loc20_ + 1)].source = ResManager.getResUrl(_loc9_);
               }
               if(_loc4_[_loc20_] == 1)
               {
                  this[_loc3_ + "Line" + (_loc20_ + 1)].source = ResManager.getResUrl(_loc10_);
               }
               if(_loc4_[_loc20_] == 2)
               {
                  this[_loc3_ + "Line" + (_loc20_ + 1)].source = ResManager.getResUrl(_loc11_);
               }
               _loc20_++;
            }
         }
         for(_loc12_ in _loc5_)
         {
            _loc15_ = "";
            _loc21_ = null;
            _loc22_ = null;
            _loc16_ = "";
            _loc23_ = 0;
            if(param2 < 4)
            {
               _loc21_ = TRIANGLE_FIGURE[_loc6_][_loc12_];
               if(param1)
               {
                  _loc16_ = Language.HEIYAOSHI_PANEL[15];
                  _loc23_ = Number(TRIANGLE_FIGURE[_loc6_][_loc12_].LResNum);
               }
               else
               {
                  _loc16_ = Language.HEIYAOSHI_PANEL[9];
                  _loc23_ = Number(TRIANGLE_FIGURE[_loc6_][_loc12_].AResNum);
               }
               _loc15_ = _loc16_;
               _loc22_ = _loc21_.attribute;
               for(_loc24_ in _loc22_)
               {
                  if(Number(_loc24_) == 59 || Number(_loc24_) == 60 || Number(_loc24_) == 62 || Number(_loc24_) == 63)
                  {
                     _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc22_[_loc24_] * 100 + "%";
                  }
                  else
                  {
                     _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc22_[_loc24_];
                  }
               }
            }
            else
            {
               _loc21_ = TRIANGLE_FIGURE[tempFigure + 1][_loc12_];
               _loc15_ = _loc16_ = Language.HEIYAOSHI_PANEL[15];
               _loc22_ = _loc21_.attribute;
               for(_loc24_ in _loc22_)
               {
                  if(Number(_loc24_) == 59 || Number(_loc24_) == 60 || Number(_loc24_) == 62 || Number(_loc24_) == 63)
                  {
                     _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc22_[_loc24_] * 100 + "%";
                  }
                  else
                  {
                     _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc22_[_loc24_];
                  }
               }
               _loc21_ = TRIANGLE_FIGURE[_loc6_][_loc12_];
               if(param1 && (param2 != 3 && param2 != 6))
               {
                  _loc16_ = Language.HEIYAOSHI_PANEL[19];
                  _loc23_ = Number(TRIANGLE_FIGURE[_loc6_][_loc12_].LResNum);
               }
               else
               {
                  _loc16_ = Language.HEIYAOSHI_PANEL[16];
                  _loc23_ = Number(TRIANGLE_FIGURE[_loc6_][_loc12_].AResNum);
               }
               _loc15_ += "\n\n" + _loc16_;
               _loc22_ = _loc21_.attribute;
               for(_loc24_ in _loc22_)
               {
                  if(Number(_loc24_) == 59 || Number(_loc24_) == 60 || Number(_loc24_) == 62 || Number(_loc24_) == 63)
                  {
                     _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc22_[_loc24_] * 100 + "%";
                  }
                  else
                  {
                     _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc22_[_loc24_];
                  }
               }
            }
            this[_loc3_ + "lightArea" + _loc12_].toolTip = _loc15_;
            this[_loc3_ + "lightArea" + _loc12_].source = ResManager.getResUrl(_loc23_);
         }
         _loc13_ = 1;
         while(_loc13_ <= AllPointNumArr[tempFigure])
         {
            if(param2 < 4)
            {
               this[_loc3_ + "light" + _loc13_].image.source = ResManager.getResUrl(2080130102070);
               this[_loc3_ + "light" + _loc13_].button.styleName = "BtnHeiyaoshiPointNotActive";
               this[_loc3_ + "light" + _loc13_].pStage = 0;
            }
            else if(param2 == 6)
            {
               this[_loc3_ + "light" + _loc13_].image.source = ResManager.getResUrl(2080130102070);
               this[_loc3_ + "light" + _loc13_].button.styleName = "BtnHeiyaoshiPointNotActive";
               this[_loc3_ + "light" + _loc13_].pStage = 0;
            }
            else
            {
               this[_loc3_ + "light" + _loc13_].image.source = ResManager.getResUrl(2080130106063);
               this[_loc3_ + "light" + _loc13_].button.styleName = "BtnHeiyaoshiPointNotActiveStage2";
               this[_loc3_ + "light" + _loc13_].pStage = 10;
            }
            if(param1 && (param2 == 2 || param2 == 5 || param2 == 7 || param2 == 6))
            {
               this[_loc3_ + "light" + _loc13_].activated = true;
            }
            else
            {
               this[_loc3_ + "light" + _loc13_].activated = false;
            }
            _loc13_++;
         }
         if(_loc7_)
         {
            for(_loc19_ in heiyaoshiData.actPoint)
            {
               this[_loc3_ + "light" + heiyaoshiData.actPoint[_loc19_]].activated = true;
            }
         }
         var _loc14_:Object = null;
         _loc15_ = "";
         _loc16_ = "";
         var _loc17_:String = "BtnHeiyaoshiNotActive";
         if(param2 < 4)
         {
            _loc14_ = HeiYaoShiConfig.ALL_HEIYAOSHI[_loc6_];
            if(param2 == 2)
            {
               _loc16_ = Language.HEIYAOSHI_PANEL[17];
               _loc17_ = "BtnHeiyaoshiActived";
            }
            else
            {
               _loc16_ = Language.HEIYAOSHI_PANEL[13];
            }
            _loc15_ = _loc16_;
            for(_loc24_ in _loc14_)
            {
               if(Number(_loc24_) == 59 || Number(_loc24_) == 60 || Number(_loc24_) == 62 || Number(_loc24_) == 63)
               {
                  _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc14_[_loc24_] * 100 + "%";
               }
               else
               {
                  _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc14_[_loc24_];
               }
            }
         }
         else
         {
            _loc14_ = HeiYaoShiConfig.ALL_HEIYAOSHI[tempFigure + 1];
            _loc15_ = _loc16_ = Language.HEIYAOSHI_PANEL[17];
            for(_loc24_ in _loc14_)
            {
               if(Number(_loc24_) == 59 || Number(_loc24_) == 60 || Number(_loc24_) == 62 || Number(_loc24_) == 63)
               {
                  _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc14_[_loc24_] * 100 + "%";
               }
               else
               {
                  _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc14_[_loc24_];
               }
            }
            _loc14_ = HeiYaoShiConfig.ALL_HEIYAOSHI[_loc6_];
            if(param2 == 5 || param2 == 7)
            {
               _loc15_ = _loc16_ = Language.HEIYAOSHI_PANEL[20];
            }
            else
            {
               _loc16_ = Language.HEIYAOSHI_PANEL[18];
               _loc15_ += "\n\n" + _loc16_;
            }
            _loc17_ = "BtnHeiyaoshiActived";
            for(_loc24_ in _loc14_)
            {
               if(Number(_loc24_) == 59 || Number(_loc24_) == 60 || Number(_loc24_) == 62 || Number(_loc24_) == 63)
               {
                  _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc14_[_loc24_] * 100 + "%";
               }
               else
               {
                  _loc15_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc24_] + " +" + _loc14_[_loc24_];
               }
            }
         }
         this["AllButton" + (tempFigure + 1)].toolTip = _loc15_;
         (this["AllButton" + (tempFigure + 1)] as Button).styleName = _loc17_;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight2() : HeiYaoShiPoint
      {
         return this._273199145sevenlight2;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight4() : HeiYaoShiPoint
      {
         return this._273199147sevenlight4;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight6() : HeiYaoShiPoint
      {
         return this._273199149sevenlight6;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight7() : HeiYaoShiPoint
      {
         return this._273199150sevenlight7;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight1() : HeiYaoShiPoint
      {
         return this._273199144sevenlight1;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight3() : HeiYaoShiPoint
      {
         return this._273199146sevenlight3;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea10() : Image
      {
         return this._1725050931eightlightArea10;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea11() : Image
      {
         return this._1725050932eightlightArea11;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea12() : Image
      {
         return this._1725050933eightlightArea12;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea14() : Image
      {
         return this._1725050935eightlightArea14;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea15() : Image
      {
         return this._1725050936eightlightArea15;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight9() : HeiYaoShiPoint
      {
         return this._273199152sevenlight9;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea13() : Image
      {
         return this._1725050934eightlightArea13;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight8() : HeiYaoShiPoint
      {
         return this._273199151sevenlight8;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight5() : HeiYaoShiPoint
      {
         return this._273199148sevenlight5;
      }
      
      public function set sevenlight1(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._273199144sevenlight1;
         if(_loc2_ !== param1)
         {
            this._273199144sevenlight1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight1",_loc2_,param1));
         }
      }
      
      public function set sevenlight3(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._273199146sevenlight3;
         if(_loc2_ !== param1)
         {
            this._273199146sevenlight3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight3",_loc2_,param1));
         }
      }
      
      public function set sevenlight5(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._273199148sevenlight5;
         if(_loc2_ !== param1)
         {
            this._273199148sevenlight5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight5",_loc2_,param1));
         }
      }
      
      public function set sevenlight6(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._273199149sevenlight6;
         if(_loc2_ !== param1)
         {
            this._273199149sevenlight6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight6",_loc2_,param1));
         }
      }
      
      public function set sevenlight7(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._273199150sevenlight7;
         if(_loc2_ !== param1)
         {
            this._273199150sevenlight7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight7",_loc2_,param1));
         }
      }
      
      public function set sevenlight8(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._273199151sevenlight8;
         if(_loc2_ !== param1)
         {
            this._273199151sevenlight8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight8",_loc2_,param1));
         }
      }
      
      public function set sevenlight2(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._273199145sevenlight2;
         if(_loc2_ !== param1)
         {
            this._273199145sevenlight2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight2",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine10() : Image
      {
         return this._790478747nineLine10;
      }
      
      public function set eightlightArea11(param1:Image) : void
      {
         var _loc2_:Object = this._1725050932eightlightArea11;
         if(_loc2_ !== param1)
         {
            this._1725050932eightlightArea11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea11",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine14() : Image
      {
         return this._790478743nineLine14;
      }
      
      public function set eightlightArea12(param1:Image) : void
      {
         var _loc2_:Object = this._1725050933eightlightArea12;
         if(_loc2_ !== param1)
         {
            this._1725050933eightlightArea12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea12",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine16() : Image
      {
         return this._790478741nineLine16;
      }
      
      public function set eightlightArea10(param1:Image) : void
      {
         var _loc2_:Object = this._1725050931eightlightArea10;
         if(_loc2_ !== param1)
         {
            this._1725050931eightlightArea10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea10",_loc2_,param1));
         }
      }
      
      public function set eightlightArea14(param1:Image) : void
      {
         var _loc2_:Object = this._1725050935eightlightArea14;
         if(_loc2_ !== param1)
         {
            this._1725050935eightlightArea14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea14",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine13() : Image
      {
         return this._790478744nineLine13;
      }
      
      public function set eightlightArea15(param1:Image) : void
      {
         var _loc2_:Object = this._1725050936eightlightArea15;
         if(_loc2_ !== param1)
         {
            this._1725050936eightlightArea15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea15",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine15() : Image
      {
         return this._790478742nineLine15;
      }
      
      public function set eightlightArea13(param1:Image) : void
      {
         var _loc2_:Object = this._1725050934eightlightArea13;
         if(_loc2_ !== param1)
         {
            this._1725050934eightlightArea13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea13",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine18() : Image
      {
         return this._790478739nineLine18;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine11() : Image
      {
         return this._790478746nineLine11;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine12() : Image
      {
         return this._790478745nineLine12;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine17() : Image
      {
         return this._790478740nineLine17;
      }
      
      public function set sevenlight4(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._273199147sevenlight4;
         if(_loc2_ !== param1)
         {
            this._273199147sevenlight4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight4",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine20() : Image
      {
         return this._790478716nineLine20;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine21() : Image
      {
         return this._790478715nineLine21;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine19() : Image
      {
         return this._790478738nineLine19;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine23() : Image
      {
         return this._790478713nineLine23;
      }
      
      private function getStageOfHeiYaoShi(param1:int, param2:int) : int
      {
         var _loc3_:* = undefined;
         if(param2 <= 0 || param2 > 21)
         {
            return 0;
         }
         if(param2 == 21)
         {
            return 7;
         }
         if(param2 < 11)
         {
            if(param2 == param1 + 1)
            {
               return 1;
            }
            if(param2 > param1 + 1)
            {
               return 2;
            }
            if(param2 < param1 + 1)
            {
               return 3;
            }
         }
         else
         {
            _loc3_ = param2 - 10;
            if(_loc3_ == param1 + 1)
            {
               return 4;
            }
            if(_loc3_ > param1 + 1)
            {
               return 5;
            }
            if(_loc3_ < param1 + 1)
            {
               return 6;
            }
         }
         return 0;
      }
      
      public function gotoLightHeiyaoshiArea(param1:Object, param2:Object) : void
      {
         var _loc5_:String = null;
         var _loc6_:* = undefined;
         var _loc7_:String = null;
         var _loc8_:Object = null;
         var _loc9_:Object = null;
         var _loc10_:String = null;
         var _loc11_:Number = NaN;
         var _loc12_:String = null;
         var _loc13_:* = undefined;
         var _loc14_:Number = NaN;
         var _loc15_:Number = NaN;
         var _loc3_:int = getStageOfHeiYaoShi(tempFigure,heiyaoshiData.lastActFigure);
         var _loc4_:int = 0;
         if(_loc3_ < 4)
         {
            _loc4_ = tempFigure + 1;
         }
         else
         {
            _loc4_ = tempFigure + 1 + 10;
         }
         if(param1)
         {
            _loc5_ = FigureNumArr[tempFigure];
            for(_loc6_ in param1)
            {
               _loc7_ = "";
               _loc8_ = null;
               _loc9_ = null;
               _loc10_ = "";
               _loc11_ = 0;
               if(_loc3_ < 4)
               {
                  _loc8_ = TRIANGLE_FIGURE[_loc4_][_loc6_];
                  _loc10_ = Language.HEIYAOSHI_PANEL[15];
                  _loc11_ = Number(TRIANGLE_FIGURE[_loc4_][_loc6_].LResNum);
                  _loc7_ = _loc10_;
                  _loc9_ = _loc8_.attribute;
                  for(_loc12_ in _loc9_)
                  {
                     if(Number(_loc12_) == 59 || Number(_loc12_) == 60 || Number(_loc12_) == 62 || Number(_loc12_) == 63)
                     {
                        _loc7_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc12_] + " +" + _loc9_[_loc12_] * 100 + "%";
                     }
                     else
                     {
                        _loc7_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc12_] + " +" + _loc9_[_loc12_];
                     }
                  }
               }
               else
               {
                  _loc8_ = TRIANGLE_FIGURE[tempFigure + 1][_loc6_];
                  _loc7_ = _loc10_ = Language.HEIYAOSHI_PANEL[15];
                  _loc9_ = _loc8_.attribute;
                  for(_loc12_ in _loc9_)
                  {
                     if(Number(_loc12_) == 59 || Number(_loc12_) == 60 || Number(_loc12_) == 62 || Number(_loc12_) == 63)
                     {
                        _loc7_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc12_] + " +" + _loc9_[_loc12_] * 100 + "%";
                     }
                     else
                     {
                        _loc7_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc12_] + " +" + _loc9_[_loc12_];
                     }
                  }
                  _loc8_ = TRIANGLE_FIGURE[_loc4_][_loc6_];
                  _loc10_ = Language.HEIYAOSHI_PANEL[19];
                  _loc11_ = Number(TRIANGLE_FIGURE[_loc4_][_loc6_].LResNum);
                  _loc7_ += "\n" + _loc10_;
                  _loc9_ = _loc8_.attribute;
                  for(_loc12_ in _loc9_)
                  {
                     if(Number(_loc12_) == 59 || Number(_loc12_) == 60 || Number(_loc12_) == 62 || Number(_loc12_) == 63)
                     {
                        _loc7_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc12_] + " +" + _loc9_[_loc12_] * 100 + "%";
                     }
                     else
                     {
                        _loc7_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc12_] + " +" + _loc9_[_loc12_];
                     }
                  }
               }
               this[_loc5_ + "lightArea" + _loc6_].toolTip = _loc7_;
               this[_loc5_ + "lightArea" + _loc6_].source = ResManager.getResUrl(_loc11_);
            }
         }
         if(param2)
         {
            heiyaoshiData.Buff = param2;
            for(_loc13_ in heiyaoshiData.Buff)
            {
               _loc14_ = Number(heiyaoshiData.Buff[_loc13_]);
               _loc15_ = Math.round(_loc14_ * 1000) / 1000;
               if(Number(_loc13_) == 59 || Number(_loc13_) == 60 || Number(_loc13_) == 62 || Number(_loc13_) == 63)
               {
                  this["buff" + _loc13_].htmlText = "+" + Math.round(_loc15_ * 10000) / 100 + "%";
               }
               else
               {
                  this["buff" + _loc13_].htmlText = "+" + _loc15_;
               }
            }
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine24() : Image
      {
         return this._790478712nineLine24;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine22() : Image
      {
         return this._790478714nineLine22;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine11() : Image
      {
         return this._1984921450sixLine11;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine12() : Image
      {
         return this._1984921449sixLine12;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine16() : Image
      {
         return this._1984921445sixLine16;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine10() : Image
      {
         return this._1984921451sixLine10;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine18() : Image
      {
         return this._1984921443sixLine18;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine19() : Image
      {
         return this._1984921442sixLine19;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine13() : Image
      {
         return this._1984921448sixLine13;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine17() : Image
      {
         return this._1984921444sixLine17;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine15() : Image
      {
         return this._1984921446sixLine15;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine14() : Image
      {
         return this._1984921447sixLine14;
      }
      
      [Bindable(event="propertyChange")]
      public function get onelightArea1() : Image
      {
         return this._1766408372onelightArea1;
      }
      
      [Bindable(event="propertyChange")]
      public function get onelightArea2() : Image
      {
         return this._1766408373onelightArea2;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine23() : Image
      {
         return this._1984921417sixLine23;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine24() : Image
      {
         return this._1984921416sixLine24;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine20() : Image
      {
         return this._1984921420sixLine20;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine21() : Image
      {
         return this._1984921419sixLine21;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine22() : Image
      {
         return this._1984921418sixLine22;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine27() : Image
      {
         return this._1984921413sixLine27;
      }
      
      public function set sevenlight9(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._273199152sevenlight9;
         if(_loc2_ !== param1)
         {
            this._273199152sevenlight9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight9",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine29() : Image
      {
         return this._1984921411sixLine29;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine26() : Image
      {
         return this._1984921414sixLine26;
      }
      
      public function heiyaoshiBuy(param1:Number, param2:Number) : void
      {
         var _loc3_:String = null;
         var _loc4_:* = undefined;
         if(initialized)
         {
            _loc3_ = "";
            if(heiyaoshiData.lastActFigure > 10)
            {
               _loc3_ += Language.HEIYAOSHI_PANEL[21].replace("{num}",param1);
            }
            else
            {
               _loc3_ += Language.HEIYAOSHI_PANEL[3].replace("{num}",param1);
            }
            _loc4_ = _core.view.getUI(ViewManager.PANEL_HEIYAOSHI_ALERT);
            if(_loc4_)
            {
               _loc4_.typeNum = 1;
               _loc4_.pointNum = param2;
               _loc4_.str = _loc3_;
               _loc4_.showPanel();
            }
         }
      }
      
      public function set nineLine14(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478743nineLine14;
         if(_loc2_ !== param1)
         {
            this._790478743nineLine14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine14",_loc2_,param1));
         }
      }
      
      public function set nineLine11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478746nineLine11;
         if(_loc2_ !== param1)
         {
            this._790478746nineLine11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine11",_loc2_,param1));
         }
      }
      
      public function set nineLine15(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478742nineLine15;
         if(_loc2_ !== param1)
         {
            this._790478742nineLine15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine15",_loc2_,param1));
         }
      }
      
      public function set nineLine12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478745nineLine12;
         if(_loc2_ !== param1)
         {
            this._790478745nineLine12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine12",_loc2_,param1));
         }
      }
      
      public function set nineLine13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478744nineLine13;
         if(_loc2_ !== param1)
         {
            this._790478744nineLine13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine13",_loc2_,param1));
         }
      }
      
      public function set nineLine17(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478740nineLine17;
         if(_loc2_ !== param1)
         {
            this._790478740nineLine17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine17",_loc2_,param1));
         }
      }
      
      public function set nineLine18(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478739nineLine18;
         if(_loc2_ !== param1)
         {
            this._790478739nineLine18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine18",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine25() : Image
      {
         return this._1984921415sixLine25;
      }
      
      public function set nineLine19(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478738nineLine19;
         if(_loc2_ !== param1)
         {
            this._790478738nineLine19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine19",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine28() : Image
      {
         return this._1984921412sixLine28;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine35() : Image
      {
         return this._1984921384sixLine35;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine36() : Image
      {
         return this._1984921383sixLine36;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine31() : Image
      {
         return this._1984921388sixLine31;
      }
      
      public function set nineLine16(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478741nineLine16;
         if(_loc2_ !== param1)
         {
            this._790478741nineLine16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine16",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine34() : Image
      {
         return this._1984921385sixLine34;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine30() : Image
      {
         return this._1984921389sixLine30;
      }
      
      public function set nineLine10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478747nineLine10;
         if(_loc2_ !== param1)
         {
            this._790478747nineLine10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine10",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine32() : Image
      {
         return this._1984921387sixLine32;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine33() : Image
      {
         return this._1984921386sixLine33;
      }
      
      private function changeSmallFigure(param1:Number) : void
      {
         var _loc4_:* = undefined;
         var _loc2_:int = 0;
         while(_loc2_ < 5)
         {
            this["smallFigurezi" + _loc2_].visible = false;
            _loc2_++;
         }
         if(param1 == 1)
         {
            if(mapArr[0] > 0)
            {
               _loc4_ = mapArr[0] - 1;
               mapArr.unshift(_loc4_);
               mapArr.pop();
            }
         }
         if(param1 == 2)
         {
            if(mapArr[4] < 9)
            {
               _loc4_ = mapArr[4] + 1;
               mapArr.push(_loc4_);
               mapArr.shift();
            }
         }
         var _loc3_:int = getStageOfHeiYaoShi(tempFigure,heiyaoshiData.lastActFigure);
         changeSmallFigureShow(_loc3_);
      }
      
      public function set nineLine20(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478716nineLine20;
         if(_loc2_ !== param1)
         {
            this._790478716nineLine20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine20",_loc2_,param1));
         }
      }
      
      public function set nineLine21(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478715nineLine21;
         if(_loc2_ !== param1)
         {
            this._790478715nineLine21 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine21",_loc2_,param1));
         }
      }
      
      public function set nineLine22(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478714nineLine22;
         if(_loc2_ !== param1)
         {
            this._790478714nineLine22 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine22",_loc2_,param1));
         }
      }
      
      public function set nineLine23(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478713nineLine23;
         if(_loc2_ !== param1)
         {
            this._790478713nineLine23 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine23",_loc2_,param1));
         }
      }
      
      public function set nineLine24(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._790478712nineLine24;
         if(_loc2_ !== param1)
         {
            this._790478712nineLine24 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine24",_loc2_,param1));
         }
      }
      
      public function set sixLine10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921451sixLine10;
         if(_loc2_ !== param1)
         {
            this._1984921451sixLine10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine10",_loc2_,param1));
         }
      }
      
      public function set sixLine11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921450sixLine11;
         if(_loc2_ !== param1)
         {
            this._1984921450sixLine11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine11",_loc2_,param1));
         }
      }
      
      public function set sixLine13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921448sixLine13;
         if(_loc2_ !== param1)
         {
            this._1984921448sixLine13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine13",_loc2_,param1));
         }
      }
      
      public function set sixLine12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921449sixLine12;
         if(_loc2_ !== param1)
         {
            this._1984921449sixLine12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine12",_loc2_,param1));
         }
      }
      
      public function set sixLine16(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921445sixLine16;
         if(_loc2_ !== param1)
         {
            this._1984921445sixLine16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine16",_loc2_,param1));
         }
      }
      
      public function set sixLine17(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921444sixLine17;
         if(_loc2_ !== param1)
         {
            this._1984921444sixLine17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine17",_loc2_,param1));
         }
      }
      
      public function set sixLine15(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921446sixLine15;
         if(_loc2_ !== param1)
         {
            this._1984921446sixLine15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine15",_loc2_,param1));
         }
      }
      
      public function set sixLine19(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921442sixLine19;
         if(_loc2_ !== param1)
         {
            this._1984921442sixLine19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine19",_loc2_,param1));
         }
      }
      
      public function set tenLine1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1326241632tenLine1;
         if(_loc2_ !== param1)
         {
            this._1326241632tenLine1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine1",_loc2_,param1));
         }
      }
      
      public function set tenLine4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1326241629tenLine4;
         if(_loc2_ !== param1)
         {
            this._1326241629tenLine4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine4",_loc2_,param1));
         }
      }
      
      public function set tenLine5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1326241628tenLine5;
         if(_loc2_ !== param1)
         {
            this._1326241628tenLine5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine5",_loc2_,param1));
         }
      }
      
      public function set sixLine14(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921447sixLine14;
         if(_loc2_ !== param1)
         {
            this._1984921447sixLine14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine14",_loc2_,param1));
         }
      }
      
      public function set tenLine3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1326241630tenLine3;
         if(_loc2_ !== param1)
         {
            this._1326241630tenLine3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine3",_loc2_,param1));
         }
      }
      
      public function set tenLine7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1326241626tenLine7;
         if(_loc2_ !== param1)
         {
            this._1326241626tenLine7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine7",_loc2_,param1));
         }
      }
      
      public function set tenLine8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1326241625tenLine8;
         if(_loc2_ !== param1)
         {
            this._1326241625tenLine8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine8",_loc2_,param1));
         }
      }
      
      public function set tenLine9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1326241624tenLine9;
         if(_loc2_ !== param1)
         {
            this._1326241624tenLine9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine9",_loc2_,param1));
         }
      }
      
      public function set tenLine2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1326241631tenLine2;
         if(_loc2_ !== param1)
         {
            this._1326241631tenLine2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine2",_loc2_,param1));
         }
      }
      
      public function set tenLine6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1326241627tenLine6;
         if(_loc2_ !== param1)
         {
            this._1326241627tenLine6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine6",_loc2_,param1));
         }
      }
      
      public function set sixLine18(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921443sixLine18;
         if(_loc2_ !== param1)
         {
            this._1984921443sixLine18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine18",_loc2_,param1));
         }
      }
      
      public function set onelightArea1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1766408372onelightArea1;
         if(_loc2_ !== param1)
         {
            this._1766408372onelightArea1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"onelightArea1",_loc2_,param1));
         }
      }
      
      public function set onelightArea2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1766408373onelightArea2;
         if(_loc2_ !== param1)
         {
            this._1766408373onelightArea2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"onelightArea2",_loc2_,param1));
         }
      }
      
      public function set sixLine22(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921418sixLine22;
         if(_loc2_ !== param1)
         {
            this._1984921418sixLine22 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine22",_loc2_,param1));
         }
      }
      
      public function set sixLine23(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921417sixLine23;
         if(_loc2_ !== param1)
         {
            this._1984921417sixLine23 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine23",_loc2_,param1));
         }
      }
      
      public function set sixLine20(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921420sixLine20;
         if(_loc2_ !== param1)
         {
            this._1984921420sixLine20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine20",_loc2_,param1));
         }
      }
      
      public function set sixLine24(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921416sixLine24;
         if(_loc2_ !== param1)
         {
            this._1984921416sixLine24 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine24",_loc2_,param1));
         }
      }
      
      public function set sixLine21(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921419sixLine21;
         if(_loc2_ !== param1)
         {
            this._1984921419sixLine21 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine21",_loc2_,param1));
         }
      }
      
      public function set sixLine27(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921413sixLine27;
         if(_loc2_ !== param1)
         {
            this._1984921413sixLine27 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine27",_loc2_,param1));
         }
      }
      
      public function set sixLine28(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921412sixLine28;
         if(_loc2_ !== param1)
         {
            this._1984921412sixLine28 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine28",_loc2_,param1));
         }
      }
      
      public function set sixLine25(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921415sixLine25;
         if(_loc2_ !== param1)
         {
            this._1984921415sixLine25 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine25",_loc2_,param1));
         }
      }
      
      public function set sixLine26(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921414sixLine26;
         if(_loc2_ !== param1)
         {
            this._1984921414sixLine26 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine26",_loc2_,param1));
         }
      }
      
      public function set ninelight11(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._406001468ninelight11;
         if(_loc2_ !== param1)
         {
            this._406001468ninelight11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight11",_loc2_,param1));
         }
      }
      
      public function set sixLine29(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921411sixLine29;
         if(_loc2_ !== param1)
         {
            this._1984921411sixLine29 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine29",_loc2_,param1));
         }
      }
      
      public function set ninelight12(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._406001467ninelight12;
         if(_loc2_ !== param1)
         {
            this._406001467ninelight12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight12",_loc2_,param1));
         }
      }
      
      public function set ninelight13(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._406001466ninelight13;
         if(_loc2_ !== param1)
         {
            this._406001466ninelight13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight13",_loc2_,param1));
         }
      }
      
      public function set ninelight10(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._406001469ninelight10;
         if(_loc2_ !== param1)
         {
            this._406001469ninelight10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight10",_loc2_,param1));
         }
      }
      
      public function set sixLine30(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921389sixLine30;
         if(_loc2_ !== param1)
         {
            this._1984921389sixLine30 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine30",_loc2_,param1));
         }
      }
      
      public function set sixLine32(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921387sixLine32;
         if(_loc2_ !== param1)
         {
            this._1984921387sixLine32 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine32",_loc2_,param1));
         }
      }
      
      public function set sixLine33(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921386sixLine33;
         if(_loc2_ !== param1)
         {
            this._1984921386sixLine33 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine33",_loc2_,param1));
         }
      }
      
      public function set sixLine34(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921385sixLine34;
         if(_loc2_ !== param1)
         {
            this._1984921385sixLine34 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine34",_loc2_,param1));
         }
      }
      
      public function set sixLine31(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921388sixLine31;
         if(_loc2_ !== param1)
         {
            this._1984921388sixLine31 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine31",_loc2_,param1));
         }
      }
      
      public function set sixLine35(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921384sixLine35;
         if(_loc2_ !== param1)
         {
            this._1984921384sixLine35 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine35",_loc2_,param1));
         }
      }
      
      public function set sixLine36(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984921383sixLine36;
         if(_loc2_ !== param1)
         {
            this._1984921383sixLine36 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine36",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get threelightArea1() : Image
      {
         return this._1763283436threelightArea1;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelightArea2() : Image
      {
         return this._1763283437threelightArea2;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelightArea4() : Image
      {
         return this._1763283439threelightArea4;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelightArea6() : Image
      {
         return this._1763283441threelightArea6;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelightArea8() : Image
      {
         return this._1763283443threelightArea8;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelightArea3() : Image
      {
         return this._1763283438threelightArea3;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelightArea7() : Image
      {
         return this._1763283442threelightArea7;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelightArea9() : Image
      {
         return this._1763283444threelightArea9;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelightArea5() : Image
      {
         return this._1763283440threelightArea5;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea10() : Image
      {
         return this._821436928sixlightArea10;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea11() : Image
      {
         return this._821436929sixlightArea11;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea12() : Image
      {
         return this._821436930sixlightArea12;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea13() : Image
      {
         return this._821436931sixlightArea13;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea15() : Image
      {
         return this._821436933sixlightArea15;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea14() : Image
      {
         return this._821436932sixlightArea14;
      }
      
      public function set ninelight2(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._125450510ninelight2;
         if(_loc2_ !== param1)
         {
            this._125450510ninelight2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight2",_loc2_,param1));
         }
      }
      
      public function set ninelight3(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._125450511ninelight3;
         if(_loc2_ !== param1)
         {
            this._125450511ninelight3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight3",_loc2_,param1));
         }
      }
      
      public function set ninelight4(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._125450512ninelight4;
         if(_loc2_ !== param1)
         {
            this._125450512ninelight4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight4",_loc2_,param1));
         }
      }
      
      public function set ninelight1(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._125450509ninelight1;
         if(_loc2_ !== param1)
         {
            this._125450509ninelight1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight1",_loc2_,param1));
         }
      }
      
      public function set ninelight5(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._125450513ninelight5;
         if(_loc2_ !== param1)
         {
            this._125450513ninelight5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight5",_loc2_,param1));
         }
      }
      
      public function set ninelight6(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._125450514ninelight6;
         if(_loc2_ !== param1)
         {
            this._125450514ninelight6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight6",_loc2_,param1));
         }
      }
      
      public function set ninelight9(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._125450517ninelight9;
         if(_loc2_ !== param1)
         {
            this._125450517ninelight9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight9",_loc2_,param1));
         }
      }
      
      public function set ninelight7(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._125450515ninelight7;
         if(_loc2_ !== param1)
         {
            this._125450515ninelight7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight7",_loc2_,param1));
         }
      }
      
      public function set ninelight8(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._125450516ninelight8;
         if(_loc2_ !== param1)
         {
            this._125450516ninelight8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelight8",_loc2_,param1));
         }
      }
      
      public function set fourLine2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._302553400fourLine2;
         if(_loc2_ !== param1)
         {
            this._302553400fourLine2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine2",_loc2_,param1));
         }
      }
      
      public function gotoLightHeiyaoshiPoint(param1:Number) : void
      {
         var _loc2_:String = FigureNumArr[tempFigure];
         this[_loc2_ + "light" + param1].activated = true;
      }
      
      public function __bangBtn1_click(param1:MouseEvent) : void
      {
         changeBigFigure(1);
      }
      
      public function set fourLine4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._302553402fourLine4;
         if(_loc2_ !== param1)
         {
            this._302553402fourLine4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine4",_loc2_,param1));
         }
      }
      
      public function set fourLine8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._302553406fourLine8;
         if(_loc2_ !== param1)
         {
            this._302553406fourLine8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine8",_loc2_,param1));
         }
      }
      
      public function set fourLine1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._302553399fourLine1;
         if(_loc2_ !== param1)
         {
            this._302553399fourLine1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get AllButton2() : Button
      {
         return this._669068673AllButton2;
      }
      
      [Bindable(event="propertyChange")]
      public function get AllButton3() : Button
      {
         return this._669068672AllButton3;
      }
      
      [Bindable(event="propertyChange")]
      public function get AllButton4() : Button
      {
         return this._669068671AllButton4;
      }
      
      [Bindable(event="propertyChange")]
      public function get AllButton5() : Button
      {
         return this._669068670AllButton5;
      }
      
      [Bindable(event="propertyChange")]
      public function get AllButton6() : Button
      {
         return this._669068669AllButton6;
      }
      
      [Bindable(event="propertyChange")]
      public function get AllButton1() : Button
      {
         return this._669068674AllButton1;
      }
      
      [Bindable(event="propertyChange")]
      public function get AllButton9() : Button
      {
         return this._669068666AllButton9;
      }
      
      public function set fourLine6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._302553404fourLine6;
         if(_loc2_ !== param1)
         {
            this._302553404fourLine6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine6",_loc2_,param1));
         }
      }
      
      public function set sixlight8(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1068992188sixlight8;
         if(_loc2_ !== param1)
         {
            this._1068992188sixlight8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight8",_loc2_,param1));
         }
      }
      
      public function set fourLine7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._302553405fourLine7;
         if(_loc2_ !== param1)
         {
            this._302553405fourLine7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine7",_loc2_,param1));
         }
      }
      
      public function set fourLine3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._302553401fourLine3;
         if(_loc2_ !== param1)
         {
            this._302553401fourLine3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get AllButton7() : Button
      {
         return this._669068668AllButton7;
      }
      
      [Bindable(event="propertyChange")]
      public function get AllButton8() : Button
      {
         return this._669068667AllButton8;
      }
      
      public function set fourLine9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._302553407fourLine9;
         if(_loc2_ !== param1)
         {
            this._302553407fourLine9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine9",_loc2_,param1));
         }
      }
      
      public function set fourLine5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._302553403fourLine5;
         if(_loc2_ !== param1)
         {
            this._302553403fourLine5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine5",_loc2_,param1));
         }
      }
      
      public function set sixlight4(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1068992192sixlight4;
         if(_loc2_ !== param1)
         {
            this._1068992192sixlight4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight4",_loc2_,param1));
         }
      }
      
      public function set sixlight1(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1068992195sixlight1;
         if(_loc2_ !== param1)
         {
            this._1068992195sixlight1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight1",_loc2_,param1));
         }
      }
      
      public function set sixlight6(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1068992190sixlight6;
         if(_loc2_ !== param1)
         {
            this._1068992190sixlight6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight6",_loc2_,param1));
         }
      }
      
      public function set sixlight3(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1068992193sixlight3;
         if(_loc2_ !== param1)
         {
            this._1068992193sixlight3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight3",_loc2_,param1));
         }
      }
      
      public function set sixlight2(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1068992194sixlight2;
         if(_loc2_ !== param1)
         {
            this._1068992194sixlight2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight2",_loc2_,param1));
         }
      }
      
      public function set sixlight9(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1068992187sixlight9;
         if(_loc2_ !== param1)
         {
            this._1068992187sixlight9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight9",_loc2_,param1));
         }
      }
      
      public function set sixlight5(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1068992191sixlight5;
         if(_loc2_ !== param1)
         {
            this._1068992191sixlight5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight5",_loc2_,param1));
         }
      }
      
      public function set sixlight7(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1068992189sixlight7;
         if(_loc2_ !== param1)
         {
            this._1068992189sixlight7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight7",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight10() : HeiYaoShiPoint
      {
         return this._583884040tenlight10;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight11() : HeiYaoShiPoint
      {
         return this._583884039tenlight11;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight13() : HeiYaoShiPoint
      {
         return this._583884037tenlight13;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight14() : HeiYaoShiPoint
      {
         return this._583884036tenlight14;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight15() : HeiYaoShiPoint
      {
         return this._583884035tenlight15;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight17() : HeiYaoShiPoint
      {
         return this._583884033tenlight17;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight18() : HeiYaoShiPoint
      {
         return this._583884032tenlight18;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight12() : HeiYaoShiPoint
      {
         return this._583884038tenlight12;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight16() : HeiYaoShiPoint
      {
         return this._583884034tenlight16;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight19() : HeiYaoShiPoint
      {
         return this._583884031tenlight19;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight20() : HeiYaoShiPoint
      {
         return this._583884009tenlight20;
      }
      
      public function set viewstack1(param1:ViewStack) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._946505330viewstack1;
         if(_loc2_ !== param1)
         {
            this._946505330viewstack1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"viewstack1",_loc2_,param1));
         }
      }
      
      public function set tenlightArea2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._144955820tenlightArea2;
         if(_loc2_ !== param1)
         {
            this._144955820tenlightArea2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea2",_loc2_,param1));
         }
      }
      
      public function set tenlightArea4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._144955822tenlightArea4;
         if(_loc2_ !== param1)
         {
            this._144955822tenlightArea4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea4",_loc2_,param1));
         }
      }
      
      public function set tenlightArea5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._144955823tenlightArea5;
         if(_loc2_ !== param1)
         {
            this._144955823tenlightArea5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea5",_loc2_,param1));
         }
      }
      
      public function set tenlightArea7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._144955825tenlightArea7;
         if(_loc2_ !== param1)
         {
            this._144955825tenlightArea7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea7",_loc2_,param1));
         }
      }
      
      public function set tenlightArea1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._144955819tenlightArea1;
         if(_loc2_ !== param1)
         {
            this._144955819tenlightArea1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea1",_loc2_,param1));
         }
      }
      
      public function set tenlightArea9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._144955827tenlightArea9;
         if(_loc2_ !== param1)
         {
            this._144955827tenlightArea9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea9",_loc2_,param1));
         }
      }
      
      public function __smallFigurezi1_click(param1:MouseEvent) : void
      {
         changeBigFigure(1);
      }
      
      public function set tenlightArea3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._144955821tenlightArea3;
         if(_loc2_ !== param1)
         {
            this._144955821tenlightArea3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea3",_loc2_,param1));
         }
      }
      
      public function set tenlightArea6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._144955824tenlightArea6;
         if(_loc2_ !== param1)
         {
            this._144955824tenlightArea6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea6",_loc2_,param1));
         }
      }
      
      public function set tenlightArea8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._144955826tenlightArea8;
         if(_loc2_ !== param1)
         {
            this._144955826tenlightArea8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea8",_loc2_,param1));
         }
      }
      
      public function goldBuyHeiyaoshi(param1:Number, param2:Number) : void
      {
         var _loc3_:String = null;
         var _loc4_:* = undefined;
         if(initialized)
         {
            _loc3_ = "";
            if(heiyaoshiData.lastActFigure > 10)
            {
               _loc3_ += Language.HEIYAOSHI_PANEL[22].replace("{num}",param1);
            }
            else
            {
               _loc3_ += Language.HEIYAOSHI_PANEL[4].replace("{num}",param1);
            }
            _loc4_ = _core.view.getUI(ViewManager.PANEL_HEIYAOSHI_ALERT);
            if(_loc4_)
            {
               _loc4_.typeNum = 2;
               _loc4_.pointNum = param2;
               _loc4_.str = _loc3_;
               _loc4_.showPanel();
            }
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea1() : Image
      {
         return this._1745468515eightlightArea1;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea2() : Image
      {
         return this._1745468514eightlightArea2;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea5() : Image
      {
         return this._1745468511eightlightArea5;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea6() : Image
      {
         return this._1745468510eightlightArea6;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea7() : Image
      {
         return this._1745468509eightlightArea7;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea8() : Image
      {
         return this._1745468508eightlightArea8;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea9() : Image
      {
         return this._1745468507eightlightArea9;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea3() : Image
      {
         return this._1745468513eightlightArea3;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlightArea4() : Image
      {
         return this._1745468512eightlightArea4;
      }
      
      public function set fourlight15(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1320045012fourlight15;
         if(_loc2_ !== param1)
         {
            this._1320045012fourlight15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight15",_loc2_,param1));
         }
      }
      
      public function set fourlight12(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1320045009fourlight12;
         if(_loc2_ !== param1)
         {
            this._1320045009fourlight12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight12",_loc2_,param1));
         }
      }
      
      public function set fourlight10(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1320045007fourlight10;
         if(_loc2_ !== param1)
         {
            this._1320045007fourlight10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight10",_loc2_,param1));
         }
      }
      
      public function set fourlight11(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1320045008fourlight11;
         if(_loc2_ !== param1)
         {
            this._1320045008fourlight11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight11",_loc2_,param1));
         }
      }
      
      public function set fourlight16(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1320045013fourlight16;
         if(_loc2_ !== param1)
         {
            this._1320045013fourlight16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight16",_loc2_,param1));
         }
      }
      
      public function set fourlight14(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1320045011fourlight14;
         if(_loc2_ !== param1)
         {
            this._1320045011fourlight14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight14",_loc2_,param1));
         }
      }
      
      public function set fourlight13(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1320045010fourlight13;
         if(_loc2_ !== param1)
         {
            this._1320045010fourlight13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight13",_loc2_,param1));
         }
      }
      
      public function set threelightArea1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1763283436threelightArea1;
         if(_loc2_ !== param1)
         {
            this._1763283436threelightArea1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelightArea1",_loc2_,param1));
         }
      }
      
      public function set threelightArea3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1763283438threelightArea3;
         if(_loc2_ !== param1)
         {
            this._1763283438threelightArea3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelightArea3",_loc2_,param1));
         }
      }
      
      public function set threelightArea4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1763283439threelightArea4;
         if(_loc2_ !== param1)
         {
            this._1763283439threelightArea4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelightArea4",_loc2_,param1));
         }
      }
      
      public function set threelightArea6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1763283441threelightArea6;
         if(_loc2_ !== param1)
         {
            this._1763283441threelightArea6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelightArea6",_loc2_,param1));
         }
      }
      
      public function set threelightArea7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1763283442threelightArea7;
         if(_loc2_ !== param1)
         {
            this._1763283442threelightArea7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelightArea7",_loc2_,param1));
         }
      }
      
      public function set threelightArea8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1763283443threelightArea8;
         if(_loc2_ !== param1)
         {
            this._1763283443threelightArea8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelightArea8",_loc2_,param1));
         }
      }
      
      public function set threelightArea9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1763283444threelightArea9;
         if(_loc2_ !== param1)
         {
            this._1763283444threelightArea9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelightArea9",_loc2_,param1));
         }
      }
      
      public function set threelightArea5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1763283440threelightArea5;
         if(_loc2_ !== param1)
         {
            this._1763283440threelightArea5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelightArea5",_loc2_,param1));
         }
      }
      
      public function set fivelightArea1(param1:Image) : void
      {
         var _loc2_:Object = this._237148672fivelightArea1;
         if(_loc2_ !== param1)
         {
            this._237148672fivelightArea1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea1",_loc2_,param1));
         }
      }
      
      public function set fivelightArea2(param1:Image) : void
      {
         var _loc2_:Object = this._237148673fivelightArea2;
         if(_loc2_ !== param1)
         {
            this._237148673fivelightArea2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea2",_loc2_,param1));
         }
      }
      
      public function set fivelightArea3(param1:Image) : void
      {
         var _loc2_:Object = this._237148674fivelightArea3;
         if(_loc2_ !== param1)
         {
            this._237148674fivelightArea3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea3",_loc2_,param1));
         }
      }
      
      public function set fivelightArea4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._237148675fivelightArea4;
         if(_loc2_ !== param1)
         {
            this._237148675fivelightArea4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea4",_loc2_,param1));
         }
      }
      
      public function set sixlightArea10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._821436928sixlightArea10;
         if(_loc2_ !== param1)
         {
            this._821436928sixlightArea10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea10",_loc2_,param1));
         }
      }
      
      public function set sixlightArea11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._821436929sixlightArea11;
         if(_loc2_ !== param1)
         {
            this._821436929sixlightArea11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea11",_loc2_,param1));
         }
      }
      
      public function set sixlightArea12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._821436930sixlightArea12;
         if(_loc2_ !== param1)
         {
            this._821436930sixlightArea12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea12",_loc2_,param1));
         }
      }
      
      public function set fivelightArea7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._237148678fivelightArea7;
         if(_loc2_ !== param1)
         {
            this._237148678fivelightArea7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea7",_loc2_,param1));
         }
      }
      
      public function set sixlightArea13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._821436931sixlightArea13;
         if(_loc2_ !== param1)
         {
            this._821436931sixlightArea13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea13",_loc2_,param1));
         }
      }
      
      public function set fivelightArea8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._237148679fivelightArea8;
         if(_loc2_ !== param1)
         {
            this._237148679fivelightArea8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea8",_loc2_,param1));
         }
      }
      
      public function set fivelightArea6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._237148677fivelightArea6;
         if(_loc2_ !== param1)
         {
            this._237148677fivelightArea6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea6",_loc2_,param1));
         }
      }
      
      public function set threelightArea2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1763283437threelightArea2;
         if(_loc2_ !== param1)
         {
            this._1763283437threelightArea2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelightArea2",_loc2_,param1));
         }
      }
      
      public function set fivelightArea5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._237148676fivelightArea5;
         if(_loc2_ !== param1)
         {
            this._237148676fivelightArea5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea5",_loc2_,param1));
         }
      }
      
      public function __bangBtn4_click(param1:MouseEvent) : void
      {
         changeBigFigure(4);
      }
      
      public function set fivelightArea9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._237148680fivelightArea9;
         if(_loc2_ !== param1)
         {
            this._237148680fivelightArea9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea9",_loc2_,param1));
         }
      }
      
      public function set sixlightArea14(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._821436932sixlightArea14;
         if(_loc2_ !== param1)
         {
            this._821436932sixlightArea14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea14",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea10() : Image
      {
         return this._284410928ninelightArea10;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea11() : Image
      {
         return this._284410929ninelightArea11;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea5() : Image
      {
         return this._165045300sixlightArea5;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea6() : Image
      {
         return this._165045301sixlightArea6;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea2() : Image
      {
         return this._165045297sixlightArea2;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea12() : Image
      {
         return this._284410930ninelightArea12;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight4() : HeiYaoShiPoint
      {
         return this._1542855621tenlight4;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea7() : Image
      {
         return this._165045302sixlightArea7;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea1() : Image
      {
         return this._165045296sixlightArea1;
      }
      
      [Bindable(event="propertyChange")]
      public function get smallFigurezi3() : Image
      {
         return this._184742969smallFigurezi3;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea4() : Image
      {
         return this._165045299sixlightArea4;
      }
      
      public function set sixlightArea15(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._821436933sixlightArea15;
         if(_loc2_ !== param1)
         {
            this._821436933sixlightArea15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea15",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight6() : HeiYaoShiPoint
      {
         return this._1542855619tenlight6;
      }
      
      [Bindable(event="propertyChange")]
      public function get smallFigurezi0() : Image
      {
         return this._184742966smallFigurezi0;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea8() : Image
      {
         return this._165045303sixlightArea8;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea9() : Image
      {
         return this._165045304sixlightArea9;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight2() : HeiYaoShiPoint
      {
         return this._1542855623tenlight2;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight5() : HeiYaoShiPoint
      {
         return this._1542855620tenlight5;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight7() : HeiYaoShiPoint
      {
         return this._1542855618tenlight7;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight8() : HeiYaoShiPoint
      {
         return this._1542855617tenlight8;
      }
      
      [Bindable(event="propertyChange")]
      public function get smallFigurezi1() : Image
      {
         return this._184742967smallFigurezi1;
      }
      
      [Bindable(event="propertyChange")]
      public function get smallFigurezi4() : Image
      {
         return this._184742970smallFigurezi4;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlightArea3() : Image
      {
         return this._165045298sixlightArea3;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight3() : HeiYaoShiPoint
      {
         return this._1542855622tenlight3;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight9() : HeiYaoShiPoint
      {
         return this._1542855616tenlight9;
      }
      
      [Bindable(event="propertyChange")]
      public function get smallFigurezi2() : Image
      {
         return this._184742968smallFigurezi2;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlight1() : HeiYaoShiPoint
      {
         return this._1542855624tenlight1;
      }
      
      public function set buff1(param1:Label) : void
      {
         var _loc2_:Object = this._94091838buff1;
         if(_loc2_ !== param1)
         {
            this._94091838buff1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff1",_loc2_,param1));
         }
      }
      
      public function set buff4(param1:Label) : void
      {
         var _loc2_:Object = this._94091841buff4;
         if(_loc2_ !== param1)
         {
            this._94091841buff4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff4",_loc2_,param1));
         }
      }
      
      public function set buff5(param1:Label) : void
      {
         var _loc2_:Object = this._94091842buff5;
         if(_loc2_ !== param1)
         {
            this._94091842buff5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff5",_loc2_,param1));
         }
      }
      
      public function set buff6(param1:Label) : void
      {
         var _loc2_:Object = this._94091843buff6;
         if(_loc2_ !== param1)
         {
            this._94091843buff6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff6",_loc2_,param1));
         }
      }
      
      public function set buff7(param1:Label) : void
      {
         var _loc2_:Object = this._94091844buff7;
         if(_loc2_ !== param1)
         {
            this._94091844buff7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff7",_loc2_,param1));
         }
      }
      
      public function set threelight10(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1193065047threelight10;
         if(_loc2_ !== param1)
         {
            this._1193065047threelight10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelight10",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get threelight2() : HeiYaoShiPoint
      {
         return this._1423959290threelight2;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelight3() : HeiYaoShiPoint
      {
         return this._1423959291threelight3;
      }
      
      public function set AllButton1(param1:Button) : void
      {
         var _loc2_:Object = this._669068674AllButton1;
         if(_loc2_ !== param1)
         {
            this._669068674AllButton1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"AllButton1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get threelight5() : HeiYaoShiPoint
      {
         return this._1423959293threelight5;
      }
      
      public function set AllButton2(param1:Button) : void
      {
         var _loc2_:Object = this._669068673AllButton2;
         if(_loc2_ !== param1)
         {
            this._669068673AllButton2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"AllButton2",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get threelight7() : HeiYaoShiPoint
      {
         return this._1423959295threelight7;
      }
      
      public function set AllButton3(param1:Button) : void
      {
         var _loc2_:Object = this._669068672AllButton3;
         if(_loc2_ !== param1)
         {
            this._669068672AllButton3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"AllButton3",_loc2_,param1));
         }
      }
      
      public function set AllButton4(param1:Button) : void
      {
         var _loc2_:Object = this._669068671AllButton4;
         if(_loc2_ !== param1)
         {
            this._669068671AllButton4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"AllButton4",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get threelight4() : HeiYaoShiPoint
      {
         return this._1423959292threelight4;
      }
      
      public function set AllButton5(param1:Button) : void
      {
         var _loc2_:Object = this._669068670AllButton5;
         if(_loc2_ !== param1)
         {
            this._669068670AllButton5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"AllButton5",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get threelight6() : HeiYaoShiPoint
      {
         return this._1423959294threelight6;
      }
      
      public function set AllButton6(param1:Button) : void
      {
         var _loc2_:Object = this._669068669AllButton6;
         if(_loc2_ !== param1)
         {
            this._669068669AllButton6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"AllButton6",_loc2_,param1));
         }
      }
      
      public function showPanel() : *
      {
         initView();
         visible = true;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight11() : HeiYaoShiPoint
      {
         return this._120761079sevenlight11;
      }
      
      public function set AllButton8(param1:Button) : void
      {
         var _loc2_:Object = this._669068667AllButton8;
         if(_loc2_ !== param1)
         {
            this._669068667AllButton8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"AllButton8",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight13() : HeiYaoShiPoint
      {
         return this._120761077sevenlight13;
      }
      
      public function set AllButton9(param1:Button) : void
      {
         var _loc2_:Object = this._669068666AllButton9;
         if(_loc2_ !== param1)
         {
            this._669068666AllButton9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"AllButton9",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight15() : HeiYaoShiPoint
      {
         return this._120761075sevenlight15;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight16() : HeiYaoShiPoint
      {
         return this._120761074sevenlight16;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight18() : HeiYaoShiPoint
      {
         return this._120761072sevenlight18;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight12() : HeiYaoShiPoint
      {
         return this._120761078sevenlight12;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight14() : HeiYaoShiPoint
      {
         return this._120761076sevenlight14;
      }
      
      public function set AllButton7(param1:Button) : void
      {
         var _loc2_:Object = this._669068668AllButton7;
         if(_loc2_ !== param1)
         {
            this._669068668AllButton7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"AllButton7",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get threelight9() : HeiYaoShiPoint
      {
         return this._1423959297threelight9;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelight1() : HeiYaoShiPoint
      {
         return this._1423959289threelight1;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight17() : HeiYaoShiPoint
      {
         return this._120761073sevenlight17;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight21() : HeiYaoShiPoint
      {
         return this._120761048sevenlight21;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight19() : HeiYaoShiPoint
      {
         return this._120761071sevenlight19;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine2() : Image
      {
         return this._1133877972nineLine2;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine3() : Image
      {
         return this._1133877971nineLine3;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine5() : Image
      {
         return this._1133877969nineLine5;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine6() : Image
      {
         return this._1133877968nineLine6;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine7() : Image
      {
         return this._1133877967nineLine7;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine9() : Image
      {
         return this._1133877965nineLine9;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine4() : Image
      {
         return this._1133877970nineLine4;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight20() : HeiYaoShiPoint
      {
         return this._120761049sevenlight20;
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine1() : Image
      {
         return this._1133877973nineLine1;
      }
      
      public function __smallFigurezi4_click(param1:MouseEvent) : void
      {
         changeBigFigure(4);
      }
      
      [Bindable(event="propertyChange")]
      public function get nineLine8() : Image
      {
         return this._1133877966nineLine8;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlight10() : HeiYaoShiPoint
      {
         return this._120761080sevenlight10;
      }
      
      [Bindable(event="propertyChange")]
      public function get threelight8() : HeiYaoShiPoint
      {
         return this._1423959296threelight8;
      }
      
      public function set fivelight10(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026301fivelight10;
         if(_loc2_ !== param1)
         {
            this._490026301fivelight10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight10",_loc2_,param1));
         }
      }
      
      public function set fivelight11(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026300fivelight11;
         if(_loc2_ !== param1)
         {
            this._490026300fivelight11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight11",_loc2_,param1));
         }
      }
      
      public function set fivelight12(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026299fivelight12;
         if(_loc2_ !== param1)
         {
            this._490026299fivelight12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight12",_loc2_,param1));
         }
      }
      
      public function set fivelight14(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026297fivelight14;
         if(_loc2_ !== param1)
         {
            this._490026297fivelight14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight14",_loc2_,param1));
         }
      }
      
      public function set fivelight15(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026296fivelight15;
         if(_loc2_ !== param1)
         {
            this._490026296fivelight15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight15",_loc2_,param1));
         }
      }
      
      public function set fivelight18(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026293fivelight18;
         if(_loc2_ !== param1)
         {
            this._490026293fivelight18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight18",_loc2_,param1));
         }
      }
      
      public function set fivelight13(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026298fivelight13;
         if(_loc2_ !== param1)
         {
            this._490026298fivelight13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight13",_loc2_,param1));
         }
      }
      
      public function set fivelight19(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026292fivelight19;
         if(_loc2_ !== param1)
         {
            this._490026292fivelight19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight19",_loc2_,param1));
         }
      }
      
      public function set fivelight16(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026295fivelight16;
         if(_loc2_ !== param1)
         {
            this._490026295fivelight16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight16",_loc2_,param1));
         }
      }
      
      public function set fivelight17(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026294fivelight17;
         if(_loc2_ !== param1)
         {
            this._490026294fivelight17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight17",_loc2_,param1));
         }
      }
      
      public function set fivelight20(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._490026270fivelight20;
         if(_loc2_ !== param1)
         {
            this._490026270fivelight20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight20",_loc2_,param1));
         }
      }
      
      private function _HeiYaoShiPanel_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.HEIYAOSHI_PANEL[0];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _HeiYaoShiPanel_BasicTitleCanvas1.text = param1;
         },"_HeiYaoShiPanel_BasicTitleCanvas1.text");
         result[0] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getIconUrl(4130220000599);
         },function(param1:Object):void
         {
            _HeiYaoShiPanel_Image1.source = param1;
         },"_HeiYaoShiPanel_Image1.source");
         result[1] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = _core.player.heiyaoshiPoint;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            heiyaoshiNum.htmlText = param1;
         },"heiyaoshiNum.htmlText");
         result[2] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = _core.player.heiyaoshiPoint2;
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            heiyaoshiNum2.htmlText = param1;
         },"heiyaoshiNum2.htmlText");
         result[3] = binding;
         binding = new Binding(this,function():Class
         {
            return null;
         },function(param1:Class):void
         {
            _HeiYaoShiPanel_LinkButton1.setStyle("overSkin",param1);
         },"_HeiYaoShiPanel_LinkButton1.overSkin");
         result[4] = binding;
         binding = new Binding(this,function():Class
         {
            return null;
         },function(param1:Class):void
         {
            _HeiYaoShiPanel_LinkButton1.setStyle("upSkin",param1);
         },"_HeiYaoShiPanel_LinkButton1.upSkin");
         result[5] = binding;
         binding = new Binding(this,function():Class
         {
            return null;
         },function(param1:Class):void
         {
            _HeiYaoShiPanel_LinkButton1.setStyle("downSkin",param1);
         },"_HeiYaoShiPanel_LinkButton1.downSkin");
         result[6] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            onelightArea1.source = param1;
         },"onelightArea1.source");
         result[7] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            onelightArea2.source = param1;
         },"onelightArea2.source");
         result[8] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fourLine1.source = param1;
         },"fourLine1.source");
         result[9] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fourLine2.source = param1;
         },"fourLine2.source");
         result[10] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fourLine3.source = param1;
         },"fourLine3.source");
         result[11] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fourLine4.source = param1;
         },"fourLine4.source");
         result[12] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fourLine5.source = param1;
         },"fourLine5.source");
         result[13] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fourLine6.source = param1;
         },"fourLine6.source");
         result[14] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fourLine7.source = param1;
         },"fourLine7.source");
         result[15] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fourLine8.source = param1;
         },"fourLine8.source");
         result[16] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fourLine9.source = param1;
         },"fourLine9.source");
         result[17] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fourLine10.source = param1;
         },"fourLine10.source");
         result[18] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fourLine11.source = param1;
         },"fourLine11.source");
         result[19] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fourLine12.source = param1;
         },"fourLine12.source");
         result[20] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fourLine13.source = param1;
         },"fourLine13.source");
         result[21] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fourLine14.source = param1;
         },"fourLine14.source");
         result[22] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fourLine15.source = param1;
         },"fourLine15.source");
         result[23] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fourLine16.source = param1;
         },"fourLine16.source");
         result[24] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fourLine17.source = param1;
         },"fourLine17.source");
         result[25] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fourLine18.source = param1;
         },"fourLine18.source");
         result[26] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fourLine19.source = param1;
         },"fourLine19.source");
         result[27] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fourLine20.source = param1;
         },"fourLine20.source");
         result[28] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fourLine21.source = param1;
         },"fourLine21.source");
         result[29] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fourLine22.source = param1;
         },"fourLine22.source");
         result[30] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fourLine23.source = param1;
         },"fourLine23.source");
         result[31] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fourLine24.source = param1;
         },"fourLine24.source");
         result[32] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fourLine25.source = param1;
         },"fourLine25.source");
         result[33] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fourLine26.source = param1;
         },"fourLine26.source");
         result[34] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fourLine27.source = param1;
         },"fourLine27.source");
         result[35] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fourLine28.source = param1;
         },"fourLine28.source");
         result[36] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fourLine29.source = param1;
         },"fourLine29.source");
         result[37] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fourlightArea1.source = param1;
         },"fourlightArea1.source");
         result[38] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fourlightArea2.source = param1;
         },"fourlightArea2.source");
         result[39] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fourlightArea3.source = param1;
         },"fourlightArea3.source");
         result[40] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fourlightArea4.source = param1;
         },"fourlightArea4.source");
         result[41] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fourlightArea5.source = param1;
         },"fourlightArea5.source");
         result[42] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fourlightArea7.source = param1;
         },"fourlightArea7.source");
         result[43] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fourlightArea6.source = param1;
         },"fourlightArea6.source");
         result[44] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fourlightArea9.source = param1;
         },"fourlightArea9.source");
         result[45] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fourlightArea8.source = param1;
         },"fourlightArea8.source");
         result[46] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fourlightArea10.source = param1;
         },"fourlightArea10.source");
         result[47] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fourlightArea11.source = param1;
         },"fourlightArea11.source");
         result[48] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fourlightArea12.source = param1;
         },"fourlightArea12.source");
         result[49] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fourlightArea13.source = param1;
         },"fourlightArea13.source");
         result[50] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fourlightArea14.source = param1;
         },"fourlightArea14.source");
         result[51] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine1.source = param1;
         },"fiveLine1.source");
         result[52] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine2.source = param1;
         },"fiveLine2.source");
         result[53] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine3.source = param1;
         },"fiveLine3.source");
         result[54] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine4.source = param1;
         },"fiveLine4.source");
         result[55] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine5.source = param1;
         },"fiveLine5.source");
         result[56] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine6.source = param1;
         },"fiveLine6.source");
         result[57] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine7.source = param1;
         },"fiveLine7.source");
         result[58] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine8.source = param1;
         },"fiveLine8.source");
         result[59] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine9.source = param1;
         },"fiveLine9.source");
         result[60] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine10.source = param1;
         },"fiveLine10.source");
         result[61] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine11.source = param1;
         },"fiveLine11.source");
         result[62] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine12.source = param1;
         },"fiveLine12.source");
         result[63] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine13.source = param1;
         },"fiveLine13.source");
         result[64] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine14.source = param1;
         },"fiveLine14.source");
         result[65] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine15.source = param1;
         },"fiveLine15.source");
         result[66] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine16.source = param1;
         },"fiveLine16.source");
         result[67] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine17.source = param1;
         },"fiveLine17.source");
         result[68] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine18.source = param1;
         },"fiveLine18.source");
         result[69] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine19.source = param1;
         },"fiveLine19.source");
         result[70] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine20.source = param1;
         },"fiveLine20.source");
         result[71] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine21.source = param1;
         },"fiveLine21.source");
         result[72] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine22.source = param1;
         },"fiveLine22.source");
         result[73] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine23.source = param1;
         },"fiveLine23.source");
         result[74] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine24.source = param1;
         },"fiveLine24.source");
         result[75] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine25.source = param1;
         },"fiveLine25.source");
         result[76] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine26.source = param1;
         },"fiveLine26.source");
         result[77] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine27.source = param1;
         },"fiveLine27.source");
         result[78] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine28.source = param1;
         },"fiveLine28.source");
         result[79] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine29.source = param1;
         },"fiveLine29.source");
         result[80] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine30.source = param1;
         },"fiveLine30.source");
         result[81] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine31.source = param1;
         },"fiveLine31.source");
         result[82] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine32.source = param1;
         },"fiveLine32.source");
         result[83] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine33.source = param1;
         },"fiveLine33.source");
         result[84] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104002);
         },function(param1:Object):void
         {
            fiveLine34.source = param1;
         },"fiveLine34.source");
         result[85] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104001);
         },function(param1:Object):void
         {
            fiveLine35.source = param1;
         },"fiveLine35.source");
         result[86] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine36.source = param1;
         },"fiveLine36.source");
         result[87] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine37.source = param1;
         },"fiveLine37.source");
         result[88] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine38.source = param1;
         },"fiveLine38.source");
         result[89] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine39.source = param1;
         },"fiveLine39.source");
         result[90] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130104000);
         },function(param1:Object):void
         {
            fiveLine40.source = param1;
         },"fiveLine40.source");
         result[91] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea2.source = param1;
         },"fivelightArea2.source");
         result[92] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fivelightArea1.source = param1;
         },"fivelightArea1.source");
         result[93] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea3.source = param1;
         },"fivelightArea3.source");
         result[94] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea6.source = param1;
         },"fivelightArea6.source");
         result[95] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fivelightArea4.source = param1;
         },"fivelightArea4.source");
         result[96] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fivelightArea5.source = param1;
         },"fivelightArea5.source");
         result[97] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea7.source = param1;
         },"fivelightArea7.source");
         result[98] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea8.source = param1;
         },"fivelightArea8.source");
         result[99] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fivelightArea9.source = param1;
         },"fivelightArea9.source");
         result[100] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fivelightArea10.source = param1;
         },"fivelightArea10.source");
         result[101] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea11.source = param1;
         },"fivelightArea11.source");
         result[102] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea12.source = param1;
         },"fivelightArea12.source");
         result[103] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fivelightArea13.source = param1;
         },"fivelightArea13.source");
         result[104] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea14.source = param1;
         },"fivelightArea14.source");
         result[105] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fivelightArea15.source = param1;
         },"fivelightArea15.source");
         result[106] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea16.source = param1;
         },"fivelightArea16.source");
         result[107] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fivelightArea17.source = param1;
         },"fivelightArea17.source");
         result[108] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea18.source = param1;
         },"fivelightArea18.source");
         result[109] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103013);
         },function(param1:Object):void
         {
            fivelightArea19.source = param1;
         },"fivelightArea19.source");
         result[110] = binding;
         binding = new Binding(this,function():Object
         {
            return ResManager.getResUrl(2080130103003);
         },function(param1:Object):void
         {
            fivelightArea20.source = param1;
         },"fivelightArea20.source");
         result[111] = binding;
         return result;
      }
      
      public function set tenlight10(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884040tenlight10;
         if(_loc2_ !== param1)
         {
            this._583884040tenlight10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight10",_loc2_,param1));
         }
      }
      
      public function set tenlight11(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884039tenlight11;
         if(_loc2_ !== param1)
         {
            this._583884039tenlight11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight11",_loc2_,param1));
         }
      }
      
      public function set tenlight12(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884038tenlight12;
         if(_loc2_ !== param1)
         {
            this._583884038tenlight12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight12",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea10() : Image
      {
         return this._1750432267sevenlightArea10;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea11() : Image
      {
         return this._1750432266sevenlightArea11;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea12() : Image
      {
         return this._1750432265sevenlightArea12;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea13() : Image
      {
         return this._1750432264sevenlightArea13;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea14() : Image
      {
         return this._1750432263sevenlightArea14;
      }
      
      public function set tenlight16(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884034tenlight16;
         if(_loc2_ !== param1)
         {
            this._583884034tenlight16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight16",_loc2_,param1));
         }
      }
      
      public function set tenlight17(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884033tenlight17;
         if(_loc2_ !== param1)
         {
            this._583884033tenlight17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight17",_loc2_,param1));
         }
      }
      
      public function set tenlight14(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884036tenlight14;
         if(_loc2_ !== param1)
         {
            this._583884036tenlight14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight14",_loc2_,param1));
         }
      }
      
      public function set tenlight18(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884032tenlight18;
         if(_loc2_ !== param1)
         {
            this._583884032tenlight18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight18",_loc2_,param1));
         }
      }
      
      public function set tenlight15(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884035tenlight15;
         if(_loc2_ !== param1)
         {
            this._583884035tenlight15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight15",_loc2_,param1));
         }
      }
      
      public function set tenlight19(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884031tenlight19;
         if(_loc2_ !== param1)
         {
            this._583884031tenlight19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight19",_loc2_,param1));
         }
      }
      
      public function set tenlight13(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884037tenlight13;
         if(_loc2_ !== param1)
         {
            this._583884037tenlight13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight13",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea10() : Image
      {
         return this._1238325712fivelightArea10;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea11() : Image
      {
         return this._1238325711fivelightArea11;
      }
      
      private function changeBigFigure(param1:Number) : void
      {
         tempFigure = mapArr[param1];
         viewstack1.selectedIndex = tempFigure;
         var _loc2_:int = 0;
         while(_loc2_ < 5)
         {
            this["bangBtn" + _loc2_].selected = false;
            _loc2_++;
         }
         this["bangBtn" + param1].selected = true;
         showPanel();
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea15() : Image
      {
         return this._1238325707fivelightArea15;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea16() : Image
      {
         return this._1238325706fivelightArea16;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea17() : Image
      {
         return this._1238325705fivelightArea17;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea18() : Image
      {
         return this._1238325704fivelightArea18;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea19() : Image
      {
         return this._1238325703fivelightArea19;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea14() : Image
      {
         return this._1238325708fivelightArea14;
      }
      
      public function set tenlight20(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._583884009tenlight20;
         if(_loc2_ !== param1)
         {
            this._583884009tenlight20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight20",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea13() : Image
      {
         return this._1238325709fivelightArea13;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea20() : Image
      {
         return this._1238325681fivelightArea20;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea12() : Image
      {
         return this._1238325710fivelightArea12;
      }
      
      private function unLightAll(param1:int) : void
      {
         bigPicOperation(false,param1);
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight3() : HeiYaoShiPoint
      {
         return this._1705150083fourlight3;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight4() : HeiYaoShiPoint
      {
         return this._1705150084fourlight4;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight5() : HeiYaoShiPoint
      {
         return this._1705150085fourlight5;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight6() : HeiYaoShiPoint
      {
         return this._1705150086fourlight6;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight7() : HeiYaoShiPoint
      {
         return this._1705150087fourlight7;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight1() : HeiYaoShiPoint
      {
         return this._1705150081fourlight1;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight2() : HeiYaoShiPoint
      {
         return this._1705150082fourlight2;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight8() : HeiYaoShiPoint
      {
         return this._1705150088fourlight8;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight9() : HeiYaoShiPoint
      {
         return this._1705150089fourlight9;
      }
      
      private function _HeiYaoShiPanel_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = Language.HEIYAOSHI_PANEL[0];
         _loc1_ = ResManager.getIconUrl(4130220000599);
         _loc1_ = _core.player.heiyaoshiPoint;
         _loc1_ = _core.player.heiyaoshiPoint2;
         _loc1_ = null;
         _loc1_ = null;
         _loc1_ = null;
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104002);
         _loc1_ = ResManager.getResUrl(2080130104001);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130104000);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
         _loc1_ = ResManager.getResUrl(2080130103013);
         _loc1_ = ResManager.getResUrl(2080130103003);
      }
      
      private function onInitHeiyaoshiData(param1:Object) : void
      {
         var _loc2_:int = 0;
         var _loc3_:* = undefined;
         var _loc4_:Number = NaN;
         var _loc5_:Number = NaN;
         if(param1)
         {
            if(param1["TRIANGLE_FIGURE"])
            {
               TRIANGLE_FIGURE = param1["TRIANGLE_FIGURE"];
            }
            if(param1["data"])
            {
               heiyaoshiData = param1["data"];
               for(_loc3_ in heiyaoshiData.Buff)
               {
                  _loc4_ = Number(heiyaoshiData.Buff[_loc3_]);
                  _loc5_ = Math.round(_loc4_ * 1000) / 1000;
                  if(Number(_loc3_) == 59 || Number(_loc3_) == 60 || Number(_loc3_) == 62 || Number(_loc3_) == 63)
                  {
                     this["buff" + _loc3_].htmlText = "+" + Math.round(_loc5_ * 10000) / 100 + "%";
                  }
                  else
                  {
                     this["buff" + _loc3_].htmlText = "+" + _loc5_;
                  }
               }
            }
            _loc2_ = getStageOfHeiYaoShi(tempFigure,heiyaoshiData.lastActFigure);
            unLightAll(_loc2_);
            IfLightAll(_loc2_);
            changeSmallFigureShow(_loc2_);
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight1() : HeiYaoShiPoint
      {
         return this._1539827955fivelight1;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight2() : HeiYaoShiPoint
      {
         return this._1539827954fivelight2;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight3() : HeiYaoShiPoint
      {
         return this._1539827953fivelight3;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight5() : HeiYaoShiPoint
      {
         return this._1539827951fivelight5;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight6() : HeiYaoShiPoint
      {
         return this._1539827950fivelight6;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight8() : HeiYaoShiPoint
      {
         return this._1539827948fivelight8;
      }
      
      public function __bangBtn0_click(param1:MouseEvent) : void
      {
         changeBigFigure(0);
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight4() : HeiYaoShiPoint
      {
         return this._1539827952fivelight4;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight9() : HeiYaoShiPoint
      {
         return this._1539827947fivelight9;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight7() : HeiYaoShiPoint
      {
         return this._1539827949fivelight7;
      }
      
      public function set tenLine12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182418tenLine12;
         if(_loc2_ !== param1)
         {
            this._1836182418tenLine12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine12",_loc2_,param1));
         }
      }
      
      public function set tenLine10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182416tenLine10;
         if(_loc2_ !== param1)
         {
            this._1836182416tenLine10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine10",_loc2_,param1));
         }
      }
      
      public function set tenLine11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182417tenLine11;
         if(_loc2_ !== param1)
         {
            this._1836182417tenLine11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine11",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight1() : HeiYaoShiPoint
      {
         return this._2114775254eightlight1;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight3() : HeiYaoShiPoint
      {
         return this._2114775252eightlight3;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine3() : Image
      {
         return this._1049049299fiveLine3;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight5() : HeiYaoShiPoint
      {
         return this._2114775250eightlight5;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight6() : HeiYaoShiPoint
      {
         return this._2114775249eightlight6;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight7() : HeiYaoShiPoint
      {
         return this._2114775248eightlight7;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight8() : HeiYaoShiPoint
      {
         return this._2114775247eightlight8;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine2() : Image
      {
         return this._1049049300fiveLine2;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine7() : Image
      {
         return this._1049049295fiveLine7;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight9() : HeiYaoShiPoint
      {
         return this._2114775246eightlight9;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight2() : HeiYaoShiPoint
      {
         return this._2114775253eightlight2;
      }
      
      public function set tenLine16(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182422tenLine16;
         if(_loc2_ !== param1)
         {
            this._1836182422tenLine16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine16",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight4() : HeiYaoShiPoint
      {
         return this._2114775251eightlight4;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine5() : Image
      {
         return this._1049049297fiveLine5;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine6() : Image
      {
         return this._1049049296fiveLine6;
      }
      
      public function set eightlightArea1(param1:Image) : void
      {
         var _loc2_:Object = this._1745468515eightlightArea1;
         if(_loc2_ !== param1)
         {
            this._1745468515eightlightArea1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea1",_loc2_,param1));
         }
      }
      
      public function set eightlightArea2(param1:Image) : void
      {
         var _loc2_:Object = this._1745468514eightlightArea2;
         if(_loc2_ !== param1)
         {
            this._1745468514eightlightArea2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea2",_loc2_,param1));
         }
      }
      
      public function set eightlightArea6(param1:Image) : void
      {
         var _loc2_:Object = this._1745468510eightlightArea6;
         if(_loc2_ !== param1)
         {
            this._1745468510eightlightArea6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea6",_loc2_,param1));
         }
      }
      
      public function set eightlightArea3(param1:Image) : void
      {
         var _loc2_:Object = this._1745468513eightlightArea3;
         if(_loc2_ !== param1)
         {
            this._1745468513eightlightArea3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea3",_loc2_,param1));
         }
      }
      
      public function set eightlightArea7(param1:Image) : void
      {
         var _loc2_:Object = this._1745468509eightlightArea7;
         if(_loc2_ !== param1)
         {
            this._1745468509eightlightArea7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea7",_loc2_,param1));
         }
      }
      
      public function set eightlightArea4(param1:Image) : void
      {
         var _loc2_:Object = this._1745468512eightlightArea4;
         if(_loc2_ !== param1)
         {
            this._1745468512eightlightArea4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea4",_loc2_,param1));
         }
      }
      
      public function set eightlightArea8(param1:Image) : void
      {
         var _loc2_:Object = this._1745468508eightlightArea8;
         if(_loc2_ !== param1)
         {
            this._1745468508eightlightArea8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea8",_loc2_,param1));
         }
      }
      
      public function set eightlightArea5(param1:Image) : void
      {
         var _loc2_:Object = this._1745468511eightlightArea5;
         if(_loc2_ !== param1)
         {
            this._1745468511eightlightArea5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea5",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine9() : Image
      {
         return this._1049049293fiveLine9;
      }
      
      public function set tenLine15(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182421tenLine15;
         if(_loc2_ !== param1)
         {
            this._1836182421tenLine15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine15",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine1() : Image
      {
         return this._1049049301fiveLine1;
      }
      
      [Bindable(event="propertyChange")]
      public function get twolight7() : HeiYaoShiPoint
      {
         return this._650463021twolight7;
      }
      
      public function set eightlightArea9(param1:Image) : void
      {
         var _loc2_:Object = this._1745468507eightlightArea9;
         if(_loc2_ !== param1)
         {
            this._1745468507eightlightArea9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlightArea9",_loc2_,param1));
         }
      }
      
      public function set tenLine18(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182424tenLine18;
         if(_loc2_ !== param1)
         {
            this._1836182424tenLine18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine18",_loc2_,param1));
         }
      }
      
      public function set tenLine13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182419tenLine13;
         if(_loc2_ !== param1)
         {
            this._1836182419tenLine13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine13",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine8() : Image
      {
         return this._1049049294fiveLine8;
      }
      
      public function set tenLine14(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182420tenLine14;
         if(_loc2_ !== param1)
         {
            this._1836182420tenLine14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine14",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolight4() : HeiYaoShiPoint
      {
         return this._650463018twolight4;
      }
      
      public function set bangBtn0(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1863324756bangBtn0;
         if(_loc2_ !== param1)
         {
            this._1863324756bangBtn0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"bangBtn0",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolight6() : HeiYaoShiPoint
      {
         return this._650463020twolight6;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine4() : Image
      {
         return this._1049049298fiveLine4;
      }
      
      public function set bangBtn2(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1863324754bangBtn2;
         if(_loc2_ !== param1)
         {
            this._1863324754bangBtn2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"bangBtn2",_loc2_,param1));
         }
      }
      
      public function set bangBtn3(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1863324753bangBtn3;
         if(_loc2_ !== param1)
         {
            this._1863324753bangBtn3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"bangBtn3",_loc2_,param1));
         }
      }
      
      public function set tenLine19(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182425tenLine19;
         if(_loc2_ !== param1)
         {
            this._1836182425tenLine19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine19",_loc2_,param1));
         }
      }
      
      public function set bangBtn4(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1863324752bangBtn4;
         if(_loc2_ !== param1)
         {
            this._1863324752bangBtn4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"bangBtn4",_loc2_,param1));
         }
      }
      
      public function set bangBtn1(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1863324755bangBtn1;
         if(_loc2_ !== param1)
         {
            this._1863324755bangBtn1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"bangBtn1",_loc2_,param1));
         }
      }
      
      public function set tenLine22(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182449tenLine22;
         if(_loc2_ !== param1)
         {
            this._1836182449tenLine22 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine22",_loc2_,param1));
         }
      }
      
      public function set tenLine23(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182450tenLine23;
         if(_loc2_ !== param1)
         {
            this._1836182450tenLine23 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine23",_loc2_,param1));
         }
      }
      
      public function set tenLine17(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182423tenLine17;
         if(_loc2_ !== param1)
         {
            this._1836182423tenLine17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine17",_loc2_,param1));
         }
      }
      
      public function set tenLine25(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182452tenLine25;
         if(_loc2_ !== param1)
         {
            this._1836182452tenLine25 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine25",_loc2_,param1));
         }
      }
      
      public function set tenLine20(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182447tenLine20;
         if(_loc2_ !== param1)
         {
            this._1836182447tenLine20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine20",_loc2_,param1));
         }
      }
      
      public function set tenLine21(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182448tenLine21;
         if(_loc2_ !== param1)
         {
            this._1836182448tenLine21 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine21",_loc2_,param1));
         }
      }
      
      public function set tenLine29(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182456tenLine29;
         if(_loc2_ !== param1)
         {
            this._1836182456tenLine29 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine29",_loc2_,param1));
         }
      }
      
      public function set tenLine26(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182453tenLine26;
         if(_loc2_ !== param1)
         {
            this._1836182453tenLine26 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine26",_loc2_,param1));
         }
      }
      
      public function set tenLine27(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182454tenLine27;
         if(_loc2_ !== param1)
         {
            this._1836182454tenLine27 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine27",_loc2_,param1));
         }
      }
      
      public function set tenLine24(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182451tenLine24;
         if(_loc2_ !== param1)
         {
            this._1836182451tenLine24 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine24",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolight1() : HeiYaoShiPoint
      {
         return this._650463015twolight1;
      }
      
      public function set threeLine1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091990593threeLine1;
         if(_loc2_ !== param1)
         {
            this._1091990593threeLine1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolight5() : HeiYaoShiPoint
      {
         return this._650463019twolight5;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine10() : Image
      {
         return this._642730112sevenLine10;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine11() : Image
      {
         return this._642730111sevenLine11;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine12() : Image
      {
         return this._642730110sevenLine12;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine16() : Image
      {
         return this._642730106sevenLine16;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine17() : Image
      {
         return this._642730105sevenLine17;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine19() : Image
      {
         return this._642730103sevenLine19;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine13() : Image
      {
         return this._642730109sevenLine13;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine14() : Image
      {
         return this._642730108sevenLine14;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine15() : Image
      {
         return this._642730107sevenLine15;
      }
      
      public function set threeLine5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091990589threeLine5;
         if(_loc2_ !== param1)
         {
            this._1091990589threeLine5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine5",_loc2_,param1));
         }
      }
      
      public function set threeLine9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091990585threeLine9;
         if(_loc2_ !== param1)
         {
            this._1091990585threeLine9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine9",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine18() : Image
      {
         return this._642730104sevenLine18;
      }
      
      public function set threeLine3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091990591threeLine3;
         if(_loc2_ !== param1)
         {
            this._1091990591threeLine3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine3",_loc2_,param1));
         }
      }
      
      public function set threeLine4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091990590threeLine4;
         if(_loc2_ !== param1)
         {
            this._1091990590threeLine4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine4",_loc2_,param1));
         }
      }
      
      public function set threeLine6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091990588threeLine6;
         if(_loc2_ !== param1)
         {
            this._1091990588threeLine6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine6",_loc2_,param1));
         }
      }
      
      public function set threeLine2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091990592threeLine2;
         if(_loc2_ !== param1)
         {
            this._1091990592threeLine2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine2",_loc2_,param1));
         }
      }
      
      public function set threeLine7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091990587threeLine7;
         if(_loc2_ !== param1)
         {
            this._1091990587threeLine7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine7",_loc2_,param1));
         }
      }
      
      public function set tenLine28(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182455tenLine28;
         if(_loc2_ !== param1)
         {
            this._1836182455tenLine28 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine28",_loc2_,param1));
         }
      }
      
      public function set tenLine30(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182478tenLine30;
         if(_loc2_ !== param1)
         {
            this._1836182478tenLine30 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine30",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine20() : Image
      {
         return this._642730081sevenLine20;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine21() : Image
      {
         return this._642730080sevenLine21;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine22() : Image
      {
         return this._642730079sevenLine22;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine23() : Image
      {
         return this._642730078sevenLine23;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine25() : Image
      {
         return this._642730076sevenLine25;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine26() : Image
      {
         return this._642730075sevenLine26;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine28() : Image
      {
         return this._642730073sevenLine28;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine29() : Image
      {
         return this._642730072sevenLine29;
      }
      
      public function set tenLine33(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182481tenLine33;
         if(_loc2_ !== param1)
         {
            this._1836182481tenLine33 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine33",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine24() : Image
      {
         return this._642730077sevenLine24;
      }
      
      public function set tenLine34(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182482tenLine34;
         if(_loc2_ !== param1)
         {
            this._1836182482tenLine34 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine34",_loc2_,param1));
         }
      }
      
      public function set tenLine38(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182486tenLine38;
         if(_loc2_ !== param1)
         {
            this._1836182486tenLine38 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine38",_loc2_,param1));
         }
      }
      
      public function set threeLine8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1091990586threeLine8;
         if(_loc2_ !== param1)
         {
            this._1091990586threeLine8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine8",_loc2_,param1));
         }
      }
      
      public function set tenLine37(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182485tenLine37;
         if(_loc2_ !== param1)
         {
            this._1836182485tenLine37 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine37",_loc2_,param1));
         }
      }
      
      public function set twoLine2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1792551890twoLine2;
         if(_loc2_ !== param1)
         {
            this._1792551890twoLine2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine2",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine27() : Image
      {
         return this._642730074sevenLine27;
      }
      
      public function set tenLine36(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182484tenLine36;
         if(_loc2_ !== param1)
         {
            this._1836182484tenLine36 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine36",_loc2_,param1));
         }
      }
      
      public function set tenLine32(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182480tenLine32;
         if(_loc2_ !== param1)
         {
            this._1836182480tenLine32 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine32",_loc2_,param1));
         }
      }
      
      public function set twoLine5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1792551893twoLine5;
         if(_loc2_ !== param1)
         {
            this._1792551893twoLine5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine5",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine30() : Image
      {
         return this._642730050sevenLine30;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine31() : Image
      {
         return this._642730049sevenLine31;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine32() : Image
      {
         return this._642730048sevenLine32;
      }
      
      [Bindable(event="propertyChange")]
      public function get onelight1() : HeiYaoShiPoint
      {
         return this._1987692607onelight1;
      }
      
      [Bindable(event="propertyChange")]
      public function get onelight2() : HeiYaoShiPoint
      {
         return this._1987692606onelight2;
      }
      
      [Bindable(event="propertyChange")]
      public function get onelight3() : HeiYaoShiPoint
      {
         return this._1987692605onelight3;
      }
      
      [Bindable(event="propertyChange")]
      public function get onelight4() : HeiYaoShiPoint
      {
         return this._1987692604onelight4;
      }
      
      public function set twoLine7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1792551895twoLine7;
         if(_loc2_ !== param1)
         {
            this._1792551895twoLine7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine7",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine34() : Image
      {
         return this._642730046sevenLine34;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine35() : Image
      {
         return this._642730045sevenLine35;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine36() : Image
      {
         return this._642730044sevenLine36;
      }
      
      public function set tenlightArea12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._198663143tenlightArea12;
         if(_loc2_ !== param1)
         {
            this._198663143tenlightArea12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea12",_loc2_,param1));
         }
      }
      
      public function set twoLine1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1792551889twoLine1;
         if(_loc2_ !== param1)
         {
            this._1792551889twoLine1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine33() : Image
      {
         return this._642730047sevenLine33;
      }
      
      public function set tenlightArea10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._198663141tenlightArea10;
         if(_loc2_ !== param1)
         {
            this._198663141tenlightArea10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea10",_loc2_,param1));
         }
      }
      
      public function set tenLine35(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182483tenLine35;
         if(_loc2_ !== param1)
         {
            this._1836182483tenLine35 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine35",_loc2_,param1));
         }
      }
      
      public function set tenlightArea15(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._198663146tenlightArea15;
         if(_loc2_ !== param1)
         {
            this._198663146tenlightArea15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea15",_loc2_,param1));
         }
      }
      
      public function set twoLine4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1792551892twoLine4;
         if(_loc2_ !== param1)
         {
            this._1792551892twoLine4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine4",_loc2_,param1));
         }
      }
      
      public function set tenLine31(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1836182479tenLine31;
         if(_loc2_ !== param1)
         {
            this._1836182479tenLine31 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenLine31",_loc2_,param1));
         }
      }
      
      public function set tenlightArea17(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._198663148tenlightArea17;
         if(_loc2_ !== param1)
         {
            this._198663148tenlightArea17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea17",_loc2_,param1));
         }
      }
      
      public function set tenlightArea14(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._198663145tenlightArea14;
         if(_loc2_ !== param1)
         {
            this._198663145tenlightArea14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea14",_loc2_,param1));
         }
      }
      
      public function set tenlightArea11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._198663142tenlightArea11;
         if(_loc2_ !== param1)
         {
            this._198663142tenlightArea11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea11",_loc2_,param1));
         }
      }
      
      public function set tenlightArea16(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._198663147tenlightArea16;
         if(_loc2_ !== param1)
         {
            this._198663147tenlightArea16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea16",_loc2_,param1));
         }
      }
      
      public function set tenlightArea13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._198663144tenlightArea13;
         if(_loc2_ !== param1)
         {
            this._198663144tenlightArea13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea13",_loc2_,param1));
         }
      }
      
      public function set tenlightArea18(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._198663149tenlightArea18;
         if(_loc2_ !== param1)
         {
            this._198663149tenlightArea18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlightArea18",_loc2_,param1));
         }
      }
      
      public function set twoLine6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1792551894twoLine6;
         if(_loc2_ !== param1)
         {
            this._1792551894twoLine6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine6",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolight3() : HeiYaoShiPoint
      {
         return this._650463017twolight3;
      }
      
      public function set twoLine8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1792551896twoLine8;
         if(_loc2_ !== param1)
         {
            this._1792551896twoLine8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine8",_loc2_,param1));
         }
      }
      
      public function set twoLine9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1792551897twoLine9;
         if(_loc2_ !== param1)
         {
            this._1792551897twoLine9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine9",_loc2_,param1));
         }
      }
      
      public function set twoLine3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1792551891twoLine3;
         if(_loc2_ !== param1)
         {
            this._1792551891twoLine3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolight2() : HeiYaoShiPoint
      {
         return this._650463016twolight2;
      }
      
      public function set ninelightArea3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._545014782ninelightArea3;
         if(_loc2_ !== param1)
         {
            this._545014782ninelightArea3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea3",_loc2_,param1));
         }
      }
      
      public function set ninelightArea4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._545014781ninelightArea4;
         if(_loc2_ !== param1)
         {
            this._545014781ninelightArea4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea4",_loc2_,param1));
         }
      }
      
      public function set ninelightArea1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._545014784ninelightArea1;
         if(_loc2_ !== param1)
         {
            this._545014784ninelightArea1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea1",_loc2_,param1));
         }
      }
      
      public function set heiyaoshiNum2(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._708226053heiyaoshiNum2;
         if(_loc2_ !== param1)
         {
            this._708226053heiyaoshiNum2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"heiyaoshiNum2",_loc2_,param1));
         }
      }
      
      public function set ninelightArea7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._545014778ninelightArea7;
         if(_loc2_ !== param1)
         {
            this._545014778ninelightArea7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea7",_loc2_,param1));
         }
      }
      
      public function set ninelightArea8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._545014777ninelightArea8;
         if(_loc2_ !== param1)
         {
            this._545014777ninelightArea8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea8",_loc2_,param1));
         }
      }
      
      public function set ninelightArea5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._545014780ninelightArea5;
         if(_loc2_ !== param1)
         {
            this._545014780ninelightArea5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea5",_loc2_,param1));
         }
      }
      
      public function set ninelightArea9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._545014776ninelightArea9;
         if(_loc2_ !== param1)
         {
            this._545014776ninelightArea9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea9",_loc2_,param1));
         }
      }
      
      public function set ninelightArea2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._545014783ninelightArea2;
         if(_loc2_ !== param1)
         {
            this._545014783ninelightArea2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea2",_loc2_,param1));
         }
      }
      
      public function set ninelightArea6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._545014779ninelightArea6;
         if(_loc2_ !== param1)
         {
            this._545014779ninelightArea6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea6",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolight8() : HeiYaoShiPoint
      {
         return this._650463022twolight8;
      }
      
      public function set ninelightArea11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._284410929ninelightArea11;
         if(_loc2_ !== param1)
         {
            this._284410929ninelightArea11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea11",_loc2_,param1));
         }
      }
      
      public function set sixlightArea4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._165045299sixlightArea4;
         if(_loc2_ !== param1)
         {
            this._165045299sixlightArea4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea4",_loc2_,param1));
         }
      }
      
      public function set ninelightArea10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._284410928ninelightArea10;
         if(_loc2_ !== param1)
         {
            this._284410928ninelightArea10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea10",_loc2_,param1));
         }
      }
      
      public function set sixlightArea2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._165045297sixlightArea2;
         if(_loc2_ !== param1)
         {
            this._165045297sixlightArea2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea2",_loc2_,param1));
         }
      }
      
      public function set sixlightArea6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._165045301sixlightArea6;
         if(_loc2_ !== param1)
         {
            this._165045301sixlightArea6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea6",_loc2_,param1));
         }
      }
      
      public function set sixlightArea1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._165045296sixlightArea1;
         if(_loc2_ !== param1)
         {
            this._165045296sixlightArea1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea1",_loc2_,param1));
         }
      }
      
      public function set sixlightArea9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._165045304sixlightArea9;
         if(_loc2_ !== param1)
         {
            this._165045304sixlightArea9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea9",_loc2_,param1));
         }
      }
      
      public function set ninelightArea12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._284410930ninelightArea12;
         if(_loc2_ !== param1)
         {
            this._284410930ninelightArea12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"ninelightArea12",_loc2_,param1));
         }
      }
      
      public function set sixlightArea8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._165045303sixlightArea8;
         if(_loc2_ !== param1)
         {
            this._165045303sixlightArea8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea8",_loc2_,param1));
         }
      }
      
      public function set tenlight4(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1542855621tenlight4;
         if(_loc2_ !== param1)
         {
            this._1542855621tenlight4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight4",_loc2_,param1));
         }
      }
      
      public function set sixlightArea5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._165045300sixlightArea5;
         if(_loc2_ !== param1)
         {
            this._165045300sixlightArea5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea5",_loc2_,param1));
         }
      }
      
      public function set tenlight5(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1542855620tenlight5;
         if(_loc2_ !== param1)
         {
            this._1542855620tenlight5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight5",_loc2_,param1));
         }
      }
      
      public function set sixlightArea7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._165045302sixlightArea7;
         if(_loc2_ !== param1)
         {
            this._165045302sixlightArea7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea7",_loc2_,param1));
         }
      }
      
      public function set sixlightArea3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._165045298sixlightArea3;
         if(_loc2_ !== param1)
         {
            this._165045298sixlightArea3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlightArea3",_loc2_,param1));
         }
      }
      
      public function set smallFigurezi1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._184742967smallFigurezi1;
         if(_loc2_ !== param1)
         {
            this._184742967smallFigurezi1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"smallFigurezi1",_loc2_,param1));
         }
      }
      
      public function set smallFigurezi2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._184742968smallFigurezi2;
         if(_loc2_ !== param1)
         {
            this._184742968smallFigurezi2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"smallFigurezi2",_loc2_,param1));
         }
      }
      
      public function set smallFigurezi3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._184742969smallFigurezi3;
         if(_loc2_ !== param1)
         {
            this._184742969smallFigurezi3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"smallFigurezi3",_loc2_,param1));
         }
      }
      
      public function set smallFigurezi4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._184742970smallFigurezi4;
         if(_loc2_ !== param1)
         {
            this._184742970smallFigurezi4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"smallFigurezi4",_loc2_,param1));
         }
      }
      
      public function set smallFigurezi0(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._184742966smallFigurezi0;
         if(_loc2_ !== param1)
         {
            this._184742966smallFigurezi0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"smallFigurezi0",_loc2_,param1));
         }
      }
      
      public function set tenlight8(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1542855617tenlight8;
         if(_loc2_ !== param1)
         {
            this._1542855617tenlight8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight8",_loc2_,param1));
         }
      }
      
      public function set tenlight9(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1542855616tenlight9;
         if(_loc2_ !== param1)
         {
            this._1542855616tenlight9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight9",_loc2_,param1));
         }
      }
      
      public function set tenlight6(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1542855619tenlight6;
         if(_loc2_ !== param1)
         {
            this._1542855619tenlight6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight6",_loc2_,param1));
         }
      }
      
      public function set tenlight2(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1542855623tenlight2;
         if(_loc2_ !== param1)
         {
            this._1542855623tenlight2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight2",_loc2_,param1));
         }
      }
      
      public function set tenlight7(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1542855618tenlight7;
         if(_loc2_ !== param1)
         {
            this._1542855618tenlight7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight7",_loc2_,param1));
         }
      }
      
      public function set tenlight1(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1542855624tenlight1;
         if(_loc2_ !== param1)
         {
            this._1542855624tenlight1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight1",_loc2_,param1));
         }
      }
      
      public function set tenlight3(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1542855622tenlight3;
         if(_loc2_ !== param1)
         {
            this._1542855622tenlight3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tenlight3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine1() : Image
      {
         return this._1326241632tenLine1;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine2() : Image
      {
         return this._1326241631tenLine2;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine4() : Image
      {
         return this._1326241629tenLine4;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine5() : Image
      {
         return this._1326241628tenLine5;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine6() : Image
      {
         return this._1326241627tenLine6;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine7() : Image
      {
         return this._1326241626tenLine7;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine8() : Image
      {
         return this._1326241625tenLine8;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine9() : Image
      {
         return this._1326241624tenLine9;
      }
      
      public function set threeLine14(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._508030037threeLine14;
         if(_loc2_ !== param1)
         {
            this._508030037threeLine14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine14",_loc2_,param1));
         }
      }
      
      public function set threeLine11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._508030034threeLine11;
         if(_loc2_ !== param1)
         {
            this._508030034threeLine11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine11",_loc2_,param1));
         }
      }
      
      public function set threeLine15(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._508030038threeLine15;
         if(_loc2_ !== param1)
         {
            this._508030038threeLine15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine15",_loc2_,param1));
         }
      }
      
      public function set threeLine12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._508030035threeLine12;
         if(_loc2_ !== param1)
         {
            this._508030035threeLine12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine12",_loc2_,param1));
         }
      }
      
      public function set threeLine13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._508030036threeLine13;
         if(_loc2_ !== param1)
         {
            this._508030036threeLine13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine13",_loc2_,param1));
         }
      }
      
      public function set threeLine17(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._508030040threeLine17;
         if(_loc2_ !== param1)
         {
            this._508030040threeLine17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine17",_loc2_,param1));
         }
      }
      
      public function set threeLine16(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._508030039threeLine16;
         if(_loc2_ !== param1)
         {
            this._508030039threeLine16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine16",_loc2_,param1));
         }
      }
      
      public function set threeLine18(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._508030041threeLine18;
         if(_loc2_ !== param1)
         {
            this._508030041threeLine18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine18",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight10() : HeiYaoShiPoint
      {
         return this._406001469ninelight10;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight11() : HeiYaoShiPoint
      {
         return this._406001468ninelight11;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight12() : HeiYaoShiPoint
      {
         return this._406001467ninelight12;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight13() : HeiYaoShiPoint
      {
         return this._406001466ninelight13;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine3() : Image
      {
         return this._1326241630tenLine3;
      }
      
      public function __bangBtn3_click(param1:MouseEvent) : void
      {
         changeBigFigure(3);
      }
      
      public function set threeLine10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._508030033threeLine10;
         if(_loc2_ !== param1)
         {
            this._508030033threeLine10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threeLine10",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight1() : HeiYaoShiPoint
      {
         return this._125450509ninelight1;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight2() : HeiYaoShiPoint
      {
         return this._125450510ninelight2;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight3() : HeiYaoShiPoint
      {
         return this._125450511ninelight3;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight4() : HeiYaoShiPoint
      {
         return this._125450512ninelight4;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight5() : HeiYaoShiPoint
      {
         return this._125450513ninelight5;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight6() : HeiYaoShiPoint
      {
         return this._125450514ninelight6;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight9() : HeiYaoShiPoint
      {
         return this._125450517ninelight9;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight8() : HeiYaoShiPoint
      {
         return this._125450516ninelight8;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelight7() : HeiYaoShiPoint
      {
         return this._125450515ninelight7;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine1() : Image
      {
         return this._302553399fourLine1;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine3() : Image
      {
         return this._302553401fourLine3;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine5() : Image
      {
         return this._302553403fourLine5;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine7() : Image
      {
         return this._302553405fourLine7;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine8() : Image
      {
         return this._302553406fourLine8;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine2() : Image
      {
         return this._302553400fourLine2;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight4() : HeiYaoShiPoint
      {
         return this._1068992192sixlight4;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight6() : HeiYaoShiPoint
      {
         return this._1068992190sixlight6;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight1() : HeiYaoShiPoint
      {
         return this._1068992195sixlight1;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight2() : HeiYaoShiPoint
      {
         return this._1068992194sixlight2;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine9() : Image
      {
         return this._302553407fourLine9;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight5() : HeiYaoShiPoint
      {
         return this._1068992191sixlight5;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine4() : Image
      {
         return this._302553402fourLine4;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine6() : Image
      {
         return this._302553404fourLine6;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight9() : HeiYaoShiPoint
      {
         return this._1068992187sixlight9;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight3() : HeiYaoShiPoint
      {
         return this._1068992193sixlight3;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight7() : HeiYaoShiPoint
      {
         return this._1068992189sixlight7;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight8() : HeiYaoShiPoint
      {
         return this._1068992188sixlight8;
      }
      
      [Bindable(event="propertyChange")]
      public function get viewstack1() : ViewStack
      {
         return this._946505330viewstack1;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea1() : Image
      {
         return this._144955819tenlightArea1;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea2() : Image
      {
         return this._144955820tenlightArea2;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea4() : Image
      {
         return this._144955822tenlightArea4;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea5() : Image
      {
         return this._144955823tenlightArea5;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea6() : Image
      {
         return this._144955824tenlightArea6;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea7() : Image
      {
         return this._144955825tenlightArea7;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea9() : Image
      {
         return this._144955827tenlightArea9;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea3() : Image
      {
         return this._144955821tenlightArea3;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea8() : Image
      {
         return this._144955826tenlightArea8;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight10() : HeiYaoShiPoint
      {
         return this._1320045007fourlight10;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight12() : HeiYaoShiPoint
      {
         return this._1320045009fourlight12;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight13() : HeiYaoShiPoint
      {
         return this._1320045010fourlight13;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight15() : HeiYaoShiPoint
      {
         return this._1320045012fourlight15;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight11() : HeiYaoShiPoint
      {
         return this._1320045008fourlight11;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight14() : HeiYaoShiPoint
      {
         return this._1320045011fourlight14;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlight16() : HeiYaoShiPoint
      {
         return this._1320045013fourlight16;
      }
      
      public function __smallFigurezi3_click(param1:MouseEvent) : void
      {
         changeBigFigure(3);
      }
      
      public function set threelight2(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1423959290threelight2;
         if(_loc2_ !== param1)
         {
            this._1423959290threelight2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelight2",_loc2_,param1));
         }
      }
      
      public function set threelight3(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1423959291threelight3;
         if(_loc2_ !== param1)
         {
            this._1423959291threelight3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelight3",_loc2_,param1));
         }
      }
      
      public function set threelight4(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1423959292threelight4;
         if(_loc2_ !== param1)
         {
            this._1423959292threelight4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelight4",_loc2_,param1));
         }
      }
      
      public function set threelight6(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1423959294threelight6;
         if(_loc2_ !== param1)
         {
            this._1423959294threelight6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelight6",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea2() : Image
      {
         return this._237148673fivelightArea2;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea4() : Image
      {
         return this._237148675fivelightArea4;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea6() : Image
      {
         return this._237148677fivelightArea6;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea7() : Image
      {
         return this._237148678fivelightArea7;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea1() : Image
      {
         return this._237148672fivelightArea1;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea9() : Image
      {
         return this._237148680fivelightArea9;
      }
      
      public function set threelight1(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1423959289threelight1;
         if(_loc2_ !== param1)
         {
            this._1423959289threelight1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelight1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea5() : Image
      {
         return this._237148676fivelightArea5;
      }
      
      public function set threelight7(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1423959295threelight7;
         if(_loc2_ !== param1)
         {
            this._1423959295threelight7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelight7",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea8() : Image
      {
         return this._237148679fivelightArea8;
      }
      
      public function set threelight8(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1423959296threelight8;
         if(_loc2_ !== param1)
         {
            this._1423959296threelight8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelight8",_loc2_,param1));
         }
      }
      
      public function set sevenlight10(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761080sevenlight10;
         if(_loc2_ !== param1)
         {
            this._120761080sevenlight10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight10",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelightArea3() : Image
      {
         return this._237148674fivelightArea3;
      }
      
      public function set sevenlight12(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761078sevenlight12;
         if(_loc2_ !== param1)
         {
            this._120761078sevenlight12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight12",_loc2_,param1));
         }
      }
      
      public function set sevenlight13(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761077sevenlight13;
         if(_loc2_ !== param1)
         {
            this._120761077sevenlight13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight13",_loc2_,param1));
         }
      }
      
      public function set sevenlight14(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761076sevenlight14;
         if(_loc2_ !== param1)
         {
            this._120761076sevenlight14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight14",_loc2_,param1));
         }
      }
      
      public function set sevenlight15(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761075sevenlight15;
         if(_loc2_ !== param1)
         {
            this._120761075sevenlight15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight15",_loc2_,param1));
         }
      }
      
      public function set sevenlight16(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761074sevenlight16;
         if(_loc2_ !== param1)
         {
            this._120761074sevenlight16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight16",_loc2_,param1));
         }
      }
      
      public function set sevenlight18(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761072sevenlight18;
         if(_loc2_ !== param1)
         {
            this._120761072sevenlight18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight18",_loc2_,param1));
         }
      }
      
      public function set sevenlight19(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761071sevenlight19;
         if(_loc2_ !== param1)
         {
            this._120761071sevenlight19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight19",_loc2_,param1));
         }
      }
      
      public function set threelight9(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1423959297threelight9;
         if(_loc2_ !== param1)
         {
            this._1423959297threelight9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelight9",_loc2_,param1));
         }
      }
      
      public function set threelight5(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1423959293threelight5;
         if(_loc2_ !== param1)
         {
            this._1423959293threelight5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"threelight5",_loc2_,param1));
         }
      }
      
      public function set twolightArea1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._671493402twolightArea1;
         if(_loc2_ !== param1)
         {
            this._671493402twolightArea1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolightArea1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get buff1() : Label
      {
         return this._94091838buff1;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff7() : Label
      {
         return this._94091844buff7;
      }
      
      public function set twolightArea2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._671493403twolightArea2;
         if(_loc2_ !== param1)
         {
            this._671493403twolightArea2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolightArea2",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get buff4() : Label
      {
         return this._94091841buff4;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff5() : Label
      {
         return this._94091842buff5;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff6() : Label
      {
         return this._94091843buff6;
      }
      
      public function set sevenlight11(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761079sevenlight11;
         if(_loc2_ !== param1)
         {
            this._120761079sevenlight11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight11",_loc2_,param1));
         }
      }
      
      public function set twolightArea6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._671493407twolightArea6;
         if(_loc2_ !== param1)
         {
            this._671493407twolightArea6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolightArea6",_loc2_,param1));
         }
      }
      
      public function set sevenlight20(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761049sevenlight20;
         if(_loc2_ !== param1)
         {
            this._120761049sevenlight20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight20",_loc2_,param1));
         }
      }
      
      public function set sevenlight21(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761048sevenlight21;
         if(_loc2_ !== param1)
         {
            this._120761048sevenlight21 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight21",_loc2_,param1));
         }
      }
      
      public function set twolightArea4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._671493405twolightArea4;
         if(_loc2_ !== param1)
         {
            this._671493405twolightArea4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolightArea4",_loc2_,param1));
         }
      }
      
      public function set twolightArea5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._671493406twolightArea5;
         if(_loc2_ !== param1)
         {
            this._671493406twolightArea5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolightArea5",_loc2_,param1));
         }
      }
      
      public function set nineLine1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1133877973nineLine1;
         if(_loc2_ !== param1)
         {
            this._1133877973nineLine1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine1",_loc2_,param1));
         }
      }
      
      public function set sevenlight17(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._120761073sevenlight17;
         if(_loc2_ !== param1)
         {
            this._120761073sevenlight17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlight17",_loc2_,param1));
         }
      }
      
      public function set nineLine2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1133877972nineLine2;
         if(_loc2_ !== param1)
         {
            this._1133877972nineLine2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine2",_loc2_,param1));
         }
      }
      
      public function set nineLine4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1133877970nineLine4;
         if(_loc2_ !== param1)
         {
            this._1133877970nineLine4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine4",_loc2_,param1));
         }
      }
      
      public function set nineLine5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1133877969nineLine5;
         if(_loc2_ !== param1)
         {
            this._1133877969nineLine5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine5",_loc2_,param1));
         }
      }
      
      public function set nineLine6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1133877968nineLine6;
         if(_loc2_ !== param1)
         {
            this._1133877968nineLine6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine6",_loc2_,param1));
         }
      }
      
      public function set nineLine9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1133877965nineLine9;
         if(_loc2_ !== param1)
         {
            this._1133877965nineLine9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine9",_loc2_,param1));
         }
      }
      
      public function ___HeiYaoShiPanel_DragableCanvas1_creationComplete(param1:FlexEvent) : void
      {
         initView();
      }
      
      public function set nineLine8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1133877966nineLine8;
         if(_loc2_ !== param1)
         {
            this._1133877966nineLine8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine8",_loc2_,param1));
         }
      }
      
      public function set nineLine7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1133877967nineLine7;
         if(_loc2_ !== param1)
         {
            this._1133877967nineLine7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine7",_loc2_,param1));
         }
      }
      
      public function set nineLine3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1133877971nineLine3;
         if(_loc2_ !== param1)
         {
            this._1133877971nineLine3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"nineLine3",_loc2_,param1));
         }
      }
      
      public function ___HeiYaoShiPanel_LinkButton1_click(param1:MouseEvent) : void
      {
         helpInfo();
      }
      
      public function set twolightArea3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._671493404twolightArea3;
         if(_loc2_ !== param1)
         {
            this._671493404twolightArea3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolightArea3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get threelight10() : HeiYaoShiPoint
      {
         return this._1193065047threelight10;
      }
      
      private function changeSmallFigureShow(param1:int) : void
      {
         var _loc3_:int = 0;
         var _loc5_:* = undefined;
         var _loc2_:int = 0;
         while(_loc2_ < 5)
         {
            this["bangBtn" + _loc2_].selected = false;
            if(mapArr[_loc2_] == tempFigure)
            {
               this["bangBtn" + _loc2_].selected = true;
            }
            _loc2_++;
         }
         if(heiyaoshiData.lastActFigure >= 11)
         {
            _loc3_ = heiyaoshiData.lastActFigure - 10;
         }
         else
         {
            _loc3_ = int(heiyaoshiData.lastActFigure);
         }
         var _loc4_:int = 0;
         while(_loc4_ < 5)
         {
            _loc5_ = mapArr[_loc4_];
            this["smallFigure" + _loc4_].source = ResManager.getIconUrl(SmallFigureArr[_loc5_]);
            this["smallFigurezi" + _loc4_].visible = true;
            if(_loc5_ + 1 < _loc3_)
            {
               if(param1 < 4)
               {
                  this["smallFigurezi" + _loc4_].source = ResManager.getIconUrl(4130220000601);
               }
               else
               {
                  this["smallFigurezi" + _loc4_].source = ResManager.getIconUrl(4130220003002);
               }
            }
            if(_loc5_ + 1 == _loc3_)
            {
               if(param1 < 4)
               {
                  this["smallFigurezi" + _loc4_].source = ResManager.getIconUrl(4130220000600);
               }
               else
               {
                  this["smallFigurezi" + _loc4_].source = ResManager.getIconUrl(4130220003001);
               }
            }
            if(_loc5_ + 1 > _loc3_)
            {
               if(param1 < 4)
               {
                  this["smallFigurezi" + _loc4_].source = ResManager.getIconUrl(4130220000602);
               }
               else
               {
                  this["smallFigurezi" + _loc4_].source = ResManager.getIconUrl(4130220000601);
               }
            }
            _loc4_++;
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight10() : HeiYaoShiPoint
      {
         return this._490026301fivelight10;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight12() : HeiYaoShiPoint
      {
         return this._490026299fivelight12;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight14() : HeiYaoShiPoint
      {
         return this._490026297fivelight14;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight17() : HeiYaoShiPoint
      {
         return this._490026294fivelight17;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight11() : HeiYaoShiPoint
      {
         return this._490026300fivelight11;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight19() : HeiYaoShiPoint
      {
         return this._490026292fivelight19;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight13() : HeiYaoShiPoint
      {
         return this._490026298fivelight13;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight15() : HeiYaoShiPoint
      {
         return this._490026296fivelight15;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight16() : HeiYaoShiPoint
      {
         return this._490026295fivelight16;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight18() : HeiYaoShiPoint
      {
         return this._490026293fivelight18;
      }
      
      [Bindable(event="propertyChange")]
      public function get fivelight20() : HeiYaoShiPoint
      {
         return this._490026270fivelight20;
      }
      
      public function set AllButton10(param1:Button) : void
      {
         var _loc2_:Object = this._733707634AllButton10;
         if(_loc2_ !== param1)
         {
            this._733707634AllButton10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"AllButton10",_loc2_,param1));
         }
      }
      
      public function gotoLightHeiyaoshiAllJihuo(param1:Object) : void
      {
         var _loc4_:String = null;
         var _loc5_:* = undefined;
         var _loc6_:int = 0;
         var _loc7_:Number = NaN;
         var _loc8_:Number = NaN;
         heiyaoshiData = param1;
         var _loc2_:Object = HeiYaoShiConfig.ALL_HEIYAOSHI[heiyaoshiData.lastActFigure - 1];
         var _loc3_:String = Language.HEIYAOSHI_PANEL[14];
         if(heiyaoshiData.lastActFigure > 11)
         {
            _loc3_ = Language.HEIYAOSHI_PANEL[20];
         }
         for(_loc4_ in _loc2_)
         {
            if(Number(_loc4_) == 59 || Number(_loc4_) == 60 || Number(_loc4_) == 62 || Number(_loc4_) == 63)
            {
               _loc3_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc4_] + " +" + _loc2_[_loc4_] * 100 + "%";
            }
            else
            {
               _loc3_ += "\n" + GamePredef.AWAKEN_PROP_DICT[_loc4_] + " +" + _loc2_[_loc4_];
            }
         }
         this["AllButton" + (tempFigure + 1)].toolTip = _loc3_;
         (this["AllButton" + (tempFigure + 1)] as Button).styleName = "BtnHeiyaoshiActived";
         for(_loc5_ in heiyaoshiData.Buff)
         {
            _loc7_ = Number(heiyaoshiData.Buff[_loc5_]);
            _loc8_ = Math.round(_loc7_ * 1000) / 1000;
            if(Number(_loc5_) == 59 || Number(_loc5_) == 60 || Number(_loc5_) == 62 || Number(_loc5_) == 63)
            {
               this["buff" + _loc5_].htmlText = "+" + Math.round(_loc8_ * 10000) / 100 + "%";
            }
            else
            {
               this["buff" + _loc5_].htmlText = "+" + _loc8_;
            }
         }
         _loc6_ = getStageOfHeiYaoShi(tempFigure,heiyaoshiData.lastActFigure);
         changeSmallFigureShow(_loc6_);
      }
      
      public function ___HeiYaoShiPanel_Button12_click(param1:MouseEvent) : void
      {
         changeSmallFigure(2);
      }
      
      public function set sevenlightArea1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1606102427sevenlightArea1;
         if(_loc2_ !== param1)
         {
            this._1606102427sevenlightArea1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea1",_loc2_,param1));
         }
      }
      
      public function set sevenlightArea4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1606102430sevenlightArea4;
         if(_loc2_ !== param1)
         {
            this._1606102430sevenlightArea4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea4",_loc2_,param1));
         }
      }
      
      public function set sevenlightArea5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1606102431sevenlightArea5;
         if(_loc2_ !== param1)
         {
            this._1606102431sevenlightArea5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea5",_loc2_,param1));
         }
      }
      
      public function set sevenlightArea2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1606102428sevenlightArea2;
         if(_loc2_ !== param1)
         {
            this._1606102428sevenlightArea2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea2",_loc2_,param1));
         }
      }
      
      public function set sevenlightArea8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1606102434sevenlightArea8;
         if(_loc2_ !== param1)
         {
            this._1606102434sevenlightArea8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea8",_loc2_,param1));
         }
      }
      
      public function set sevenlightArea9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1606102435sevenlightArea9;
         if(_loc2_ !== param1)
         {
            this._1606102435sevenlightArea9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea9",_loc2_,param1));
         }
      }
      
      public function set sevenlightArea6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1606102432sevenlightArea6;
         if(_loc2_ !== param1)
         {
            this._1606102432sevenlightArea6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea6",_loc2_,param1));
         }
      }
      
      public function set sevenlightArea3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1606102429sevenlightArea3;
         if(_loc2_ !== param1)
         {
            this._1606102429sevenlightArea3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea3",_loc2_,param1));
         }
      }
      
      public function set sevenlightArea7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1606102433sevenlightArea7;
         if(_loc2_ !== param1)
         {
            this._1606102433sevenlightArea7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea7",_loc2_,param1));
         }
      }
      
      public function set buff11(param1:Label) : void
      {
         var _loc2_:Object = this._1378120269buff11;
         if(_loc2_ !== param1)
         {
            this._1378120269buff11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff11",_loc2_,param1));
         }
      }
      
      public function set buff13(param1:Label) : void
      {
         var _loc2_:Object = this._1378120267buff13;
         if(_loc2_ !== param1)
         {
            this._1378120267buff13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff13",_loc2_,param1));
         }
      }
      
      public function set buff14(param1:Label) : void
      {
         var _loc2_:Object = this._1378120266buff14;
         if(_loc2_ !== param1)
         {
            this._1378120266buff14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff14",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine11() : Image
      {
         return this._1836182417tenLine11;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine12() : Image
      {
         return this._1836182418tenLine12;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine13() : Image
      {
         return this._1836182419tenLine13;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine15() : Image
      {
         return this._1836182421tenLine15;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine16() : Image
      {
         return this._1836182422tenLine16;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:HeiYaoShiPanel = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _HeiYaoShiPanel_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_HeiYaoShiPanelWatcherSetupUtil");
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
      
      [Bindable(event="propertyChange")]
      public function get tenLine19() : Image
      {
         return this._1836182425tenLine19;
      }
      
      public function set heiyaoshiNum(param1:Label) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._992677325heiyaoshiNum;
         if(_loc2_ !== param1)
         {
            this._992677325heiyaoshiNum = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"heiyaoshiNum",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine14() : Image
      {
         return this._1836182420tenLine14;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine17() : Image
      {
         return this._1836182423tenLine17;
      }
      
      [Bindable(event="propertyChange")]
      public function get bangBtn2() : BasicGlowButton
      {
         return this._1863324754bangBtn2;
      }
      
      [Bindable(event="propertyChange")]
      public function get bangBtn3() : BasicGlowButton
      {
         return this._1863324753bangBtn3;
      }
      
      [Bindable(event="propertyChange")]
      public function get bangBtn4() : BasicGlowButton
      {
         return this._1863324752bangBtn4;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine22() : Image
      {
         return this._1836182449tenLine22;
      }
      
      [Bindable(event="propertyChange")]
      public function get bangBtn0() : BasicGlowButton
      {
         return this._1863324756bangBtn0;
      }
      
      [Bindable(event="propertyChange")]
      public function get bangBtn1() : BasicGlowButton
      {
         return this._1863324755bangBtn1;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine21() : Image
      {
         return this._1836182448tenLine21;
      }
      
      public function set fourLine13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220828fourLine13;
         if(_loc2_ !== param1)
         {
            this._789220828fourLine13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine13",_loc2_,param1));
         }
      }
      
      public function set fourLine10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220825fourLine10;
         if(_loc2_ !== param1)
         {
            this._789220825fourLine10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine10",_loc2_,param1));
         }
      }
      
      public function set fourLine14(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220829fourLine14;
         if(_loc2_ !== param1)
         {
            this._789220829fourLine14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine14",_loc2_,param1));
         }
      }
      
      public function set fourLine15(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220830fourLine15;
         if(_loc2_ !== param1)
         {
            this._789220830fourLine15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine15",_loc2_,param1));
         }
      }
      
      public function set fourLine12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220827fourLine12;
         if(_loc2_ !== param1)
         {
            this._789220827fourLine12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine12",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine29() : Image
      {
         return this._1836182456tenLine29;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine23() : Image
      {
         return this._1836182450tenLine23;
      }
      
      public function set fourLine11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220826fourLine11;
         if(_loc2_ !== param1)
         {
            this._789220826fourLine11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine11",_loc2_,param1));
         }
      }
      
      public function set fourLine16(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220831fourLine16;
         if(_loc2_ !== param1)
         {
            this._789220831fourLine16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine16",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine28() : Image
      {
         return this._1836182455tenLine28;
      }
      
      public function set fourLine17(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220832fourLine17;
         if(_loc2_ !== param1)
         {
            this._789220832fourLine17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine17",_loc2_,param1));
         }
      }
      
      public function set fourLine18(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220833fourLine18;
         if(_loc2_ !== param1)
         {
            this._789220833fourLine18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine18",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine5() : Image
      {
         return this._1091990589threeLine5;
      }
      
      public function set fourLine19(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220834fourLine19;
         if(_loc2_ !== param1)
         {
            this._789220834fourLine19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine19",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine25() : Image
      {
         return this._1836182452tenLine25;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine26() : Image
      {
         return this._1836182453tenLine26;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine27() : Image
      {
         return this._1836182454tenLine27;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine31() : Image
      {
         return this._1836182479tenLine31;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine18() : Image
      {
         return this._1836182424tenLine18;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine34() : Image
      {
         return this._1836182482tenLine34;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine35() : Image
      {
         return this._1836182483tenLine35;
      }
      
      override public function initView() : void
      {
         if(!initialized)
         {
            addEventListener(FlexEvent.CREATION_COMPLETE,completeHandler);
            return;
         }
         _core.remote.call("initHeiyaoshiPanelData",new Responder(onInitHeiyaoshiData));
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine10() : Image
      {
         return this._1836182416tenLine10;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine32() : Image
      {
         return this._1836182480tenLine32;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine3() : Image
      {
         return this._1091990591threeLine3;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine4() : Image
      {
         return this._1091990590threeLine4;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine36() : Image
      {
         return this._1836182484tenLine36;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine20() : Image
      {
         return this._1836182447tenLine20;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine30() : Image
      {
         return this._1836182478tenLine30;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine8() : Image
      {
         return this._1091990586threeLine8;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine9() : Image
      {
         return this._1091990585threeLine9;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine24() : Image
      {
         return this._1836182451tenLine24;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine1() : Image
      {
         return this._1091990593threeLine1;
      }
      
      public function set buff31(param1:Label) : void
      {
         var _loc2_:Object = this._1378120207buff31;
         if(_loc2_ !== param1)
         {
            this._1378120207buff31 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff31",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine4() : Image
      {
         return this._1792551892twoLine4;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine38() : Image
      {
         return this._1836182486tenLine38;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea12() : Image
      {
         return this._198663143tenlightArea12;
      }
      
      public function set buff34(param1:Label) : void
      {
         var _loc2_:Object = this._1378120204buff34;
         if(_loc2_ !== param1)
         {
            this._1378120204buff34 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff34",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine33() : Image
      {
         return this._1836182481tenLine33;
      }
      
      public function set sevenlightArea10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1750432267sevenlightArea10;
         if(_loc2_ !== param1)
         {
            this._1750432267sevenlightArea10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea10",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea16() : Image
      {
         return this._198663147tenlightArea16;
      }
      
      public function set sevenlightArea11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1750432266sevenlightArea11;
         if(_loc2_ !== param1)
         {
            this._1750432266sevenlightArea11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea11",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenLine37() : Image
      {
         return this._1836182485tenLine37;
      }
      
      public function set sevenlightArea12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1750432265sevenlightArea12;
         if(_loc2_ !== param1)
         {
            this._1750432265sevenlightArea12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea12",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea13() : Image
      {
         return this._198663144tenlightArea13;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea15() : Image
      {
         return this._198663146tenlightArea15;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea17() : Image
      {
         return this._198663148tenlightArea17;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea11() : Image
      {
         return this._198663142tenlightArea11;
      }
      
      public function set fourLine23(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220859fourLine23;
         if(_loc2_ !== param1)
         {
            this._789220859fourLine23 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine23",_loc2_,param1));
         }
      }
      
      public function set fourLine20(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220856fourLine20;
         if(_loc2_ !== param1)
         {
            this._789220856fourLine20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine20",_loc2_,param1));
         }
      }
      
      public function set fourLine24(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220860fourLine24;
         if(_loc2_ !== param1)
         {
            this._789220860fourLine24 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine24",_loc2_,param1));
         }
      }
      
      public function set fourLine26(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220862fourLine26;
         if(_loc2_ !== param1)
         {
            this._789220862fourLine26 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine26",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea10() : Image
      {
         return this._198663141tenlightArea10;
      }
      
      public function set fourLine27(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220863fourLine27;
         if(_loc2_ !== param1)
         {
            this._789220863fourLine27 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine27",_loc2_,param1));
         }
      }
      
      public function set fourLine29(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220865fourLine29;
         if(_loc2_ !== param1)
         {
            this._789220865fourLine29 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine29",_loc2_,param1));
         }
      }
      
      public function set fourLine22(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220858fourLine22;
         if(_loc2_ !== param1)
         {
            this._789220858fourLine22 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine22",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea5() : Image
      {
         return this._545014780ninelightArea5;
      }
      
      [Bindable(event="propertyChange")]
      public function get heiyaoshiNum2() : Label
      {
         return this._708226053heiyaoshiNum2;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea7() : Image
      {
         return this._545014778ninelightArea7;
      }
      
      public function set fourLine28(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220864fourLine28;
         if(_loc2_ !== param1)
         {
            this._789220864fourLine28 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine28",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea2() : Image
      {
         return this._545014783ninelightArea2;
      }
      
      public function set fourLine21(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220857fourLine21;
         if(_loc2_ !== param1)
         {
            this._789220857fourLine21 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine21",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea14() : Image
      {
         return this._198663145tenlightArea14;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea6() : Image
      {
         return this._545014779ninelightArea6;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea1() : Image
      {
         return this._545014784ninelightArea1;
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine7() : Image
      {
         return this._1792551895twoLine7;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea3() : Image
      {
         return this._545014782ninelightArea3;
      }
      
      public function set fourLine25(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._789220861fourLine25;
         if(_loc2_ !== param1)
         {
            this._789220861fourLine25 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourLine25",_loc2_,param1));
         }
      }
      
      public function set sevenlightArea14(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1750432263sevenlightArea14;
         if(_loc2_ !== param1)
         {
            this._1750432263sevenlightArea14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea14",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea8() : Image
      {
         return this._545014777ninelightArea8;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea9() : Image
      {
         return this._545014776ninelightArea9;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine6() : Image
      {
         return this._1091990588threeLine6;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine7() : Image
      {
         return this._1091990587threeLine7;
      }
      
      [Bindable(event="propertyChange")]
      public function get tenlightArea18() : Image
      {
         return this._198663149tenlightArea18;
      }
      
      [Bindable(event="propertyChange")]
      public function get ninelightArea4() : Image
      {
         return this._545014781ninelightArea4;
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine6() : Image
      {
         return this._1792551894twoLine6;
      }
      
      public function set sevenlightArea13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1750432264sevenlightArea13;
         if(_loc2_ !== param1)
         {
            this._1750432264sevenlightArea13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenlightArea13",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine8() : Image
      {
         return this._1792551896twoLine8;
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine9() : Image
      {
         return this._1792551897twoLine9;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine2() : Image
      {
         return this._1091990592threeLine2;
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine1() : Image
      {
         return this._1792551889twoLine1;
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine2() : Image
      {
         return this._1792551890twoLine2;
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine3() : Image
      {
         return this._1792551891twoLine3;
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine5() : Image
      {
         return this._1792551893twoLine5;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine10() : Image
      {
         return this._508030033threeLine10;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine11() : Image
      {
         return this._508030034threeLine11;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine12() : Image
      {
         return this._508030035threeLine12;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine13() : Image
      {
         return this._508030036threeLine13;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine14() : Image
      {
         return this._508030037threeLine14;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine16() : Image
      {
         return this._508030039threeLine16;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine17() : Image
      {
         return this._508030040threeLine17;
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine18() : Image
      {
         return this._508030041threeLine18;
      }
      
      public function set fivelightArea10(param1:Image) : void
      {
         var _loc2_:Object = this._1238325712fivelightArea10;
         if(_loc2_ !== param1)
         {
            this._1238325712fivelightArea10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea10",_loc2_,param1));
         }
      }
      
      public function set fivelightArea11(param1:Image) : void
      {
         var _loc2_:Object = this._1238325711fivelightArea11;
         if(_loc2_ !== param1)
         {
            this._1238325711fivelightArea11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea11",_loc2_,param1));
         }
      }
      
      public function set fivelightArea12(param1:Image) : void
      {
         var _loc2_:Object = this._1238325710fivelightArea12;
         if(_loc2_ !== param1)
         {
            this._1238325710fivelightArea12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea12",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get threeLine15() : Image
      {
         return this._508030038threeLine15;
      }
      
      public function set fivelightArea13(param1:Image) : void
      {
         var _loc2_:Object = this._1238325709fivelightArea13;
         if(_loc2_ !== param1)
         {
            this._1238325709fivelightArea13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea13",_loc2_,param1));
         }
      }
      
      public function set fivelightArea14(param1:Image) : void
      {
         var _loc2_:Object = this._1238325708fivelightArea14;
         if(_loc2_ !== param1)
         {
            this._1238325708fivelightArea14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea14",_loc2_,param1));
         }
      }
      
      public function set buff59(param1:Label) : void
      {
         var _loc2_:Object = this._1378120137buff59;
         if(_loc2_ !== param1)
         {
            this._1378120137buff59 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff59",_loc2_,param1));
         }
      }
      
      public function set fivelightArea18(param1:Image) : void
      {
         var _loc2_:Object = this._1238325704fivelightArea18;
         if(_loc2_ !== param1)
         {
            this._1238325704fivelightArea18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea18",_loc2_,param1));
         }
      }
      
      public function set fivelightArea15(param1:Image) : void
      {
         var _loc2_:Object = this._1238325707fivelightArea15;
         if(_loc2_ !== param1)
         {
            this._1238325707fivelightArea15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea15",_loc2_,param1));
         }
      }
      
      public function set fivelightArea16(param1:Image) : void
      {
         var _loc2_:Object = this._1238325706fivelightArea16;
         if(_loc2_ !== param1)
         {
            this._1238325706fivelightArea16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea16",_loc2_,param1));
         }
      }
      
      public function set fivelightArea17(param1:Image) : void
      {
         var _loc2_:Object = this._1238325705fivelightArea17;
         if(_loc2_ !== param1)
         {
            this._1238325705fivelightArea17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea17",_loc2_,param1));
         }
      }
      
      public function set fivelightArea19(param1:Image) : void
      {
         var _loc2_:Object = this._1238325703fivelightArea19;
         if(_loc2_ !== param1)
         {
            this._1238325703fivelightArea19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea19",_loc2_,param1));
         }
      }
      
      public function set eightlight11(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1133523385eightlight11;
         if(_loc2_ !== param1)
         {
            this._1133523385eightlight11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight11",_loc2_,param1));
         }
      }
      
      public function set eightlight12(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1133523384eightlight12;
         if(_loc2_ !== param1)
         {
            this._1133523384eightlight12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight12",_loc2_,param1));
         }
      }
      
      public function set eightlight10(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1133523386eightlight10;
         if(_loc2_ !== param1)
         {
            this._1133523386eightlight10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight10",_loc2_,param1));
         }
      }
      
      public function set eightlight14(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1133523382eightlight14;
         if(_loc2_ !== param1)
         {
            this._1133523382eightlight14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight14",_loc2_,param1));
         }
      }
      
      public function set eightlight16(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1133523380eightlight16;
         if(_loc2_ !== param1)
         {
            this._1133523380eightlight16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight16",_loc2_,param1));
         }
      }
      
      public function set eightlight13(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1133523383eightlight13;
         if(_loc2_ !== param1)
         {
            this._1133523383eightlight13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight13",_loc2_,param1));
         }
      }
      
      public function set buff61(param1:Label) : void
      {
         var _loc2_:Object = this._1378120114buff61;
         if(_loc2_ !== param1)
         {
            this._1378120114buff61 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff61",_loc2_,param1));
         }
      }
      
      public function set buff62(param1:Label) : void
      {
         var _loc2_:Object = this._1378120113buff62;
         if(_loc2_ !== param1)
         {
            this._1378120113buff62 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff62",_loc2_,param1));
         }
      }
      
      public function set buff63(param1:Label) : void
      {
         var _loc2_:Object = this._1378120112buff63;
         if(_loc2_ !== param1)
         {
            this._1378120112buff63 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff63",_loc2_,param1));
         }
      }
      
      public function set buff60(param1:Label) : void
      {
         var _loc2_:Object = this._1378120115buff60;
         if(_loc2_ !== param1)
         {
            this._1378120115buff60 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"buff60",_loc2_,param1));
         }
      }
      
      public function set fivelightArea20(param1:Image) : void
      {
         var _loc2_:Object = this._1238325681fivelightArea20;
         if(_loc2_ !== param1)
         {
            this._1238325681fivelightArea20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelightArea20",_loc2_,param1));
         }
      }
      
      public function set eightlight17(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1133523379eightlight17;
         if(_loc2_ !== param1)
         {
            this._1133523379eightlight17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight17",_loc2_,param1));
         }
      }
      
      public function set eightlight15(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1133523381eightlight15;
         if(_loc2_ !== param1)
         {
            this._1133523381eightlight15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight15",_loc2_,param1));
         }
      }
      
      public function set fiveLine10(param1:Image) : void
      {
         var _loc2_:Object = this._1839210085fiveLine10;
         if(_loc2_ !== param1)
         {
            this._1839210085fiveLine10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine10",_loc2_,param1));
         }
      }
      
      public function set fiveLine11(param1:Image) : void
      {
         var _loc2_:Object = this._1839210086fiveLine11;
         if(_loc2_ !== param1)
         {
            this._1839210086fiveLine11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine11",_loc2_,param1));
         }
      }
      
      public function set fiveLine12(param1:Image) : void
      {
         var _loc2_:Object = this._1839210087fiveLine12;
         if(_loc2_ !== param1)
         {
            this._1839210087fiveLine12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine12",_loc2_,param1));
         }
      }
      
      public function set fiveLine13(param1:Image) : void
      {
         var _loc2_:Object = this._1839210088fiveLine13;
         if(_loc2_ !== param1)
         {
            this._1839210088fiveLine13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine13",_loc2_,param1));
         }
      }
      
      public function set fiveLine15(param1:Image) : void
      {
         var _loc2_:Object = this._1839210090fiveLine15;
         if(_loc2_ !== param1)
         {
            this._1839210090fiveLine15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine15",_loc2_,param1));
         }
      }
      
      public function set fiveLine14(param1:Image) : void
      {
         var _loc2_:Object = this._1839210089fiveLine14;
         if(_loc2_ !== param1)
         {
            this._1839210089fiveLine14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine14",_loc2_,param1));
         }
      }
      
      public function set fiveLine18(param1:Image) : void
      {
         var _loc2_:Object = this._1839210093fiveLine18;
         if(_loc2_ !== param1)
         {
            this._1839210093fiveLine18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine18",_loc2_,param1));
         }
      }
      
      public function set fiveLine19(param1:Image) : void
      {
         var _loc2_:Object = this._1839210094fiveLine19;
         if(_loc2_ !== param1)
         {
            this._1839210094fiveLine19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine19",_loc2_,param1));
         }
      }
      
      public function set fiveLine16(param1:Image) : void
      {
         var _loc2_:Object = this._1839210091fiveLine16;
         if(_loc2_ !== param1)
         {
            this._1839210091fiveLine16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine16",_loc2_,param1));
         }
      }
      
      public function set fiveLine17(param1:Image) : void
      {
         var _loc2_:Object = this._1839210092fiveLine17;
         if(_loc2_ !== param1)
         {
            this._1839210092fiveLine17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine17",_loc2_,param1));
         }
      }
      
      public function set twoLine11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._265466240twoLine11;
         if(_loc2_ !== param1)
         {
            this._265466240twoLine11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine11",_loc2_,param1));
         }
      }
      
      public function set eightLine10(param1:Image) : void
      {
         var _loc2_:Object = this._1264262786eightLine10;
         if(_loc2_ !== param1)
         {
            this._1264262786eightLine10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine10",_loc2_,param1));
         }
      }
      
      public function set twoLine10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._265466241twoLine10;
         if(_loc2_ !== param1)
         {
            this._265466241twoLine10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine10",_loc2_,param1));
         }
      }
      
      public function set fourlight1(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1705150081fourlight1;
         if(_loc2_ !== param1)
         {
            this._1705150081fourlight1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight1",_loc2_,param1));
         }
      }
      
      public function set eightLine13(param1:Image) : void
      {
         var _loc2_:Object = this._1264262789eightLine13;
         if(_loc2_ !== param1)
         {
            this._1264262789eightLine13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine13",_loc2_,param1));
         }
      }
      
      public function set fourlight2(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1705150082fourlight2;
         if(_loc2_ !== param1)
         {
            this._1705150082fourlight2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight2",_loc2_,param1));
         }
      }
      
      public function set eightLine14(param1:Image) : void
      {
         var _loc2_:Object = this._1264262790eightLine14;
         if(_loc2_ !== param1)
         {
            this._1264262790eightLine14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine14",_loc2_,param1));
         }
      }
      
      public function set eightLine11(param1:Image) : void
      {
         var _loc2_:Object = this._1264262787eightLine11;
         if(_loc2_ !== param1)
         {
            this._1264262787eightLine11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine11",_loc2_,param1));
         }
      }
      
      public function set eightLine15(param1:Image) : void
      {
         var _loc2_:Object = this._1264262791eightLine15;
         if(_loc2_ !== param1)
         {
            this._1264262791eightLine15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine15",_loc2_,param1));
         }
      }
      
      private function IfLightAll(param1:int) : void
      {
         bigPicOperation(true,param1);
      }
      
      public function set eightLine16(param1:Image) : void
      {
         var _loc2_:Object = this._1264262792eightLine16;
         if(_loc2_ !== param1)
         {
            this._1264262792eightLine16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine16",_loc2_,param1));
         }
      }
      
      public function set fiveLine21(param1:Image) : void
      {
         var _loc2_:Object = this._1839210117fiveLine21;
         if(_loc2_ !== param1)
         {
            this._1839210117fiveLine21 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine21",_loc2_,param1));
         }
      }
      
      public function set eightLine17(param1:Image) : void
      {
         var _loc2_:Object = this._1264262793eightLine17;
         if(_loc2_ !== param1)
         {
            this._1264262793eightLine17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine17",_loc2_,param1));
         }
      }
      
      public function set fiveLine22(param1:Image) : void
      {
         var _loc2_:Object = this._1839210118fiveLine22;
         if(_loc2_ !== param1)
         {
            this._1839210118fiveLine22 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine22",_loc2_,param1));
         }
      }
      
      public function set eightLine18(param1:Image) : void
      {
         var _loc2_:Object = this._1264262794eightLine18;
         if(_loc2_ !== param1)
         {
            this._1264262794eightLine18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine18",_loc2_,param1));
         }
      }
      
      public function set fiveLine23(param1:Image) : void
      {
         var _loc2_:Object = this._1839210119fiveLine23;
         if(_loc2_ !== param1)
         {
            this._1839210119fiveLine23 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine23",_loc2_,param1));
         }
      }
      
      public function set fiveLine24(param1:Image) : void
      {
         var _loc2_:Object = this._1839210120fiveLine24;
         if(_loc2_ !== param1)
         {
            this._1839210120fiveLine24 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine24",_loc2_,param1));
         }
      }
      
      public function set fiveLine28(param1:Image) : void
      {
         var _loc2_:Object = this._1839210124fiveLine28;
         if(_loc2_ !== param1)
         {
            this._1839210124fiveLine28 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine28",_loc2_,param1));
         }
      }
      
      public function set fiveLine29(param1:Image) : void
      {
         var _loc2_:Object = this._1839210125fiveLine29;
         if(_loc2_ !== param1)
         {
            this._1839210125fiveLine29 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine29",_loc2_,param1));
         }
      }
      
      public function set twoLine13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._265466238twoLine13;
         if(_loc2_ !== param1)
         {
            this._265466238twoLine13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine13",_loc2_,param1));
         }
      }
      
      public function set fourlight8(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1705150088fourlight8;
         if(_loc2_ !== param1)
         {
            this._1705150088fourlight8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight8",_loc2_,param1));
         }
      }
      
      public function set eightLine12(param1:Image) : void
      {
         var _loc2_:Object = this._1264262788eightLine12;
         if(_loc2_ !== param1)
         {
            this._1264262788eightLine12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine12",_loc2_,param1));
         }
      }
      
      public function set fourlight5(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1705150085fourlight5;
         if(_loc2_ !== param1)
         {
            this._1705150085fourlight5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight5",_loc2_,param1));
         }
      }
      
      public function set fiveLine26(param1:Image) : void
      {
         var _loc2_:Object = this._1839210122fiveLine26;
         if(_loc2_ !== param1)
         {
            this._1839210122fiveLine26 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine26",_loc2_,param1));
         }
      }
      
      public function set fourlight6(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1705150086fourlight6;
         if(_loc2_ !== param1)
         {
            this._1705150086fourlight6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight6",_loc2_,param1));
         }
      }
      
      public function set fourlight7(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1705150087fourlight7;
         if(_loc2_ !== param1)
         {
            this._1705150087fourlight7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight7",_loc2_,param1));
         }
      }
      
      public function set fourlight3(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1705150083fourlight3;
         if(_loc2_ !== param1)
         {
            this._1705150083fourlight3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolightArea1() : Image
      {
         return this._671493402twolightArea1;
      }
      
      public function set fiveLine25(param1:Image) : void
      {
         var _loc2_:Object = this._1839210121fiveLine25;
         if(_loc2_ !== param1)
         {
            this._1839210121fiveLine25 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine25",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolightArea3() : Image
      {
         return this._671493404twolightArea3;
      }
      
      public function set sixlight13(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1220980374sixlight13;
         if(_loc2_ !== param1)
         {
            this._1220980374sixlight13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight13",_loc2_,param1));
         }
      }
      
      public function set sixlight10(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1220980371sixlight10;
         if(_loc2_ !== param1)
         {
            this._1220980371sixlight10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight10",_loc2_,param1));
         }
      }
      
      public function set eightLine19(param1:Image) : void
      {
         var _loc2_:Object = this._1264262795eightLine19;
         if(_loc2_ !== param1)
         {
            this._1264262795eightLine19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine19",_loc2_,param1));
         }
      }
      
      public function set sixlight11(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1220980372sixlight11;
         if(_loc2_ !== param1)
         {
            this._1220980372sixlight11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight11",_loc2_,param1));
         }
      }
      
      public function set sixlight15(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1220980376sixlight15;
         if(_loc2_ !== param1)
         {
            this._1220980376sixlight15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight15",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolightArea2() : Image
      {
         return this._671493403twolightArea2;
      }
      
      public function set fiveLine20(param1:Image) : void
      {
         var _loc2_:Object = this._1839210116fiveLine20;
         if(_loc2_ !== param1)
         {
            this._1839210116fiveLine20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine20",_loc2_,param1));
         }
      }
      
      public function set sixlight18(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1220980379sixlight18;
         if(_loc2_ !== param1)
         {
            this._1220980379sixlight18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight18",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolightArea6() : Image
      {
         return this._671493407twolightArea6;
      }
      
      public function set sixlight12(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1220980373sixlight12;
         if(_loc2_ !== param1)
         {
            this._1220980373sixlight12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight12",_loc2_,param1));
         }
      }
      
      public function set sixlight17(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1220980378sixlight17;
         if(_loc2_ !== param1)
         {
            this._1220980378sixlight17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight17",_loc2_,param1));
         }
      }
      
      public function set sixlight14(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1220980375sixlight14;
         if(_loc2_ !== param1)
         {
            this._1220980375sixlight14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight14",_loc2_,param1));
         }
      }
      
      public function set fourlight9(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1705150089fourlight9;
         if(_loc2_ !== param1)
         {
            this._1705150089fourlight9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight9",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolightArea5() : Image
      {
         return this._671493406twolightArea5;
      }
      
      public function set eightLine20(param1:Image) : void
      {
         var _loc2_:Object = this._1264262817eightLine20;
         if(_loc2_ !== param1)
         {
            this._1264262817eightLine20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine20",_loc2_,param1));
         }
      }
      
      public function set fiveLine27(param1:Image) : void
      {
         var _loc2_:Object = this._1839210123fiveLine27;
         if(_loc2_ !== param1)
         {
            this._1839210123fiveLine27 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine27",_loc2_,param1));
         }
      }
      
      public function set eightLine21(param1:Image) : void
      {
         var _loc2_:Object = this._1264262818eightLine21;
         if(_loc2_ !== param1)
         {
            this._1264262818eightLine21 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine21",_loc2_,param1));
         }
      }
      
      public function set eightLine22(param1:Image) : void
      {
         var _loc2_:Object = this._1264262819eightLine22;
         if(_loc2_ !== param1)
         {
            this._1264262819eightLine22 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine22",_loc2_,param1));
         }
      }
      
      public function set sixlight19(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1220980380sixlight19;
         if(_loc2_ !== param1)
         {
            this._1220980380sixlight19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight19",_loc2_,param1));
         }
      }
      
      public function set eightLine23(param1:Image) : void
      {
         var _loc2_:Object = this._1264262820eightLine23;
         if(_loc2_ !== param1)
         {
            this._1264262820eightLine23 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine23",_loc2_,param1));
         }
      }
      
      public function set eightLine24(param1:Image) : void
      {
         var _loc2_:Object = this._1264262821eightLine24;
         if(_loc2_ !== param1)
         {
            this._1264262821eightLine24 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine24",_loc2_,param1));
         }
      }
      
      public function set fiveLine30(param1:Image) : void
      {
         var _loc2_:Object = this._1839210147fiveLine30;
         if(_loc2_ !== param1)
         {
            this._1839210147fiveLine30 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine30",_loc2_,param1));
         }
      }
      
      public function set eightLine26(param1:Image) : void
      {
         var _loc2_:Object = this._1264262823eightLine26;
         if(_loc2_ !== param1)
         {
            this._1264262823eightLine26 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine26",_loc2_,param1));
         }
      }
      
      public function set fiveLine31(param1:Image) : void
      {
         var _loc2_:Object = this._1839210148fiveLine31;
         if(_loc2_ !== param1)
         {
            this._1839210148fiveLine31 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine31",_loc2_,param1));
         }
      }
      
      public function set eightLine27(param1:Image) : void
      {
         var _loc2_:Object = this._1264262824eightLine27;
         if(_loc2_ !== param1)
         {
            this._1264262824eightLine27 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine27",_loc2_,param1));
         }
      }
      
      public function set fiveLine32(param1:Image) : void
      {
         var _loc2_:Object = this._1839210149fiveLine32;
         if(_loc2_ !== param1)
         {
            this._1839210149fiveLine32 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine32",_loc2_,param1));
         }
      }
      
      public function set eightLine28(param1:Image) : void
      {
         var _loc2_:Object = this._1264262825eightLine28;
         if(_loc2_ !== param1)
         {
            this._1264262825eightLine28 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine28",_loc2_,param1));
         }
      }
      
      public function set fiveLine34(param1:Image) : void
      {
         var _loc2_:Object = this._1839210151fiveLine34;
         if(_loc2_ !== param1)
         {
            this._1839210151fiveLine34 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine34",_loc2_,param1));
         }
      }
      
      public function set fiveLine38(param1:Image) : void
      {
         var _loc2_:Object = this._1839210155fiveLine38;
         if(_loc2_ !== param1)
         {
            this._1839210155fiveLine38 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine38",_loc2_,param1));
         }
      }
      
      public function set fiveLine39(param1:Image) : void
      {
         var _loc2_:Object = this._1839210156fiveLine39;
         if(_loc2_ !== param1)
         {
            this._1839210156fiveLine39 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine39",_loc2_,param1));
         }
      }
      
      public function set fiveLine36(param1:Image) : void
      {
         var _loc2_:Object = this._1839210153fiveLine36;
         if(_loc2_ !== param1)
         {
            this._1839210153fiveLine36 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine36",_loc2_,param1));
         }
      }
      
      public function set eightLine29(param1:Image) : void
      {
         var _loc2_:Object = this._1264262826eightLine29;
         if(_loc2_ !== param1)
         {
            this._1264262826eightLine29 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine29",_loc2_,param1));
         }
      }
      
      public function set fourlight4(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1705150084fourlight4;
         if(_loc2_ !== param1)
         {
            this._1705150084fourlight4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlight4",_loc2_,param1));
         }
      }
      
      public function set fiveLine35(param1:Image) : void
      {
         var _loc2_:Object = this._1839210152fiveLine35;
         if(_loc2_ !== param1)
         {
            this._1839210152fiveLine35 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine35",_loc2_,param1));
         }
      }
      
      public function set sevenLine1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1129111888sevenLine1;
         if(_loc2_ !== param1)
         {
            this._1129111888sevenLine1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine1",_loc2_,param1));
         }
      }
      
      public function set sevenLine2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1129111887sevenLine2;
         if(_loc2_ !== param1)
         {
            this._1129111887sevenLine2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine2",_loc2_,param1));
         }
      }
      
      public function set fiveLine37(param1:Image) : void
      {
         var _loc2_:Object = this._1839210154fiveLine37;
         if(_loc2_ !== param1)
         {
            this._1839210154fiveLine37 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine37",_loc2_,param1));
         }
      }
      
      public function set twoLine12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._265466239twoLine12;
         if(_loc2_ !== param1)
         {
            this._265466239twoLine12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twoLine12",_loc2_,param1));
         }
      }
      
      public function set sevenLine4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1129111885sevenLine4;
         if(_loc2_ !== param1)
         {
            this._1129111885sevenLine4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine4",_loc2_,param1));
         }
      }
      
      public function set sevenLine5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1129111884sevenLine5;
         if(_loc2_ !== param1)
         {
            this._1129111884sevenLine5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine5",_loc2_,param1));
         }
      }
      
      public function set sevenLine6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1129111883sevenLine6;
         if(_loc2_ !== param1)
         {
            this._1129111883sevenLine6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine6",_loc2_,param1));
         }
      }
      
      public function set sevenLine7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1129111882sevenLine7;
         if(_loc2_ !== param1)
         {
            this._1129111882sevenLine7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine7",_loc2_,param1));
         }
      }
      
      public function set sevenLine9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1129111880sevenLine9;
         if(_loc2_ !== param1)
         {
            this._1129111880sevenLine9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine9",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twolightArea4() : Image
      {
         return this._671493405twolightArea4;
      }
      
      public function set sixlight16(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1220980377sixlight16;
         if(_loc2_ !== param1)
         {
            this._1220980377sixlight16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixlight16",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get AllButton10() : Button
      {
         return this._733707634AllButton10;
      }
      
      public function set sevenLine3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1129111886sevenLine3;
         if(_loc2_ !== param1)
         {
            this._1129111886sevenLine3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine3",_loc2_,param1));
         }
      }
      
      public function set sevenLine8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1129111881sevenLine8;
         if(_loc2_ !== param1)
         {
            this._1129111881sevenLine8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine8",_loc2_,param1));
         }
      }
      
      public function set eightLine30(param1:Image) : void
      {
         var _loc2_:Object = this._1264262848eightLine30;
         if(_loc2_ !== param1)
         {
            this._1264262848eightLine30 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine30",_loc2_,param1));
         }
      }
      
      public function set eightLine31(param1:Image) : void
      {
         var _loc2_:Object = this._1264262849eightLine31;
         if(_loc2_ !== param1)
         {
            this._1264262849eightLine31 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine31",_loc2_,param1));
         }
      }
      
      public function set fiveLine40(param1:Image) : void
      {
         var _loc2_:Object = this._1839210178fiveLine40;
         if(_loc2_ !== param1)
         {
            this._1839210178fiveLine40 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine40",_loc2_,param1));
         }
      }
      
      public function set eightLine25(param1:Image) : void
      {
         var _loc2_:Object = this._1264262822eightLine25;
         if(_loc2_ !== param1)
         {
            this._1264262822eightLine25 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine25",_loc2_,param1));
         }
      }
      
      public function set smallFigure0(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._102601019smallFigure0;
         if(_loc2_ !== param1)
         {
            this._102601019smallFigure0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"smallFigure0",_loc2_,param1));
         }
      }
      
      public function set smallFigure1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._102601018smallFigure1;
         if(_loc2_ !== param1)
         {
            this._102601018smallFigure1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"smallFigure1",_loc2_,param1));
         }
      }
      
      public function set smallFigure2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._102601017smallFigure2;
         if(_loc2_ !== param1)
         {
            this._102601017smallFigure2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"smallFigure2",_loc2_,param1));
         }
      }
      
      public function set smallFigure3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._102601016smallFigure3;
         if(_loc2_ !== param1)
         {
            this._102601016smallFigure3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"smallFigure3",_loc2_,param1));
         }
      }
      
      public function set fiveLine33(param1:Image) : void
      {
         var _loc2_:Object = this._1839210150fiveLine33;
         if(_loc2_ !== param1)
         {
            this._1839210150fiveLine33 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine33",_loc2_,param1));
         }
      }
      
      public function __bangBtn2_click(param1:MouseEvent) : void
      {
         changeBigFigure(2);
      }
      
      public function set smallFigure4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._102601015smallFigure4;
         if(_loc2_ !== param1)
         {
            this._102601015smallFigure4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"smallFigure4",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea1() : Image
      {
         return this._1606102427sevenlightArea1;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea5() : Image
      {
         return this._1606102431sevenlightArea5;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea8() : Image
      {
         return this._1606102434sevenlightArea8;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea2() : Image
      {
         return this._1606102428sevenlightArea2;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea3() : Image
      {
         return this._1606102429sevenlightArea3;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea4() : Image
      {
         return this._1606102430sevenlightArea4;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea6() : Image
      {
         return this._1606102432sevenlightArea6;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea7() : Image
      {
         return this._1606102433sevenlightArea7;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenlightArea9() : Image
      {
         return this._1606102435sevenlightArea9;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff11() : Label
      {
         return this._1378120269buff11;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff13() : Label
      {
         return this._1378120267buff13;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff14() : Label
      {
         return this._1378120266buff14;
      }
      
      [Bindable(event="propertyChange")]
      public function get heiyaoshiNum() : Label
      {
         return this._992677325heiyaoshiNum;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine11() : Image
      {
         return this._789220826fourLine11;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine12() : Image
      {
         return this._789220827fourLine12;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine13() : Image
      {
         return this._789220828fourLine13;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine14() : Image
      {
         return this._789220829fourLine14;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine15() : Image
      {
         return this._789220830fourLine15;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine17() : Image
      {
         return this._789220832fourLine17;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine18() : Image
      {
         return this._789220833fourLine18;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine19() : Image
      {
         return this._789220834fourLine19;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine16() : Image
      {
         return this._789220831fourLine16;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff31() : Label
      {
         return this._1378120207buff31;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff34() : Label
      {
         return this._1378120204buff34;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine10() : Image
      {
         return this._789220825fourLine10;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine24() : Image
      {
         return this._789220860fourLine24;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine26() : Image
      {
         return this._789220862fourLine26;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine20() : Image
      {
         return this._789220856fourLine20;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine23() : Image
      {
         return this._789220859fourLine23;
      }
      
      public function set sixLine4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._767254270sixLine4;
         if(_loc2_ !== param1)
         {
            this._767254270sixLine4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine4",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine25() : Image
      {
         return this._789220861fourLine25;
      }
      
      public function set sixLine1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._767254267sixLine1;
         if(_loc2_ !== param1)
         {
            this._767254267sixLine1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine27() : Image
      {
         return this._789220863fourLine27;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine28() : Image
      {
         return this._789220864fourLine28;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine22() : Image
      {
         return this._789220858fourLine22;
      }
      
      public function set sixLine8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._767254274sixLine8;
         if(_loc2_ !== param1)
         {
            this._767254274sixLine8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine8",_loc2_,param1));
         }
      }
      
      public function set sixLine5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._767254271sixLine5;
         if(_loc2_ !== param1)
         {
            this._767254271sixLine5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine5",_loc2_,param1));
         }
      }
      
      public function set sixLine6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._767254272sixLine6;
         if(_loc2_ !== param1)
         {
            this._767254272sixLine6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine6",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine29() : Image
      {
         return this._789220865fourLine29;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourLine21() : Image
      {
         return this._789220857fourLine21;
      }
      
      public function set fivelight3(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1539827953fivelight3;
         if(_loc2_ !== param1)
         {
            this._1539827953fivelight3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight3",_loc2_,param1));
         }
      }
      
      public function set fivelight1(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1539827955fivelight1;
         if(_loc2_ !== param1)
         {
            this._1539827955fivelight1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight1",_loc2_,param1));
         }
      }
      
      public function set fivelight5(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1539827951fivelight5;
         if(_loc2_ !== param1)
         {
            this._1539827951fivelight5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight5",_loc2_,param1));
         }
      }
      
      public function set fivelight2(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1539827954fivelight2;
         if(_loc2_ !== param1)
         {
            this._1539827954fivelight2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight2",_loc2_,param1));
         }
      }
      
      public function set sixLine2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._767254268sixLine2;
         if(_loc2_ !== param1)
         {
            this._767254268sixLine2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine2",_loc2_,param1));
         }
      }
      
      public function set fivelight8(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1539827948fivelight8;
         if(_loc2_ !== param1)
         {
            this._1539827948fivelight8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight8",_loc2_,param1));
         }
      }
      
      public function set fivelight9(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1539827947fivelight9;
         if(_loc2_ !== param1)
         {
            this._1539827947fivelight9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight9",_loc2_,param1));
         }
      }
      
      public function set fivelight6(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1539827950fivelight6;
         if(_loc2_ !== param1)
         {
            this._1539827950fivelight6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight6",_loc2_,param1));
         }
      }
      
      public function set fivelight7(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1539827949fivelight7;
         if(_loc2_ !== param1)
         {
            this._1539827949fivelight7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight7",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get buff59() : Label
      {
         return this._1378120137buff59;
      }
      
      public function set fivelight4(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._1539827952fivelight4;
         if(_loc2_ !== param1)
         {
            this._1539827952fivelight4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fivelight4",_loc2_,param1));
         }
      }
      
      public function set sixLine3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._767254269sixLine3;
         if(_loc2_ !== param1)
         {
            this._767254269sixLine3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight10() : HeiYaoShiPoint
      {
         return this._1133523386eightlight10;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight11() : HeiYaoShiPoint
      {
         return this._1133523385eightlight11;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight12() : HeiYaoShiPoint
      {
         return this._1133523384eightlight12;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight13() : HeiYaoShiPoint
      {
         return this._1133523383eightlight13;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight14() : HeiYaoShiPoint
      {
         return this._1133523382eightlight14;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight16() : HeiYaoShiPoint
      {
         return this._1133523380eightlight16;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff60() : Label
      {
         return this._1378120115buff60;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff61() : Label
      {
         return this._1378120114buff61;
      }
      
      [Bindable(event="propertyChange")]
      public function get buff62() : Label
      {
         return this._1378120113buff62;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight15() : HeiYaoShiPoint
      {
         return this._1133523381eightlight15;
      }
      
      public function set twolight1(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._650463015twolight1;
         if(_loc2_ !== param1)
         {
            this._650463015twolight1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolight1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get buff63() : Label
      {
         return this._1378120112buff63;
      }
      
      public function set eightlight3(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._2114775252eightlight3;
         if(_loc2_ !== param1)
         {
            this._2114775252eightlight3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight3",_loc2_,param1));
         }
      }
      
      public function set twolight3(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._650463017twolight3;
         if(_loc2_ !== param1)
         {
            this._650463017twolight3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolight3",_loc2_,param1));
         }
      }
      
      public function set eightlight4(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._2114775251eightlight4;
         if(_loc2_ !== param1)
         {
            this._2114775251eightlight4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight4",_loc2_,param1));
         }
      }
      
      public function set eightlight1(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._2114775254eightlight1;
         if(_loc2_ !== param1)
         {
            this._2114775254eightlight1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight1",_loc2_,param1));
         }
      }
      
      public function set eightlight2(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._2114775253eightlight2;
         if(_loc2_ !== param1)
         {
            this._2114775253eightlight2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight2",_loc2_,param1));
         }
      }
      
      public function set eightlight6(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._2114775249eightlight6;
         if(_loc2_ !== param1)
         {
            this._2114775249eightlight6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight6",_loc2_,param1));
         }
      }
      
      public function set fiveLine2(param1:Image) : void
      {
         var _loc2_:Object = this._1049049300fiveLine2;
         if(_loc2_ !== param1)
         {
            this._1049049300fiveLine2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine2",_loc2_,param1));
         }
      }
      
      public function set eightlight5(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._2114775250eightlight5;
         if(_loc2_ !== param1)
         {
            this._2114775250eightlight5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight5",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine10() : Image
      {
         return this._1839210085fiveLine10;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine11() : Image
      {
         return this._1839210086fiveLine11;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine12() : Image
      {
         return this._1839210087fiveLine12;
      }
      
      public function set eightlight8(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._2114775247eightlight8;
         if(_loc2_ !== param1)
         {
            this._2114775247eightlight8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight8",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine17() : Image
      {
         return this._1839210092fiveLine17;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine18() : Image
      {
         return this._1839210093fiveLine18;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine13() : Image
      {
         return this._1839210088fiveLine13;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine14() : Image
      {
         return this._1839210089fiveLine14;
      }
      
      public function set fiveLine4(param1:Image) : void
      {
         var _loc2_:Object = this._1049049298fiveLine4;
         if(_loc2_ !== param1)
         {
            this._1049049298fiveLine4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine4",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine19() : Image
      {
         return this._1839210094fiveLine19;
      }
      
      public function set fiveLine5(param1:Image) : void
      {
         var _loc2_:Object = this._1049049297fiveLine5;
         if(_loc2_ !== param1)
         {
            this._1049049297fiveLine5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine5",_loc2_,param1));
         }
      }
      
      public function set eightlight7(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._2114775248eightlight7;
         if(_loc2_ !== param1)
         {
            this._2114775248eightlight7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight7",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine15() : Image
      {
         return this._1839210090fiveLine15;
      }
      
      public function set eightlight9(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = this._2114775246eightlight9;
         if(_loc2_ !== param1)
         {
            this._2114775246eightlight9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightlight9",_loc2_,param1));
         }
      }
      
      public function set twolight2(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._650463016twolight2;
         if(_loc2_ !== param1)
         {
            this._650463016twolight2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolight2",_loc2_,param1));
         }
      }
      
      public function set fiveLine9(param1:Image) : void
      {
         var _loc2_:Object = this._1049049293fiveLine9;
         if(_loc2_ !== param1)
         {
            this._1049049293fiveLine9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine9",_loc2_,param1));
         }
      }
      
      public function set fourlightArea14(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1994768192fourlightArea14;
         if(_loc2_ !== param1)
         {
            this._1994768192fourlightArea14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea14",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine10() : Image
      {
         return this._1264262786eightLine10;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine11() : Image
      {
         return this._1264262787eightLine11;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine13() : Image
      {
         return this._1264262789eightLine13;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine14() : Image
      {
         return this._1264262790eightLine14;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine15() : Image
      {
         return this._1264262791eightLine15;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine16() : Image
      {
         return this._1264262792eightLine16;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine17() : Image
      {
         return this._1264262793eightLine17;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine18() : Image
      {
         return this._1264262794eightLine18;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine29() : Image
      {
         return this._1839210125fiveLine29;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine23() : Image
      {
         return this._1839210119fiveLine23;
      }
      
      public function set fiveLine1(param1:Image) : void
      {
         var _loc2_:Object = this._1049049301fiveLine1;
         if(_loc2_ !== param1)
         {
            this._1049049301fiveLine1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine25() : Image
      {
         return this._1839210121fiveLine25;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine26() : Image
      {
         return this._1839210122fiveLine26;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine21() : Image
      {
         return this._1839210117fiveLine21;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine22() : Image
      {
         return this._1839210118fiveLine22;
      }
      
      public function set fourlightArea13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1994768191fourlightArea13;
         if(_loc2_ !== param1)
         {
            this._1994768191fourlightArea13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea13",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine24() : Image
      {
         return this._1839210120fiveLine24;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine16() : Image
      {
         return this._1839210091fiveLine16;
      }
      
      public function set fiveLine6(param1:Image) : void
      {
         var _loc2_:Object = this._1049049296fiveLine6;
         if(_loc2_ !== param1)
         {
            this._1049049296fiveLine6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine6",_loc2_,param1));
         }
      }
      
      public function set fiveLine7(param1:Image) : void
      {
         var _loc2_:Object = this._1049049295fiveLine7;
         if(_loc2_ !== param1)
         {
            this._1049049295fiveLine7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine7",_loc2_,param1));
         }
      }
      
      public function set fiveLine8(param1:Image) : void
      {
         var _loc2_:Object = this._1049049294fiveLine8;
         if(_loc2_ !== param1)
         {
            this._1049049294fiveLine8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine8",_loc2_,param1));
         }
      }
      
      public function set fourlightArea12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1994768190fourlightArea12;
         if(_loc2_ !== param1)
         {
            this._1994768190fourlightArea12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea12",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight15() : HeiYaoShiPoint
      {
         return this._1220980376sixlight15;
      }
      
      public function __smallFigurezi2_click(param1:MouseEvent) : void
      {
         changeBigFigure(2);
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine21() : Image
      {
         return this._1264262818eightLine21;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine19() : Image
      {
         return this._1264262795eightLine19;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine23() : Image
      {
         return this._1264262820eightLine23;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine24() : Image
      {
         return this._1264262821eightLine24;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine26() : Image
      {
         return this._1264262823eightLine26;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine20() : Image
      {
         return this._1264262817eightLine20;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine28() : Image
      {
         return this._1264262825eightLine28;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine38() : Image
      {
         return this._1839210155fiveLine38;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine32() : Image
      {
         return this._1839210149fiveLine32;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine25() : Image
      {
         return this._1264262822eightLine25;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine27() : Image
      {
         return this._1264262824eightLine27;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightlight17() : HeiYaoShiPoint
      {
         return this._1133523379eightlight17;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine12() : Image
      {
         return this._1264262788eightLine12;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine22() : Image
      {
         return this._1264262819eightLine22;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine39() : Image
      {
         return this._1839210156fiveLine39;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine33() : Image
      {
         return this._1839210150fiveLine33;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine27() : Image
      {
         return this._1839210123fiveLine27;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine29() : Image
      {
         return this._1264262826eightLine29;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine30() : Image
      {
         return this._1839210147fiveLine30;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine20() : Image
      {
         return this._1839210116fiveLine20;
      }
      
      public function set fourlightArea10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1994768188fourlightArea10;
         if(_loc2_ !== param1)
         {
            this._1994768188fourlightArea10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea10",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine34() : Image
      {
         return this._1839210151fiveLine34;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine30() : Image
      {
         return this._1264262848eightLine30;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine31() : Image
      {
         return this._1264262849eightLine31;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine37() : Image
      {
         return this._1839210154fiveLine37;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine5() : Image
      {
         return this._1129111884sevenLine5;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine6() : Image
      {
         return this._1129111883sevenLine6;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine28() : Image
      {
         return this._1839210124fiveLine28;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine31() : Image
      {
         return this._1839210148fiveLine31;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine9() : Image
      {
         return this._1129111880sevenLine9;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine1() : Image
      {
         return this._1129111888sevenLine1;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine36() : Image
      {
         return this._1839210153fiveLine36;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight10() : HeiYaoShiPoint
      {
         return this._1220980371sixlight10;
      }
      
      public function set fourlightArea11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1994768189fourlightArea11;
         if(_loc2_ !== param1)
         {
            this._1994768189fourlightArea11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea11",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight14() : HeiYaoShiPoint
      {
         return this._1220980375sixlight14;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight16() : HeiYaoShiPoint
      {
         return this._1220980377sixlight16;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine2() : Image
      {
         return this._1129111887sevenLine2;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine35() : Image
      {
         return this._1839210152fiveLine35;
      }
      
      [Bindable(event="propertyChange")]
      public function get smallFigure3() : Image
      {
         return this._102601016smallFigure3;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine7() : Image
      {
         return this._1129111882sevenLine7;
      }
      
      [Bindable(event="propertyChange")]
      public function get fiveLine40() : Image
      {
         return this._1839210178fiveLine40;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight12() : HeiYaoShiPoint
      {
         return this._1220980373sixlight12;
      }
      
      public function set eightLine3(param1:Image) : void
      {
         var _loc2_:Object = this._1149161328eightLine3;
         if(_loc2_ !== param1)
         {
            this._1149161328eightLine3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine3",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight18() : HeiYaoShiPoint
      {
         return this._1220980379sixlight18;
      }
      
      public function set eightLine4(param1:Image) : void
      {
         var _loc2_:Object = this._1149161329eightLine4;
         if(_loc2_ !== param1)
         {
            this._1149161329eightLine4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine4",_loc2_,param1));
         }
      }
      
      public function set eightLine1(param1:Image) : void
      {
         var _loc2_:Object = this._1149161326eightLine1;
         if(_loc2_ !== param1)
         {
            this._1149161326eightLine1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine1",_loc2_,param1));
         }
      }
      
      public function set eightLine2(param1:Image) : void
      {
         var _loc2_:Object = this._1149161327eightLine2;
         if(_loc2_ !== param1)
         {
            this._1149161327eightLine2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine2",_loc2_,param1));
         }
      }
      
      public function set eightLine6(param1:Image) : void
      {
         var _loc2_:Object = this._1149161331eightLine6;
         if(_loc2_ !== param1)
         {
            this._1149161331eightLine6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine6",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get smallFigure0() : Image
      {
         return this._102601019smallFigure0;
      }
      
      [Bindable(event="propertyChange")]
      public function get smallFigure2() : Image
      {
         return this._102601017smallFigure2;
      }
      
      public function set eightLine8(param1:Image) : void
      {
         var _loc2_:Object = this._1149161333eightLine8;
         if(_loc2_ !== param1)
         {
            this._1149161333eightLine8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine8",_loc2_,param1));
         }
      }
      
      public function set eightLine5(param1:Image) : void
      {
         var _loc2_:Object = this._1149161330eightLine5;
         if(_loc2_ !== param1)
         {
            this._1149161330eightLine5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine5",_loc2_,param1));
         }
      }
      
      public function set fourlightArea4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._757084023fourlightArea4;
         if(_loc2_ !== param1)
         {
            this._757084023fourlightArea4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea4",_loc2_,param1));
         }
      }
      
      public function set eightLine7(param1:Image) : void
      {
         var _loc2_:Object = this._1149161332eightLine7;
         if(_loc2_ !== param1)
         {
            this._1149161332eightLine7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine7",_loc2_,param1));
         }
      }
      
      public function set fiveLine3(param1:Image) : void
      {
         var _loc2_:Object = this._1049049299fiveLine3;
         if(_loc2_ !== param1)
         {
            this._1049049299fiveLine3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fiveLine3",_loc2_,param1));
         }
      }
      
      public function set fourlightArea2(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._757084021fourlightArea2;
         if(_loc2_ !== param1)
         {
            this._757084021fourlightArea2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea2",_loc2_,param1));
         }
      }
      
      public function set fourlightArea6(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._757084025fourlightArea6;
         if(_loc2_ !== param1)
         {
            this._757084025fourlightArea6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea6",_loc2_,param1));
         }
      }
      
      public function set eightLine9(param1:Image) : void
      {
         var _loc2_:Object = this._1149161334eightLine9;
         if(_loc2_ !== param1)
         {
            this._1149161334eightLine9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"eightLine9",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine13() : Image
      {
         return this._265466238twoLine13;
      }
      
      public function set fourlightArea1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._757084020fourlightArea1;
         if(_loc2_ !== param1)
         {
            this._757084020fourlightArea1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea1",_loc2_,param1));
         }
      }
      
      public function set fourlightArea9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._757084028fourlightArea9;
         if(_loc2_ !== param1)
         {
            this._757084028fourlightArea9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea9",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine4() : Image
      {
         return this._1129111885sevenLine4;
      }
      
      public function set fourlightArea3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._757084022fourlightArea3;
         if(_loc2_ !== param1)
         {
            this._757084022fourlightArea3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea3",_loc2_,param1));
         }
      }
      
      public function set fourlightArea8(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._757084027fourlightArea8;
         if(_loc2_ !== param1)
         {
            this._757084027fourlightArea8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea8",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine4() : Image
      {
         return this._767254270sixLine4;
      }
      
      public function set fourlightArea5(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._757084024fourlightArea5;
         if(_loc2_ !== param1)
         {
            this._757084024fourlightArea5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea5",_loc2_,param1));
         }
      }
      
      public function set sevenLine10(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730112sevenLine10;
         if(_loc2_ !== param1)
         {
            this._642730112sevenLine10 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine10",_loc2_,param1));
         }
      }
      
      public function set fourlightArea7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._757084026fourlightArea7;
         if(_loc2_ !== param1)
         {
            this._757084026fourlightArea7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"fourlightArea7",_loc2_,param1));
         }
      }
      
      public function set sevenLine12(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730110sevenLine12;
         if(_loc2_ !== param1)
         {
            this._642730110sevenLine12 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine12",_loc2_,param1));
         }
      }
      
      public function set sixLine9(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._767254275sixLine9;
         if(_loc2_ !== param1)
         {
            this._767254275sixLine9 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine9",_loc2_,param1));
         }
      }
      
      public function set sevenLine13(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730109sevenLine13;
         if(_loc2_ !== param1)
         {
            this._642730109sevenLine13 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine13",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine6() : Image
      {
         return this._767254272sixLine6;
      }
      
      public function set sevenLine14(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730108sevenLine14;
         if(_loc2_ !== param1)
         {
            this._642730108sevenLine14 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine14",_loc2_,param1));
         }
      }
      
      public function set sevenLine11(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730111sevenLine11;
         if(_loc2_ !== param1)
         {
            this._642730111sevenLine11 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine11",_loc2_,param1));
         }
      }
      
      public function set sevenLine15(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730107sevenLine15;
         if(_loc2_ !== param1)
         {
            this._642730107sevenLine15 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine15",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine8() : Image
      {
         return this._1129111881sevenLine8;
      }
      
      public function set sevenLine16(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730106sevenLine16;
         if(_loc2_ !== param1)
         {
            this._642730106sevenLine16 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine16",_loc2_,param1));
         }
      }
      
      public function set sevenLine17(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730105sevenLine17;
         if(_loc2_ !== param1)
         {
            this._642730105sevenLine17 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine17",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight19() : HeiYaoShiPoint
      {
         return this._1220980380sixlight19;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine8() : Image
      {
         return this._767254274sixLine8;
      }
      
      public function set sevenLine19(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730103sevenLine19;
         if(_loc2_ !== param1)
         {
            this._642730103sevenLine19 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine19",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine1() : Image
      {
         return this._767254267sixLine1;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine2() : Image
      {
         return this._767254268sixLine2;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight13() : HeiYaoShiPoint
      {
         return this._1220980374sixlight13;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine9() : Image
      {
         return this._767254275sixLine9;
      }
      
      [Bindable(event="propertyChange")]
      public function get smallFigure4() : Image
      {
         return this._102601015smallFigure4;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight17() : HeiYaoShiPoint
      {
         return this._1220980378sixlight17;
      }
      
      public function set sevenLine18(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730104sevenLine18;
         if(_loc2_ !== param1)
         {
            this._642730104sevenLine18 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine18",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine5() : Image
      {
         return this._767254271sixLine5;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine7() : Image
      {
         return this._767254273sixLine7;
      }
      
      [Bindable(event="propertyChange")]
      public function get sevenLine3() : Image
      {
         return this._1129111886sevenLine3;
      }
      
      public function set twolight4(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._650463018twolight4;
         if(_loc2_ !== param1)
         {
            this._650463018twolight4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolight4",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get smallFigure1() : Image
      {
         return this._102601018smallFigure1;
      }
      
      [Bindable(event="propertyChange")]
      public function get sixLine3() : Image
      {
         return this._767254269sixLine3;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea10() : Image
      {
         return this._1994768188fourlightArea10;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea11() : Image
      {
         return this._1994768189fourlightArea11;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea12() : Image
      {
         return this._1994768190fourlightArea12;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea13() : Image
      {
         return this._1994768191fourlightArea13;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea14() : Image
      {
         return this._1994768192fourlightArea14;
      }
      
      public function set sevenLine23(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730078sevenLine23;
         if(_loc2_ !== param1)
         {
            this._642730078sevenLine23 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine23",_loc2_,param1));
         }
      }
      
      public function set sevenLine20(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730081sevenLine20;
         if(_loc2_ !== param1)
         {
            this._642730081sevenLine20 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine20",_loc2_,param1));
         }
      }
      
      public function set sevenLine21(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730080sevenLine21;
         if(_loc2_ !== param1)
         {
            this._642730080sevenLine21 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine21",_loc2_,param1));
         }
      }
      
      public function set sevenLine26(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730075sevenLine26;
         if(_loc2_ !== param1)
         {
            this._642730075sevenLine26 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine26",_loc2_,param1));
         }
      }
      
      public function set sevenLine27(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730074sevenLine27;
         if(_loc2_ !== param1)
         {
            this._642730074sevenLine27 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine27",_loc2_,param1));
         }
      }
      
      public function set sevenLine25(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730076sevenLine25;
         if(_loc2_ !== param1)
         {
            this._642730076sevenLine25 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine25",_loc2_,param1));
         }
      }
      
      public function set sevenLine22(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730079sevenLine22;
         if(_loc2_ !== param1)
         {
            this._642730079sevenLine22 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine22",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine11() : Image
      {
         return this._265466240twoLine11;
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine12() : Image
      {
         return this._265466239twoLine12;
      }
      
      public function set sevenLine24(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730077sevenLine24;
         if(_loc2_ !== param1)
         {
            this._642730077sevenLine24 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine24",_loc2_,param1));
         }
      }
      
      public function set sevenLine29(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730072sevenLine29;
         if(_loc2_ !== param1)
         {
            this._642730072sevenLine29 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine29",_loc2_,param1));
         }
      }
      
      public function set sevenLine28(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730073sevenLine28;
         if(_loc2_ !== param1)
         {
            this._642730073sevenLine28 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine28",_loc2_,param1));
         }
      }
      
      public function set sixLine7(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._767254273sixLine7;
         if(_loc2_ !== param1)
         {
            this._767254273sixLine7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sixLine7",_loc2_,param1));
         }
      }
      
      public function set twolight5(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._650463019twolight5;
         if(_loc2_ !== param1)
         {
            this._650463019twolight5 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolight5",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine1() : Image
      {
         return this._1149161326eightLine1;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine2() : Image
      {
         return this._1149161327eightLine2;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine4() : Image
      {
         return this._1149161329eightLine4;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine5() : Image
      {
         return this._1149161330eightLine5;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine6() : Image
      {
         return this._1149161331eightLine6;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine8() : Image
      {
         return this._1149161333eightLine8;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine9() : Image
      {
         return this._1149161334eightLine9;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine3() : Image
      {
         return this._1149161328eightLine3;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea5() : Image
      {
         return this._757084024fourlightArea5;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea6() : Image
      {
         return this._757084025fourlightArea6;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea7() : Image
      {
         return this._757084026fourlightArea7;
      }
      
      [Bindable(event="propertyChange")]
      public function get eightLine7() : Image
      {
         return this._1149161332eightLine7;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea2() : Image
      {
         return this._757084021fourlightArea2;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea8() : Image
      {
         return this._757084027fourlightArea8;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea1() : Image
      {
         return this._757084020fourlightArea1;
      }
      
      public function set onelight2(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1987692606onelight2;
         if(_loc2_ !== param1)
         {
            this._1987692606onelight2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"onelight2",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea3() : Image
      {
         return this._757084022fourlightArea3;
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea4() : Image
      {
         return this._757084023fourlightArea4;
      }
      
      public function set onelight1(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1987692607onelight1;
         if(_loc2_ !== param1)
         {
            this._1987692607onelight1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"onelight1",_loc2_,param1));
         }
      }
      
      public function set twolight7(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._650463021twolight7;
         if(_loc2_ !== param1)
         {
            this._650463021twolight7 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolight7",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get fourlightArea9() : Image
      {
         return this._757084028fourlightArea9;
      }
      
      public function set twolight8(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._650463022twolight8;
         if(_loc2_ !== param1)
         {
            this._650463022twolight8 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolight8",_loc2_,param1));
         }
      }
      
      public function set onelight3(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1987692605onelight3;
         if(_loc2_ !== param1)
         {
            this._1987692605onelight3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"onelight3",_loc2_,param1));
         }
      }
      
      private function helpInfo() : void
      {
         if(_helpAlert)
         {
            PopUpManager.removePopUp(_helpAlert);
            _helpAlert = null;
         }
         Language.HEIYAOSHI_PANEL[1] = Language.HEIYAOSHI_PANEL[1];
         var _loc1_:String = Language.HEIYAOSHI_PANEL[1].toString();
         _helpAlert = Alert.show(_loc1_,Language.HEIYAOSHI_PANEL[1].toString(),Alert.YES,null,null);
      }
      
      public function set sevenLine33(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730047sevenLine33;
         if(_loc2_ !== param1)
         {
            this._642730047sevenLine33 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine33",_loc2_,param1));
         }
      }
      
      public function set sevenLine34(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730046sevenLine34;
         if(_loc2_ !== param1)
         {
            this._642730046sevenLine34 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine34",_loc2_,param1));
         }
      }
      
      public function set sevenLine30(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730050sevenLine30;
         if(_loc2_ !== param1)
         {
            this._642730050sevenLine30 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine30",_loc2_,param1));
         }
      }
      
      public function set onelight4(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1987692604onelight4;
         if(_loc2_ !== param1)
         {
            this._1987692604onelight4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"onelight4",_loc2_,param1));
         }
      }
      
      public function set sevenLine32(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730048sevenLine32;
         if(_loc2_ !== param1)
         {
            this._642730048sevenLine32 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine32",_loc2_,param1));
         }
      }
      
      public function set sevenLine35(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730045sevenLine35;
         if(_loc2_ !== param1)
         {
            this._642730045sevenLine35 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine35",_loc2_,param1));
         }
      }
      
      public function set sevenLine31(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730049sevenLine31;
         if(_loc2_ !== param1)
         {
            this._642730049sevenLine31 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine31",_loc2_,param1));
         }
      }
      
      public function set twolight6(param1:HeiYaoShiPoint) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._650463020twolight6;
         if(_loc2_ !== param1)
         {
            this._650463020twolight6 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"twolight6",_loc2_,param1));
         }
      }
      
      public function set sevenLine36(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._642730044sevenLine36;
         if(_loc2_ !== param1)
         {
            this._642730044sevenLine36 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"sevenLine36",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get sixlight11() : HeiYaoShiPoint
      {
         return this._1220980372sixlight11;
      }
      
      [Bindable(event="propertyChange")]
      public function get twoLine10() : Image
      {
         return this._265466241twoLine10;
      }
      
      public function gotoLightHeiyaoshiLine(param1:Object, param2:int) : void
      {
         var _loc3_:int = 0;
         var _loc4_:String = null;
         var _loc5_:Array = null;
         var _loc6_:Number = NaN;
         var _loc7_:Number = NaN;
         var _loc8_:Number = NaN;
         var _loc9_:* = undefined;
         if(param1)
         {
            _loc3_ = getStageOfHeiYaoShi(tempFigure,param2);
            _loc4_ = FigureNumArr[tempFigure];
            _loc5_ = LineType[tempFigure + 1];
            if(_loc3_ < 4)
            {
               _loc6_ = 2080130103000;
               _loc7_ = 2080130103002;
               _loc8_ = 2080130103001;
            }
            else
            {
               _loc6_ = 2080130103023;
               _loc7_ = 2080130103025;
               _loc8_ = 2080130103024;
            }
            for(_loc9_ in param1)
            {
               if(_loc5_[_loc9_ - 1] == 0)
               {
                  this[_loc4_ + "Line" + _loc9_].source = ResManager.getResUrl(_loc6_);
               }
               if(_loc5_[_loc9_ - 1] == 1)
               {
                  this[_loc4_ + "Line" + _loc9_].source = ResManager.getResUrl(_loc7_);
               }
               if(_loc5_[_loc9_ - 1] == 2)
               {
                  this[_loc4_ + "Line" + _loc9_].source = ResManager.getResUrl(_loc8_);
               }
            }
         }
      }
      
      public function set oneLine1(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984544759oneLine1;
         if(_loc2_ !== param1)
         {
            this._1984544759oneLine1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"oneLine1",_loc2_,param1));
         }
      }
      
      public function ___HeiYaoShiPanel_Button11_click(param1:MouseEvent) : void
      {
         changeSmallFigure(1);
      }
      
      public function set oneLine3(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984544761oneLine3;
         if(_loc2_ !== param1)
         {
            this._1984544761oneLine3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"oneLine3",_loc2_,param1));
         }
      }
      
      public function set oneLine4(param1:Image) : void
      {
         var _loc2_:Object = null;
         _loc2_ = this._1984544762oneLine4;
         if(_loc2_ !== param1)
         {
            this._1984544762oneLine4 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"oneLine4",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get oneLine1() : Image
      {
         return this._1984544759oneLine1;
      }
      
      [Bindable(event="propertyChange")]
      public function get oneLine3() : Image
      {
         return this._1984544761oneLine3;
      }
      
      [Bindable(event="propertyChange")]
      public function get oneLine5() : Image
      {
         return this._1984544763oneLine5;
      }
      
      [Bindable(event="propertyChange")]
      public function get oneLine2() : Image
      {
         return this._1984544760oneLine2;
      }
   }
}

