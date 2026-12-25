-- FIX_57: rune bags, Bi Ngan bags, and the NPCs of Tham Hiem Di Tich and Me Huyen Dong.
-- Award type 119 is a rune (data_tbl_deco_rune); type 35 id 216 is Bi Ngan and id 217 rune exp.
-- 5132..5207 give the rune in their name, 5209/5210 a random one, 5211..5214 and 5280 let the player choose.
-- 5208 says "up to 1000"; the lower bound 100 is an assumption. The paid boxes 5866, 5952, 5957, 6077, 6662 and 6666
-- already contain the free box and are left alone.
-- The NPCs below were parked on map 200 because the original scripts create them. 582 and 2003/1620 keep the positions of
-- the original rows. The positions on 2004, 587, 588 (2509) and of 1619 are assumptions near walkable battle points.
-- npc_creature levels and exp are assumptions based on the entry level (60 and 50) and the rows of nid 2301.
-- Quest 5241..5243 had no requirement rows; these follow the quest texts.
-- Reserved ids: item_award 356000..356999, npc_creature, creature_loot and quest_require 357000..357099.
-- Safe to run repeatedly.

begin;

delete from data.data_tbl_item_award
where item_id between 5132 and 5216 or item_id between 5238 and 5243 or item_id = 5280 or id between 356000 and 356999;

