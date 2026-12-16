package com.qeedoo.ui.view.compDragable
{
   import com.adobe.serialization.json.JSON;
   import com.qeedoo.game.data.GameData;
   import com.qeedoo.game.predef.GamePredef;
   import com.qeedoo.game.system.Core;
   import flash.text.AntiAliasType;
   import flash.text.TextField;
   import flash.text.TextFormat;
   import mx.controls.treeClasses.TreeItemRenderer;
   import mx.core.IUITextField;
   
   public class DressItemRenderer extends TreeItemRenderer
   {
      
      private var _statText:TextField;
      
      private var _core:Core = Core.getInstance();
      
      public function DressItemRenderer()
      {
         super();
         var _loc1_:TextFormat = new TextFormat();
         _loc1_.font = "宋体";
         _loc1_.size = 12;
         _loc1_.color = 65280;
         _statText = new TextField();
         _statText.selectable = false;
         _statText.mouseEnabled = false;
         _statText.mouseWheelEnabled = false;
         _statText.defaultTextFormat = _loc1_;
         _statText.y = 2;
         _statText.x = 130;
         _statText.antiAliasType = AntiAliasType.ADVANCED;
         _statText.filters = [GamePredef.FILTER_GLOW_LOWBLACK];
         this.addChild(_statText);
      }
      
      private function checkRecipeByDressId(param1:Number) : Boolean
      {
         if(!_core.player.dressInfo)
         {
            return false;
         }
         var _loc2_:Object = com.adobe.serialization.json.JSON.decode(_core.player.dressInfo);
         if(!_loc2_ || !_loc2_.recipe || !_loc2_.bag)
         {
            return false;
         }
         if(Boolean(_loc2_.book) && Boolean(_loc2_.book[param1]))
         {
            return false;
         }
         var _loc3_:Object = _loc2_.bag;
         var _loc4_:Object = _loc2_.recipe;
         var _loc5_:Object = GameData.d[GamePredef.TBL_DRESS][param1];
         if(!_loc5_)
         {
            return false;
         }
         var _loc6_:Number = Number(_loc4_[_loc5_.recipeId]);
         if(isNaN(_loc6_) || _loc6_ <= 0)
         {
            return false;
         }
         return true;
      }
      
      override protected function commitProperties() : void
      {
         var _loc3_:int = 0;
         var _loc4_:String = null;
         var _loc5_:Object = null;
         var _loc6_:String = null;
         var _loc7_:Number = NaN;
         var _loc8_:Object = null;
         var _loc9_:Object = null;
         super.commitProperties();
         var _loc1_:Boolean = false;
         var _loc2_:Boolean = false;
         if(!data)
         {
            label.htmlText = "";
            _loc1_ = false;
         }
         else if(!data.hasOwnProperty("id"))
         {
            _loc3_ = int(data.color);
            if(!_loc3_ || _loc3_ < 0)
            {
               _loc3_ = 0;
            }
            _loc4_ = "<font color=\'" + GamePredef.MSG_ITEM_COLOR[_loc3_] + "\'>" + data.name + "</font>";
            label.htmlText = _loc4_;
            for each(_loc5_ in data.children)
            {
               if(checkStackByDressId(_loc5_.id))
               {
                  _loc1_ = true;
                  break;
               }
               if(checkRecipeByDressId(_loc5_.id))
               {
                  _loc2_ = true;
                  break;
               }
            }
         }
         else
         {
            _loc6_ = "#999999";
            _loc7_ = Number(data.id);
            if(Core.getInstance().player.dressInfo)
            {
               _loc8_ = com.adobe.serialization.json.JSON.decode(Core.getInstance().player.dressInfo);
               if((Boolean(_loc8_)) && Boolean(_loc8_.book))
               {
                  _loc9_ = _loc8_.book;
                  if(_loc9_[_loc7_])
                  {
                     _loc3_ = int(data.color);
                     if(!_loc3_ || _loc3_ < 0)
                     {
                        _loc3_ = 0;
                     }
                     _loc6_ = GamePredef.MSG_ITEM_COLOR[_loc3_];
                  }
               }
            }
            _loc4_ = "<font color=\'" + _loc6_ + "\'>" + data.name + "</font>";
            label.htmlText = _loc4_;
            _loc1_ = checkStackByDressId(data.id);
            _loc2_ = checkRecipeByDressId(data.id);
         }
         _statText.text = "";
         if(_loc2_)
         {
            _statText.text = "(Có bộ)";
         }
         if(_loc1_)
         {
            _statText.text = "(K.Hoạt)";
         }
      }
      
      private function checkStackByDressId(param1:Number) : Boolean
      {
         if(!_core.player.dressInfo)
         {
            return false;
         }
         var _loc2_:Object = com.adobe.serialization.json.JSON.decode(_core.player.dressInfo);
         if(!_loc2_ || !_loc2_.recipe || !_loc2_.bag)
         {
            return false;
         }
         if(Boolean(_loc2_.book) && Boolean(_loc2_.book[param1]))
         {
            return false;
         }
         var _loc3_:Object = _loc2_.bag;
         var _loc4_:Object = _loc2_.recipe;
         var _loc5_:Number = _loc3_.crystal ? Number(_loc3_.crystal) : 0;
         var _loc6_:Number = _loc3_.jewel ? Number(_loc3_.jewel) : 0;
         var _loc7_:Object = GameData.d[GamePredef.TBL_DRESS][param1];
         if(!_loc7_)
         {
            return false;
         }
         var _loc8_:Number = Number(_loc4_[_loc7_.recipeId]);
         if(isNaN(_loc8_) || _loc8_ <= 0)
         {
            return false;
         }
         if(_loc5_ < Number(_loc7_.num1) || _loc6_ < Number(_loc7_.num2))
         {
            return false;
         }
         return true;
      }
      
      override protected function createInFontContext(param1:Class) : Object
      {
         var _loc2_:Object = super.createInFontContext(param1);
         var _loc3_:IUITextField = IUITextField(_loc2_);
         _loc3_.filters = [GamePredef.FILTER_GLOW_LOWBLACK];
         return _loc3_;
      }
   }
}

