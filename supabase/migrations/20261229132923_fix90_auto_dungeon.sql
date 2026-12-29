SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.has_cleared_dungeon (
  p_character_id   bigint,
  p_dungeon        text,
  p_min_difficulty integer
)
  RETURNS boolean
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select exists (
    select 1
    from "player"."instance_run_members" m
    join "player"."instance_runs" r on r."id" = m."run_id"
    where m."character_id" = p_character_id
      and r."dungeon" = p_dungeon
      and m."reward_state" <> 'none'
      and (p_min_difficulty <= 0 or r."difficulty" >= p_min_difficulty)
  );
$function$;

CREATE OR REPLACE FUNCTION player.release_auto_dungeon (
  p_character_id bigint,
  p_dungeon      text,
  p_day          date
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with "del" as (
    delete from "player"."instance_daily_rewards"
    where "character_id" = p_character_id
      and "dungeon" = p_dungeon
      and "day" = p_day
      and "run_id" = 0
    returning 1
  )
  select exists (select 1 from "del");
$function$;

CREATE OR REPLACE FUNCTION player.reserve_auto_dungeon (
  p_character_id bigint,
  p_dungeon      text,
  p_day          date
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with "ins" as (
    insert into "player"."instance_daily_rewards" ("character_id", "dungeon", "day", "run_id")
    values (p_character_id, p_dungeon, p_day, 0)
    on conflict ("character_id", "dungeon", "day") do nothing
    returning 1
  )
  select exists (select 1 from "ins");
$function$;

REVOKE ALL ON FUNCTION "player"."has_cleared_dungeon"(bigint, text, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."has_cleared_dungeon"(bigint, text, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."release_auto_dungeon"(bigint, text, date) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."release_auto_dungeon"(bigint, text, date) TO "service_role";

REVOKE ALL ON FUNCTION "player"."reserve_auto_dungeon"(bigint, text, date) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."reserve_auto_dungeon"(bigint, text, date) TO "service_role";
