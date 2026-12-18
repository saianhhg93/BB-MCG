-- FIX_26 / FEAT_14: Rename channels to BB MCG [N] across existing runtime gateway_config rows.
UPDATE public.gateway_config
SET name = 'BB MCG ' || (id + 1)
WHERE id IN (0, 1, 2)
   OR name ILIKE 'Vibe%'
   OR name ILIKE 'Channel %'
   OR name LIKE 'BB MCG - Kênh %';
