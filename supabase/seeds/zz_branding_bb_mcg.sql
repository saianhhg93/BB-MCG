-- BB MCG Branding Seed (FEAT_12)
-- Safe idempotent branding updates for channel names, login banner, headline, and repeating notices.

UPDATE public.gateway_config
SET name = 'BB MCG - Kênh ' || (id + 1)
WHERE id IN (0, 1, 2);

INSERT INTO public.server_settings (key, value, description)
VALUES ('announcement_banner', '"Chào mừng bạn đến với BB MCG!"'::jsonb, 'Banner shown on login (empty = none)')
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value;

INSERT INTO public.gm_settings (key, value, description)
VALUES
  ('headline', '"BB MCG — Vua Pháp Thuật"'::jsonb, 'Global headline string returned by getHeadline'),
  ('repeat_sys_msgs', '[{"t": 300, "end": 0, "msg": "Chào mừng bạn đến với BB MCG!", "info": "Chào mừng bạn đến với BB MCG!", "interval": 300}]'::jsonb, 'Repeating system notices pushed by getRepeatSysMsg')
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value;
