SET local check_function_bodies = off;

CREATE TABLE "player"."treasure_hunt_brackets" (
  "hunt"       date                     NOT NULL,
  "bracket"    integer                  NOT NULL,
  "red"        integer                  NOT NULL DEFAULT 0,
  "blue"       integer                  NOT NULL DEFAULT 0,
  "state"      text                     NOT NULL DEFAULT 'open'::text,
  "winner"     integer,
  "settled_at" timestamp with time zone,
  CONSTRAINT "treasure_hunt_brackets_pkey" PRIMARY KEY (hunt, bracket),
  CONSTRAINT "treasure_hunt_brackets_state_check" CHECK ((state = ANY (ARRAY['open'::text, 'won'::text, 'cancelled'::text]))),
  CONSTRAINT "treasure_hunt_brackets_winner_check" CHECK ((winner = ANY (ARRAY[0, 1])))
);

ALTER TABLE "player"."treasure_hunt_brackets"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."treasure_hunt_entries" (
  "hunt"         date                     NOT NULL,
  "character_id" bigint                   NOT NULL,
  "bracket"      integer                  NOT NULL,
  "side"         integer                  NOT NULL,
  "fee"          bigint                   NOT NULL,
  "state"        text                     NOT NULL DEFAULT 'in'::text,
  "digs"         integer                  NOT NULL DEFAULT 0,
  "refunded"     boolean                  NOT NULL DEFAULT false,
  "entered_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "treasure_hunt_entries_fee_check" CHECK ((fee >= 0)),
  CONSTRAINT "treasure_hunt_entries_pkey" PRIMARY KEY (hunt, character_id),
  CONSTRAINT "treasure_hunt_entries_side_check" CHECK ((side = ANY (ARRAY[0, 1]))),
  CONSTRAINT "treasure_hunt_entries_state_check" CHECK ((state = ANY (ARRAY['in'::text, 'left'::text])))
);

ALTER TABLE "player"."treasure_hunt_entries"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.treasure_hunt_cancel (
  p_hunt    date,
  p_bracket integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."treasure_hunt_brackets" set "state" = 'cancelled', "settled_at" = now()
    where "hunt" = p_hunt and "bracket" = p_bracket and "state" = 'open' returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.treasure_hunt_dig (
  p_hunt         date,
  p_character_id bigint,
  p_limit        integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."treasure_hunt_entries" e set "digs" = e."digs" + 1
    where e."hunt" = p_hunt and e."character_id" = p_character_id and e."state" = 'in' and e."digs" < p_limit
      and exists (select 1 from "player"."treasure_hunt_brackets" b where b."hunt" = p_hunt and b."bracket" = e."bracket" and b."state" = 'won' and b."winner" = e."side")
    returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.treasure_hunt_drop (
  p_hunt         date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  delete from "player"."treasure_hunt_entries" where "hunt" = p_hunt and "character_id" = p_character_id;
$function$;

CREATE OR REPLACE FUNCTION player.treasure_hunt_enter (
  p_hunt         date,
  p_character_id bigint,
  p_bracket      integer,
  p_fee          bigint,
  p_tie          integer
)
  RETURNS TABLE (
    side    integer,
    bracket integer,
    created boolean
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
begin
  perform pg_catalog.pg_advisory_xact_lock(pg_catalog.hashtextextended('treasure_hunt:' || p_hunt::text, 0));
  return query
    update "player"."treasure_hunt_entries" e set "state" = 'in'
    where e."hunt" = p_hunt and e."character_id" = p_character_id
    returning e."side", e."bracket", false;
  if found then
    return;
  end if;
  insert into "player"."treasure_hunt_brackets" ("hunt", "bracket") values (p_hunt, p_bracket) on conflict do nothing;
  return query
    insert into "player"."treasure_hunt_entries" ("hunt", "character_id", "bracket", "side", "fee")
    select p_hunt, p_character_id, p_bracket,
      case when count(*) filter (where c."side" = 0) < count(*) filter (where c."side" = 1) then 0
        when count(*) filter (where c."side" = 0) > count(*) filter (where c."side" = 1) then 1 else p_tie end, p_fee
    from "player"."treasure_hunt_entries" c where c."hunt" = p_hunt and c."bracket" = p_bracket and c."state" = 'in'
    returning "treasure_hunt_entries"."side", "treasure_hunt_entries"."bracket", true;
end;
$function$;

CREATE OR REPLACE FUNCTION player.treasure_hunt_leave (
  p_hunt         date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."treasure_hunt_entries" set "state" = 'left' where "hunt" = p_hunt and "character_id" = p_character_id;
$function$;

CREATE OR REPLACE FUNCTION player.treasure_hunt_list_brackets (
  p_hunt date
)
  RETURNS SETOF player.treasure_hunt_brackets
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select * from "player"."treasure_hunt_brackets" where "hunt" = p_hunt order by "bracket";
$function$;

CREATE OR REPLACE FUNCTION player.treasure_hunt_list_entries (
  p_hunt date
)
  RETURNS SETOF player.treasure_hunt_entries
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select * from "player"."treasure_hunt_entries" where "hunt" = p_hunt order by "character_id";
$function$;

CREATE OR REPLACE FUNCTION player.treasure_hunt_score (
  p_hunt    date,
  p_bracket integer,
  p_side    integer,
  p_points  integer
)
  RETURNS SETOF player.treasure_hunt_brackets
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."treasure_hunt_brackets" b
  set "red" = b."red" + case when p_side = 0 then p_points else 0 end, "blue" = b."blue" + case when p_side = 1 then p_points else 0 end
  where b."hunt" = p_hunt and b."bracket" = p_bracket and b."state" = 'open'
  returning b.*;
$function$;

CREATE OR REPLACE FUNCTION player.treasure_hunt_settle (
  p_hunt    date,
  p_bracket integer,
  p_winner  integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."treasure_hunt_brackets" set "state" = 'won', "winner" = p_winner, "settled_at" = now()
    where "hunt" = p_hunt and "bracket" = p_bracket and "state" = 'open' returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.treasure_hunt_take_refund (
  p_hunt         date,
  p_character_id bigint,
  p_taken        boolean
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with upd as (
    update "player"."treasure_hunt_entries" e set "refunded" = p_taken
    where e."hunt" = p_hunt and e."character_id" = p_character_id and e."refunded" <> p_taken
      and exists (select 1 from "player"."treasure_hunt_brackets" b where b."hunt" = p_hunt and b."bracket" = e."bracket" and b."state" = 'cancelled')
    returning 1
  )
  select exists (select 1 from upd);
$function$;

CREATE OR REPLACE FUNCTION player.treasure_hunt_undig (
  p_hunt         date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."treasure_hunt_entries" set "digs" = "digs" - 1 where "hunt" = p_hunt and "character_id" = p_character_id and "digs" > 0;
$function$;
