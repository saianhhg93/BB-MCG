SET local check_function_bodies = off;

CREATE TABLE "player"."mirage_entries" (
  "event"        date                     NOT NULL,
  "character_id" bigint                   NOT NULL,
  "state"        text                     NOT NULL DEFAULT 'in'::text,
  "fell"         boolean                  NOT NULL DEFAULT false,
  "finished_at"  timestamp with time zone,
  "place"        integer,
  "claimed"      boolean                  NOT NULL DEFAULT false,
  "entered_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "mirage_entries_pkey" PRIMARY KEY (EVENT, character_id),
  CONSTRAINT "mirage_entries_state_check" CHECK ((state = ANY (ARRAY['in'::text, 'left'::text])))
);

ALTER TABLE "player"."mirage_entries"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.mirage_claim (
  p_event        date,
  p_character_id bigint
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."mirage_entries" set "claimed" = true
    where "event" = p_event and "character_id" = p_character_id and "finished_at" is not null and not "claimed" returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.mirage_enter (
  p_event        date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  insert into "player"."mirage_entries" ("event", "character_id") values (p_event, p_character_id)
  on conflict ("event", "character_id") do update set "state" = 'in';
$function$;

CREATE OR REPLACE FUNCTION player.mirage_fall (
  p_event         date,
  p_character_ids bigint[]
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."mirage_entries" set "fell" = true where "event" = p_event and "character_id" = any (p_character_ids);
$function$;

CREATE OR REPLACE FUNCTION player.mirage_finish (
  p_event         date,
  p_character_ids bigint[],
  p_at            timestamp with time zone
)
  RETURNS SETOF bigint
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
begin
  perform pg_catalog.pg_advisory_xact_lock(pg_catalog.hashtextextended('mirage:' || p_event::text, 0));
  return query
    with fresh as (
      select e."character_id", row_number() over (order by array_position(p_character_ids, e."character_id")) as "n"
      from "player"."mirage_entries" e
      where e."event" = p_event and e."character_id" = any (p_character_ids) and e."state" = 'in' and e."finished_at" is null
    ), taken as (
      select coalesce(max(e."place"), 0) as "last" from "player"."mirage_entries" e where e."event" = p_event
    )
    update "player"."mirage_entries" e set "finished_at" = p_at, "place" = taken."last" + fresh."n"
    from fresh, taken where e."event" = p_event and e."character_id" = fresh."character_id"
    returning e."character_id";
end;
$function$;

CREATE OR REPLACE FUNCTION player.mirage_leave (
  p_event        date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."mirage_entries" set "state" = 'left' where "event" = p_event and "character_id" = p_character_id;
$function$;

CREATE OR REPLACE FUNCTION player.mirage_list (
  p_event date
)
  RETURNS SETOF player.mirage_entries
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select * from "player"."mirage_entries" where "event" = p_event;
$function$;

CREATE OR REPLACE FUNCTION player.mirage_ranking (
  p_event date
)
  RETURNS TABLE (
    rank         integer,
    character_id bigint,
    name         text,
    finished_at  timestamp with time zone,
    claimed      boolean
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select e."place", e."character_id", coalesce(c."name", '')::text, e."finished_at", e."claimed"
  from "player"."mirage_entries" e left join "player"."characters" c on c."id" = e."character_id"
  where e."event" = p_event and e."finished_at" is not null
  order by e."place";
$function$;

CREATE OR REPLACE FUNCTION player.mirage_unclaim (
  p_event        date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."mirage_entries" set "claimed" = false where "event" = p_event and "character_id" = p_character_id;
$function$;
