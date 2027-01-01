SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.clear_character_currencies (
  p_character_id bigint,
  p_types        integer[]
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with upd as (
        update "player"."character_currencies"
        set amount = 0, updated_at = now()
        where character_id = p_character_id and currency_type = any (p_types) and season = 0 and amount <> 0
        returning 1
    )
    select exists (select 1 from upd);
$function$;

REVOKE ALL ON FUNCTION "player"."clear_character_currencies"(bigint, integer[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."clear_character_currencies"(bigint, integer[]) TO "service_role";
