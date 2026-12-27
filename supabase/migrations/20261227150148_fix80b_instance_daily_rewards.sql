SET local check_function_bodies = off;

CREATE TABLE "player"."instance_daily_rewards" (
  "character_id" bigint                   NOT NULL,
  "dungeon"      text                     NOT NULL,
  "day"          date                     NOT NULL,
  "run_id"       bigint                   NOT NULL,
  "created_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "instance_daily_rewards_pkey" PRIMARY KEY (character_id, dungeon, day)
);

ALTER TABLE "player"."instance_daily_rewards"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.list_instance_daily_rewarded (
  p_dungeon       text,
  p_day           date,
  p_character_ids bigint[]
)
  RETURNS SETOF bigint
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select d."character_id"
  from "player"."instance_daily_rewards" d
  where d."dungeon" = p_dungeon
    and d."day" = p_day
    and d."character_id" = any (p_character_ids)
  order by d."character_id";
$function$;

CREATE OR REPLACE FUNCTION player.set_instance_run_member_daily_reward (
  p_run_id       bigint,
  p_character_id bigint,
  p_reward       jsonb,
  p_day          date
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with "claim" as (
    insert into "player"."instance_daily_rewards" ("character_id", "dungeon", "day", "run_id")
    select m."character_id", r."dungeon", p_day, r."id"
    from "player"."instance_run_members" m
    join "player"."instance_runs" r on r."id" = m."run_id"
    where m."run_id" = p_run_id
      and m."character_id" = p_character_id
      and m."reward_state" = 'none'
    on conflict ("character_id", "dungeon", "day") do nothing
    returning "run_id", "character_id"
  ), "upd" as (
    update "player"."instance_run_members" m
    set "reward_state" = 'pending',
        "reward" = coalesce(p_reward, '{}'::jsonb)
    from "claim" c
    where m."run_id" = c."run_id"
      and m."character_id" = c."character_id"
      and m."reward_state" = 'none'
    returning 1
  )
  select exists (select 1 from "upd");
$function$;

CREATE POLICY "instance_daily_rewards_service_role" ON "player"."instance_daily_rewards"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

REVOKE ALL ON FUNCTION "player"."list_instance_daily_rewarded"(text, date, bigint[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."list_instance_daily_rewarded"(text, date, bigint[]) TO "service_role";

REVOKE ALL ON FUNCTION "player"."set_instance_run_member_daily_reward"(bigint, bigint, jsonb, date) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."set_instance_run_member_daily_reward"(bigint, bigint, jsonb, date) TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "player"."instance_daily_rewards" TO "service_role";
