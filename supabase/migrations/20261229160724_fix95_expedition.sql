SET local check_function_bodies = off;

CREATE TABLE "player"."expedition_claims" (
  "event"        date                     NOT NULL,
  "character_id" bigint                   NOT NULL,
  "kind"         text                     NOT NULL,
  "claimed_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "expedition_claims_pkey" PRIMARY KEY (EVENT, character_id, kind)
);

ALTER TABLE "player"."expedition_claims"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."expedition_holds" (
  "event"        date                     NOT NULL,
  "area"         integer                  NOT NULL,
  "fort"         integer                  NOT NULL,
  "character_id" bigint                   NOT NULL,
  "name"         text                     NOT NULL,
  "level"        integer                  NOT NULL,
  "icon_code"    bigint                   NOT NULL DEFAULT 0,
  "leader"       boolean                  NOT NULL DEFAULT false,
  "first"        boolean                  NOT NULL DEFAULT false,
  "taken_at"     timestamp with time zone NOT NULL,
  "left_at"      timestamp with time zone,
  CONSTRAINT "expedition_holds_pkey" PRIMARY KEY (EVENT, area, fort, character_id, taken_at)
);

ALTER TABLE "player"."expedition_holds"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."expedition_scores" (
  "event"        date    NOT NULL,
  "character_id" bigint  NOT NULL,
  "area"         integer NOT NULL,
  "wins"         integer NOT NULL DEFAULT 0,
  "losses"       integer NOT NULL DEFAULT 0,
  CONSTRAINT "expedition_scores_pkey" PRIMARY KEY (EVENT, character_id, area)
);

ALTER TABLE "player"."expedition_scores"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.expedition_add_score (
  p_event         date,
  p_area          integer,
  p_character_ids bigint[],
  p_won           boolean
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  insert into "player"."expedition_scores" ("event", "character_id", "area", "wins", "losses")
  select p_event, m.id, p_area, case when p_won then 1 else 0 end, case when p_won then 0 else 1 end
  from (select distinct unnest(p_character_ids) as id) m
  on conflict ("event", "character_id", "area") do update
  set "wins" = "player"."expedition_scores"."wins" + excluded."wins", "losses" = "player"."expedition_scores"."losses" + excluded."losses";
$function$;

CREATE OR REPLACE FUNCTION player.expedition_capture (
  p_event   date,
  p_area    integer,
  p_fort    integer,
  p_members jsonb,
  p_at      timestamp with time zone
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
  v_first boolean;
begin
  perform pg_catalog.pg_advisory_xact_lock(pg_catalog.hashtextextended('expedition:' || p_event::text || ':' || p_area::text || ':' || p_fort::text, 0));
  if exists (select 1 from "player"."expedition_holds" h where h."event" = p_event and h."area" = p_area and h."fort" = p_fort and h."left_at" is null) then
    return false;
  end if;
  v_first := not exists (select 1 from "player"."expedition_holds" h where h."event" = p_event and h."area" = p_area and h."fort" = p_fort);
  insert into "player"."expedition_holds" ("event", "area", "fort", "character_id", "name", "level", "icon_code", "leader", "first", "taken_at")
  select p_event, p_area, p_fort, m."character_id", m."name", m."level", m."icon_code", m."leader", v_first, p_at
  from pg_catalog.jsonb_to_recordset(p_members) as m("character_id" bigint, "name" text, "level" integer, "icon_code" bigint, "leader" boolean);
  return true;
end;
$function$;

CREATE OR REPLACE FUNCTION player.expedition_claim (
  p_event        date,
  p_character_id bigint,
  p_kind         text
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with ins as (
    insert into "player"."expedition_claims" ("event", "character_id", "kind") values (p_event, p_character_id, p_kind)
    on conflict do nothing returning 1
  )
  select exists (select 1 from ins);
$function$;

CREATE OR REPLACE FUNCTION player.expedition_give_up (
  p_event        date,
  p_area         integer,
  p_fort         integer,
  p_character_id bigint,
  p_at           timestamp with time zone
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."expedition_holds" h set "left_at" = p_at
    where h."event" = p_event and h."area" = p_area and h."fort" = p_fort and h."character_id" = p_character_id and h."left_at" is null
    returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.expedition_list_holds (
  p_event date
)
  RETURNS SETOF player.expedition_holds
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select h.* from "player"."expedition_holds" h where h."event" = p_event order by h."taken_at", h."area", h."fort", h."leader" desc, h."character_id";
$function$;

CREATE OR REPLACE FUNCTION player.expedition_list_scores (
  p_event        date,
  p_character_id bigint
)
  RETURNS SETOF player.expedition_scores
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select s.* from "player"."expedition_scores" s where s."event" = p_event and s."character_id" = p_character_id order by s."area";
$function$;

CREATE OR REPLACE FUNCTION player.expedition_unclaim (
  p_event        date,
  p_character_id bigint,
  p_kind         text
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  delete from "player"."expedition_claims" c where c."event" = p_event and c."character_id" = p_character_id and c."kind" = p_kind;
$function$;
