SET local check_function_bodies = off;

CREATE TABLE "player"."guild_war_fighters" (
  "war"          date                     NOT NULL,
  "character_id" bigint                   NOT NULL,
  "guild_id"     bigint                   NOT NULL,
  "slot"         integer                  NOT NULL,
  "points"       integer                  NOT NULL DEFAULT 100,
  "state"        text                     NOT NULL DEFAULT 'in'::text,
  "chests"       integer                  NOT NULL DEFAULT 0,
  "claimed_at"   timestamp with time zone,
  CONSTRAINT "guild_war_fighters_pkey" PRIMARY KEY (war, character_id),
  CONSTRAINT "guild_war_fighters_state_check" CHECK ((state = ANY (ARRAY['in'::text, 'left'::text, 'out'::text])))
);

ALTER TABLE "player"."guild_war_fighters"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."guild_war_matches" (
  "war"        date                     NOT NULL,
  "slot"       integer                  NOT NULL,
  "channel_id" integer                  NOT NULL,
  "guild_a"    bigint                   NOT NULL,
  "guild_b"    bigint                   NOT NULL,
  "name_a"     text                     NOT NULL,
  "name_b"     text                     NOT NULL,
  "state"      text                     NOT NULL DEFAULT 'open'::text,
  "winner"     bigint,
  "seconds"    bigint                   NOT NULL DEFAULT 0,
  "settled_at" timestamp with time zone,
  CONSTRAINT "guild_war_matches_pkey" PRIMARY KEY (war, slot),
  CONSTRAINT "guild_war_matches_state_check" CHECK ((state = ANY (ARRAY['open'::text, 'won'::text, 'cancelled'::text])))
);

ALTER TABLE "player"."guild_war_matches"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."guild_war_registrations" (
  "war"           date                     NOT NULL,
  "guild_id"      bigint                   NOT NULL,
  "fee"           bigint                   NOT NULL,
  "status"        text                     NOT NULL DEFAULT 'waiting'::text,
  "registered_at" timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "guild_war_registrations_pkey" PRIMARY KEY (war, guild_id),
  CONSTRAINT "guild_war_registrations_status_check" CHECK ((status = ANY (ARRAY['waiting'::text, 'drawn'::text, 'dropped'::text])))
);

ALTER TABLE "player"."guild_war_registrations"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."guild_war_title_claims" (
  "month"        date                     NOT NULL,
  "character_id" bigint                   NOT NULL,
  "guild_id"     bigint                   NOT NULL,
  "claimed_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "guild_war_title_claims_pkey" PRIMARY KEY (month, character_id)
);

