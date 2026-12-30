export type RateCategoryId =
    | "equip_upgrade"
    | "pet_wing_heart"
    | "loot_drop"
    | "server_combat"

export type RateCategoryMeta = {
    id: RateCategoryId
    label: string
    description: string
}

export type GameTuningRateDef = {
    id: string
    key: string
    category: RateCategoryId
    label: string
    description: string
    valueType: "number" | "array"
    defaultValue: number | number[]
    unit: string
    min: number
    max: number
    step: number
    isInteger?: boolean
    arrayLabels?: string[]
}

export type DbRateTableDef = {
    id: string
    table: string
    category: RateCategoryId
    label: string
    description: string
    pkColumn: string
    rateColumn: string
    displayColumns: string[]
    searchableTextColumns: string[]
    searchableIntColumns: string[]
    itemLookupColumn?: string
    creatureLookupColumn?: string
    unit: string
    percentDivisor?: number
    min: number
    max: number
    step: number
    isInteger?: boolean
}

export const EXCLUDED_RATE_TABLES = new Set([
    "data_tbl_box_items",
    "data_tbl_item_award",
])

export const RATE_CATEGORIES: RateCategoryMeta[] = [
    {
        id: "equip_upgrade",
        label: "Nâng cấp Trang bị",
        description:
            "Cường hóa sao, thăng hoa, rèn phẩm chất, đục lỗ tinh bàn/trang trí, thức tỉnh & thần binh.",
    },
    {
        id: "pet_wing_heart",
        label: "Pet, Cánh & Ma Tâm",
        description:
            "Cường hóa/dung hợp/tiến hóa Cánh, lông vũ, Ma Vật Tâm, trang bị Pet, bắt Pet & thú cưỡi.",
    },
    {
        id: "loot_drop",
        label: "Rơi đồ & Loot",
        description:
            "Rơi đồ từ quái, boss, bảng kế hoạch quay thưởng/sự kiện và mê cung (không gồm túi quà Tab 2).",
    },
    {
        id: "server_combat",
        label: "Hệ số & Chiến đấu",
        description:
            "Hệ số EXP/Vàng/Rơi đồ toàn server, cổ vũ World Boss, tỉ lệ gặp quái trên map & chia EXP Pet.",
    },
]

