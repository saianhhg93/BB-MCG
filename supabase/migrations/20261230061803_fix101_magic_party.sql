SET local check_function_bodies = off;

CREATE TABLE "player"."magic_party_claims" (
  "board"        text   NOT NULL,
  "period"       date   NOT NULL,
  "character_id" bigint NOT NULL,
  CONSTRAINT "magic_party_claims_pkey" PRIMARY KEY (board, period, character_id)
);

ALTER TABLE "player"."magic_party_claims"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."magic_party_games" (
  "day"          date                     NOT NULL,
  "character_id" bigint                   NOT NULL,
  "game"         text                     NOT NULL,
  "state"        jsonb                    NOT NULL,
  "points"       integer                  NOT NULL DEFAULT 0,
  "done_at"      timestamp with time zone,
  CONSTRAINT "magic_party_games_pkey" PRIMARY KEY (day, character_id, game)
);

ALTER TABLE "player"."magic_party_games"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.magic_party_board (
  p_from  date,
  p_to    date,
  p_limit integer
)
  RETURNS TABLE (
    character_id bigint,
    name         text,
    points       integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select g."character_id", coalesce(max(c."name"), '')::text, sum(g."points")::integer
  from "player"."magic_party_games" g left join "player"."characters" c on c."id" = g."character_id"
  where g."day" between p_from and p_to and g."done_at" is not null and g."points" > 0
  group by g."character_id"
  order by 3 desc, max(g."done_at"), 1
  limit p_limit;
$function$;

CREATE OR REPLACE FUNCTION player.magic_party_claim (
  p_board        text,
  p_period       date,
  p_character_id bigint,
  p_taken        boolean
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with taken as (
    insert into "player"."magic_party_claims" ("board", "period", "character_id") select p_board, p_period, p_character_id where p_taken
    on conflict do nothing returning 1
  ), given_back as (
    delete from "player"."magic_party_claims" where not p_taken and "board" = p_board and "period" = p_period and "character_id" = p_character_id
    returning 1
  )
  select exists (select 1 from taken union all select 1 from given_back);
$function$;

CREATE OR REPLACE FUNCTION player.magic_party_finish (
  p_day          date,
  p_character_id bigint,
  p_game         text,
  p_points       integer,
  p_over         boolean
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with done as (
    update "player"."magic_party_games" g set "points" = p_points, "done_at" = case when p_over then pg_catalog.clock_timestamp() end
    where g."day" = p_day and g."character_id" = p_character_id and g."game" = p_game and p_over = (g."done_at" is null)
    returning 1
  )
  select exists (select 1 from done);
$function$;

CREATE OR REPLACE FUNCTION player.magic_party_load (
  p_day          date,
  p_character_id bigint,
  p_game         text
)
  RETURNS TABLE (
    state   jsonb,
    points  integer,
    is_over boolean
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select g."state", g."points", g."done_at" is not null from "player"."magic_party_games" g
  where g."day" = p_day and g."character_id" = p_character_id and g."game" = p_game;
$function$;

CREATE OR REPLACE FUNCTION player.magic_party_save (
  p_day          date,
  p_character_id bigint,
  p_game         text,
  p_state        jsonb
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with saved as (
    insert into "player"."magic_party_games" as g ("day", "character_id", "game", "state") values (p_day, p_character_id, p_game, p_state)
    on conflict ("day", "character_id", "game") do update set "state" = excluded."state" where g."done_at" is null
    returning 1
  )
  select exists (select 1 from saved);
$function$;
