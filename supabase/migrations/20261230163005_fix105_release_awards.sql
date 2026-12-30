SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.release_flop_pass_rank_award (
  p_season  text,
  p_char_id bigint
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with upd as (
        update "player"."flop_pass_rankings" set award_claimed = false, updated_at = pg_catalog.now()
        where season_key = p_season and character_id = p_char_id and award_claimed
        returning 1)
    select exists(select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.release_magic_king_award (
  p_season  text,
  p_char_id bigint
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with upd as (
        update "player"."magic_king_entries" set award_claimed = false, updated_at = pg_catalog.now()
        where season_key = p_season and character_id = p_char_id and award_claimed
        returning 1)
    select exists(select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.release_minigame_rank_award (
  p_game_key text,
  p_season   text,
  p_char_id  bigint
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with upd as (
        update "player"."minigame_rankings" set award_claimed = false, updated_at = pg_catalog.now()
        where game_key = p_game_key and season_key = p_season and character_id = p_char_id and award_claimed
        returning 1)
    select exists(select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.release_world_boss_award (
  p_event_date date,
  p_char_id    bigint
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with upd as (
        update "player"."world_boss_progress" set award_claimed = false, updated_at = pg_catalog.now()
        where event_date = p_event_date and character_id = p_char_id and award_claimed
        returning 1)
    select exists(select 1 from upd);
$function$;
