UPDATE data.data_tbl_stat_feature
SET target_scope = 'pet',
    bonus_ready = 1,
    enable = 1
WHERE feature_key IN ('prs', 'active_pet', 'contract_pet', 'pet_talent', 'pet_stone');

INSERT INTO data.data_tbl_stat_feature (
    id,
    feature_key,
    name,
    target_scope,
    config_table,
    state_table,
    state_key,
    panel_key,
    primary_rpc,
    primary_callback,
    bonus_strategy,
    bonus_ready,
    enable,
    note
)
VALUES (
    22,
    'pet_guard',
    'Chiến Thú Hộ Vệ',
    'pet',
    'data.data_tbl_pet_guard',
    'player.character_feature_states',
    'pet_guard_data',
    'PANEL_PETGUARD',
    'getPetGuardData',
    'onUpdatePetGuardData',
    'pet_guard_grid',
    1,
    1,
    'FIX_35: 1-based lvData (outer 1..5, inner 1..30) boosting slot 0 and slots 1..4 pets.'
)
ON CONFLICT (feature_key) DO UPDATE SET
    name = EXCLUDED.name,
    target_scope = EXCLUDED.target_scope,
    config_table = EXCLUDED.config_table,
    state_table = EXCLUDED.state_table,
    state_key = EXCLUDED.state_key,
    panel_key = EXCLUDED.panel_key,
    primary_rpc = EXCLUDED.primary_rpc,
    primary_callback = EXCLUDED.primary_callback,
    bonus_strategy = EXCLUDED.bonus_strategy,
    bonus_ready = EXCLUDED.bonus_ready,
    enable = EXCLUDED.enable,
    note = EXCLUDED.note;
