SET local check_function_bodies = off;

CREATE TABLE "player"."sunken_weekly" (
  "character_id" bigint  NOT NULL,
  "week_key"     text    NOT NULL,
  "run_id"       bigint  NOT NULL,
  "stages"       integer NOT NULL DEFAULT 0,
  "cleared"      boolean NOT NULL DEFAULT false,
  "gift_taken"   boolean NOT NULL DEFAULT false,
  CONSTRAINT "sunken_weekly_pkey" PRIMARY KEY (character_id, week_key)
);

ALTER TABLE "player"."sunken_weekly"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.sunken_claim_week (
  p_week          text,
  p_run_id        bigint,
  p_character_ids bigint[]
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
begin
    if exists (
        select 1 from "player"."sunken_weekly" w
        where w.week_key = p_week and w.character_id = any (p_character_ids)
    ) then
        return false;
    end if;
    insert into "player"."sunken_weekly" (character_id, week_key, run_id)
    select distinct c.id, p_week, p_run_id from unnest(p_character_ids) as c(id);
    return true;
end;
$function$;

CREATE OR REPLACE FUNCTION player.sunken_mark_stage (
  p_week          text,
  p_character_ids bigint[],
  p_stages        integer,
  p_cleared       boolean
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    update "player"."sunken_weekly" w
    set stages = greatest(w.stages, p_stages), cleared = w.cleared or p_cleared
    where w.week_key = p_week and w.character_id = any (p_character_ids);
$function$;

CREATE OR REPLACE FUNCTION player.sunken_set_gift (
  p_week         text,
  p_character_id bigint,
  p_taken        boolean
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with upd as (
        update "player"."sunken_weekly" w
        set gift_taken = p_taken
        where w.week_key = p_week and w.character_id = p_character_id and w.gift_taken <> p_taken
        returning 1
    )
    select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.sunken_week_status (
  p_week          text,
  p_character_ids bigint[]
)
  RETURNS SETOF player.sunken_weekly
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    select w.* from "player"."sunken_weekly" w
    where w.week_key = p_week and w.character_id = any (p_character_ids);
$function$;

CREATE POLICY "sunken_weekly_service_role" ON "player"."sunken_weekly"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

REVOKE ALL ON FUNCTION "player"."sunken_claim_week"(text, bigint, bigint[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."sunken_claim_week"(text, bigint, bigint[]) TO "service_role";

REVOKE ALL ON FUNCTION "player"."sunken_mark_stage"(text, bigint[], integer, boolean) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."sunken_mark_stage"(text, bigint[], integer, boolean) TO "service_role";

REVOKE ALL ON FUNCTION "player"."sunken_set_gift"(text, bigint, boolean) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."sunken_set_gift"(text, bigint, boolean) TO "service_role";

REVOKE ALL ON FUNCTION "player"."sunken_week_status"(text, bigint[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."sunken_week_status"(text, bigint[]) TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "player"."sunken_weekly" TO "service_role";
