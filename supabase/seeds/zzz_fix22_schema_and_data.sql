-- FIX_22 schema functions, persistence columns, gift codes table, and achievement reward backfill.

CREATE OR REPLACE FUNCTION "player"."add_character_daily_act_online_seconds"(
    p_character_id bigint,
    p_day date,
    p_delta integer
)
RETURNS integer
LANGUAGE plpgsql
SECURITY INVOKER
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

DROP FUNCTION IF EXISTS "player"."upsert_guild_skill"(bigint, integer);
CREATE OR REPLACE FUNCTION "player"."upsert_guild_skill"(
    p_guild_id bigint,
    p_skill_id integer,
    p_level integer DEFAULT 1
)
RETURNS void
LANGUAGE sql
SECURITY INVOKER
SET search_path TO ''
AS $function$
    INSERT INTO "player"."guild_skills" ("guild_id", "skill_id", "level")
    VALUES (p_guild_id, p_skill_id, GREATEST(COALESCE(p_level, 1), 1))
    ON CONFLICT ("guild_id", "skill_id")
    DO UPDATE SET
        "level" = GREATEST("player"."guild_skills"."level", EXCLUDED."level");
$function$;

ALTER TABLE "player"."guilds"
    ADD COLUMN IF NOT EXISTS "buildings" jsonb NOT NULL DEFAULT '{}'::jsonb;

CREATE OR REPLACE FUNCTION "player"."get_guild_buildings"(p_guild_id bigint)
RETURNS jsonb
LANGUAGE sql
STABLE
SECURITY INVOKER
SET search_path TO ''
AS $function$
    SELECT COALESCE("buildings", '{}'::jsonb)
    FROM "player"."guilds"
    WHERE "id" = p_guild_id;
$function$;

CREATE OR REPLACE FUNCTION "player"."set_guild_buildings"(p_guild_id bigint, p_buildings jsonb)
RETURNS void
LANGUAGE sql
SECURITY INVOKER
SET search_path TO ''
AS $function$
    UPDATE "player"."guilds"
    SET "buildings" = COALESCE(p_buildings, '{}'::jsonb),
        "updated_at" = now()
    WHERE "id" = p_guild_id;
$function$;

CREATE OR REPLACE FUNCTION "player"."add_marriage_intimacy"(
    p_char_id bigint,
    p_delta integer
)
RETURNS integer
LANGUAGE plpgsql
SECURITY INVOKER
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

CREATE OR REPLACE FUNCTION "player"."divorce_marriage"(p_char_id bigint)
RETURNS boolean
LANGUAGE plpgsql
SECURITY INVOKER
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

CREATE OR REPLACE FUNCTION "player"."upgrade_marriage_ring"(
    p_char_id bigint,
    p_ring_type integer
)
RETURNS boolean
LANGUAGE plpgsql
SECURITY INVOKER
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

CREATE OR REPLACE FUNCTION "player"."ppve_challenge_next_floor"(
    p_char_id bigint,
    p_max_floor integer,
    p_free_challenges integer,
    p_today text
)
RETURNS jsonb
LANGUAGE plpgsql
SECURITY INVOKER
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

CREATE OR REPLACE FUNCTION "player"."list_character_rankings"(
    p_category text,
    p_limit integer DEFAULT 50
)
RETURNS TABLE(
    rank integer,
    character_id bigint,
    name text,
    guild_name text,
    score bigint
)
LANGUAGE plpgsql
STABLE
SECURITY INVOKER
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

CREATE OR REPLACE FUNCTION "player"."transfer_character_pet"(
    p_pet_id bigint,
    p_from_char_id bigint,
    p_to_char_id bigint
)
RETURNS boolean
LANGUAGE plpgsql
SECURITY INVOKER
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

CREATE TABLE IF NOT EXISTS "player"."gift_codes" (
    "code" text PRIMARY KEY,
    "reward_money_bind" bigint NOT NULL DEFAULT 0,
    "reward_gold_bind" bigint NOT NULL DEFAULT 0,
    "reward_item_id" integer NOT NULL DEFAULT 0,
    "reward_item_qty" integer NOT NULL DEFAULT 0,
    "max_uses" integer NOT NULL DEFAULT 0,
    "used_count" integer NOT NULL DEFAULT 0,
    "expires_at" timestamp with time zone,
    "enabled" boolean NOT NULL DEFAULT true,
    "created_at" timestamp with time zone NOT NULL DEFAULT now()
);

INSERT INTO "player"."gift_codes" (
    "code", "reward_money_bind", "reward_gold_bind", "reward_item_id", "reward_item_qty", "max_uses", "enabled"
) VALUES
    ('WELCOME2026', 50000, 50, 0, 0, 0, true),
    ('BBMCGVIP', 100000, 100, 0, 0, 0, true)
ON CONFLICT ("code") DO NOTHING;

CREATE OR REPLACE FUNCTION "player"."redeem_gift_code_v2"(
    p_code text,
    p_char_id bigint
)
RETURNS TABLE(
    ok boolean,
    reward_money_bind bigint,
    reward_gold_bind bigint,
    reward_item_id integer,
    reward_item_qty integer
)
LANGUAGE plpgsql
SECURITY INVOKER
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

UPDATE "data"."data_tbl_achievement"
SET "reward_type" = 4,
    "reward_id" = CASE "id"
        WHEN 1021 THEN 277
        WHEN 2013 THEN 257
        WHEN 2017 THEN 256
        WHEN 4013 THEN 275
        WHEN 5050 THEN 279
        WHEN 6030 THEN 276
        WHEN 6078 THEN 278
        WHEN 6092 THEN 273
        WHEN 6226 THEN 344
        ELSE "reward_id"
    END,
    "reward_qty" = 1
WHERE "id" IN (1021, 2013, 2017, 4013, 5050, 6030, 6078, 6092, 6226)
  AND "reward_type" IS NULL;

UPDATE "data"."data_tbl_achievement"
SET "reward_type" = 1,
    "reward_id" = 0,
    "reward_qty" = GREATEST(COALESCE("award", 10) * 1000, 10000)
WHERE "is_award" = 1
  AND "reward_type" IS NULL;
