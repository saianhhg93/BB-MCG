SET local check_function_bodies = off;

CREATE TABLE "player"."fishing_contest_entries" (
  "season"       date                     NOT NULL,
  "character_id" bigint                   NOT NULL,
  "char_name"    text                     NOT NULL DEFAULT ''::text,
  "score"        integer                  NOT NULL DEFAULT 0,
  "score_at"     timestamp with time zone NOT NULL DEFAULT clock_timestamp(),
  "joined_at"    timestamp with time zone NOT NULL DEFAULT now(),
  "final_rank"   integer,
  "claimed_at"   timestamp with time zone,
  CONSTRAINT "fishing_contest_entries_pkey" PRIMARY KEY (season, character_id),
  CONSTRAINT "fishing_contest_entries_score_check" CHECK ((score >= 0))
);

ALTER TABLE "player"."fishing_contest_entries"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.fishing_add_score (
  p_season       date,
  p_character_id bigint,
  p_points       integer
)
  RETURNS TABLE (
    score integer
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."fishing_contest_entries" e
  set "score" = e."score" + p_points, "score_at" = clock_timestamp()
  where e."season" = p_season and e."character_id" = p_character_id and p_points > 0
    and not exists (
      select 1 from "player"."fishing_contest_entries" d where d."season" = p_season and d."final_rank" is not null
    )
  returning e."score";
$function$;

CREATE OR REPLACE FUNCTION player.fishing_board (
  p_season date,
  p_limit  integer
)
  RETURNS TABLE (
    character_id bigint,
    char_name    text,
    score        integer,
    place        integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select e."character_id", e."char_name", e."score",
    (row_number() over (order by e."score" desc, e."score_at", e."character_id"))::integer
  from "player"."fishing_contest_entries" e
  where e."season" = p_season and e."score" > 0
  order by 4
  limit p_limit;
$function$;

CREATE OR REPLACE FUNCTION player.fishing_claim (
  p_character_id bigint,
  p_since        date
)
  RETURNS TABLE (
    season date,
    place  integer
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."fishing_contest_entries" e set "claimed_at" = now()
  where e."character_id" = p_character_id and e."claimed_at" is null and e."season" = (
    select o."season" from "player"."fishing_contest_entries" o
    where o."character_id" = p_character_id and o."claimed_at" is null and o."final_rank" between 1 and 3 and o."season" >= p_since
    order by o."season" limit 1
  )
  returning e."season", e."final_rank";
$function$;

CREATE OR REPLACE FUNCTION player.fishing_join (
  p_season       date,
  p_character_id bigint,
  p_name         text
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  insert into "player"."fishing_contest_entries" ("season", "character_id", "char_name")
  values (p_season, p_character_id, p_name)
  on conflict ("season", "character_id") do update set "char_name" = excluded."char_name";
$function$;

CREATE OR REPLACE FUNCTION player.fishing_settle (
  p_season date
)
  RETURNS TABLE (
    character_id bigint,
    char_name    text,
    score        integer,
    place        integer
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  with ranked as (
    select e."character_id" as id,
      (row_number() over (order by e."score" desc, e."score_at", e."character_id"))::integer as place
    from "player"."fishing_contest_entries" e
    where e."season" = p_season and e."score" > 0
      and not exists (
        select 1 from "player"."fishing_contest_entries" d where d."season" = p_season and d."final_rank" is not null
      )
  ), upd as (
    update "player"."fishing_contest_entries" e set "final_rank" = r.place
    from ranked r
    where e."season" = p_season and e."character_id" = r.id and e."final_rank" is null
    returning e."character_id", e."char_name", e."score", e."final_rank"
  )
  select u."character_id", u."char_name", u."score", u."final_rank" from upd u where u."final_rank" <= 3 order by u."final_rank";
$function$;

CREATE OR REPLACE FUNCTION player.fishing_standing (
  p_season       date,
  p_character_id bigint
)
  RETURNS TABLE (
    score integer,
    place integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select e."score",
    case when e."score" = 0 then 0 else (
      select count(*)::integer + 1 from "player"."fishing_contest_entries" o
      where o."season" = p_season
        and (o."score" > e."score"
          or (o."score" = e."score" and (o."score_at", o."character_id") < (e."score_at", e."character_id")))
    ) end
  from "player"."fishing_contest_entries" e
  where e."season" = p_season and e."character_id" = p_character_id;
$function$;

CREATE OR REPLACE FUNCTION player.fishing_unclaim (
  p_season       date,
  p_character_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  update "player"."fishing_contest_entries" e set "claimed_at" = null
  where e."season" = p_season and e."character_id" = p_character_id;
$function$;

CREATE OR REPLACE FUNCTION player.grant_timed_title (
  p_character_id bigint,
  p_title_id     integer,
  p_expires_at   timestamp with time zone
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  insert into "player"."character_titles" as t ("character_id", "title_id", "is_active", "expires_at")
  values (p_character_id, p_title_id, false, p_expires_at)
  on conflict ("character_id", "title_id") do update
  set "expires_at" = case when t."expires_at" is null then null else greatest(t."expires_at", excluded."expires_at") end;
$function$;

CREATE INDEX fishing_contest_entries_character_idx ON player.fishing_contest_entries USING btree (character_id);

CREATE INDEX fishing_contest_entries_rank_idx ON player.fishing_contest_entries USING btree (season, score DESC, score_at, character_id);

CREATE POLICY "fishing_contest_entries_service_role" ON "player"."fishing_contest_entries"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

REVOKE ALL ON FUNCTION "player"."fishing_add_score"(date, bigint, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."fishing_add_score"(date, bigint, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."fishing_board"(date, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."fishing_board"(date, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."fishing_claim"(bigint, date) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."fishing_claim"(bigint, date) TO "service_role";

REVOKE ALL ON FUNCTION "player"."fishing_join"(date, bigint, text) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."fishing_join"(date, bigint, text) TO "service_role";

REVOKE ALL ON FUNCTION "player"."fishing_settle"(date) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."fishing_settle"(date) TO "service_role";

REVOKE ALL ON FUNCTION "player"."fishing_standing"(date, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."fishing_standing"(date, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."fishing_unclaim"(date, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."fishing_unclaim"(date, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."grant_timed_title"(bigint, integer, timestamp WITH time zone) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."grant_timed_title"(bigint, integer, timestamp WITH time zone) TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "player"."fishing_contest_entries" TO "service_role";
