SET local check_function_bodies = off;

CREATE TABLE "player"."achilles_attacks" (
  "contest"     date    NOT NULL,
  "attacker_id" bigint  NOT NULL,
  "target_id"   bigint  NOT NULL,
  "times"       integer NOT NULL DEFAULT 1,
  CONSTRAINT "achilles_attacks_pkey" PRIMARY KEY (contest, attacker_id, target_id)
);

ALTER TABLE "player"."achilles_attacks"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."achilles_fighters" (
  "contest"      date    NOT NULL,
  "character_id" bigint  NOT NULL,
  "match_wins"   integer NOT NULL DEFAULT 0,
  "spike_wins"   integer NOT NULL DEFAULT 0,
  CONSTRAINT "achilles_fighters_pkey" PRIMARY KEY (contest, character_id)
);

ALTER TABLE "player"."achilles_fighters"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.achilles_attack (
  p_contest     date,
  p_attacker_id bigint,
  p_target_id   bigint,
  p_limit       integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with claimed as (
    insert into "player"."achilles_attacks" as a ("contest", "attacker_id", "target_id") values (p_contest, p_attacker_id, p_target_id)
    on conflict ("contest", "attacker_id", "target_id") do update set "times" = a."times" + 1 where a."times" < p_limit
    returning 1
  )
  select exists (select 1 from claimed);
$function$;

CREATE OR REPLACE FUNCTION player.achilles_board (
  p_contest   date,
  p_spike_cap integer
)
  RETURNS TABLE (
    character_id bigint,
    name         text,
    level        integer,
    spike_wins   integer,
    total        integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select f."character_id", coalesce(c."name", '')::text, coalesce(p."level", 0)::integer, f."spike_wins", f."match_wins" + least(f."spike_wins", p_spike_cap)
  from "player"."achilles_fighters" f left join "player"."characters" c on c."id" = f."character_id"
    left join "player"."character_progression" p on p."character_id" = f."character_id"
  where f."contest" = p_contest
  order by 5 desc, 4 desc, 3, 1;
$function$;

CREATE OR REPLACE FUNCTION player.achilles_take_back (
  p_contest     date,
  p_attacker_id bigint,
  p_target_id   bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."achilles_attacks" set "times" = "times" - 1
  where "contest" = p_contest and "attacker_id" = p_attacker_id and "target_id" = p_target_id and "times" > 0;
$function$;

CREATE OR REPLACE FUNCTION player.achilles_win (
  p_contest      date,
  p_character_id bigint,
  p_by_spike     boolean,
  p_spike_cap    integer
)
  RETURNS TABLE (
    character_id bigint,
    name         text,
    level        integer,
    spike_wins   integer,
    total        integer
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with won as (
    insert into "player"."achilles_fighters" as f ("contest", "character_id", "match_wins", "spike_wins")
    values (p_contest, p_character_id, (not p_by_spike)::integer, p_by_spike::integer)
    on conflict ("contest", "character_id") do update
      set "match_wins" = f."match_wins" + excluded."match_wins", "spike_wins" = f."spike_wins" + excluded."spike_wins"
    returning f."character_id", f."match_wins", f."spike_wins"
  )
  select w."character_id", coalesce(c."name", '')::text, coalesce(p."level", 0)::integer, w."spike_wins", w."match_wins" + least(w."spike_wins", p_spike_cap)
  from won w left join "player"."characters" c on c."id" = w."character_id"
    left join "player"."character_progression" p on p."character_id" = w."character_id";
$function$;
