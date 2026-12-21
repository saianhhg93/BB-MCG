-- FIX_39: Normalize Wing of Light (1675) base stats to ~10% below standard wings (1676..1678, 1911).
-- Standard wings (1676/1677/1678/1911): Speed=300, HP=1100, PhysDef=2300, MagDef=2300, Bind=6 (Orange max x3.5: 1050/3850/8050/8050, 21%).
-- Wing of Light (1675): Speed=270, HP=990, PhysDef=2070, MagDef=2070, Bind=6 (Orange max x3.5: 945/3465/7245/7245, 21%).

UPDATE data.data_tbl_equipt_template
SET main_prop_num1 = 270,
    main_prop_num2 = 990,
    prop_num1      = 2070,
    prop_num2      = 2070,
    bind_prop_num  = 6
WHERE id = 1675;
