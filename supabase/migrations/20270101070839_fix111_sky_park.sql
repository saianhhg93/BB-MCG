SET local check_function_bodies = off;

CREATE TABLE "player"."character_credit_use" (
  "character_id" bigint  NOT NULL,
  "credit_id"    integer NOT NULL,
  "period"       date    NOT NULL,
  "used"         integer NOT NULL DEFAULT 0,
  CONSTRAINT "character_credit_use_pkey" PRIMARY KEY (character_id, credit_id, period)
);

ALTER TABLE "player"."character_credit_use"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."sky_park_weekly" (
  "character_id" bigint  NOT NULL,
  "week_key"     text    NOT NULL,
  "passed"       integer NOT NULL DEFAULT 0,
  "chests"       integer NOT NULL DEFAULT 0,
  CONSTRAINT "sky_park_weekly_pkey" PRIMARY KEY (character_id, week_key)
);

ALTER TABLE "player"."sky_park_weekly"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.credit_use_counts (
  p_character_id bigint,
  p_periods      date[]
)
  RETURNS SETOF player.character_credit_use
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    select u.* from "player"."character_credit_use" u
    where u.character_id = p_character_id and u.period = any (p_periods) and u.used > 0;
$function$;

CREATE OR REPLACE FUNCTION player.credit_use_return (
  p_character_id bigint,
  p_credit_id    integer,
  p_period       date,
  p_amount       integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with upd as (
        update "player"."character_credit_use" u set used = greatest(u.used - p_amount, 0)
        where u.character_id = p_character_id and u.credit_id = p_credit_id and u.period = p_period
        returning 1
    )
    select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.credit_use_take (
  p_character_id bigint,
  p_credit_id    integer,
  p_period       date,
  p_amount       integer,
  p_limit        integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with upd as (
        insert into "player"."character_credit_use" as u (character_id, credit_id, period, used)
        select p_character_id, p_credit_id, p_period, p_amount where p_amount > 0 and p_amount <= p_limit
        on conflict (character_id, credit_id, period) do update set used = u.used + excluded.used
            where u.used + excluded.used <= p_limit
        returning 1
    )
    select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.sky_park_mark_passed (
  p_week          text,
  p_character_ids bigint[],
  p_stage         integer
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    insert into "player"."sky_park_weekly" as w (character_id, week_key, passed)
    select distinct c.id, p_week, p_stage from unnest(p_character_ids) as c(id)
    on conflict (character_id, week_key) do update set passed = greatest(w.passed, excluded.passed);
$function$;

CREATE OR REPLACE FUNCTION player.sky_park_set_chest (
  p_week         text,
  p_character_id bigint,
  p_stage        integer,
  p_taken        boolean
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with upd as (
        insert into "player"."sky_park_weekly" as w (character_id, week_key, passed, chests)
        select p_character_id, p_week, p_stage, 1 << (p_stage - 1) where p_taken
        on conflict (character_id, week_key) do update
            set passed = greatest(w.passed, excluded.passed), chests = w.chests | excluded.chests
            where w.chests & excluded.chests = 0
        returning 1
    ), undone as (
        update "player"."sky_park_weekly" w
        set chests = w.chests & ~(1 << (p_stage - 1))
        where not p_taken and w.week_key = p_week and w.character_id = p_character_id and w.chests & (1 << (p_stage - 1)) <> 0
        returning 1
    )
    select exists (select 1 from upd) or exists (select 1 from undone);
$function$;

CREATE OR REPLACE FUNCTION player.sky_park_week_status (
  p_week          text,
  p_character_ids bigint[]
)
  RETURNS SETOF player.sky_park_weekly
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    select w.* from "player"."sky_park_weekly" w
    where w.week_key = p_week and w.character_id = any (p_character_ids);
$function$;

CREATE POLICY "character_credit_use_service_role" ON "player"."character_credit_use"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

CREATE POLICY "sky_park_weekly_service_role" ON "player"."sky_park_weekly"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

REVOKE ALL ON FUNCTION "player"."credit_use_counts"(bigint, date[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."credit_use_counts"(bigint, date[]) TO "service_role";

REVOKE ALL ON FUNCTION "player"."credit_use_return"(bigint, integer, date, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."credit_use_return"(bigint, integer, date, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."credit_use_take"(bigint, integer, date, integer, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."credit_use_take"(bigint, integer, date, integer, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."sky_park_mark_passed"(text, bigint[], integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."sky_park_mark_passed"(text, bigint[], integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."sky_park_set_chest"(text, bigint, integer, boolean) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."sky_park_set_chest"(text, bigint, integer, boolean) TO "service_role";

REVOKE ALL ON FUNCTION "player"."sky_park_week_status"(text, bigint[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."sky_park_week_status"(text, bigint[]) TO "service_role";
