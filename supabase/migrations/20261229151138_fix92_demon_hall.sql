SET local check_function_bodies = off;

CREATE TABLE "player"."demon_hall_days" (
  "day"          date                     NOT NULL,
  "king_down_at" timestamp with time zone NOT NULL,
  CONSTRAINT "demon_hall_days_pkey" PRIMARY KEY (day)
);

ALTER TABLE "player"."demon_hall_days"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."demon_hall_entries" (
  "day"          date                     NOT NULL,
  "character_id" bigint                   NOT NULL,
  "team"         integer                  NOT NULL,
  "entered_at"   timestamp with time zone NOT NULL DEFAULT now(),
  "left_at"      timestamp with time zone,
  "chest_at"     timestamp with time zone,
  CONSTRAINT "demon_hall_entries_pkey" PRIMARY KEY (day, character_id)
);

ALTER TABLE "player"."demon_hall_entries"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.demon_hall_cancel (
  p_day          date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  delete from "player"."demon_hall_entries" e where e."day" = p_day and e."character_id" = p_character_id;
$function$;

CREATE OR REPLACE FUNCTION player.demon_hall_claim_chest (
  p_day          date,
  p_character_id bigint
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."demon_hall_entries" e set "chest_at" = now()
    where e."day" = p_day and e."character_id" = p_character_id and e."chest_at" is null and e."left_at" is null
    returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.demon_hall_enter (
  p_day           date,
  p_character_ids bigint[],
  p_max_teams     integer
)
  RETURNS integer
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
  v_team integer;
begin
  perform pg_catalog.pg_advisory_xact_lock(pg_catalog.hashtextextended('demon_hall:' || p_day::text, 0));
  if exists (select 1 from "player"."demon_hall_entries" e where e."day" = p_day and e."character_id" = any(p_character_ids)) then
    return -1;
  end if;
  if (select count(distinct e."team") from "player"."demon_hall_entries" e where e."day" = p_day) >= p_max_teams then
    return 0;
  end if;
  select coalesce(max(e."team"), 0) + 1 into v_team from "player"."demon_hall_entries" e where e."day" = p_day;
  insert into "player"."demon_hall_entries" ("day", "character_id", "team")
  select p_day, m.id, v_team from (select distinct unnest(p_character_ids) as id) m;
  return v_team;
end;
$function$;

CREATE OR REPLACE FUNCTION player.demon_hall_entrants (
  p_day date
)
  RETURNS SETOF player.demon_hall_entries
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select * from "player"."demon_hall_entries" e where e."day" = p_day order by e."team", e."character_id";
$function$;

CREATE OR REPLACE FUNCTION player.demon_hall_king_down (
  p_day date,
  p_at  timestamp with time zone
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  insert into "player"."demon_hall_days" ("day", "king_down_at") values (p_day, p_at) on conflict ("day") do nothing;
$function$;

CREATE OR REPLACE FUNCTION player.demon_hall_king_down_at (
  p_day date
)
  RETURNS timestamp WITH time zone
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select d."king_down_at" from "player"."demon_hall_days" d where d."day" = p_day;
$function$;

CREATE OR REPLACE FUNCTION player.demon_hall_leave (
  p_day          date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."demon_hall_entries" e set "left_at" = now()
  where e."day" = p_day and e."character_id" = p_character_id and e."left_at" is null;
$function$;

CREATE OR REPLACE FUNCTION player.demon_hall_unclaim_chest (
  p_day          date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."demon_hall_entries" e set "chest_at" = null where e."day" = p_day and e."character_id" = p_character_id;
$function$;

CREATE POLICY "demon_hall_days_service_role" ON "player"."demon_hall_days"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

CREATE POLICY "demon_hall_entries_service_role" ON "player"."demon_hall_entries"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

REVOKE ALL ON FUNCTION "player"."demon_hall_cancel"(date, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."demon_hall_cancel"(date, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."demon_hall_claim_chest"(date, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."demon_hall_claim_chest"(date, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."demon_hall_enter"(date, bigint[], integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."demon_hall_enter"(date, bigint[], integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."demon_hall_entrants"(date) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."demon_hall_entrants"(date) TO "service_role";

REVOKE ALL ON FUNCTION "player"."demon_hall_king_down"(date, timestamp WITH time zone) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."demon_hall_king_down"(date, timestamp WITH time zone) TO "service_role";

REVOKE ALL ON FUNCTION "player"."demon_hall_king_down_at"(date) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."demon_hall_king_down_at"(date) TO "service_role";

REVOKE ALL ON FUNCTION "player"."demon_hall_leave"(date, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."demon_hall_leave"(date, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."demon_hall_unclaim_chest"(date, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."demon_hall_unclaim_chest"(date, bigint) TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "player"."demon_hall_days" TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "player"."demon_hall_entries" TO "service_role";
