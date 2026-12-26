set check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.set_character_max_vigor (
  p_character_id bigint,
  p_max_vigor    integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
WITH upd AS (
    UPDATE "player"."character_resources"
    SET "max_vigor" = p_max_vigor
    WHERE "character_id" = p_character_id
    RETURNING 1
)
SELECT EXISTS (SELECT 1 FROM upd);
$function$;

REVOKE ALL ON FUNCTION "player"."set_character_max_vigor"(bigint, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."set_character_max_vigor"(bigint, integer) TO "service_role";
