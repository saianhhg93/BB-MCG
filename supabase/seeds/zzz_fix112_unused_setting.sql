-- FIX_112: pet_catch_base_rate was replaced by pet_catch_base_higher, _equal and _lower. The server no longer reads it,
-- so it only misled whoever changed it in the dashboard.
BEGIN;

DELETE FROM public.game_tuning WHERE key = 'pet_catch_base_rate';

COMMIT;