insert into data.data_tbl_item_award (id, item_id, award_id, type, count, rate, quality, payload, pre_name_type)
select v.id, v.item_id, v.award_id, v.type, v.count, v.rate, 0, v.payload::jsonb, 0 from (values
    (356000,5132,21,119,1,100,'{"guaranteed":true}'),
    (356001,5133,61,119,1,100,'{"guaranteed":true}'),
    (356002,5134,101,119,1,100,'{"guaranteed":true}'),
    (356003,5135,141,119,1,100,'{"guaranteed":true}'),
    (356004,5136,181,119,1,100,'{"guaranteed":true}'),
    (356005,5137,221,119,1,100,'{"guaranteed":true}'),
    (356006,5138,261,119,1,100,'{"guaranteed":true}'),
    (356007,5139,301,119,1,100,'{"guaranteed":true}'),
    (356008,5140,341,119,1,100,'{"guaranteed":true}'),
    (356009,5141,381,119,1,100,'{"guaranteed":true}'),
    (356010,5142,501,119,1,100,'{"guaranteed":true}'),
    (356011,5143,541,119,1,100,'{"guaranteed":true}'),
    (356012,5144,741,119,1,100,'{"guaranteed":true}'),
    (356013,5145,781,119,1,100,'{"guaranteed":true}'),
    (356014,5146,821,119,1,100,'{"guaranteed":true}'),
    (356015,5147,861,119,1,100,'{"guaranteed":true}'),
    (356016,5148,901,119,1,100,'{"guaranteed":true}'),
    (356017,5149,941,119,1,100,'{"guaranteed":true}'),
    (356018,5150,981,119,1,100,'{"guaranteed":true}'),
    (356019,5151,1021,119,1,100,'{"guaranteed":true}'),
    (356020,5152,1061,119,1,100,'{"guaranteed":true}'),
    (356021,5153,1101,119,1,100,'{"guaranteed":true}'),
    (356022,5154,1141,119,1,100,'{"guaranteed":true}'),
    (356023,5155,1261,119,1,100,'{"guaranteed":true}'),
    (356024,5156,1301,119,1,100,'{"guaranteed":true}'),
    (356025,5157,1501,119,1,100,'{"guaranteed":true}'),
    (356026,5158,31,119,1,100,'{"guaranteed":true}'),
    (356027,5159,71,119,1,100,'{"guaranteed":true}'),
    (356028,5160,111,119,1,100,'{"guaranteed":true}'),
    (356029,5161,151,119,1,100,'{"guaranteed":true}'),
    (356030,5162,191,119,1,100,'{"guaranteed":true}'),
    (356031,5163,231,119,1,100,'{"guaranteed":true}'),
    (356032,5164,271,119,1,100,'{"guaranteed":true}'),
    (356033,5165,311,119,1,100,'{"guaranteed":true}'),
    (356034,5166,351,119,1,100,'{"guaranteed":true}'),
    (356035,5167,391,119,1,100,'{"guaranteed":true}'),
    (356036,5168,511,119,1,100,'{"guaranteed":true}'),
    (356037,5169,551,119,1,100,'{"guaranteed":true}'),
    (356038,5170,751,119,1,100,'{"guaranteed":true}'),
    (356039,5171,791,119,1,100,'{"guaranteed":true}'),
    (356040,5172,831,119,1,100,'{"guaranteed":true}'),
    (356041,5173,871,119,1,100,'{"guaranteed":true}'),
    (356042,5174,911,119,1,100,'{"guaranteed":true}'),
    (356043,5175,951,119,1,100,'{"guaranteed":true}'),
    (356044,5176,991,119,1,100,'{"guaranteed":true}'),
    (356045,5177,1031,119,1,100,'{"guaranteed":true}'),
    (356046,5178,1071,119,1,100,'{"guaranteed":true}'),
    (356047,5179,1111,119,1,100,'{"guaranteed":true}'),
    (356048,5180,1151,119,1,100,'{"guaranteed":true}'),
    (356049,5181,1271,119,1,100,'{"guaranteed":true}'),
    (356050,5182,1311,119,1,100,'{"guaranteed":true}'),
    (356051,5183,1511,119,1,100,'{"guaranteed":true}'),
    (356052,5184,421,119,1,100,'{"guaranteed":true}'),
    (356053,5185,461,119,1,100,'{"guaranteed":true}'),
    (356054,5186,581,119,1,100,'{"guaranteed":true}'),
    (356055,5187,621,119,1,100,'{"guaranteed":true}'),
    (356056,5188,661,119,1,100,'{"guaranteed":true}'),
    (356057,5189,701,119,1,100,'{"guaranteed":true}'),
    (356058,5190,1181,119,1,100,'{"guaranteed":true}'),
    (356059,5191,1221,119,1,100,'{"guaranteed":true}'),
    (356060,5192,1341,119,1,100,'{"guaranteed":true}'),
    (356061,5193,1381,119,1,100,'{"guaranteed":true}'),
    (356062,5194,1421,119,1,100,'{"guaranteed":true}'),
    (356063,5195,1461,119,1,100,'{"guaranteed":true}'),
    (356064,5196,431,119,1,100,'{"guaranteed":true}'),
    (356065,5197,471,119,1,100,'{"guaranteed":true}'),
    (356066,5198,591,119,1,100,'{"guaranteed":true}'),
    (356067,5199,631,119,1,100,'{"guaranteed":true}'),
    (356068,5200,671,119,1,100,'{"guaranteed":true}'),
    (356069,5201,711,119,1,100,'{"guaranteed":true}'),
    (356070,5202,1191,119,1,100,'{"guaranteed":true}'),
    (356071,5203,1231,119,1,100,'{"guaranteed":true}'),
    (356072,5204,1351,119,1,100,'{"guaranteed":true}'),
    (356073,5205,1391,119,1,100,'{"guaranteed":true}'),
    (356074,5206,1431,119,1,100,'{"guaranteed":true}'),
    (356075,5207,1471,119,1,100,'{"guaranteed":true}'),
    (356076,5208,216,35,1000,100,'{"guaranteed":true,"min":100,"max":1000}'),
    (356077,5209,21,119,1,100,'{"group":"phu-van"}'),
    (356078,5209,61,119,1,100,'{"group":"phu-van"}'),
    (356079,5209,101,119,1,100,'{"group":"phu-van"}'),
    (356080,5209,141,119,1,100,'{"group":"phu-van"}'),
    (356081,5209,181,119,1,100,'{"group":"phu-van"}'),
    (356082,5209,221,119,1,100,'{"group":"phu-van"}'),
    (356083,5209,261,119,1,100,'{"group":"phu-van"}'),
    (356084,5209,301,119,1,100,'{"group":"phu-van"}'),
    (356085,5209,341,119,1,100,'{"group":"phu-van"}'),
    (356086,5209,381,119,1,100,'{"group":"phu-van"}'),
    (356087,5209,501,119,1,100,'{"group":"phu-van"}'),
    (356088,5209,541,119,1,100,'{"group":"phu-van"}'),
    (356089,5209,741,119,1,100,'{"group":"phu-van"}'),
    (356090,5210,31,119,1,100,'{"group":"phu-van"}'),
    (356091,5210,71,119,1,100,'{"group":"phu-van"}'),
    (356092,5210,111,119,1,100,'{"group":"phu-van"}'),
    (356093,5210,151,119,1,100,'{"group":"phu-van"}'),
    (356094,5210,191,119,1,100,'{"group":"phu-van"}'),
    (356095,5210,231,119,1,100,'{"group":"phu-van"}'),
    (356096,5210,271,119,1,100,'{"group":"phu-van"}'),
    (356097,5210,311,119,1,100,'{"group":"phu-van"}'),
    (356098,5210,351,119,1,100,'{"group":"phu-van"}'),
    (356099,5210,391,119,1,100,'{"group":"phu-van"}'),
    (356100,5210,511,119,1,100,'{"group":"phu-van"}'),
    (356101,5210,551,119,1,100,'{"group":"phu-van"}'),
    (356102,5210,751,119,1,100,'{"group":"phu-van"}'),
    (356103,5211,421,119,1,100,'{"choose":true}'),
    (356104,5211,461,119,1,100,'{"choose":true}'),
    (356105,5213,431,119,1,100,'{"choose":true}'),
    (356106,5213,471,119,1,100,'{"choose":true}'),
    (356107,5212,581,119,1,100,'{"choose":true}'),
    (356108,5212,621,119,1,100,'{"choose":true}'),
    (356109,5212,661,119,1,100,'{"choose":true}'),
    (356110,5212,701,119,1,100,'{"choose":true}'),
    (356111,5214,591,119,1,100,'{"choose":true}'),
    (356112,5214,631,119,1,100,'{"choose":true}'),
    (356113,5214,671,119,1,100,'{"choose":true}'),
    (356114,5214,711,119,1,100,'{"choose":true}'),
    (356115,5215,217,35,500,100,'{"guaranteed":true}'),
    (356116,5216,217,35,50,100,'{"guaranteed":true}'),
    (356117,5238,216,35,20,100,'{"guaranteed":true}'),
    (356118,5239,216,35,50,100,'{"guaranteed":true}'),
    (356119,5240,216,35,100,100,'{"guaranteed":true}'),
    (356120,5241,216,35,200,100,'{"guaranteed":true}'),
    (356121,5242,216,35,500,100,'{"guaranteed":true}'),
    (356122,5243,216,35,1000,100,'{"guaranteed":true}'),
    (356123,5280,31,119,1,100,'{"choose":true}'),
    (356124,5280,71,119,1,100,'{"choose":true}'),
    (356125,5280,111,119,1,100,'{"choose":true}'),
    (356126,5280,151,119,1,100,'{"choose":true}'),
    (356127,5280,191,119,1,100,'{"choose":true}'),
    (356128,5280,231,119,1,100,'{"choose":true}'),
    (356129,5280,271,119,1,100,'{"choose":true}'),
    (356130,5280,311,119,1,100,'{"choose":true}'),
    (356131,5280,351,119,1,100,'{"choose":true}'),
    (356132,5280,391,119,1,100,'{"choose":true}'),
    (356133,5280,511,119,1,100,'{"choose":true}'),
    (356134,5280,551,119,1,100,'{"choose":true}'),
    (356135,5280,751,119,1,100,'{"choose":true}')
) as v(id, item_id, award_id, type, count, rate, payload);

