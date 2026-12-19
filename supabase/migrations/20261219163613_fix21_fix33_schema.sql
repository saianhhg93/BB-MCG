SET local check_function_bodies = off;

ALTER TABLE "data"."data_tbl_activity"
  DROP CONSTRAINT "data_tbl_activity_id_range";

DROP FUNCTION "player"."upsert_guild_skill"(bigint, integer);

CREATE TABLE "player"."gift_codes" (
  "code"              text                     NOT NULL,
  "reward_money_bind" bigint                   NOT NULL DEFAULT 0,
  "reward_gold_bind"  bigint                   NOT NULL DEFAULT 0,
  "reward_item_id"    integer                  NOT NULL DEFAULT 0,
  "reward_item_qty"   integer                  NOT NULL DEFAULT 0,
  "max_uses"          integer                  NOT NULL DEFAULT 0,
  "used_count"        integer                  NOT NULL DEFAULT 0,
  "expires_at"        timestamp with time zone,
  "enabled"           boolean                  NOT NULL DEFAULT true,
  "created_at"        timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "gift_codes_pkey" PRIMARY KEY (code)
);

ALTER TABLE "player"."gift_codes"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."guild_war_ranks" (
  "gid"         bigint                   NOT NULL,
  "guild_name"  text                     NOT NULL DEFAULT ''::text,
  "level"       integer                  NOT NULL DEFAULT 1,
  "leader_name" text                     NOT NULL DEFAULT ''::text,
  "total_time"  bigint                   NOT NULL DEFAULT 0,
  "win_num"     integer                  NOT NULL DEFAULT 0,
  "updated_at"  timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "guild_war_ranks_pkey" PRIMARY KEY (gid)
);

ALTER TABLE "player"."guilds"
  ADD COLUMN "buildings" jsonb NOT NULL DEFAULT '{}'::jsonb;

CREATE OR REPLACE FUNCTION player.add_character_daily_act_online_seconds (
  p_character_id bigint,
  p_day          date,
  p_delta        integer
)
  RETURNS integer
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_total integer;
BEGIN
    INSERT INTO "player"."character_daily_act" (
        "character_id",
        "day",
        "online_seconds_offline",
        "updated_at"
    )
    VALUES (
        p_character_id,
        p_day,
        GREATEST(COALESCE(p_delta, 0), 0),
        now()
    )
    ON CONFLICT ("character_id", "day")
    DO UPDATE SET
        "online_seconds_offline" = "player"."character_daily_act"."online_seconds_offline" + GREATEST(COALESCE(p_delta, 0), 0),
        "updated_at" = now()
    RETURNING "online_seconds_offline" INTO v_total;

    RETURN COALESCE(v_total, 0);
END;
$function$;

CREATE OR REPLACE FUNCTION player.add_marriage_intimacy (
  p_char_id bigint,
  p_delta   integer
)
  RETURNS integer
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_intimacy integer;
BEGIN
    UPDATE "player"."marriages"
    SET "intimacy" = GREATEST(0, COALESCE("intimacy", 0) + COALESCE(p_delta, 0))
    WHERE ("partner1_id" = p_char_id OR "partner2_id" = p_char_id)
      AND "divorced_at" IS NULL
    RETURNING "intimacy" INTO v_intimacy;

    IF NOT FOUND THEN
        RETURN -1;
    END IF;
    RETURN v_intimacy;
END;
$function$;

