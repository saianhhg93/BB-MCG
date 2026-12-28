SET local check_function_bodies = off;

CREATE TABLE "player"."tower_records" (
  "character_id" bigint                   NOT NULL,
  "cleared"      integer                  NOT NULL DEFAULT 0,
  "best"         integer                  NOT NULL DEFAULT 0,
  "week_key"     text                     NOT NULL DEFAULT ''::text,
  "week_best"    integer                  NOT NULL DEFAULT 0,
  "week_at"      timestamp with time zone NOT NULL DEFAULT now(),
  "reset_week"   text                     NOT NULL DEFAULT ''::text,
  CONSTRAINT "tower_records_pkey" PRIMARY KEY (character_id)
);

ALTER TABLE "player"."tower_records"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.tower_get (
  p_character_id bigint
)
  RETURNS SETOF player.tower_records
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select t.* from "player"."tower_records" t where t.character_id = p_character_id;
$function$;

CREATE OR REPLACE FUNCTION player.tower_jump (
  p_character_id bigint,
  p_floor        integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."tower_records" t set cleared = p_floor - 1
    where t.character_id = p_character_id and t.best >= p_floor and t.cleared < p_floor - 1
    returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.tower_reset (
  p_character_id bigint,
  p_week         text
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."tower_records" t set cleared = 0, reset_week = p_week
    where t.character_id = p_character_id and t.cleared > 0 and t.reset_week <> p_week
    returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.tower_undo_reset (
  p_character_id bigint,
  p_week         text,
  p_cleared      integer,
  p_old_week     text
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."tower_records" t set cleared = greatest(t.cleared, p_cleared), reset_week = p_old_week
    where t.character_id = p_character_id and t.reset_week = p_week
    returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.tower_week_ranks (
  p_week  text,
  p_limit integer
)
  RETURNS TABLE (
    character_id bigint,
    name         text,
    level        integer,
    week_best    integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select t.character_id, c.name::text, g.level::integer, t.week_best
  from "player"."tower_records" t
  join "player"."characters" c on c.id = t.character_id
  join "player"."character_progression" g on g.character_id = t.character_id
  where t.week_key = p_week and t.week_best > 0
  order by t.week_best desc, t.week_at, t.character_id
  limit p_limit;
$function$;

CREATE OR REPLACE FUNCTION player.tower_win (
  p_character_id bigint,
  p_floor        integer,
  p_week         text
)
  RETURNS SETOF player.tower_records
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  insert into "player"."tower_records" as t (character_id, cleared, best, week_key, week_best, week_at)
  values (p_character_id, p_floor, p_floor, p_week, p_floor, now())
  on conflict (character_id) do update set
    cleared = greatest(t.cleared, excluded.cleared),
    best = greatest(t.best, excluded.best),
    week_at = case when t.week_key = excluded.week_key and t.week_best >= excluded.week_best then t.week_at else excluded.week_at end,
    week_best = case when t.week_key = excluded.week_key then greatest(t.week_best, excluded.week_best) else excluded.week_best end,
    week_key = excluded.week_key
  returning t.*;
$function$;

CREATE INDEX tower_records_week_idx ON player.tower_records USING btree (week_key, week_best DESC, week_at);

CREATE POLICY "tower_records_service_role" ON "player"."tower_records"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

REVOKE ALL ON FUNCTION "player"."tower_get"(bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."tower_get"(bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."tower_jump"(bigint, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."tower_jump"(bigint, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."tower_reset"(bigint, text) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."tower_reset"(bigint, text) TO "service_role";

REVOKE ALL ON FUNCTION "player"."tower_undo_reset"(bigint, text, integer, text) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."tower_undo_reset"(bigint, text, integer, text) TO "service_role";

REVOKE ALL ON FUNCTION "player"."tower_week_ranks"(text, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."tower_week_ranks"(text, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."tower_win"(bigint, integer, text) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."tower_win"(bigint, integer, text) TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "player"."tower_records" TO "service_role";
