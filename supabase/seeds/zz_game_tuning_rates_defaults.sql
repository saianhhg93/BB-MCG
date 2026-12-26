-- Default game rate & probability tuning rows in public.game_tuning (FEAT_13).
-- Safe idempotent seed: inserts only missing keys so admin customizations remain intact.

INSERT INTO public.game_tuning (key, value, category, description)
VALUES
  ('equip_star_rates', '[100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30]'::jsonb, 'rates', 'Ti le thanh cong cuong hoa Sao trang bi tu 0->1* den 10* (5 vien, %)'),
  ('jewel_upgrade_base_rate', '20'::jsonb, 'rates', 'Ti le co ban moi vien ngoc khi dung hop/nang cap ngoc (%)'),
  ('craft_lv5_orange_rate', '5'::jsonb, 'rates', 'Ti le ra pham chat Cam khi che tao bang nguyen lieu cap 5 (%)'),
  ('monster_heart_base_rate', '20'::jsonb, 'rates', 'Ti le co ban moi vien khi dung hop Ma Vat Tam (%)'),
  ('monster_heart_jingshi_bonus', '20'::jsonb, 'rates', 'Ti le cong them khi dung Tinh Thach ho tro dung hop Ma Vat Tam (%)'),
  ('wing_star_rates', '[100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30]'::jsonb, 'rates', 'Ti le thanh cong nang sao Canh tu 0* den 10* (5 vien, %)'),
  ('wing_join_rates', '[100, 80, 50, 30]'::jsonb, 'rates', 'Ti le thanh cong dung hop Canh theo pham chat tu Trang den Cam (%)'),
  ('wing_evo_crit_x5_rate', '20'::jsonb, 'rates', 'Ti le bao kich x5 kinh nghiem khi tien hoa Canh dung bua bao kich (%)'),
  ('wing_feather_update_rates', '[100, 90, 75, 55]'::jsonb, 'rates', 'Ti le co ban nang cap Long Vu theo bac pham chat (%)'),
  ('wing_feather_update_luck_bonus', '5'::jsonb, 'rates', 'Ti le cong them moi bua may man khi nang cap Long Vu (%)'),
  ('wing_feather_mix_rate_normal', '60'::jsonb, 'rates', 'Ti le co ban dung hop Long Vu cong thuc thuong (%)'),
  ('wing_feather_mix_rate_rare', '30'::jsonb, 'rates', 'Ti le co ban dung hop Long Vu cong thuc hiem (%)'),
  ('wing_feather_mix_luck_bonus', '10'::jsonb, 'rates', 'Ti le cong them moi bua may man khi dung hop Long Vu (%)'),
  ('pet_equ_color_rates', '[80, 50, 30, 20]'::jsonb, 'rates', 'Ti le tang pham chat trang bi Pet tu Trang den Tim (%)'),
  ('pet_catch_base_higher', '50'::jsonb, 'rates', 'Ti le nen khi bat Pet co cap thap hon nhan vat (%)'),
  ('pet_catch_base_equal', '36'::jsonb, 'rates', 'Ti le nen khi bat Pet bang cap nhan vat (%)'),
  ('pet_catch_base_lower', '5'::jsonb, 'rates', 'Ti le nen khi bat Pet cao hon nhan vat toi da 5 cap (%)'),
  ('pet_catch_missing_hp_bonus', '65'::jsonb, 'rates', 'Ti le cong them toi da theo luong mau da mat cua Pet (%)'),
  ('pet_catch_deficit_penalty', '2'::jsonb, 'rates', 'Muc tru ti le (%) cho moi diem bat con thieu so voi catchable'),
  ('mount_feed_crit_rate', '5'::jsonb, 'rates', 'Ti le bao kich +10 EXP moi lan cho Thu Cuoi an (%)'),
  ('worldboss_silver_rates', '[100, 85, 65, 45, 25]'::jsonb, 'rates', 'Ti le co vu bang Bac World Boss tu cap 1 den cap 5 (%)'),
  ('quest_drop_multiplier', '5'::jsonb, 'rates', 'He so nhan ti le roi vat pham nhiem vu khi dang lam Q (x)'),
  ('pet_exp_share_ratio', '0.5'::jsonb, 'rates', 'Ti le chia se EXP cho Pet tham chien sau tran dau (x)'),
  ('encounter_rate_multiplier', '1.0'::jsonb, 'rates', 'He so nhan tan suat gap quai ngau nhien khi di chuyen (x)'),
  ('encounter_max_rate', '75'::jsonb, 'rates', 'Gioi han tran ti le gap quai moi buoc di chuyen (%)')
ON CONFLICT (key) DO NOTHING;