ALTER TABLE "player"."guild_war_title_claims"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.guild_war_champion (
  p_month date
)
  RETURNS TABLE (
    guild_id bigint,
    wins     integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select m."winner", count(*)::integer
  from "player"."guild_war_matches" m
  where m."war" >= p_month and m."war" < (p_month + interval '1 month')::date and m."winner" is not null
  group by m."winner" order by count(*) desc, sum(m."seconds"), m."winner" limit 1;
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_claim (
  p_war          date,
  p_character_id bigint
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."guild_war_fighters" f set "claimed_at" = now()
    where f."war" = p_war and f."character_id" = p_character_id and f."claimed_at" is null and f."state" <> 'left'
      and exists (
        select 1 from "player"."guild_war_matches" m
        where m."war" = p_war and m."slot" = f."slot" and m."state" <> 'open' and (f."state" = 'out' or m."winner" is distinct from f."guild_id")
      )
    returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_claim_title (
  p_month         date,
  p_character_id  bigint,
  p_guild_id      bigint,
  p_joined_before timestamp with time zone
)
  RETURNS text
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with member as (
    select g."leader_id" = p_character_id as leads
    from "player"."guild_members" gm join "player"."guilds" g on g."id" = gm."guild_id"
    where gm."guild_id" = p_guild_id and gm."character_id" = p_character_id and gm."joined_at" < p_joined_before
  ), ins as (
    insert into "player"."guild_war_title_claims" ("month", "character_id", "guild_id")
    select p_month, p_character_id, p_guild_id from member
    on conflict do nothing returning 1
  )
  select case when not exists (select 1 from member) then 'stranger' when not exists (select 1 from ins) then 'claimed'
    when (select leads from member) then 'leader' else 'member' end;
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_draw (
  p_war      date,
  p_max      integer,
  p_channels integer[]
)
  RETURNS integer
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
  v_count integer;
begin
  perform pg_catalog.pg_advisory_xact_lock(pg_catalog.hashtextextended('guild_war:' || p_war::text, 0));
  if not exists (select 1 from "player"."guild_war_registrations" r where r."war" = p_war and r."status" = 'waiting') then
    return 0;
  end if;
  select count(*) into v_count
  from "player"."guild_war_registrations" r join "player"."guilds" g on g."id" = r."guild_id"
  where r."war" = p_war and r."status" = 'waiting';
  v_count := least(v_count, p_max, 2 * coalesce(pg_catalog.array_length(p_channels, 1), 0));
  if exists (select 1 from "player"."guild_war_matches" m where m."war" = p_war) then
    v_count := 0;
  end if;
  v_count := v_count - v_count % 2;
  with ranked as (
    select r."guild_id", g."name", (row_number() over (order by g."level" desc, g."experience" desc, g."population" desc, r."registered_at", r."guild_id"))::integer as place
    from "player"."guild_war_registrations" r join "player"."guilds" g on g."id" = r."guild_id"
    where r."war" = p_war and r."status" = 'waiting'
  )
  insert into "player"."guild_war_matches" ("war", "slot", "channel_id", "guild_a", "guild_b", "name_a", "name_b")
  select p_war, a.place / 2, p_channels[a.place / 2 + 1], a."guild_id", b."guild_id", a."name", b."name"
  from ranked a join ranked b on b.place = a.place + 1
  where a.place % 2 = 1 and b.place <= v_count;
  update "player"."guild_war_registrations" r set "status" = 'drawn'
  where r."war" = p_war and r."status" = 'waiting'
    and exists (select 1 from "player"."guild_war_matches" m where m."war" = p_war and r."guild_id" in (m."guild_a", m."guild_b"));
  with dropped as (
    update "player"."guild_war_registrations" r set "status" = 'dropped' where r."war" = p_war and r."status" = 'waiting'
    returning r."guild_id", r."fee"
  )
  update "player"."guilds" g set "funds" = g."funds" + d."fee", "updated_at" = now() from dropped d where g."id" = d."guild_id";
  return v_count / 2;
end;
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_enter (
  p_war          date,
  p_character_id bigint
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with ins as (
    insert into "player"."guild_war_fighters" as t ("war", "character_id", "guild_id", "slot")
    select m."war", p_character_id, gm."guild_id", m."slot"
    from "player"."guild_members" gm join "player"."guild_war_matches" m on gm."guild_id" in (m."guild_a", m."guild_b")
    where gm."character_id" = p_character_id and m."war" = p_war and m."state" = 'open'
    limit 1
    on conflict ("war", "character_id") do update set "state" = 'in'
    where t."state" <> 'out' and t."guild_id" = excluded."guild_id"
    returning 1
  )
  select exists (select 1 from ins);
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_list_fighters (
  p_war date
)
  RETURNS SETOF player.guild_war_fighters
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select f.* from "player"."guild_war_fighters" f where f."war" = p_war order by f."slot", f."guild_id", f."character_id";
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_list_matches (
  p_war date
)
  RETURNS SETOF player.guild_war_matches
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select m.* from "player"."guild_war_matches" m where m."war" = p_war order by m."slot";
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_list_registrations (
  p_war date
)
  RETURNS TABLE (
    guild_id bigint,
    name     text,
    level    integer,
    status   text
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select r."guild_id", coalesce(g."name", '')::text, coalesce(g."level", 0), r."status"
  from "player"."guild_war_registrations" r left join "player"."guilds" g on g."id" = r."guild_id"
  where r."war" = p_war
  order by g."level" desc nulls last, g."experience" desc, g."population" desc, r."registered_at", r."guild_id";
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_quit (
  p_war          date,
  p_character_id bigint,
  p_state        text
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."guild_war_fighters" f set "state" = p_state
    where f."war" = p_war and f."character_id" = p_character_id and f."state" = 'in'
      and exists (select 1 from "player"."guild_war_matches" m where m."war" = p_war and m."slot" = f."slot" and m."state" = 'open')
    returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_register (
  p_war          date,
  p_character_id bigint,
  p_min_level    integer,
  p_min_funds    bigint,
  p_fee          bigint
)
  RETURNS text
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
  v_guild "player"."guilds"%rowtype;
begin
  perform pg_catalog.pg_advisory_xact_lock(pg_catalog.hashtextextended('guild_war:' || p_war::text, 0));
  select g.* into v_guild from "player"."guilds" g where g."leader_id" = p_character_id for update;
  if not found then
    return 'not_leader';
  end if;
  if exists (select 1 from "player"."guild_war_registrations" r where r."war" = p_war and r."guild_id" = v_guild."id") then
    return 'already';
  end if;
  if exists (select 1 from "player"."guild_war_registrations" r where r."war" = p_war and r."status" <> 'waiting') then
    return 'closed';
  end if;
  if v_guild."level" < p_min_level then
    return 'level';
  end if;
  if v_guild."funds" <= p_min_funds then
    return 'funds';
  end if;
  update "player"."guilds" g set "funds" = g."funds" - p_fee, "updated_at" = now() where g."id" = v_guild."id";
  insert into "player"."guild_war_registrations" ("war", "guild_id", "fee") values (p_war, v_guild."id", p_fee);
  return 'ok';
end;
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_return_chest (
  p_war          date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."guild_war_fighters" f set "chests" = f."chests" - 1 where f."war" = p_war and f."character_id" = p_character_id and f."chests" > 0;
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_settle (
  p_war           date,
  p_slot          integer,
  p_winner        bigint,
  p_seconds       bigint,
  p_exp_per_level bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
  v_match "player"."guild_war_matches"%rowtype;
begin
  update "player"."guild_war_matches" m
  set "state" = case when p_winner > 0 then 'won' else 'cancelled' end, "winner" = nullif(p_winner, 0), "seconds" = greatest(0, p_seconds), "settled_at" = now()
  where m."war" = p_war and m."slot" = p_slot and m."state" = 'open' and p_winner in (0, m."guild_a", m."guild_b")
  returning m.* into v_match;
  if not found then
    return false;
  end if;
  if v_match."winner" is null then
    return true;
  end if;
  perform "player"."record_guild_war_result"(g."id", g."name"::text, g."level", coalesce(c."name", '')::text, v_match."seconds", g."id" = v_match."winner")
  from "player"."guilds" g left join "player"."characters" c on c."id" = g."leader_id"
  where g."id" in (v_match."guild_a", v_match."guild_b");
  update "player"."guilds" g set "experience" = g."experience" + p_exp_per_level * g."level", "updated_at" = now() where g."id" = v_match."winner";
  return true;
end;
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_spend (
  p_war           date,
  p_character_ids bigint[],
  p_points        integer
)
  RETURNS SETOF player.guild_war_fighters
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."guild_war_fighters" f
  set "points" = greatest(0, f."points" - p_points), "state" = case when f."points" <= p_points then 'out' else f."state" end
  where f."war" = p_war and f."character_id" = any(p_character_ids) and f."state" = 'in'
    and exists (select 1 from "player"."guild_war_matches" m where m."war" = p_war and m."slot" = f."slot" and m."state" = 'open')
  returning f.*;
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_take_chest (
  p_war          date,
  p_character_id bigint,
  p_max          integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."guild_war_fighters" f set "chests" = f."chests" + 1
    where f."war" = p_war and f."character_id" = p_character_id and f."state" = 'in' and f."chests" < p_max
      and exists (select 1 from "player"."guild_war_matches" m where m."war" = p_war and m."slot" = f."slot" and m."winner" = f."guild_id")
    returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_unclaim (
  p_war          date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."guild_war_fighters" f set "claimed_at" = null where f."war" = p_war and f."character_id" = p_character_id;
$function$;

CREATE OR REPLACE FUNCTION player.guild_war_unclaim_title (
  p_month        date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  delete from "player"."guild_war_title_claims" t where t."month" = p_month and t."character_id" = p_character_id;
$function$;
