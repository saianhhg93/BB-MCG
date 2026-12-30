SET local check_function_bodies = off;

CREATE TABLE "player"."asura_fighters" (
  "contest"      date    NOT NULL,
  "character_id" bigint  NOT NULL,
  "arena"        integer NOT NULL,
  "side"         integer NOT NULL,
  "score"        integer NOT NULL DEFAULT 0,
  "pvp"          integer NOT NULL DEFAULT 0,
  "result_taken" boolean NOT NULL DEFAULT false,
  "rank_taken"   boolean NOT NULL DEFAULT false,
  CONSTRAINT "asura_fighters_pkey" PRIMARY KEY (contest, character_id)
);

ALTER TABLE "player"."asura_fighters"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."asura_matches" (
  "contest" date    NOT NULL,
  "arena"   integer NOT NULL,
  "state"   jsonb,
  "winner"  integer,
  CONSTRAINT "asura_matches_pkey" PRIMARY KEY (contest, arena)
);

ALTER TABLE "player"."asura_matches"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.asura_claim (
  p_contest      date,
  p_character_id bigint,
  p_by_rank      boolean,
  p_taken        boolean
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with claimed as (
    update "player"."asura_fighters" set
      "rank_taken" = case when p_by_rank then p_taken else "rank_taken" end,
      "result_taken" = case when p_by_rank then "result_taken" else p_taken end
    where "contest" = p_contest and "character_id" = p_character_id and p_taken is distinct from (case when p_by_rank then "rank_taken" else "result_taken" end)
    returning 1
  )
  select exists (select 1 from claimed);
$function$;

CREATE OR REPLACE FUNCTION player.asura_finish (
  p_contest date,
  p_arena   integer,
  p_winner  integer,
  p_state   jsonb
)
  RETURNS integer
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."asura_matches" m set "winner" = coalesce(m."winner", p_winner), "state" = case when m."winner" is null then p_state else m."state" end
  where m."contest" = p_contest and m."arena" = p_arena
  returning m."winner";
$function$;

CREATE OR REPLACE FUNCTION player.asura_list_fighters (
  p_contest date
)
  RETURNS TABLE (
    character_id bigint,
    name         text,
    arena        integer,
    side         integer,
    score        integer,
    pvp          integer,
    place        integer,
    result_taken boolean,
    rank_taken   boolean
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select f."character_id", coalesce(c."name", '')::text, f."arena", f."side", f."score", f."pvp",
    (rank() over (partition by f."arena" order by f."score" desc))::integer, f."result_taken", f."rank_taken"
  from "player"."asura_fighters" f left join "player"."characters" c on c."id" = f."character_id"
  where f."contest" = p_contest
  order by 3, 5 desc, 6 desc, 1;
$function$;

CREATE OR REPLACE FUNCTION player.asura_list_matches (
  p_contest date
)
  RETURNS TABLE (
    arena  integer,
    state  jsonb,
    winner integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select m."arena", m."state", coalesce(m."winner", 0) from "player"."asura_matches" m where m."contest" = p_contest order by 1;
$function$;

CREATE OR REPLACE FUNCTION player.asura_open (
  p_contest  date,
  p_arena    integer,
  p_fighters jsonb
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with opened as (
    insert into "player"."asura_matches" ("contest", "arena") values (p_contest, p_arena)
    on conflict ("contest", "arena") do nothing returning 1
  ), placed as (
    insert into "player"."asura_fighters" ("contest", "character_id", "arena", "side")
    select p_contest, f."id", p_arena, f."side" from pg_catalog.jsonb_to_recordset(p_fighters) as f("id" bigint, "side" integer)
    where exists (select 1 from opened)
    on conflict ("contest", "character_id") do nothing
  )
  select exists (select 1 from opened);
$function$;

CREATE OR REPLACE FUNCTION player.asura_save (
  p_contest date,
  p_arena   integer,
  p_state   jsonb
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."asura_matches" set "state" = p_state where "contest" = p_contest and "arena" = p_arena and "winner" is null;
$function$;

CREATE OR REPLACE FUNCTION player.asura_score (
  p_contest      date,
  p_character_id bigint,
  p_points       integer,
  p_pvp          integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with scored as (
    update "player"."asura_fighters" f set "score" = f."score" + p_points, "pvp" = f."pvp" + p_pvp
    where f."contest" = p_contest and f."character_id" = p_character_id
      and exists (select 1 from "player"."asura_matches" m where m."contest" = f."contest" and m."arena" = f."arena" and m."winner" is null)
    returning 1
  )
  select exists (select 1 from scored);
$function$;
