-- FEAT_14: Admin Shop Management columns/scanner and BB MCG default channel naming.

ALTER TABLE "data"."data_tbl_shop"
    ADD COLUMN IF NOT EXISTS "is_enabled" boolean NOT NULL DEFAULT true;

ALTER TABLE "data"."data_tbl_shop_slot"
    ADD COLUMN IF NOT EXISTS "is_enabled" boolean NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS "sale_price" numeric,
    ADD COLUMN IF NOT EXISTS "sale_start_at" timestamptz,
    ADD COLUMN IF NOT EXISTS "sale_end_at" timestamptz;

ALTER TABLE "data"."data_tbl_credit"
    ADD COLUMN IF NOT EXISTS "sale_price" numeric,
    ADD COLUMN IF NOT EXISTS "sale_start_at" timestamptz,
    ADD COLUMN IF NOT EXISTS "sale_end_at" timestamptz;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'data_tbl_shop_slot_sale_price_nonneg'
          AND conrelid = '"data"."data_tbl_shop_slot"'::regclass
    ) THEN
        ALTER TABLE "data"."data_tbl_shop_slot"
            ADD CONSTRAINT "data_tbl_shop_slot_sale_price_nonneg"
            CHECK ("sale_price" IS NULL OR "sale_price" >= 0);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'data_tbl_shop_slot_sale_window_valid'
          AND conrelid = '"data"."data_tbl_shop_slot"'::regclass
    ) THEN
        ALTER TABLE "data"."data_tbl_shop_slot"
            ADD CONSTRAINT "data_tbl_shop_slot_sale_window_valid"
            CHECK ("sale_start_at" IS NULL OR "sale_end_at" IS NULL OR "sale_end_at" >= "sale_start_at");
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'data_tbl_credit_sale_price_nonneg'
          AND conrelid = '"data"."data_tbl_credit"'::regclass
    ) THEN
        ALTER TABLE "data"."data_tbl_credit"
            ADD CONSTRAINT "data_tbl_credit_sale_price_nonneg"
            CHECK ("sale_price" IS NULL OR "sale_price" >= 0);
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'data_tbl_credit_sale_window_valid'
          AND conrelid = '"data"."data_tbl_credit"'::regclass
    ) THEN
        ALTER TABLE "data"."data_tbl_credit"
            ADD CONSTRAINT "data_tbl_credit_sale_window_valid"
            CHECK ("sale_start_at" IS NULL OR "sale_end_at" IS NULL OR "sale_end_at" >= "sale_start_at");
    END IF;
END $$;