update data.data_tbl_npc n
set pos_map_id = v.map_id, pos_x = v.x, pos_y = v.y
from (values
    (2481,582,870,310),
    (2482,582,530,380),
    (2483,582,230,210),
    (2484,582,460,640),
    (2485,582,970,520),
    (2487,582,1140,850),
    (2496,585,721,1392),
    (2507,587,992,393),
    (2508,588,773,555),
    (2509,588,1100,700),
    (2512,588,151,440),
    (1619,2003,1740,560),
    (1620,2003,1817,485),
    (1621,2004,1470,1600),
    (1622,2004,1890,1680),
    (1624,2004,2420,300),
    (1626,2004,2140,470)
) as v(id, map_id, x, y)
where n.id = v.id;

delete from data.data_tbl_npc_creature
where id between 357000 and 357099 or nid in (2481,2482,2483,2484,2485,2487,2496,2507,2508,2509,2512,1619,1620,1621,1622,1624,1626);

insert into data.data_tbl_npc_creature
    (id, boss_flag, cid, end_rate, exp, exp_multi, exp_set, level, nid, q_level, start_rate, unique_flag)
values
    (357000,1,2213,100,6000,1,2,60,2481,3,0,1),
    (357001,1,2213,100,6000,1,2,60,2482,3,0,1),
    (357002,1,2213,100,6000,1,2,60,2483,3,0,1),
    (357003,1,2213,100,6000,1,2,60,2484,3,0,1),
    (357004,1,2213,100,6000,1,2,60,2485,3,0,1),
    (357005,1,2203,100,10000,1,2,75,2508,3,0,1),
    (357006,2,2208,100,5000,1,2,72,2508,3,0,1),
    (357007,2,2208,100,5000,1,2,72,2508,3,0,1),
    (357008,1,2209,100,10000,1,2,75,2509,3,0,1),
    (357009,2,2212,100,5000,1,2,72,2509,3,0,1),
    (357010,2,2212,100,5000,1,2,72,2509,3,0,1),
    (357011,1,1005,100,6000,1,2,55,1619,3,0,1),
    (357012,2,1009,100,3000,1,2,53,1619,3,0,1),
    (357013,2,1009,100,3000,1,2,53,1619,3,0,1),
    (357014,1,1008,100,6000,1,2,58,1621,3,0,1),
    (357015,2,1007,100,3000,1,2,56,1621,3,0,1),
    (357016,2,1007,100,3000,1,2,56,1621,3,0,1),
    (357017,1,1008,100,6000,1,2,58,1622,3,0,1),
    (357018,2,1007,100,3000,1,2,56,1622,3,0,1),
    (357019,2,1007,100,3000,1,2,56,1622,3,0,1),
    (357020,1,1006,100,10000,1,2,60,1624,3,0,1),
    (357021,2,1007,100,5000,1,2,58,1624,3,0,1),
    (357022,2,1007,100,5000,1,2,58,1624,3,0,1);

delete from data.data_tbl_creature_loot where id between 357000 and 357099;

insert into data.data_tbl_creature_loot (id, b, cid, item_id, qid, quality, rate, type, qty_max, qty_min)
values (357000, 1, 1008, 3020, 5242, 1, 50000, 29, 10, 10);

delete from data.data_tbl_quest_require where id between 357000 and 357099;

insert into data.data_tbl_quest_require (id, item_id, kind, num, q, qid, type)
values
    (357000, 1005, 2, 1, 1, 5241, 12),
    (357001, 3020, 1, 20, -1, 5242, 29),
    (357002, 1006, 2, 1, 1, 5243, 12);

commit;
