-- FIX_31A: Repair Mojibake UTF-8 strings in public.gm_settings and disable duplicate PANEL_ANNIVERSARY activity slots (70, 73).
INSERT INTO public.gm_settings (key, value, description)
VALUES
  ('headline', '"BB MCG — Vua Pháp Thuật"'::jsonb, 'Global headline string returned by getHeadline'),
  ('repeat_sys_msgs', '[{"t": 300, "end": 0, "msg": "Chào mừng bạn đến với BB MCG!", "info": "Chào mừng bạn đến với BB MCG!", "interval": 300}]'::jsonb, 'Repeating system notices pushed by getRepeatSysMsg')
ON CONFLICT (key) DO UPDATE SET
  value = EXCLUDED.value,
  description = EXCLUDED.description;

UPDATE data.data_tbl_activity
SET enable = false
WHERE id IN (70, 73);