CREATE OR REPLACE FUNCTION "data"."scan_all_shops"()
RETURNS TABLE (
    "source_table" text,
    "shop_id" integer,
    "name" text,
    "shop_type" integer,
    "category" text,
    "is_enabled" boolean,
    "slot_count" integer,
    "active_slot_count" integer,
    "sale_slot_count" integer,
    "npc_names" text,
    "currency_summary" text
)
LANGUAGE sql
SECURITY INVOKER
SET search_path TO ''
AS $function$
    WITH npc_agg AS (
        SELECT
            n."shop_id"::integer AS shop_id,
            string_agg(DISTINCT nullif(btrim(n."name"), ''), ', ' ORDER BY nullif(btrim(n."name"), '')) AS npc_names
        FROM "data"."data_tbl_npc" n
        WHERE n."shop_id" IS NOT NULL AND n."shop_id" > 0
        GROUP BY n."shop_id"::integer
    ),
    slot_agg AS (
        SELECT
            sl."sid"::integer AS shop_id,
            count(*)::integer AS slot_count,
            count(*) FILTER (WHERE coalesce(sl."is_enabled", true) AND sl."st" <> 5)::integer AS active_slot_count,
            count(*) FILTER (
                WHERE sl."sale_price" IS NOT NULL
                  AND sl."sale_price" >= 0
                  AND (sl."sale_start_at" IS NULL OR sl."sale_start_at" <= now())
                  AND (sl."sale_end_at" IS NULL OR sl."sale_end_at" >= now())
            )::integer AS sale_slot_count,
            bool_or(sl."gold" > 0) AS has_gold,
            bool_or(sl."money" > 0) AS has_money,
            bool_or(sl."point" > 0) AS has_point,
            bool_or(sl."p_type1" > 0 AND sl."p_num1" > 0) AS has_custom,
            string_agg(
                DISTINCT CASE WHEN sl."p_type1" > 0 AND sl."p_num1" > 0 THEN sl."p_type1"::integer::text END,
                ','
            ) AS custom_types
        FROM "data"."data_tbl_shop_slot" sl
        WHERE sl."sid" IS NOT NULL AND sl."sid" >= 0
        GROUP BY sl."sid"::integer
    ),
    regular_shops AS (
        SELECT
            'data_tbl_shop'::text AS source_table,
            s."id" AS shop_id,
            coalesce(nullif(btrim(s."name"), ''), 'Shop #' || s."id"::text) AS name,
            coalesce(s."type"::integer, 1) AS shop_type,
            CASE
                WHEN s."id" = 99 THEN 'VIP'
                WHEN s."id" IN (35, 36, 41, 65, 66, 67, 70, 81, 88, 89, 109) THEN 'Vàng'
                WHEN coalesce(s."type"::integer, 1) = 2
                     OR (coalesce(sa.has_point, false) AND NOT coalesce(sa.has_gold, false) AND NOT coalesce(sa.has_money, false))
                     OR coalesce(sa.has_custom, false) THEN 'Điểm'
                WHEN coalesce(na.npc_names, '') <> '' OR coalesce(s."type"::integer, 1) = 1 THEN 'NPC'
                ELSE 'Khác'
            END AS category,
            coalesce(s."is_enabled", true) AS is_enabled,
            coalesce(sa.slot_count, 0) AS slot_count,
            coalesce(sa.active_slot_count, 0) AS active_slot_count,
            coalesce(sa.sale_slot_count, 0) AS sale_slot_count,
            coalesce(na.npc_names, '') AS npc_names,
            coalesce(
                nullif(
                    concat_ws(
                        ', ',
                        CASE WHEN coalesce(sa.has_gold, false) THEN 'Vàng' END,
                        CASE WHEN coalesce(sa.has_money, false) THEN 'Bạc' END,
                        CASE WHEN coalesce(sa.has_point, false) THEN 'Điểm / Danh vọng' END,
                        CASE WHEN coalesce(sa.custom_types, '') <> '' THEN 'Tiền tệ #' || sa.custom_types END
                    ),
                    ''
                ),
                CASE WHEN coalesce(s."type"::integer, 1) = 2 THEN 'Điểm' ELSE 'Bạc / Vàng' END
            ) AS currency_summary
        FROM "data"."data_tbl_shop" s
        LEFT JOIN slot_agg sa ON sa.shop_id = s."id"
        LEFT JOIN npc_agg na ON na.shop_id = s."id"
    ),
    credit_shops AS (
        SELECT
            'data_tbl_credit'::text AS source_table,
            c."shop_id"::integer AS shop_id,
            'Shop Đổi Điểm #' || (c."shop_id"::integer)::text AS name,
            2::integer AS shop_type,
            'Điểm'::text AS category,
            bool_or(c."is_sell" > 0) AS is_enabled,
            count(*)::integer AS slot_count,
            count(*) FILTER (WHERE c."is_sell" > 0)::integer AS active_slot_count,
            count(*) FILTER (
                WHERE c."sale_price" IS NOT NULL
                  AND c."sale_price" >= 0
                  AND (c."sale_start_at" IS NULL OR c."sale_start_at" <= now())
                  AND (c."sale_end_at" IS NULL OR c."sale_end_at" >= now())
            )::integer AS sale_slot_count,
            ''::text AS npc_names,
            'Tín vật / Vật phẩm đổi'::text AS currency_summary
        FROM "data"."data_tbl_credit" c
        WHERE c."shop_id" IS NOT NULL AND c."shop_id" > 0
        GROUP BY c."shop_id"::integer
    )
    SELECT * FROM regular_shops
    UNION ALL
    SELECT * FROM credit_shops
    ORDER BY source_table ASC, shop_id ASC;
$function$;

GRANT EXECUTE ON FUNCTION "data"."scan_all_shops"() TO anon, authenticated, service_role;

CREATE OR REPLACE FUNCTION "public"."upsert_gateway_config"(
    "p_id" smallint,
    "p_name" text,
    "p_url" text,
    "p_max_clients" integer,
    "p_auction" boolean,
    "p_guild" boolean,
    "p_status" text,
    "p_sort_order" smallint
)
RETURNS "public"."gateway_config"
LANGUAGE sql
SECURITY INVOKER
SET search_path TO ''
AS $function$
    insert into "public"."gateway_config" (
        "id","name","url","max_clients","auction","guild","status","sort_order"
    )
    values (
        "p_id",
        coalesce(nullif(btrim("p_name"), ''), 'BB MCG ' || ("p_id"::integer + 1)::text),
        "p_url",
        "p_max_clients",
        "p_auction",
        "p_guild",
        "p_status",
        "p_sort_order"
    )
    on conflict ("id") do update
    set "name" = excluded."name",
        "url" = excluded."url",
        "max_clients" = excluded."max_clients",
        "auction" = excluded."auction",
        "guild" = excluded."guild",
        "status" = excluded."status",
        "sort_order" = excluded."sort_order"
    returning *;
$function$;