CREATE OR REPLACE FUNCTION player.divorce_marriage (
  p_char_id bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
    UPDATE "player"."marriages"
    SET "divorced_at" = now()
    WHERE ("partner1_id" = p_char_id OR "partner2_id" = p_char_id)
      AND "divorced_at" IS NULL;
    RETURN FOUND;
END;
$function$;

CREATE OR REPLACE FUNCTION player.get_guild_buildings (
  p_guild_id bigint
)
  RETURNS jsonb
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT COALESCE("buildings", '{}'::jsonb)
    FROM "player"."guilds"
    WHERE "id" = p_guild_id;
$function$;

CREATE OR REPLACE FUNCTION player.list_character_rankings (
  p_category text,
  p_limit    integer DEFAULT 50
)
  RETURNS TABLE (
    rank         integer,
    character_id bigint,
    name         text,
    guild_name   text,
    score        bigint
  )
  LANGUAGE plpgsql
  STABLE
  SET search_path TO ''
  AS $function$
DECLARE
    v_limit integer := LEAST(GREATEST(COALESCE(p_limit, 50), 1), 100);
BEGIN
    IF p_category NOT IN ('exp', 'expBattle', 'money', 'pop', 'totalBp', 'achPoint') THEN
        RETURN;
    END IF;

    RETURN QUERY
    WITH scored AS (
        SELECT
            c."id" AS cid,
            c."name"::text AS cname,
            COALESCE(g."name", 'Không có bang')::text AS gname,
            CASE p_category
                WHEN 'exp' THEN COALESCE(p."experience", 0)
                WHEN 'expBattle' THEN COALESCE(p."experience", 0)
                WHEN 'money' THEN COALESCE(w."money", 0) + COALESCE(w."money_bind", 0)
                WHEN 'pop' THEN COALESCE(w."pop", 0)
                WHEN 'totalBp' THEN (
                    COALESCE(p."level", 1)::bigint * 1000
                    + COALESCE(a."strength", 0)::bigint
                    + COALESCE(a."agility", 0)::bigint
                    + COALESCE(a."stamina", 0)::bigint
                    + COALESCE(a."intelligence", 0)::bigint
                    + COALESCE(a."spirit", 0)::bigint
                )
                WHEN 'achPoint' THEN COALESCE((
                    SELECT SUM(COALESCE(ta."award", 0))::bigint
                    FROM "player"."character_achievements" ca
                    JOIN "data"."data_tbl_achievement" ta ON ta."id" = ca."achievement_id"
                    WHERE ca."character_id" = c."id" AND ca."is_completed" = true
                ), 0)
                ELSE 0::bigint
            END AS val,
            COALESCE(p."level", 1) AS lvl
        FROM "player"."characters" c
        LEFT JOIN "player"."character_progression" p ON p."character_id" = c."id"
        LEFT JOIN "player"."character_attributes" a ON a."character_id" = c."id"
        LEFT JOIN "player"."character_wallet" w ON w."character_id" = c."id"
        LEFT JOIN "player"."guild_members" gm ON gm."character_id" = c."id"
        LEFT JOIN "player"."guilds" g ON g."id" = gm."guild_id"
    )
    SELECT
        ROW_NUMBER() OVER (ORDER BY s."val" DESC, s."lvl" DESC, s."cid" ASC)::integer AS rank,
        s."cid" AS character_id,
        s."cname" AS name,
        s."gname" AS guild_name,
        s."val" AS score
    FROM scored s
    ORDER BY s."val" DESC, s."lvl" DESC, s."cid" ASC
    LIMIT v_limit;
END;
$function$;

CREATE OR REPLACE FUNCTION player.list_guild_war_ranks (
  p_limit integer DEFAULT 50
)
  RETURNS TABLE (
    gid         bigint,
    guild_name  text,
    level       integer,
    leader_name text,
    total_time  bigint,
    win_num     integer
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    select g."gid", g."guild_name", g."level", g."leader_name", g."total_time", g."win_num"
    from "player"."guild_war_ranks" g
    order by g."win_num" desc, g."total_time" asc, g."gid" asc
    limit greatest(1, least(coalesce(p_limit, 50), 200));
$function$;

CREATE OR REPLACE FUNCTION player.ppve_challenge_next_floor (
  p_char_id         bigint,
  p_max_floor       integer,
  p_free_challenges integer,
  p_today           text
)
  RETURNS jsonb
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_state         jsonb;
    v_free_time     integer;
    v_gold_clg_time integer;
    v_gold_time     integer;
    v_ppve_floor    integer;
    v_today_floor   integer;
    v_last_reset    text;
    v_new_floor     integer;
    v_new_state     jsonb;
BEGIN
    SELECT state
    INTO v_state
    FROM "player"."character_stat_features"
    WHERE character_id = p_char_id
      AND feature_key  = 'pet_pve'
    FOR UPDATE;

    IF NOT FOUND THEN
        v_state := '{}'::jsonb;
    END IF;

    v_ppve_floor    := COALESCE((v_state->>'ppvefloor')::integer, 0);
    v_today_floor   := COALESCE((v_state->>'todayFloor')::integer, -1);
    v_free_time     := COALESCE((v_state->>'freeTime')::integer, p_free_challenges);
    v_gold_clg_time := COALESCE((v_state->>'goldClgTime')::integer, 0);
    v_gold_time     := COALESCE((v_state->>'goldTime')::integer, 0);
    v_last_reset    := COALESCE(v_state->>'lastResetDay', '');

    IF v_last_reset <> p_today THEN
        v_free_time     := p_free_challenges;
        v_gold_clg_time := 0;
        v_gold_time     := 0;
        v_today_floor   := -1;
        v_last_reset    := p_today;
    END IF;

    IF v_ppve_floor >= p_max_floor THEN
        RETURN jsonb_build_object('error', 'max_floor');
    END IF;

    IF v_free_time > 0 THEN
        v_free_time := v_free_time - 1;
        IF v_free_time < v_gold_clg_time THEN
            v_gold_clg_time := v_free_time;
        END IF;
    ELSIF v_gold_clg_time > 0 THEN
        v_gold_clg_time := v_gold_clg_time - 1;
    ELSE
        RETURN jsonb_build_object('error', 'no_free_challenges');
    END IF;

    v_new_floor := v_ppve_floor + 1;

    v_new_state := v_state
        || jsonb_build_object(
            'ppvefloor',    v_new_floor,
            'todayFloor',   v_new_floor,
            'freeTime',     v_free_time,
            'goldClgTime',  v_gold_clg_time,
            'goldTime',     v_gold_time,
            'lastResetDay', v_last_reset
        );

    INSERT INTO "player"."character_stat_features" (character_id, feature_key, state)
    VALUES (p_char_id, 'pet_pve', v_new_state)
    ON CONFLICT (character_id, feature_key)
    DO UPDATE SET
        state      = EXCLUDED.state,
        updated_at = now();

    RETURN jsonb_build_object(
        'ppvefloor',    v_new_floor,
        'todayFloor',   v_new_floor,
        'freeTime',     v_free_time,
        'goldClgTime',  v_gold_clg_time,
        'lastResetDay', v_last_reset
    );
END;
$function$;

CREATE OR REPLACE FUNCTION player.record_guild_war_result (
  p_gid          bigint,
  p_guild_name   text,
  p_level        integer,
  p_leader_name  text,
  p_duration_sec bigint,
  p_won          boolean
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    insert into "player"."guild_war_ranks" (
        "gid", "guild_name", "level", "leader_name", "total_time", "win_num", "updated_at"
    )
    values (
        p_gid,
        coalesce(p_guild_name, ''),
        greatest(1, coalesce(p_level, 1)),
        coalesce(p_leader_name, ''),
        greatest(0, coalesce(p_duration_sec, 0)),
        case when coalesce(p_won, false) then 1 else 0 end,
        now()
    )
    on conflict ("gid") do update set
        "guild_name" = excluded."guild_name",
        "level" = excluded."level",
        "leader_name" = excluded."leader_name",
        "total_time" = "player"."guild_war_ranks"."total_time" + excluded."total_time",
        "win_num" = "player"."guild_war_ranks"."win_num" + excluded."win_num",
        "updated_at" = now();
$function$;

CREATE OR REPLACE FUNCTION player.redeem_gift_code_v2 (
  p_code    text,
  p_char_id bigint
)
  RETURNS TABLE (
    ok                boolean,
    reward_money_bind bigint,
    reward_gold_bind  bigint,
    reward_item_id    integer,
    reward_item_qty   integer
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_norm text := UPPER(TRIM(COALESCE(p_code, '')));
    v_rec "player"."gift_codes"%ROWTYPE;
BEGIN
    IF char_length(v_norm) < 6 OR char_length(v_norm) > 12 THEN
        RETURN QUERY SELECT false, 0::bigint, 0::bigint, 0, 0;
        RETURN;
    END IF;

    SELECT *
    INTO v_rec
    FROM "player"."gift_codes"
    WHERE "code" = v_norm
    FOR UPDATE;

    IF NOT FOUND
       OR NOT v_rec."enabled"
       OR (v_rec."expires_at" IS NOT NULL AND v_rec."expires_at" < now())
       OR (v_rec."max_uses" > 0 AND v_rec."used_count" >= v_rec."max_uses") THEN
        RETURN QUERY SELECT false, 0::bigint, 0::bigint, 0, 0;
        RETURN;
    END IF;

    INSERT INTO "player"."gift_code_redemptions" ("code", "character_id")
    VALUES (v_norm, p_char_id)
    ON CONFLICT ("code", "character_id") DO NOTHING;

    IF NOT FOUND THEN
        RETURN QUERY SELECT false, 0::bigint, 0::bigint, 0, 0;
        RETURN;
    END IF;

    UPDATE "player"."gift_codes"
    SET "used_count" = "used_count" + 1
    WHERE "code" = v_norm;

    RETURN QUERY SELECT
        true,
        v_rec."reward_money_bind",
        v_rec."reward_gold_bind",
        v_rec."reward_item_id",
        v_rec."reward_item_qty";
END;
$function$;

CREATE OR REPLACE FUNCTION player.set_guild_buildings (
  p_guild_id  bigint,
  p_buildings jsonb
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    UPDATE "player"."guilds"
    SET "buildings" = COALESCE(p_buildings, '{}'::jsonb),
        "updated_at" = now()
    WHERE "id" = p_guild_id;
$function$;

CREATE OR REPLACE FUNCTION player.transfer_character_pet (
  p_pet_id       bigint,
  p_from_char_id bigint,
  p_to_char_id   bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
    UPDATE "player"."character_pets"
    SET "character_id" = p_to_char_id,
        "is_following" = false,
        "is_mounting" = false,
        "updated_at" = now()
    WHERE "id" = p_pet_id
      AND "character_id" = p_from_char_id;
    RETURN FOUND;
END;
$function$;

CREATE OR REPLACE FUNCTION player.upgrade_marriage_ring (
  p_char_id   bigint,
  p_ring_type integer
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
    UPDATE "player"."marriages"
    SET "ring_type" = p_ring_type
    WHERE ("partner1_id" = p_char_id OR "partner2_id" = p_char_id)
      AND "divorced_at" IS NULL
      AND COALESCE("ring_type", 1) < p_ring_type;
    RETURN FOUND;
END;
$function$;

CREATE OR REPLACE FUNCTION player.upsert_guild_skill (
  p_guild_id bigint,
  p_skill_id integer,
  p_level    integer DEFAULT 1
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    INSERT INTO "player"."guild_skills" ("guild_id", "skill_id", "level")
    VALUES (p_guild_id, p_skill_id, GREATEST(COALESCE(p_level, 1), 1))
    ON CONFLICT ("guild_id", "skill_id")
    DO UPDATE SET
        "level" = GREATEST("player"."guild_skills"."level", EXCLUDED."level");
$function$;

CREATE OR REPLACE FUNCTION public.account_exists_by_username (
  p_username text
)
  RETURNS boolean
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT EXISTS (
        SELECT 1
        FROM "public"."accounts"
        WHERE lower("username") = lower(btrim("p_username"))
           OR ("email" IS NOT NULL AND btrim("email") <> '' AND lower(btrim("email")) = lower(btrim("p_username")))
    );
$function$;

CREATE OR REPLACE FUNCTION public.get_account_by_username (
  p_username text
)
  RETURNS SETOF public.accounts
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT *
    FROM "public"."accounts"
    WHERE lower("username") = lower(btrim("p_username"))
       OR ("email" IS NOT NULL AND btrim("email") <> '' AND lower(btrim("email")) = lower(btrim("p_username")))
    ORDER BY
        CASE WHEN lower("username") = lower(btrim("p_username")) THEN 0 ELSE 1 END,
        "created_at" ASC,
        "id" ASC
    LIMIT 1;
$function$;

CREATE OR REPLACE FUNCTION public.list_gift_boxes (
  p_q      text    DEFAULT ''::text,
  p_limit  integer DEFAULT 20,
  p_offset integer DEFAULT 0
)
  RETURNS TABLE (
    id           integer,
    name         text,
    description  text,
    type         numeric,
    kind         numeric,
    use_type     numeric,
    color        numeric,
    icon_code    numeric,
    res_code     numeric,
    i1           numeric,
    i2           numeric,
    i3           numeric,
    t            numeric,
    award_count  bigint,
    i1_item_name text,
    total_count  bigint
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with matched as (
        select
            t.id,
            t.name,
            t.description,
            t.type,
            t.kind,
            t.use_type,
            t.color,
            t.icon_code,
            t.res_code,
            t.i1,
            t.i2,
            t.i3,
            t.t,
            (
                select count(*)
                from "data"."data_tbl_item_award" a
                where a.item_id = t.id
            ) as award_count,
            (
                select i.name
                from "data"."data_tbl_item_template" i
                where i.id = t.i1::integer
                limit 1
            ) as i1_item_name
        from "data"."data_tbl_item_template" t
        where (
            exists (
                select 1
                from "data"."data_tbl_item_award" a
                where a.item_id = t.id
            )
            or (t.use_type = 1 and t.i1 > 0)
        )
        and (
            coalesce(btrim(p_q), '') = ''
            or (
                btrim(p_q) ~ '^\d+$'
                and t.id = btrim(p_q)::integer
            )
            or t.name ilike '%' || btrim(p_q) || '%'
        )
    )
    select
        m.id,
        m.name,
        m.description,
        m.type,
        m.kind,
        m.use_type,
        m.color,
        m.icon_code,
        m.res_code,
        m.i1,
        m.i2,
        m.i3,
        m.t,
        m.award_count,
        m.i1_item_name,
        count(*) over() as total_count
    from matched m
    order by m.id asc
    limit greatest(1, least(coalesce(p_limit, 20), 100))
    offset greatest(0, coalesce(p_offset, 0));
$function$;

CREATE OR REPLACE FUNCTION public.verify_account_password (
  p_username     text,
  p_md5_password text
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT EXISTS (
        SELECT 1
        FROM "public"."accounts" a
        WHERE (
            lower(a."username") = lower(btrim("p_username"))
            OR (a."email" IS NOT NULL AND btrim(a."email") <> '' AND lower(btrim(a."email")) = lower(btrim("p_username")))
        )
          AND (
              a."password_hash" = "p_md5_password"
              OR (
                  a."password_hash" LIKE '$2%'
                  AND extensions.crypt("p_md5_password", a."password_hash") = a."password_hash"
              )
          )
    );
$function$;

ALTER TABLE "data"."data_tbl_activity"
  ADD CONSTRAINT "data_tbl_activity_id_range" CHECK (((id >= 0) AND (id <= 85)));

CREATE INDEX idx_accounts_email_lower ON public.accounts USING btree (lower(btrim((email)::text)))
  WHERE ((email IS NOT NULL) AND (btrim((email)::text) <> ''::text));

CREATE INDEX idx_accounts_username_lower ON public.accounts USING btree (lower((username)::text));

REVOKE ALL ON FUNCTION "player"."add_character_daily_act_online_seconds"(bigint, date, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."add_character_daily_act_online_seconds"(bigint, date, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."add_marriage_intimacy"(bigint, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."add_marriage_intimacy"(bigint, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."divorce_marriage"(bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."divorce_marriage"(bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."get_guild_buildings"(bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."get_guild_buildings"(bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."list_character_rankings"(text, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."list_character_rankings"(text, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."redeem_gift_code_v2"(text, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."redeem_gift_code_v2"(text, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."set_guild_buildings"(bigint, jsonb) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."set_guild_buildings"(bigint, jsonb) TO "service_role";

REVOKE ALL ON FUNCTION "player"."transfer_character_pet"(bigint, bigint, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."transfer_character_pet"(bigint, bigint, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."upgrade_marriage_ring"(bigint, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."upgrade_marriage_ring"(bigint, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."upsert_guild_skill"(bigint, integer, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."upsert_guild_skill"(bigint, integer, integer) TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "player"."gift_codes" TO "service_role";
