INSERT INTO public.gm_settings (key, value, description)
VALUES
  ('repeat_sys_msgs', '[{"info":"Chào mừng bạn đến với Magic Campus Online!","t":300,"end":0,"msg":"Chào mừng bạn đến với Magic Campus Online!","interval":300}]'::jsonb, 'Repeating system notices pushed by getRepeatSysMsg'),
  ('headline', '""'::jsonb, 'Global headline string returned by getHeadline')
ON CONFLICT (key) DO UPDATE SET
  value = EXCLUDED.value,
  description = EXCLUDED.description;