export const GAME_TUNING_RATE_DEFS: GameTuningRateDef[] = [
    {
        id: "gt:equip_star_rates",
        key: "equip_star_rates",
        category: "equip_upgrade",
        label: "Tỉ lệ cường hóa Sao trang bị (0→10★)",
        description:
            "Tỉ lệ cơ bản (%) khi dùng đủ 5 Thăng Tinh Thạch ở mỗi bậc Sao hiện tại (từ 0★ đến 10★).",
        valueType: "array",
        defaultValue: [100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30],
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
        arrayLabels: [
            "0→1★",
            "1→2★",
            "2→3★",
            "3→4★",
            "4→5★",
            "5→6★",
            "6→7★",
            "7→8★",
            "8→9★",
            "9→10★",
            "10★+",
        ],
    },
    {
        id: "gt:jewel_upgrade_base_rate",
        key: "jewel_upgrade_base_rate",
        category: "equip_upgrade",
        label: "Tỉ lệ cơ bản nâng cấp Ngọc (mỗi viên)",
        description:
            "Mỗi viên ngọc góp thêm bao nhiêu % thành công khi ép lên bậc tiếp theo (dùng 2–5 viên).",
        valueType: "number",
        defaultValue: 20,
        unit: "%",
        min: 1,
        max: 100,
        step: 0.5,
    },
    {
        id: "gt:craft_lv5_orange_rate",
        key: "craft_lv5_orange_rate",
        category: "equip_upgrade",
        label: "Tỉ lệ rèn ra trang bị Cam (NL cấp 5)",
        description:
            "Khi chế tạo bằng nguyên liệu cấp 5, % cơ hội ra phẩm chất Cam (phần còn lại là Tím).",
        valueType: "number",
        defaultValue: 5,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:monster_heart_base_rate",
        key: "monster_heart_base_rate",
        category: "pet_wing_heart",
        label: "Ma Vật Tâm: tỉ lệ cơ bản mỗi Tâm",
        description:
            "Mỗi Ma Vật Tâm đưa vào dung hợp đóng góp bao nhiêu % tỉ lệ thành công (mặc định 20%/Tâm).",
        valueType: "number",
        defaultValue: 20,
        unit: "%",
        min: 1,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:monster_heart_jingshi_bonus",
        key: "monster_heart_jingshi_bonus",
        category: "pet_wing_heart",
        label: "Ma Vật Tâm: tỉ lệ cộng thêm từ Tinh Thạch",
        description:
            "Khi kích hoạt dùng Ma Tâm Tinh Thạch, cộng thêm bao nhiêu % tỉ lệ thành công.",
        valueType: "number",
        defaultValue: 20,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:wing_star_rates",
        key: "wing_star_rates",
        category: "pet_wing_heart",
        label: "Tỉ lệ lên Sao Cánh (0→10★)",
        description:
            "Tỉ lệ thành công (%) khi cường hóa sao Cánh với 5 đá mỗi lượt theo từng cấp sao.",
        valueType: "array",
        defaultValue: [100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30],
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
        arrayLabels: [
            "0★",
            "1★",
            "2★",
            "3★",
            "4★",
            "5★",
            "6★",
            "7★",
            "8★",
            "9★",
            "10★",
        ],
    },
    {
        id: "gt:wing_join_rates",
        key: "wing_join_rates",
        category: "pet_wing_heart",
        label: "Tỉ lệ dung hợp Cánh theo phẩm chất",
        description:
            "Tỉ lệ (%) hợp thành phẩm chất kế tiếp khi dung hợp Cánh từ bậc Trắng → Cam.",
        valueType: "array",
        defaultValue: [100, 80, 50, 30],
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
        arrayLabels: ["Trắng→Lục", "Lục→Lam", "Lam→Tím", "Tím→Cam"],
    },
    {
        id: "gt:wing_evo_crit_x5_rate",
        key: "wing_evo_crit_x5_rate",
        category: "pet_wing_heart",
        label: "Tiến hóa Cánh: tỉ lệ bạo kích x5 EXP",
        description:
            "Khi dùng Bùa bạo kích tiến hóa Cánh, % cơ hội nhận x5 EXP thay vì x2 EXP.",
        valueType: "number",
        defaultValue: 20,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:wing_feather_update_rates",
        key: "wing_feather_update_rates",
        category: "pet_wing_heart",
        label: "Nâng cấp Lông Vũ theo phẩm chất",
        description:
            "Tỉ lệ cơ bản (%) khi ghép 5 Lông Vũ cùng cấp thành Lông Vũ bậc kế tiếp.",
        valueType: "array",
        defaultValue: [100, 90, 75, 55],
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
        arrayLabels: ["Bậc 0", "Bậc 1", "Bậc 2", "Bậc 3+"],
    },
    {
        id: "gt:wing_feather_update_luck_bonus",
        key: "wing_feather_update_luck_bonus",
        category: "pet_wing_heart",
        label: "Nâng cấp Lông Vũ: bonus mỗi Bùa may mắn",
        description:
            "Phần trăm cộng thêm cho mỗi Bùa may mắn tiêu hao khi nâng cấp Lông Vũ.",
        valueType: "number",
        defaultValue: 5,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:wing_feather_mix_rate_normal",
        key: "wing_feather_mix_rate_normal",
        category: "pet_wing_heart",
        label: "Dung hợp Lông Vũ: tỉ lệ công thức thường",
        description:
            "Tỉ lệ thành công (%) mặc định khi dung hợp Lông Vũ theo công thức thông thường.",
        valueType: "number",
        defaultValue: 60,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:wing_feather_mix_rate_rare",
        key: "wing_feather_mix_rate_rare",
        category: "pet_wing_heart",
        label: "Dung hợp Lông Vũ: tỉ lệ công thức hiếm",
        description:
            "Tỉ lệ thành công (%) khi dung hợp công thức Lông Vũ kép/hiếm (có i3 > 0).",
        valueType: "number",
        defaultValue: 30,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:wing_feather_mix_luck_bonus",
        key: "wing_feather_mix_luck_bonus",
        category: "pet_wing_heart",
        label: "Dung hợp Lông Vũ: bonus mỗi Bùa may mắn",
        description:
            "Phần trăm cộng thêm cho mỗi Bùa may mắn khi dung hợp công thức Lông Vũ.",
        valueType: "number",
        defaultValue: 10,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:pet_equ_color_rates",
        key: "pet_equ_color_rates",
        category: "pet_wing_heart",
        label: "Tỉ lệ nâng phẩm trang bị Pet",
        description:
            "Tỉ lệ (%) nâng màu trang bị Pet từ Trắng → Lục → Lam → Tím → Cam.",
        valueType: "array",
        defaultValue: [80, 50, 30, 20],
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
        arrayLabels: ["Trắng→Lục", "Lục→Lam", "Lam→Tím", "Tím→Cam"],
    },
    {
        id: "gt:pet_catch_base_higher",
        key: "pet_catch_base_higher",
        category: "pet_wing_heart",
        label: "Bắt Pet: tỉ lệ nền khi hơn cấp quái",
        description:
            "Tỉ lệ nền (%) khi cấp nhân vật lớn hơn cấp quái (trước khi cộng bonus theo HP đã mất, vật phẩm và trừ điểm thiếu).",
        valueType: "number",
        defaultValue: 50,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:pet_catch_base_equal",
        key: "pet_catch_base_equal",
        category: "pet_wing_heart",
        label: "Bắt Pet: tỉ lệ nền khi bằng cấp quái",
        description:
            "Tỉ lệ nền (%) khi cấp nhân vật bằng cấp quái.",
        valueType: "number",
        defaultValue: 36,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:pet_catch_base_lower",
        key: "pet_catch_base_lower",
        category: "pet_wing_heart",
        label: "Bắt Pet: tỉ lệ nền khi thấp hơn cấp quái",
        description:
            "Tỉ lệ nền (%) khi cấp nhân vật thấp hơn cấp quái (trong ngưỡng cho phép tối đa 5 cấp).",
        valueType: "number",
        defaultValue: 5,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:pet_catch_deficit_penalty",
        key: "pet_catch_deficit_penalty",
        category: "pet_wing_heart",
        label: "Bắt Pet: mức trừ mỗi điểm thiếu độ khó",
        description:
            "Số % trừ đi cho mỗi điểm bắt còn thiếu so với độ khó catchable của quái (kết quả vẫn kẹp trong [5%, 95%]).",
        valueType: "number",
        defaultValue: 2,
        unit: "%",
        min: 0,
        max: 20,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:pet_catch_missing_hp_bonus",
        key: "pet_catch_missing_hp_bonus",
        category: "pet_wing_heart",
        label: "Bắt Pet: tỉ lệ cộng thêm tối đa theo HP mất",
        description:
            "Lượng % cộng thêm tối đa khi mục tiêu gần cạn máu (kết quả vẫn kẹp trong [5%, 95%]).",
        valueType: "number",
        defaultValue: 65,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:mount_feed_crit_rate",
        key: "mount_feed_crit_rate",
        category: "pet_wing_heart",
        label: "Nuôi Thú Cưỡi: tỉ lệ bạo kích +10 EXP",
        description:
            "Tỉ lệ (%) mỗi lần cho ăn nhận +10 EXP thay vì ngẫu nhiên 1–3 EXP.",
        valueType: "number",
        defaultValue: 5,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:exp_multiplier",
        key: "exp_multiplier",
        category: "server_combat",
        label: "Hệ số EXP toàn server",
        description:
            "Nhân trực tiếp toàn bộ EXP nhân vật (và phần EXP Pet chia theo nhân vật) nhận được sau trận đấu.",
        valueType: "number",
        defaultValue: 1,
        unit: "x",
        min: 0.1,
        max: 100,
        step: 0.1,
    },
    {
        id: "gt:drop_multiplier",
        key: "drop_multiplier",
        category: "server_combat",
        label: "Hệ số tỉ lệ rơi đồ toàn server",
        description:
            "Nhân tỉ lệ rơi đồ từ quái (data_tbl_creature_loot) và boss (data_tbl_boss_loot), trần 100%.",
        valueType: "number",
        defaultValue: 1,
        unit: "x",
        min: 0.1,
        max: 100,
        step: 0.1,
    },
    {
        id: "gt:gold_multiplier",
        key: "gold_multiplier",
        category: "server_combat",
        label: "Hệ số Bạc thưởng chiến đấu",
        description:
            "Nhân lượng Bạc khóa thưởng sau khi kết thúc thắng trận đấu PvE.",
        valueType: "number",
        defaultValue: 1,
        unit: "x",
        min: 0.1,
        max: 100,
        step: 0.1,
    },
    {
        id: "gt:worldboss_silver_rates",
        key: "worldboss_silver_rates",
        category: "server_combat",
        label: "World Boss: tỉ lệ cổ vũ bằng Bạc (Lv1→5)",
        description:
            "Tỉ lệ thành công (%) khi cổ vũ World Boss bằng Bạc theo cấp cổ vũ hiện tại.",
        valueType: "array",
        defaultValue: [100, 85, 65, 45, 25],
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
        arrayLabels: ["Lv0→1", "Lv1→2", "Lv2→3", "Lv3→4", "Lv4→5"],
    },
    {
        id: "gt:quest_drop_multiplier",
        key: "quest_drop_multiplier",
        category: "server_combat",
        label: "Hệ số rơi vật phẩm Nhiệm vụ",
        description:
            "Nhân tỉ lệ rơi (mặc định x5) khi người chơi đang nhận nhiệm vụ yêu cầu vật phẩm đó.",
        valueType: "number",
        defaultValue: 5,
        unit: "x",
        min: 1,
        max: 50,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:pet_exp_share_ratio",
        key: "pet_exp_share_ratio",
        category: "server_combat",
        label: "Hệ số chia EXP cho Pet xuất chiến",
        description:
            "Tỉ lệ EXP Pet nhận được so với EXP nhân vật sau trận thắng (mặc định 0.5 = 50%).",
        valueType: "number",
        defaultValue: 0.5,
        unit: "x",
        min: 0,
        max: 10,
        step: 0.05,
    },
    {
        id: "gt:encounter_rate_multiplier",
        key: "encounter_rate_multiplier",
        category: "server_combat",
        label: "Hệ số tần suất gặp quái trên map",
        description:
            "Nhân tỉ lệ gặp quái ngẫu nhiên khi di chuyển (đặt 0 để tắt gặp quái ngẫu nhiên tạm thời).",
        valueType: "number",
        defaultValue: 1,
        unit: "x",
        min: 0,
        max: 10,
        step: 0.1,
    },
    {
        id: "gt:encounter_max_rate",
        key: "encounter_max_rate",
        category: "server_combat",
        label: "Trần tỉ lệ gặp quái mỗi bước di chuyển",
        description:
            "Giới hạn tối đa xác suất gặp quái ở mỗi bước check (mặc định 75%).",
        valueType: "number",
        defaultValue: 75,
        unit: "%",
        min: 5,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:fairy_big_crit_rate",
        key: "fairy_big_crit_rate",
        category: "pet_wing_heart",
        label: "Tiên nữ: tỉ lệ bạo kích lớn (trả vàng)",
        description:
            "Nuôi tiên nữ bằng vàng, % cơ hội lên thẳng một cấp.",
        valueType: "number",
        defaultValue: 5,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:fairy_small_crit_rate",
        key: "fairy_small_crit_rate",
        category: "pet_wing_heart",
        label: "Tiên nữ: tỉ lệ bạo kích nhỏ",
        description:
            "Nuôi tiên nữ bằng bạc hoặc vàng, % cơ hội nhận gấp 10 điểm.",
        valueType: "number",
        defaultValue: 15,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "gt:pet_feather_rate_multiplier",
        key: "pet_feather_rate_multiplier",
        category: "pet_wing_heart",
        label: "Vũ hoá Pet: hệ số tỉ lệ thành công",
        description:
            "Nhân vào bảng tỉ lệ gốc của 27 bậc vũ hoá (12% đến 35%), tối đa 100%.",
        valueType: "number",
        defaultValue: 1,
        unit: "x",
        min: 0,
        max: 10,
        step: 0.1,
    },
    {
        id: "gt:dungeon_rare_box_rate",
        key: "dungeon_rare_box_rate",
        category: "loot_drop",
        label: "Phụ bản: tỉ lệ rương hiếm khi hoàn thành",
        description:
            "Áp dụng cho Kho Báu Sa Mạc, Lục Tiên và Mê Huyễn.",
        valueType: "number",
        defaultValue: 50,
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
]

export const DB_RATE_TABLE_DEFS: DbRateTableDef[] = [
    {
        id: "db:data_tbl_sublimation",
        table: "data_tbl_sublimation",
        category: "equip_upgrade",
        label: "Thăng Hoa Trang bị",
        description: "Tỉ lệ (%) thành công thăng hoa trang bị theo từng bậc ID.",
        pkColumn: "id",
        rateColumn: "rate",
        displayColumns: ["id", "element_num", "item_num1", "item_num2", "rate"],
        searchableTextColumns: [],
        searchableIntColumns: ["element_num"],
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "db:data_tbl_recipe_plan",
        table: "data_tbl_recipe_plan",
        category: "equip_upgrade",
        label: "Công thức Rèn Trang bị",
        description:
            "Tỉ lệ ra các bậc phẩm chất (st) theo từng recipe_id khi chế tạo trang bị.",
        pkColumn: "id",
        rateColumn: "rate",
        displayColumns: ["id", "recipe_id", "st", "num", "p", "rate"],
        searchableTextColumns: [],
        searchableIntColumns: ["recipe_id", "st"],
        itemLookupColumn: "recipe_id",
        unit: "%",
        min: 0,
        max: 200,
        step: 1,
    },
    {
        id: "db:data_tbl_deco_hole",
        table: "data_tbl_deco_hole",
        category: "equip_upgrade",
        label: "Lỗ Trang trí / Khảm",
        description:
            "Tỉ lệ thành công (%) mở/nâng cấp ô lỗ trang trí theo vị trí và cấp.",
        pkColumn: "id",
        rateColumn: "rate",
        displayColumns: ["id", "position", "level", "target_type", "cost_sil", "rate"],
        searchableTextColumns: [],
        searchableIntColumns: ["position", "level", "target_type"],
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
    },
    {
        id: "db:data_tbl_artifact",
        table: "data_tbl_artifact",
        category: "equip_upgrade",
        label: "Thần Binh (Artifact)",
        description: "Tỉ lệ (%) nâng cấp từng bậc Thần Binh.",
        pkColumn: "id",
        rateColumn: "rate",
        displayColumns: ["id", "tid", "level", "item_num", "spirit_num", "rate"],
        searchableTextColumns: [],
        searchableIntColumns: ["tid", "level"],
        itemLookupColumn: "tid",
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
    },
    {
        id: "db:data_tbl_awakening",
        table: "data_tbl_awakening",
        category: "equip_upgrade",
        label: "Thức Tỉnh (Awakening)",
        description: "Tỉ lệ (%) thức tỉnh nhân vật / trang bị theo từng cấp.",
        pkColumn: "id",
        rateColumn: "rate",
        displayColumns: ["id", "name", "req_level", "item_num", "money", "rate"],
        searchableTextColumns: ["name"],
        searchableIntColumns: ["req_level"],
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
    },
    {
        id: "db:data_tbl_sublimation_pet",
        table: "data_tbl_sublimation_pet",
        category: "pet_wing_heart",
        label: "Thăng Hoa Trang bị Pet",
        description: "Tỉ lệ (%) thành công thăng hoa trang bị Pet theo bậc.",
        pkColumn: "id",
        rateColumn: "rate",
        displayColumns: ["id", "element_num", "item_num1", "item_num2", "rate"],
        searchableTextColumns: [],
        searchableIntColumns: ["element_num"],
        unit: "%",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "db:data_tbl_mount",
        table: "data_tbl_mount",
        category: "pet_wing_heart",
        label: "Thú Cưỡi (add_rate)",
        description:
            "Điểm may mắn cộng thêm (add_rate) và tỉ lệ tiến giai ở bảng Thú Cưỡi.",
        pkColumn: "id",
        rateColumn: "add_rate",
        displayColumns: ["id", "type", "level", "exp", "item_num", "add_rate"],
        searchableTextColumns: [],
        searchableIntColumns: ["type", "level"],
        unit: "điểm",
        min: 0,
        max: 100,
        step: 1,
        isInteger: true,
    },
    {
        id: "db:data_tbl_creature_loot",
        table: "data_tbl_creature_loot",
        category: "loot_drop",
        label: "Rơi đồ từ Quái",
        description:
            "Thang gốc 50.000 (rate / 500 = %). Đã loại trừ hoàn toàn bảng túi quà Tab 2.",
        pkColumn: "id",
        rateColumn: "rate",
        displayColumns: ["id", "cid", "item_id", "type", "qty_min", "qty_max", "rate"],
        searchableTextColumns: [],
        searchableIntColumns: ["cid", "item_id", "type"],
        itemLookupColumn: "item_id",
        creatureLookupColumn: "cid",
        unit: "/50000",
        percentDivisor: 500,
        min: 0,
        max: 50000,
        step: 100,
        isInteger: true,
    },
    {
        id: "db:data_tbl_boss_loot",
        table: "data_tbl_boss_loot",
        category: "loot_drop",
        label: "Rơi đồ từ Boss",
        description:
            "Thang gốc 50.000 (rate / 500 = %). Áp dụng cho Boss sự kiện và Boss ngày.",
        pkColumn: "id",
        rateColumn: "rate",
        displayColumns: [
            "id",
            "boss_nid",
            "item_id",
            "type",
            "qty_min",
            "qty_max",
            "tier_filter",
            "source_filter",
            "rate",
        ],
        searchableTextColumns: ["tier_filter", "source_filter", "notes"],
        searchableIntColumns: ["boss_nid", "item_id"],
        itemLookupColumn: "item_id",
        creatureLookupColumn: "boss_nid",
        unit: "/50000",
        percentDivisor: 500,
        min: 0,
        max: 50000,
        step: 100,
        isInteger: true,
    },
    {
        id: "db:data_tbl_plan",
        table: "data_tbl_plan",
        category: "loot_drop",
        label: "Bảng Loot Sự kiện / Quay thưởng (data_tbl_plan)",
        description:
            "Trọng số / xác suất r (cột r) cho các vòng quay, sự kiện, mê cung & hoạt động (không gồm box_items).",
        pkColumn: "id",
        rateColumn: "r",
        displayColumns: ["id", "p", "ii", "t", "n", "q", "st", "r"],
        searchableTextColumns: ["st"],
        searchableIntColumns: ["p", "ii", "t"],
        itemLookupColumn: "ii",
        unit: "weight",
        min: 0,
        max: 50000,
        step: 1,
    },
    {
        id: "db:data_tbl_maze",
        table: "data_tbl_maze",
        category: "loot_drop",
        label: "Sự kiện Mê Cung",
        description: "Trọng số / tỉ lệ xuất hiện từng sự kiện trong Mê Cung.",
        pkColumn: "id",
        rateColumn: "rate",
        displayColumns: ["id", "name", "min", "max", "description", "rate"],
        searchableTextColumns: ["name", "description"],
        searchableIntColumns: [],
        unit: "weight",
        min: 0,
        max: 1000,
        step: 1,
    },
    {
        id: "db:data_tbl_map",
        table: "data_tbl_map",
        category: "server_combat",
        label: "Tỉ lệ gặp quái theo Bản đồ",
        description:
            "Cột basic_battle_rate trên thang 1000 (/ 10 = % gốc, sau đó nhân hệ số encounter_rate_multiplier).",
        pkColumn: "id",
        rateColumn: "basic_battle_rate",
        displayColumns: ["id", "name", "level", "safe_flag", "exp_multi", "basic_battle_rate"],
        searchableTextColumns: ["name"],
        searchableIntColumns: ["level"],
        unit: "/1000",
        percentDivisor: 10,
        min: 0,
        max: 1000,
        step: 10,
    },
]

const TUNING_BY_KEY = new Map(GAME_TUNING_RATE_DEFS.map(d => [d.key, d]))
const DB_TABLE_BY_NAME = new Map(DB_RATE_TABLE_DEFS.map(d => [d.table, d]))

export function getGameTuningRateDef(key: string): GameTuningRateDef | undefined {
    return TUNING_BY_KEY.get(key)
}

export function getDbRateTableDef(table: string): DbRateTableDef | undefined {
    if (EXCLUDED_RATE_TABLES.has(table)) {
        return undefined
    }
    return DB_TABLE_BY_NAME.get(table)
}
