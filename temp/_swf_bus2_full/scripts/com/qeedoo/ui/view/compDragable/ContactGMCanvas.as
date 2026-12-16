package com.qeedoo.ui.view.compDragable
{
   import com.qeedoo.game.config.Language;
   import com.qeedoo.game.system.Core;
   import com.qeedoo.ui.view.comp.BasicGlowButton;
   import com.qeedoo.ui.view.comp.BasicTxtButton;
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
   import mx.containers.VBox;
   import mx.containers.ViewStack;
   import mx.controls.Alert;
   import mx.controls.DataGrid;
   import mx.controls.TextArea;
   import mx.controls.TextInput;
   import mx.controls.dataGridClasses.DataGridColumn;
   import mx.core.UIComponentDescriptor;
   import mx.core.mx_internal;
   import mx.events.FlexEvent;
   import mx.events.ListEvent;
   import mx.events.PropertyChangeEvent;
   import mx.styles.*;
   
   use namespace mx_internal;
   
   public class ContactGMCanvas extends Canvas implements IBindingClient
   {
      
      private static var _watcherSetupUtil:IWatcherSetupUtil;
      
      public static var NEW:int = 0;
      
      public static var PROCESSING:int = 1;
      
      public static var EDIT:int = 2;
      
      public static var STATE_PROCESSING:int = 0;
      
      public static var STATE_PROCESSED:int = 1;
      
      public static var SUBMIT_TIME:String = Language.CONTACTGMCANVAS_U[15];
      
      public static var HANDLE_TIME:String = Language.CONTACTGMCANVAS_U[17];
      
      private var _2004280302returnButton0:BasicGlowButton;
      
      private var _298601526titleLabel2:BasicTxtButton;
      
      private var _341748866returnButton:BasicGlowButton;
      
      private var _1793852334titleInput:TextInput;
      
      private var _1220853527questionProcessingCollection:ArrayCollection = new ArrayCollection();
      
      private var _831054186submitButton:BasicGlowButton;
      
      private var _1257428874contactInput:TextInput;
      
      mx_internal var _bindingsByDestination:Object = {};
      
      private var _769574358contentDetail:TextArea;
      
      private var _73794761titleDetail:TextInput;
      
      private var _1454002652editButton:BasicGlowButton;
      
      public var _ContactGMCanvas_DataGrid1:DataGrid;
      
      public var _ContactGMCanvas_DataGrid2:DataGrid;
      
      private var _389150394contentText:TextArea;
      
      private var _1387827504refreshBtn1:BasicGlowButton;
      
      private var _1647062330questionProcessedCollection:ArrayCollection = new ArrayCollection();
      
      private var _core:Core = Core.getInstance();
      
      private var _1554141558tabBtn1:BasicGlowButton;
      
      private var _1554141557tabBtn2:BasicGlowButton;
      
      private var questionId:int = -1;
      
      private var _298601525titleLabel1:BasicTxtButton;
      
      mx_internal var _watchers:Array = [];
      
      private var _1554553085viewstack:ViewStack;
      
      public var _ContactGMCanvas_DataGridColumn1:DataGridColumn;
      
      public var _ContactGMCanvas_DataGridColumn2:DataGridColumn;
      
      public var _ContactGMCanvas_DataGridColumn3:DataGridColumn;
      
      public var _ContactGMCanvas_DataGridColumn4:DataGridColumn;
      
      public var _ContactGMCanvas_BasicTxtButton2:BasicTxtButton;
      
      public var _ContactGMCanvas_BasicTxtButton5:BasicTxtButton;
      
      private var _1554141556tabBtn3:BasicGlowButton;
      
      private var cid:int = -1;
      
      private var _1387827505refreshBtn0:BasicGlowButton;
      
      mx_internal var _bindingsBeginWithWord:Object = {};
      
      private var _174231697contactDetail:TextInput;
      
      private var _1494701993commonQuestionCanvas:Canvas;
      
      private var question:Object = null;
      
      private var _631128101replyDetail:TextArea;
      
      mx_internal var _bindings:Array = [];
      
      private var _245695261stateLabel:BasicTxtButton;
      
      private var _documentDescriptor_:UIComponentDescriptor = new UIComponentDescriptor({
         "type":Canvas,
         "propertiesFactory":function():Object
         {
            return {"childDescriptors":[new UIComponentDescriptor({
               "type":ViewStack,
               "id":"viewstack",
               "stylesFactory":function():void
               {
                  this.left = "96";
                  this.bottom = "10";
                  this.right = "10";
                  this.top = "10";
               },
               "propertiesFactory":function():Object
               {
                  return {
                     "creationPolicy":"all",
                     "selectedIndex":1,
                     "childDescriptors":[new UIComponentDescriptor({
                        "type":Canvas,
                        "id":"commonQuestionCanvas",
                        "propertiesFactory":function():Object
                        {
                           return {
                              "label":"Common Question",
                              "percentWidth":100,
                              "percentHeight":100
                           };
                        }
                     }),new UIComponentDescriptor({
                        "type":Canvas,
                        "propertiesFactory":function():Object
                        {
                           return {
                              "label":"newCanvas",
                              "percentWidth":100,
                              "percentHeight":100,
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":BasicTxtButton,
                                 "id":"titleLabel1",
                                 "stylesFactory":function():void
                                 {
                                    this.left = "10";
                                    this.top = "12";
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicTxtButton,
                                 "id":"_ContactGMCanvas_BasicTxtButton2",
                                 "stylesFactory":function():void
                                 {
                                    this.left = "10";
                                    this.top = "44";
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextInput,
                                 "id":"titleInput",
                                 "stylesFactory":function():void
                                 {
                                    this.top = "10";
                                    this.left = "92";
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextInput,
                                 "id":"contactInput",
                                 "stylesFactory":function():void
                                 {
                                    this.left = "92";
                                    this.top = "42";
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicGlowButton,
                                 "id":"submitButton",
                                 "events":{"click":"__submitButton_click"},
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "10";
                                    this.horizontalCenter = "0";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "width":50,
                                       "styleName":"BtnStdRed"
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextArea,
                                 "id":"contentText",
                                 "stylesFactory":function():void
                                 {
                                    this.left = "10";
                                    this.top = "74";
                                    this.bottom = "42";
                                    this.right = "10";
                                    this.color = 16777215;
                                    this.backgroundAlpha = 0;
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {"styleName":"CSSBorder"};
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicTxtButton,
                                 "id":"stateLabel",
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "10";
                                    this.left = "10";
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicGlowButton,
                                 "id":"editButton",
                                 "events":{"click":"__editButton_click"},
                                 "stylesFactory":function():void
                                 {
                                    this.right = "10";
                                    this.top = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "width":50,
                                       "styleName":"BtnStdRed"
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicGlowButton,
                                 "id":"returnButton",
                                 "events":{"click":"__returnButton_click"},
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "10";
                                    this.right = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "width":50,
                                       "styleName":"BtnStdRed"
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
                              "label":"processedCanvas",
                              "percentWidth":100,
                              "percentHeight":100,
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":DataGrid,
                                 "id":"_ContactGMCanvas_DataGrid1",
                                 "events":{"itemClick":"___ContactGMCanvas_DataGrid1_itemClick"},
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "42";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "percentWidth":100,
                                       "columns":[_ContactGMCanvas_DataGridColumn1_i(),_ContactGMCanvas_DataGridColumn2_i()]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicGlowButton,
                                 "id":"refreshBtn0",
                                 "events":{"click":"__refreshBtn0_click"},
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "10";
                                    this.right = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "width":50,
                                       "styleName":"BtnStdRed"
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
                              "label":"processingCanvas",
                              "percentWidth":100,
                              "percentHeight":100,
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":DataGrid,
                                 "id":"_ContactGMCanvas_DataGrid2",
                                 "events":{"itemClick":"___ContactGMCanvas_DataGrid2_itemClick"},
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "42";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "percentWidth":100,
                                       "columns":[_ContactGMCanvas_DataGridColumn3_i(),_ContactGMCanvas_DataGridColumn4_i()]
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicGlowButton,
                                 "id":"refreshBtn1",
                                 "events":{"click":"__refreshBtn1_click"},
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "10";
                                    this.right = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "width":50,
                                       "styleName":"BtnStdRed"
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
                              "label":"detailCanvas",
                              "percentWidth":100,
                              "percentHeight":100,
                              "childDescriptors":[new UIComponentDescriptor({
                                 "type":BasicTxtButton,
                                 "id":"titleLabel2",
                                 "stylesFactory":function():void
                                 {
                                    this.left = "10";
                                    this.top = "12";
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicTxtButton,
                                 "id":"_ContactGMCanvas_BasicTxtButton5",
                                 "stylesFactory":function():void
                                 {
                                    this.left = "10";
                                    this.top = "44";
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextInput,
                                 "id":"titleDetail",
                                 "stylesFactory":function():void
                                 {
                                    this.top = "10";
                                    this.left = "92";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {"editable":false};
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextInput,
                                 "id":"contactDetail",
                                 "stylesFactory":function():void
                                 {
                                    this.left = "92";
                                    this.top = "42";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {"editable":false};
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextArea,
                                 "id":"contentDetail",
                                 "stylesFactory":function():void
                                 {
                                    this.left = "10";
                                    this.top = "74";
                                    this.right = "10";
                                    this.bottom = "163";
                                    this.color = 16777215;
                                    this.backgroundAlpha = 0;
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "styleName":"CSSBorder",
                                       "editable":false
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":TextArea,
                                 "id":"replyDetail",
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "42";
                                    this.right = "10";
                                    this.left = "10";
                                    this.color = 16777215;
                                    this.backgroundAlpha = 0;
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "height":113,
                                       "styleName":"CSSBorder",
                                       "editable":false
                                    };
                                 }
                              }),new UIComponentDescriptor({
                                 "type":BasicGlowButton,
                                 "id":"returnButton0",
                                 "events":{"click":"__returnButton0_click"},
                                 "stylesFactory":function():void
                                 {
                                    this.bottom = "10";
                                    this.right = "10";
                                 },
                                 "propertiesFactory":function():Object
                                 {
                                    return {
                                       "width":50,
                                       "styleName":"BtnStdRed"
                                    };
                                 }
                              })]
                           };
                        }
                     })]
                  };
               }
            }),new UIComponentDescriptor({
               "type":VBox,
               "stylesFactory":function():void
               {
                  this.left = "10";
                  this.top = "20";
               },
               "propertiesFactory":function():Object
               {
                  return {
                     "width":78,
                     "childDescriptors":[new UIComponentDescriptor({
                        "type":BasicGlowButton,
                        "id":"tabBtn1",
                        "events":{"click":"__tabBtn1_click"},
                        "propertiesFactory":function():Object
                        {
                           return {
                              "width":77,
                              "styleName":"BtnStdRed",
                              "selected":true
                           };
                        }
                     }),new UIComponentDescriptor({
                        "type":BasicGlowButton,
                        "id":"tabBtn2",
                        "events":{"click":"__tabBtn2_click"},
                        "propertiesFactory":function():Object
                        {
                           return {
                              "width":77,
                              "styleName":"BtnStdRed"
                           };
                        }
                     }),new UIComponentDescriptor({
                        "type":BasicGlowButton,
                        "id":"tabBtn3",
                        "events":{"click":"__tabBtn3_click"},
                        "propertiesFactory":function():Object
                        {
                           return {
                              "width":77,
                              "styleName":"BtnStdRed"
                           };
                        }
                     })]
                  };
               }
            })]};
         }
      });
      
      public function ContactGMCanvas()
      {
         super();
         mx_internal::_document = this;
         if(!this.styleDeclaration)
         {
            this.styleDeclaration = new CSSStyleDeclaration();
         }
         this.styleDeclaration.defaultFactory = function():void
         {
            this.fontSize = 12;
         };
         this.percentWidth = 100;
         this.percentHeight = 100;
         this.addEventListener("creationComplete",___ContactGMCanvas_Canvas1_creationComplete);
      }
      
      public static function set watcherSetupUtil(param1:IWatcherSetupUtil) : void
      {
         ContactGMCanvas._watcherSetupUtil = param1;
      }
      
      public function set submitButton(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._831054186submitButton;
         if(_loc2_ !== param1)
         {
            this._831054186submitButton = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"submitButton",_loc2_,param1));
         }
      }
      
      private function onProcessingItemClick(param1:Event) : void
      {
         var _loc2_:DataGrid = DataGrid(param1.currentTarget);
         var _loc3_:Object = _loc2_.selectedItem;
         question = _loc3_;
         titleInput.text = _loc3_.title;
         contactInput.text = _loc3_.contact;
         contentText.htmlText = _loc3_.content + "<br/>" + SUBMIT_TIME + _loc3_.submitTime;
         setState(PROCESSING);
         viewstack.selectedIndex = 1;
      }
      
      public function set viewstack(param1:ViewStack) : void
      {
         var _loc2_:Object = this._1554553085viewstack;
         if(_loc2_ !== param1)
         {
            this._1554553085viewstack = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"viewstack",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get viewstack() : ViewStack
      {
         return this._1554553085viewstack;
      }
      
      public function updateQuestionList(param1:int, param2:Object) : void
      {
         var _loc4_:Object = null;
         if(!param2)
         {
            return;
         }
         var _loc3_:ArrayCollection = new ArrayCollection();
         for each(_loc4_ in param2)
         {
            _loc3_.addItem(_loc4_);
         }
         switch(param1)
         {
            case STATE_PROCESSED:
               questionProcessedCollection = _loc3_;
               break;
            case STATE_PROCESSING:
               questionProcessingCollection = _loc3_;
         }
      }
      
      private function checkQuestion() : Boolean
      {
         if(titleInput.text == "" || contentText.text == "")
         {
            return false;
         }
         return true;
      }
      
      public function set returnButton(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._341748866returnButton;
         if(_loc2_ !== param1)
         {
            this._341748866returnButton = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"returnButton",_loc2_,param1));
         }
      }
      
      public function set tabBtn2(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1554141557tabBtn2;
         if(_loc2_ !== param1)
         {
            this._1554141557tabBtn2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn2",_loc2_,param1));
         }
      }
      
      private function _ContactGMCanvas_DataGridColumn4_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = new DataGridColumn();
         _ContactGMCanvas_DataGridColumn4 = _loc1_;
         _loc1_.width = 0.3;
         _loc1_.dataField = "submitTime";
         BindingManager.executeBindings(this,"_ContactGMCanvas_DataGridColumn4",_ContactGMCanvas_DataGridColumn4);
         return _loc1_;
      }
      
      private function onClickSubmitCanvas() : void
      {
         titleInput.text = "";
         contactInput.text = "";
         contentText.text = "";
         setState(NEW);
         viewstack.selectedIndex = 1;
         questionId = -1;
      }
      
      public function set contactInput(param1:TextInput) : void
      {
         var _loc2_:Object = this._1257428874contactInput;
         if(_loc2_ !== param1)
         {
            this._1257428874contactInput = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"contactInput",_loc2_,param1));
         }
      }
      
      public function __returnButton0_click(param1:MouseEvent) : void
      {
         tabBtnClick(2);
      }
      
      private function init() : void
      {
         setState(NEW);
      }
      
      public function set contactDetail(param1:TextInput) : void
      {
         var _loc2_:Object = this._174231697contactDetail;
         if(_loc2_ !== param1)
         {
            this._174231697contactDetail = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"contactDetail",_loc2_,param1));
         }
      }
      
      public function set tabBtn1(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1554141558tabBtn1;
         if(_loc2_ !== param1)
         {
            this._1554141558tabBtn1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn1",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      private function get questionProcessingCollection() : ArrayCollection
      {
         return this._1220853527questionProcessingCollection;
      }
      
      [Bindable(event="propertyChange")]
      public function get contentDetail() : TextArea
      {
         return this._769574358contentDetail;
      }
      
      private function set questionProcessingCollection(param1:ArrayCollection) : void
      {
         var _loc2_:Object = this._1220853527questionProcessingCollection;
         if(_loc2_ !== param1)
         {
            this._1220853527questionProcessingCollection = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"questionProcessingCollection",_loc2_,param1));
         }
      }
      
      public function set tabBtn3(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1554141556tabBtn3;
         if(_loc2_ !== param1)
         {
            this._1554141556tabBtn3 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"tabBtn3",_loc2_,param1));
         }
      }
      
      public function __tabBtn3_click(param1:MouseEvent) : void
      {
         tabBtnClick(3);
      }
      
      [Bindable(event="propertyChange")]
      public function get titleLabel2() : BasicTxtButton
      {
         return this._298601526titleLabel2;
      }
      
      public function __refreshBtn0_click(param1:MouseEvent) : void
      {
         initQuestionList();
      }
      
      [Bindable(event="propertyChange")]
      public function get titleLabel1() : BasicTxtButton
      {
         return this._298601525titleLabel1;
      }
      
      public function __editButton_click(param1:MouseEvent) : void
      {
         onEdit();
      }
      
      [Bindable(event="propertyChange")]
      public function get contentText() : TextArea
      {
         return this._389150394contentText;
      }
      
      private function tabBtnClick(param1:int) : void
      {
         viewstack.selectedIndex = param1;
         var _loc2_:int = 1;
         while(_loc2_ < viewstack.numChildren - 1)
         {
            if(_loc2_ == param1)
            {
               this["tabBtn" + _loc2_].selected = true;
            }
            else
            {
               this["tabBtn" + _loc2_].selected = false;
            }
            _loc2_++;
         }
         switch(param1)
         {
            case 0:
               break;
            case 1:
               onClickSubmitCanvas();
               break;
            case 2:
               if(_core.player.id != cid)
               {
                  initQuestionList();
               }
               break;
            case 3:
               if(_core.player.id != cid)
               {
                  initQuestionList();
               }
         }
      }
      
      private function setState(param1:int) : void
      {
         switch(param1)
         {
            case NEW:
               submitButton.visible = true;
               editButton.visible = false;
               stateLabel.visible = false;
               returnButton.visible = false;
               titleInput.editable = true;
               contactInput.editable = true;
               contentText.editable = true;
               break;
            case EDIT:
               submitButton.visible = true;
               editButton.visible = false;
               stateLabel.visible = false;
               returnButton.visible = true;
               titleInput.editable = true;
               contactInput.editable = true;
               contentText.editable = true;
               break;
            case PROCESSING:
               submitButton.visible = false;
               editButton.visible = true;
               stateLabel.visible = true;
               returnButton.visible = true;
               titleInput.editable = false;
               contactInput.editable = false;
               contentText.editable = false;
         }
      }
      
      private function setDelay(param1:int) : void
      {
         refreshBtn0.enabled = false;
         refreshBtn1.enabled = false;
         var _loc2_:Timer = new Timer(param1,1);
         _loc2_.addEventListener(TimerEvent.TIMER,setEnable);
         _loc2_.start();
      }
      
      private function _ContactGMCanvas_bindingExprs() : void
      {
         var _loc1_:* = undefined;
         _loc1_ = Language.CONTACTGMCANVAS_U[5];
         _loc1_ = Language.CONTACTGMCANVAS_U[6];
         _loc1_ = Language.CONTACTGMCANVAS_U[7];
         _loc1_ = Language.CONTACTGMCANVAS_U[8];
         _loc1_ = Language.CONTACTGMCANVAS_U[9];
         _loc1_ = Language.CONTACTGMCANVAS_U[10];
         _loc1_ = questionProcessedCollection;
         _loc1_ = Language.CONTACTGMCANVAS_U[11];
         _loc1_ = Language.CONTACTGMCANVAS_U[12];
         _loc1_ = Language.CONTACTGMCANVAS_U[16];
         _loc1_ = questionProcessingCollection;
         _loc1_ = Language.CONTACTGMCANVAS_U[11];
         _loc1_ = Language.CONTACTGMCANVAS_U[12];
         _loc1_ = Language.CONTACTGMCANVAS_U[16];
         _loc1_ = Language.CONTACTGMCANVAS_U[5];
         _loc1_ = Language.CONTACTGMCANVAS_U[6];
         _loc1_ = Language.CONTACTGMCANVAS_U[10];
         _loc1_ = Language.CONTACTGMCANVAS_U[1];
         _loc1_ = Language.CONTACTGMCANVAS_U[2];
         _loc1_ = Language.CONTACTGMCANVAS_U[3];
      }
      
      public function set commonQuestionCanvas(param1:Canvas) : void
      {
         var _loc2_:Object = this._1494701993commonQuestionCanvas;
         if(_loc2_ !== param1)
         {
            this._1494701993commonQuestionCanvas = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"commonQuestionCanvas",_loc2_,param1));
         }
      }
      
      public function __submitButton_click(param1:MouseEvent) : void
      {
         onSubmit();
      }
      
      public function set contentDetail(param1:TextArea) : void
      {
         var _loc2_:Object = this._769574358contentDetail;
         if(_loc2_ !== param1)
         {
            this._769574358contentDetail = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"contentDetail",_loc2_,param1));
         }
      }
      
      private function _ContactGMCanvas_DataGridColumn3_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = new DataGridColumn();
         _ContactGMCanvas_DataGridColumn3 = _loc1_;
         _loc1_.width = 0.7;
         _loc1_.dataField = "title";
         BindingManager.executeBindings(this,"_ContactGMCanvas_DataGridColumn3",_ContactGMCanvas_DataGridColumn3);
         return _loc1_;
      }
      
      [Bindable(event="propertyChange")]
      public function get titleInput() : TextInput
      {
         return this._1793852334titleInput;
      }
      
      [Bindable(event="propertyChange")]
      public function get submitButton() : BasicGlowButton
      {
         return this._831054186submitButton;
      }
      
      public function __returnButton_click(param1:MouseEvent) : void
      {
         tabBtnClick(3);
      }
      
      public function set titleLabel2(param1:BasicTxtButton) : void
      {
         var _loc2_:Object = this._298601526titleLabel2;
         if(_loc2_ !== param1)
         {
            this._298601526titleLabel2 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"titleLabel2",_loc2_,param1));
         }
      }
      
      public function set titleLabel1(param1:BasicTxtButton) : void
      {
         var _loc2_:Object = this._298601525titleLabel1;
         if(_loc2_ !== param1)
         {
            this._298601525titleLabel1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"titleLabel1",_loc2_,param1));
         }
      }
      
      public function ___ContactGMCanvas_DataGrid2_itemClick(param1:ListEvent) : void
      {
         onProcessingItemClick(param1);
      }
      
      public function __refreshBtn1_click(param1:MouseEvent) : void
      {
         initQuestionList();
      }
      
      private function setEnable(param1:Event) : void
      {
         param1.currentTarget.removeEventListener(TimerEvent.TIMER,setEnable);
         refreshBtn0.enabled = true;
         refreshBtn1.enabled = true;
      }
      
      [Bindable(event="propertyChange")]
      public function get contactInput() : TextInput
      {
         return this._1257428874contactInput;
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn2() : BasicGlowButton
      {
         return this._1554141557tabBtn2;
      }
      
      public function set contentText(param1:TextArea) : void
      {
         var _loc2_:Object = this._389150394contentText;
         if(_loc2_ !== param1)
         {
            this._389150394contentText = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"contentText",_loc2_,param1));
         }
      }
      
      private function onEdit() : void
      {
         setState(EDIT);
         questionId = question.id;
         contentText.text = question.content;
      }
      
      [Bindable(event="propertyChange")]
      public function get contactDetail() : TextInput
      {
         return this._174231697contactDetail;
      }
      
      public function set titleDetail(param1:TextInput) : void
      {
         var _loc2_:Object = this._73794761titleDetail;
         if(_loc2_ !== param1)
         {
            this._73794761titleDetail = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"titleDetail",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get tabBtn3() : BasicGlowButton
      {
         return this._1554141556tabBtn3;
      }
      
      override public function initialize() : void
      {
         var bindings:Array;
         var watchers:Array;
         var i:uint;
         var target:ContactGMCanvas = null;
         var watcherSetupUtilClass:Object = null;
         mx_internal::setDocumentDescriptor(_documentDescriptor_);
         bindings = _ContactGMCanvas_bindingsSetup();
         watchers = [];
         target = this;
         if(_watcherSetupUtil == null)
         {
            watcherSetupUtilClass = getDefinitionByName("_com_qeedoo_ui_view_compDragable_ContactGMCanvasWatcherSetupUtil");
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
      public function get tabBtn1() : BasicGlowButton
      {
         return this._1554141558tabBtn1;
      }
      
      [Bindable(event="propertyChange")]
      public function get returnButton() : BasicGlowButton
      {
         return this._341748866returnButton;
      }
      
      private function set questionProcessedCollection(param1:ArrayCollection) : void
      {
         var _loc2_:Object = this._1647062330questionProcessedCollection;
         if(_loc2_ !== param1)
         {
            this._1647062330questionProcessedCollection = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"questionProcessedCollection",_loc2_,param1));
         }
      }
      
      private function _ContactGMCanvas_DataGridColumn2_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = new DataGridColumn();
         _ContactGMCanvas_DataGridColumn2 = _loc1_;
         _loc1_.width = 0.3;
         _loc1_.dataField = "submitTime";
         BindingManager.executeBindings(this,"_ContactGMCanvas_DataGridColumn2",_ContactGMCanvas_DataGridColumn2);
         return _loc1_;
      }
      
      public function set refreshBtn0(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1387827505refreshBtn0;
         if(_loc2_ !== param1)
         {
            this._1387827505refreshBtn0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"refreshBtn0",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get commonQuestionCanvas() : Canvas
      {
         return this._1494701993commonQuestionCanvas;
      }
      
      public function set refreshBtn1(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1387827504refreshBtn1;
         if(_loc2_ !== param1)
         {
            this._1387827504refreshBtn1 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"refreshBtn1",_loc2_,param1));
         }
      }
      
      public function __tabBtn1_click(param1:MouseEvent) : void
      {
         tabBtnClick(1);
      }
      
      public function set replyDetail(param1:TextArea) : void
      {
         var _loc2_:Object = this._631128101replyDetail;
         if(_loc2_ !== param1)
         {
            this._631128101replyDetail = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"replyDetail",_loc2_,param1));
         }
      }
      
      public function ___ContactGMCanvas_DataGrid1_itemClick(param1:ListEvent) : void
      {
         onProcessedItemClick(param1);
      }
      
      public function set editButton(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._1454002652editButton;
         if(_loc2_ !== param1)
         {
            this._1454002652editButton = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"editButton",_loc2_,param1));
         }
      }
      
      private function onProcessedItemClick(param1:Event) : void
      {
         var _loc2_:DataGrid = DataGrid(param1.currentTarget);
         var _loc3_:Object = _loc2_.selectedItem;
         question = _loc3_;
         titleDetail.text = _loc3_.title;
         contactDetail.text = _loc3_.contact;
         contentDetail.htmlText = _loc3_.content + "<br/>" + SUBMIT_TIME + _loc3_.submitTime;
         replyDetail.htmlText = _loc3_.reply + "<br/>" + HANDLE_TIME + _loc3_.handleTime;
         viewstack.selectedIndex = 4;
      }
      
      public function ___ContactGMCanvas_Canvas1_creationComplete(param1:FlexEvent) : void
      {
         init();
      }
      
      [Bindable(event="propertyChange")]
      public function get refreshBtn0() : BasicGlowButton
      {
         return this._1387827505refreshBtn0;
      }
      
      [Bindable(event="propertyChange")]
      public function get refreshBtn1() : BasicGlowButton
      {
         return this._1387827504refreshBtn1;
      }
      
      private function initQuestionList() : void
      {
         _core.player.getQuestionList(STATE_PROCESSED);
         _core.player.getQuestionList(STATE_PROCESSING);
         cid = _core.player.id;
         setDelay(3000);
      }
      
      private function _ContactGMCanvas_DataGridColumn1_i() : DataGridColumn
      {
         var _loc1_:DataGridColumn = new DataGridColumn();
         _ContactGMCanvas_DataGridColumn1 = _loc1_;
         _loc1_.width = 0.7;
         _loc1_.dataField = "title";
         BindingManager.executeBindings(this,"_ContactGMCanvas_DataGridColumn1",_ContactGMCanvas_DataGridColumn1);
         return _loc1_;
      }
      
      private function onSubmit() : void
      {
         if(checkQuestion() == false)
         {
            Alert.show(Language.CONTACTGMCANVAS_U[14],Language.CONTACTGMCANVAS_U[13],Alert.YES);
            return;
         }
         var _loc1_:Object = new Object();
         _loc1_.id = questionId;
         _loc1_.title = titleInput.text;
         _loc1_.contact = contactInput.text;
         _loc1_.content = contentText.text;
         _core.player.submitQuestion(_loc1_);
         callLater(tabBtnClick,[3]);
      }
      
      [Bindable(event="propertyChange")]
      public function get titleDetail() : TextInput
      {
         return this._73794761titleDetail;
      }
      
      [Bindable(event="propertyChange")]
      public function get replyDetail() : TextArea
      {
         return this._631128101replyDetail;
      }
      
      [Bindable(event="propertyChange")]
      public function get editButton() : BasicGlowButton
      {
         return this._1454002652editButton;
      }
      
      public function set titleInput(param1:TextInput) : void
      {
         var _loc2_:Object = this._1793852334titleInput;
         if(_loc2_ !== param1)
         {
            this._1793852334titleInput = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"titleInput",_loc2_,param1));
         }
      }
      
      public function set returnButton0(param1:BasicGlowButton) : void
      {
         var _loc2_:Object = this._2004280302returnButton0;
         if(_loc2_ !== param1)
         {
            this._2004280302returnButton0 = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"returnButton0",_loc2_,param1));
         }
      }
      
      [Bindable(event="propertyChange")]
      public function get stateLabel() : BasicTxtButton
      {
         return this._245695261stateLabel;
      }
      
      [Bindable(event="propertyChange")]
      public function get returnButton0() : BasicGlowButton
      {
         return this._2004280302returnButton0;
      }
      
      private function _ContactGMCanvas_bindingsSetup() : Array
      {
         var binding:Binding = null;
         var result:Array = [];
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[5];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            titleLabel1.htmlText = param1;
         },"titleLabel1.htmlText");
         result[0] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[6];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _ContactGMCanvas_BasicTxtButton2.text = param1;
         },"_ContactGMCanvas_BasicTxtButton2.text");
         result[1] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[7];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            submitButton.label = param1;
         },"submitButton.label");
         result[2] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[8];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            stateLabel.text = param1;
         },"stateLabel.text");
         result[3] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[9];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            editButton.label = param1;
         },"editButton.label");
         result[4] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[10];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            returnButton.label = param1;
         },"returnButton.label");
         result[5] = binding;
         binding = new Binding(this,function():Object
         {
            return questionProcessedCollection;
         },function(param1:Object):void
         {
            _ContactGMCanvas_DataGrid1.dataProvider = param1;
         },"_ContactGMCanvas_DataGrid1.dataProvider");
         result[6] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[11];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _ContactGMCanvas_DataGridColumn1.headerText = param1;
         },"_ContactGMCanvas_DataGridColumn1.headerText");
         result[7] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[12];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _ContactGMCanvas_DataGridColumn2.headerText = param1;
         },"_ContactGMCanvas_DataGridColumn2.headerText");
         result[8] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[16];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            refreshBtn0.label = param1;
         },"refreshBtn0.label");
         result[9] = binding;
         binding = new Binding(this,function():Object
         {
            return questionProcessingCollection;
         },function(param1:Object):void
         {
            _ContactGMCanvas_DataGrid2.dataProvider = param1;
         },"_ContactGMCanvas_DataGrid2.dataProvider");
         result[10] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[11];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _ContactGMCanvas_DataGridColumn3.headerText = param1;
         },"_ContactGMCanvas_DataGridColumn3.headerText");
         result[11] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[12];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _ContactGMCanvas_DataGridColumn4.headerText = param1;
         },"_ContactGMCanvas_DataGridColumn4.headerText");
         result[12] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[16];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            refreshBtn1.label = param1;
         },"refreshBtn1.label");
         result[13] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[5];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            titleLabel2.htmlText = param1;
         },"titleLabel2.htmlText");
         result[14] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[6];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            _ContactGMCanvas_BasicTxtButton5.text = param1;
         },"_ContactGMCanvas_BasicTxtButton5.text");
         result[15] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[10];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            returnButton0.label = param1;
         },"returnButton0.label");
         result[16] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[1];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn1.label = param1;
         },"tabBtn1.label");
         result[17] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[2];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn2.label = param1;
         },"tabBtn2.label");
         result[18] = binding;
         binding = new Binding(this,function():String
         {
            var _loc1_:* = Language.CONTACTGMCANVAS_U[3];
            return _loc1_ == undefined ? null : String(_loc1_);
         },function(param1:String):void
         {
            tabBtn3.label = param1;
         },"tabBtn3.label");
         result[19] = binding;
         return result;
      }
      
      public function set stateLabel(param1:BasicTxtButton) : void
      {
         var _loc2_:Object = this._245695261stateLabel;
         if(_loc2_ !== param1)
         {
            this._245695261stateLabel = param1;
            this.dispatchEvent(PropertyChangeEvent.createUpdateEvent(this,"stateLabel",_loc2_,param1));
         }
      }
      
      public function __tabBtn2_click(param1:MouseEvent) : void
      {
         tabBtnClick(2);
      }
      
      [Bindable(event="propertyChange")]
      private function get questionProcessedCollection() : ArrayCollection
      {
         return this._1647062330questionProcessedCollection;
      }
   }
}

