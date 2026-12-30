export type ItemSourceType = "item" | "equipment"

export type GameItemRecord = {
    id: number
    name: string | null
    description: string | null
    info?: string | null
    color: number
    color_code?: number | null
    req_level: number
    req_class?: string | null
    price: number
    gold: number
    honor?: number | null
    t?: number
    type?: number
    kind: number
    use_type?: number
    prop_type?: number
    propl_num?: number
    i1?: number
    i2?: number
    i3?: number
    n1?: number
    n2?: number
    n3?: number
    stack_max?: number
    bind_type?: number | null
    tradable?: number
    skill_id?: number
    position?: number
    endure_max?: number
    hole_num?: number
    main_prop1?: number
    main_prop_num1?: number
    main_prop2?: number
    main_prop_num2?: number
    prop1?: number
    prop_num1?: number
    prop2?: number
    prop_num2?: number
    item_level?: number
    icon_code?: number
    res_code?: number | null
    bright_code?: number
}

export type BoxSummary = {
    id: number
    name: string | null
    description: string | null
    type: number
    kind: number
    use_type: number
    color: number
    icon_code?: number
    res_code?: number | null
    i1: number
    i2: number
    i3: number
    t: number
    awardCount: number
    i1ItemName?: string | null
}

export type BoxAwardRecord = {
    id: number
    itemId: number
    awardId: number
    awardName: string
    awardIconCode?: number
    type: number
    typeName: string
    count: number
    rate: number
    quality: number
    preNameType: number
    guaranteed: boolean
    durationDays: number
    payload: Record<string, unknown>
}

export type SkillRecord = {
    id: number
    name: string | null
    description: string | null
    info: string | null
    type: number
    kind: number
    level: number
    req_level: number
    req_class: string | null
    use_mp: number
    use_sp: number
    use_hp: number
    exp_skill: number
    dex_skill: number
    attack_num: number
    multi_attack: number
    area_attack: number
    target_type: number
    target_num: number
    buff_id: number
    buff_name?: string
    buff_icon_code?: number
    buff_rate: number
    buff_round: number | null
    price: number
    element?: number
    use_env?: number
    icon_code: number
    front_eff_id: number
    attack_eff_id: number
    skill_eff_id: number
    bullet_id: number
}

export type CreatureRecord = {
    id: number
    name: string | null
    msg: string | null
    element: number
    color_code: number
    q_level: number
    grow_base: number
    use_lv: number
    life: number
    catchable: number
    is_bind: number
    att_stamina: number
    att_strength: number
    att_agility: number
    att_intelligence: number
    att_energy: number
    att_luck: number
    apt_stamina: number
    apt_strength: number
    apt_agility: number
    apt_intelligence: number
    apt_energy: number
    prop_hit: number
    prop_dodge: number
    prop_critical: number
    prop_speed: number
    prop_combo: number
    prop_counter: number
    prop_defy: number
    prop_reborn: number
    skill: string | null
    icon_code: number
    res_code: number
    bright_code: number
}

export type CreatureSkillRecord = {
    id: number
    cid: number
    sid: number
    position: number | null
    skillName: string
    skillDescription: string
    useMp: number
    iconCode?: number
}

export type TitleBuffRecord = {
    id: number
    name: string | null
    description: string | null
    icon_code?: number
    effect_time: number
    percent_flag: number
    prop1: number
    prop_num1: number
    prop2: number
    prop_num2: number
    prop3: number
    prop_num3: number
    prop4: number
    prop_num4: number
}

export type TitleRecord = {
    id: number
    n: string | null
    i: string | null
    a: string | null
    b: number
    buff_id: number | null
    effectiveBuffId: number
    k: number
    l: number
    s: number
    t: number
    buff: TitleBuffRecord | null
}

export type CharacterRow = {
    id: number
    account_id: string
    username: string
    name: string
    class_id: number
    gender: number
    map_id: number
    gm_level: number
    vip_type: number
    online: boolean
    channelId: number | null
    progression: {
        level: number
        experience: number
        class_rank: number
        rebirth_level: number
        soul_level: number
    } | null
    wallet: {
        gold: number
        gold_bind: number
        money: number
        money_bind: number
        honor: number
    } | null
    resources: {
        move_points: number
        max_move_points: number
        activity_points: number
        max_activity_points: number
        vigor: number
        max_vigor: number
        bag_slots: number
        bank_slots: number
        pet_slots: number
    } | null
    attributes: {
        attr_points: number
        current_hp: number
        current_mp: number
        current_sp: number
        strength: number
        agility: number
        stamina: number
        intelligence: number
        spirit: number
    } | null
}

export type DeletedBackupItem = {
    backupId: string
    deletedAt: string
    entityType:
        | "item"
        | "equipment"
        | "box"
        | "skill"
        | "creature"
        | "title"
        | "shop"
        | "shop_slot"
        | "credit"
    table: string
    id: number
    name: string
    relatedTable?: string
    relatedRows?: Array<Record<string, unknown>>
}

export type OverrideSummary = {
    filePath: string
    overrideCount: number
    updatedAt: string | null
    exists: boolean
}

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

export type RateTuningItem = {
    id: string
    key: string
    category: RateCategoryId
    sourceType: "game_tuning"
    sourceName: string
    label: string
    description: string
    valueType: "number" | "array"
    currentValue: number | number[]
    defaultValue: number | number[]
    isModified: boolean
    unit: string
    min: number
    max: number
    step: number
    isInteger?: boolean
    arrayLabels?: string[]
    updatedAt?: string | null
}

export type RateDbTableSummary = {
    id: string
    table: string
    category: RateCategoryId
    sourceType: "db_table"
    sourceName: string
    label: string
    description: string
    pkColumn: string
    rateColumn: string
    displayColumns: string[]
    unit: string
    percentDivisor?: number
    min: number
    max: number
    step: number
    isInteger?: boolean
    rowCount: number
}

export type RateDbRowRecord = Record<string, unknown> & {
    _itemName?: string | null
    _creatureName?: string | null
}

export type ShopSourceTable = "data_tbl_shop" | "data_tbl_credit"

export type ShopCategory = "NPC" | "Vàng" | "VIP" | "Điểm" | "Khác"

export type ShopSummary = {
    source_table: ShopSourceTable
    shop_id: number
    name: string
    shop_type: number
    category: ShopCategory
    is_enabled: boolean
    slot_count: number
    active_slot_count: number
    sale_slot_count: number
    npc_names: string
    currency_summary: string
}

export type ShopSlotRecord = {
    id: number
    source_table: "data_tbl_shop_slot" | "data_tbl_credit"
    shop_id: number
    tab: number
    position: number
    type: number
    item_id: number
    item_name: string | null
    item_description: string
    icon_code: number
    quality: number
    currency_kind: string
    currency_label: string
    currency_type: number
    price: number
    money: number
    gold: number
    point: number
    p_type1: number
    p_num1: number
    p_type2: number
    p_num2: number
    price_all: number
    amount: number
    sale: number
    gt: number
    r: number
    bind: number
    limit_type: number
    limit_num: number
    is_enabled: boolean
    sale_price: number | null
    sale_start_at: string | null
    sale_end_at: string | null
    sale_active_now: boolean
    effective_price: number
}
