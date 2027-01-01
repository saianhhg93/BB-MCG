SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.consume_item_daily_use (
  p_character_id bigint,
  p_item_id      integer,
  p_day          date,
  p_limit        integer
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
    IF p_limit IS NULL OR p_limit <= 0 THEN
        RETURN false;
    END IF;

    INSERT INTO "player"."character_item_daily_use" ("character_id", "item_id", "day", "used")
    VALUES (p_character_id, p_item_id, p_day, 1)
    ON CONFLICT ("character_id", "item_id", "day")
    DO UPDATE SET "used" = "player"."character_item_daily_use"."used" + 1
    WHERE "player"."character_item_daily_use"."used" < p_limit;

    RETURN FOUND;
END;
$function$;

CREATE OR REPLACE FUNCTION player.preview_gift_code_v2 (
  p_code    text,
  p_char_id bigint
)
  RETURNS TABLE (
    ok                boolean,
    reason            text,
    reward_money_bind bigint,
    reward_gold_bind  bigint,
    reward_item_id    integer,
    reward_item_qty   integer
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
#variable_conflict use_column
DECLARE
    v_norm text := upper(btrim(coalesce(p_code, '')));
    v_rec "player"."gift_codes"%ROWTYPE;
BEGIN
    IF char_length(v_norm) < 6 OR char_length(v_norm) > 12 THEN
        RETURN QUERY SELECT false, 'not_found'::text, 0::bigint, 0::bigint, 0, 0;
        RETURN;
    END IF;

    SELECT gc.*
    INTO v_rec
    FROM "player"."gift_codes" AS gc
    WHERE gc."code" = v_norm;

    IF NOT FOUND THEN
        RETURN QUERY SELECT false, 'not_found'::text, 0::bigint, 0::bigint, 0, 0;
        RETURN;
    END IF;

    IF NOT v_rec."enabled" THEN
        RETURN QUERY SELECT false, 'inactive'::text, 0::bigint, 0::bigint, 0, 0;
        RETURN;
    END IF;

    IF v_rec."expires_at" IS NOT NULL AND v_rec."expires_at" < now() THEN
        RETURN QUERY SELECT false, 'expired'::text, 0::bigint, 0::bigint, 0, 0;
        RETURN;
    END IF;

    IF EXISTS (
        SELECT 1
        FROM "player"."gift_code_redemptions" AS gr
        WHERE gr."code" = v_norm
          AND gr."character_id" = p_char_id
    ) THEN
        RETURN QUERY SELECT false, 'already_redeemed'::text, 0::bigint, 0::bigint, 0, 0;
        RETURN;
    END IF;

    IF v_rec."max_uses" > 0 AND v_rec."used_count" >= v_rec."max_uses" THEN
        RETURN QUERY SELECT false, 'exhausted'::text, 0::bigint, 0::bigint, 0, 0;
        RETURN;
    END IF;

    RETURN QUERY SELECT
        true,
        'ok'::text,
        v_rec."reward_money_bind",
        v_rec."reward_gold_bind",
        v_rec."reward_item_id",
        v_rec."reward_item_qty";
END;
$function$;

CREATE OR REPLACE FUNCTION player.refund_gift_code_v2 (
  p_code    text,
  p_char_id bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_norm text := upper(btrim(coalesce(p_code, '')));
BEGIN
    DELETE FROM "player"."gift_code_redemptions" AS gr
    WHERE gr."code" = v_norm
      AND gr."character_id" = p_char_id;

    IF NOT FOUND THEN
        RETURN false;
    END IF;

    UPDATE "player"."gift_codes" AS gc
    SET "used_count" = GREATEST(0, gc."used_count" - 1)
    WHERE gc."code" = v_norm;

    RETURN true;
END;
$function$;

CREATE OR REPLACE FUNCTION player.refund_item_daily_use (
  p_character_id bigint,
  p_item_id      integer,
  p_day          date,
  p_amount       integer DEFAULT 1
)
  RETURNS integer
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_used integer;
BEGIN
    IF p_amount IS NULL OR p_amount <= 0 THEN
        RETURN 0;
    END IF;

    UPDATE "player"."character_item_daily_use"
    SET "used" = greatest(0, "used" - p_amount)
    WHERE "character_id" = p_character_id
      AND "item_id" = p_item_id
      AND "day" = p_day
    RETURNING "used" INTO v_used;

    IF NOT FOUND THEN
        RETURN 0;
    END IF;

    RETURN v_used;
END;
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

CREATE OR REPLACE FUNCTION public.preview_giftcode (
  p_code         text,
  p_character_id bigint
)
  RETURNS TABLE (
    ok          boolean,
    reason      text,
    campaign_id bigint,
    code_id     bigint,
    rewards     jsonb
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
#variable_conflict use_column
DECLARE
    v_norm text := lower(btrim(coalesce(p_code, '')));
    v_code "public"."giftcode_codes"%ROWTYPE;
    v_camp "public"."giftcode_campaigns"%ROWTYPE;
    v_player_uses bigint := 0;
    v_rewards jsonb := '[]'::jsonb;
BEGIN
    IF v_norm = '' THEN
        RETURN QUERY SELECT false, 'not_found'::text, 0::bigint, 0::bigint, '[]'::jsonb;
        RETURN;
    END IF;

    SELECT k.*
    INTO v_code
    FROM "public"."giftcode_codes" AS k
    WHERE k."code_norm" = v_norm;

    IF NOT FOUND THEN
        RETURN QUERY SELECT false, 'not_found'::text, 0::bigint, 0::bigint, '[]'::jsonb;
        RETURN;
    END IF;

    SELECT c.*
    INTO v_camp
    FROM "public"."giftcode_campaigns" AS c
    WHERE c."id" = v_code."campaign_id";

    IF NOT FOUND THEN
        RETURN QUERY SELECT false, 'not_found'::text, 0::bigint, 0::bigint, '[]'::jsonb;
        RETURN;
    END IF;

    IF v_camp."status" <> 1 OR v_code."status" <> 1 THEN
        RETURN QUERY SELECT false, 'inactive'::text, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    IF v_camp."starts_at" IS NOT NULL AND now() < v_camp."starts_at" THEN
        RETURN QUERY SELECT false, 'not_started'::text, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    IF v_camp."ends_at" IS NOT NULL AND now() > v_camp."ends_at" THEN
        RETURN QUERY SELECT false, 'expired'::text, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    IF EXISTS (
        SELECT 1
        FROM "public"."giftcode_redemptions" AS gr
        WHERE gr."code_id" = v_code."id"
          AND gr."character_id" = p_character_id
    ) THEN
        RETURN QUERY SELECT false, 'already_redeemed'::text, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    IF v_camp."max_uses_per_player" > 0 THEN
        SELECT count(*)
        INTO v_player_uses
        FROM "public"."giftcode_redemptions" AS gr
        WHERE gr."campaign_id" = v_camp."id"
          AND gr."character_id" = p_character_id;

        IF v_player_uses >= v_camp."max_uses_per_player" THEN
            RETURN QUERY SELECT false, 'player_limit_reached'::text, v_camp."id", v_code."id", '[]'::jsonb;
            RETURN;
        END IF;
    END IF;

    IF (v_code."max_uses" > 0 AND v_code."redeemed_count" >= v_code."max_uses")
       OR (v_camp."max_total_uses" > 0 AND v_camp."redeemed_count" >= v_camp."max_total_uses") THEN
        RETURN QUERY SELECT false, 'exhausted'::text, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    SELECT coalesce(
        jsonb_agg(
            jsonb_build_object(
                'reward_type', r."reward_type",
                'amount', r."amount",
                'payload', r."payload"
            )
            ORDER BY r."sort_order", r."id"
        ),
        '[]'::jsonb
    )
    INTO v_rewards
    FROM "public"."giftcode_rewards" AS r
    WHERE r."campaign_id" = v_camp."id";

    RETURN QUERY SELECT true, 'ok'::text, v_camp."id", v_code."id", v_rewards;
END;
$function$;

REVOKE ALL ON FUNCTION "public"."preview_giftcode"(text, bigint) FROM "anon", "authenticated";

CREATE OR REPLACE FUNCTION public.redeem_giftcode (
  p_code         text,
  p_character_id bigint
)
  RETURNS TABLE (
    ok            boolean,
    reason        text,
    redemption_id bigint,
    campaign_id   bigint,
    code_id       bigint,
    rewards       jsonb
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
#variable_conflict use_column
DECLARE
    v_norm text := lower(btrim(coalesce(p_code, '')));
    v_camp_id bigint;
    v_code_id bigint;
    v_camp "public"."giftcode_campaigns"%ROWTYPE;
    v_code "public"."giftcode_codes"%ROWTYPE;
    v_player_uses bigint := 0;
    v_rewards jsonb := '[]'::jsonb;
    v_redemption_id bigint;
BEGIN
    IF v_norm = '' THEN
        RETURN QUERY SELECT false, 'not_found'::text, 0::bigint, 0::bigint, 0::bigint, '[]'::jsonb;
        RETURN;
    END IF;

    SELECT k."id", k."campaign_id"
    INTO v_code_id, v_camp_id
    FROM "public"."giftcode_codes" AS k
    WHERE k."code_norm" = v_norm;

    IF NOT FOUND THEN
        RETURN QUERY SELECT false, 'not_found'::text, 0::bigint, 0::bigint, 0::bigint, '[]'::jsonb;
        RETURN;
    END IF;

    SELECT c.*
    INTO v_camp
    FROM "public"."giftcode_campaigns" AS c
    WHERE c."id" = v_camp_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RETURN QUERY SELECT false, 'not_found'::text, 0::bigint, 0::bigint, 0::bigint, '[]'::jsonb;
        RETURN;
    END IF;

    SELECT k.*
    INTO v_code
    FROM "public"."giftcode_codes" AS k
    WHERE k."id" = v_code_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RETURN QUERY SELECT false, 'not_found'::text, 0::bigint, 0::bigint, 0::bigint, '[]'::jsonb;
        RETURN;
    END IF;

    IF v_camp."status" <> 1 OR v_code."status" <> 1 THEN
        RETURN QUERY SELECT false, 'inactive'::text, 0::bigint, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    IF v_camp."starts_at" IS NOT NULL AND now() < v_camp."starts_at" THEN
        RETURN QUERY SELECT false, 'not_started'::text, 0::bigint, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    IF v_camp."ends_at" IS NOT NULL AND now() > v_camp."ends_at" THEN
        RETURN QUERY SELECT false, 'expired'::text, 0::bigint, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    IF EXISTS (
        SELECT 1
        FROM "public"."giftcode_redemptions" AS gr
        WHERE gr."code_id" = v_code."id"
          AND gr."character_id" = p_character_id
    ) THEN
        RETURN QUERY SELECT false, 'already_redeemed'::text, 0::bigint, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    IF v_camp."max_uses_per_player" > 0 THEN
        SELECT count(*)
        INTO v_player_uses
        FROM "public"."giftcode_redemptions" AS gr
        WHERE gr."campaign_id" = v_camp."id"
          AND gr."character_id" = p_character_id;

        IF v_player_uses >= v_camp."max_uses_per_player" THEN
            RETURN QUERY SELECT false, 'player_limit_reached'::text, 0::bigint, v_camp."id", v_code."id", '[]'::jsonb;
            RETURN;
        END IF;
    END IF;

    IF (v_code."max_uses" > 0 AND v_code."redeemed_count" >= v_code."max_uses")
       OR (v_camp."max_total_uses" > 0 AND v_camp."redeemed_count" >= v_camp."max_total_uses") THEN
        RETURN QUERY SELECT false, 'exhausted'::text, 0::bigint, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    SELECT coalesce(
        jsonb_agg(
            jsonb_build_object(
                'reward_type', r."reward_type",
                'amount', r."amount",
                'payload', r."payload"
            )
            ORDER BY r."sort_order", r."id"
        ),
        '[]'::jsonb
    )
    INTO v_rewards
    FROM "public"."giftcode_rewards" AS r
    WHERE r."campaign_id" = v_camp."id";

    INSERT INTO "public"."giftcode_redemptions" (
        "campaign_id",
        "code_id",
        "character_id",
        "reward_snapshot"
    )
    VALUES (
        v_camp."id",
        v_code."id",
        p_character_id,
        v_rewards
    )
    ON CONFLICT ("code_id", "character_id") DO NOTHING
    RETURNING "id" INTO v_redemption_id;

    IF v_redemption_id IS NULL THEN
        RETURN QUERY SELECT false, 'already_redeemed'::text, 0::bigint, v_camp."id", v_code."id", '[]'::jsonb;
        RETURN;
    END IF;

    UPDATE "public"."giftcode_codes" AS k
    SET "redeemed_count" = k."redeemed_count" + 1,
        "last_redeemed_at" = now(),
        "updated_at" = now()
    WHERE k."id" = v_code."id";

    UPDATE "public"."giftcode_campaigns" AS c
    SET "redeemed_count" = c."redeemed_count" + 1,
        "updated_at" = now()
    WHERE c."id" = v_camp."id";

    RETURN QUERY SELECT true, 'ok'::text, v_redemption_id, v_camp."id", v_code."id", v_rewards;
END;
$function$;

REVOKE ALL ON FUNCTION "public"."redeem_giftcode"(text, bigint) FROM "anon", "authenticated";

CREATE OR REPLACE FUNCTION public.refund_giftcode_redemption (
  p_redemption_id bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_camp_id bigint;
    v_code_id bigint;
    v_last_at timestamp with time zone;
BEGIN
    DELETE FROM "public"."giftcode_redemptions" AS gr
    WHERE gr."id" = p_redemption_id
    RETURNING gr."campaign_id", gr."code_id" INTO v_camp_id, v_code_id;

    IF NOT FOUND THEN
        RETURN false;
    END IF;

    PERFORM 1
    FROM "public"."giftcode_campaigns" AS c
    WHERE c."id" = v_camp_id
    FOR UPDATE;

    PERFORM 1
    FROM "public"."giftcode_codes" AS k
    WHERE k."id" = v_code_id
    FOR UPDATE;

    SELECT max(gr."redeemed_at")
    INTO v_last_at
    FROM "public"."giftcode_redemptions" AS gr
    WHERE gr."code_id" = v_code_id;

    UPDATE "public"."giftcode_codes" AS k
    SET "redeemed_count" = GREATEST(0, k."redeemed_count" - 1),
        "last_redeemed_at" = v_last_at,
        "updated_at" = now()
    WHERE k."id" = v_code_id;

    UPDATE "public"."giftcode_campaigns" AS c
    SET "redeemed_count" = GREATEST(0, c."redeemed_count" - 1),
        "updated_at" = now()
    WHERE c."id" = v_camp_id;

    RETURN true;
END;
$function$;

REVOKE ALL ON FUNCTION "public"."refund_giftcode_redemption"(bigint) FROM "anon", "authenticated";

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

GRANT EXECUTE ON FUNCTION "public"."preview_giftcode"(text, bigint) TO PUBLIC;

REVOKE ALL ON FUNCTION "public"."preview_giftcode"(text, bigint) FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."preview_giftcode"(text, bigint) TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."preview_giftcode"(text, bigint) TO "service_role";

GRANT EXECUTE ON FUNCTION "public"."redeem_giftcode"(text, bigint) TO PUBLIC;

REVOKE ALL ON FUNCTION "public"."redeem_giftcode"(text, bigint) FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."redeem_giftcode"(text, bigint) TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."redeem_giftcode"(text, bigint) TO "service_role";

GRANT EXECUTE ON FUNCTION "public"."refund_giftcode_redemption"(bigint) TO PUBLIC;

REVOKE ALL ON FUNCTION "public"."refund_giftcode_redemption"(bigint) FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."refund_giftcode_redemption"(bigint) TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."refund_giftcode_redemption"(bigint) TO "service_role";
