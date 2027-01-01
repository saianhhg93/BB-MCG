SET local check_function_bodies = off;

DROP VIEW "public"."vw_item_source";

CREATE OR REPLACE FUNCTION data.gold_digging_goods()
  RETURNS TABLE (
    item_id integer,
    name    text,
    amount  integer,
    price   integer,
    weight  double precision
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select g."item_id", coalesce(t."name", ''), g."amount", g."price", g."weight"::double precision
  from "data"."data_tbl_gold_digging" g
  join "data"."data_tbl_item_template" t on t."id" = g."item_id"
  where g."is_enabled" and g."price" > 0
  order by g."weight" desc, g."item_id";
$function$;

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

CREATE OR REPLACE FUNCTION player.gold_digging_shelf (
  p_character_id bigint
)
  RETURNS TABLE (
    day       text,
    free_used integer,
    slots     jsonb
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  select s."day"::text, s."free_used", s."slots"
  from "player"."gold_digging_shelves" s where s."character_id" = p_character_id;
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

CREATE OR REPLACE FUNCTION player.save_gold_digging_shelf (
  p_character_id bigint,
  p_day          text,
  p_free_used    integer,
  p_slots        jsonb
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  insert into "player"."gold_digging_shelves" ("character_id", "day", "free_used", "slots")
  values (p_character_id, p_day::date, p_free_used, p_slots)
  on conflict ("character_id") do update
    set "day" = excluded."day", "free_used" = excluded."free_used", "slots" = excluded."slots";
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

CREATE VIEW "public"."vw_item_source" WITH (security_invoker=on) AS  SELECT eq.id AS item_id,
    1 AS item_type,
    19 AS template_table_id,
    'equipt_template'::text AS template_table_name,
    (COALESCE(eq.type, (0)::numeric))::integer AS template_type,
    (COALESCE(eq.use_type, (0)::numeric))::integer AS use_type,
    (COALESCE(eq.kind, (0)::numeric))::integer AS kind,
    (COALESCE(eq.bind_type, (0)::numeric))::integer AS bind_type,
    (COALESCE(eq.tradable, (0)::numeric))::integer AS tradable,
    (COALESCE(eq.item_level, (0)::numeric))::integer AS template_level,
    eq.name,
    COALESCE(NULLIF(eq.description, ''::text), eq.info, ''::text) AS description,
    (COALESCE(eq.icon_code, (0)::numeric))::bigint AS icon_id,
    (COALESCE(eq.req_level, (0)::numeric))::integer AS required_level,
    (COALESCE(eq.price, (0)::numeric))::bigint AS price,
    GREATEST((COALESCE(eq.stack_max, (1)::numeric))::integer, 1) AS max_stack,
    0 AS dungeon_id,
    jsonb_build_object('color', (COALESCE(eq.color_code, eq.color, (0)::numeric))::integer, 'quality', (COALESCE(eq.item_level, eq.color, eq.color_code, (0)::numeric))::integer, 'item_type', (COALESCE(eq."position", (0)::numeric))::integer, 'set_id', (COALESCE(eq.suit_id, (0)::numeric))::integer, 'socket_count', (COALESCE(eq.hole_num, (0)::numeric))::integer, 'bind_prop_num', (COALESCE(eq.bind_prop_num, (0)::numeric))::integer, 'endure_max', (COALESCE(eq.endure_max, (0)::numeric))::integer, 'expire_minutes', (COALESCE(eq.t, (0)::numeric))::bigint, 'active_equip_id', (COALESCE(eq.active_equip_id, (0)::numeric))::integer, 'random_quality', '', 'stat_type_1', (COALESCE(eq.main_prop1, (0)::numeric))::integer, 'stat_value_1', (COALESCE(eq.main_prop_num1, (0)::numeric))::integer, 'growth_1', 0, 'stat_type_2', (COALESCE(eq.main_prop2, (0)::numeric))::integer, 'stat_value_2', (COALESCE(eq.main_prop_num2, (0)::numeric))::integer, 'growth_2', 0, 'stat_type_3', (COALESCE(eq.prop1, (0)::numeric))::integer, 'stat_value_3', (COALESCE(eq.prop_num1, (0)::numeric))::integer, 'growth_3', 0, 'stat_type_4', (COALESCE(eq.prop2, (0)::numeric))::integer, 'stat_value_4', (COALESCE(eq.prop_num2, (0)::numeric))::integer, 'growth_4', 0, 'stat_type_5', (COALESCE(eq.active_prop_type, (0)::numeric))::integer, 'stat_value_5', (COALESCE(eq.active_prop_num, (0)::numeric))::integer, 'growth_5', 0) AS meta,
    COALESCE(eq.req_class, ''::text) AS req_class,
    false AS is_box
   FROM data.data_tbl_equipt_template eq
UNION ALL
 SELECT it.id AS item_id,
        CASE
            WHEN ((COALESCE(it.type, (0)::numeric))::integer = 503) THEN 11
            WHEN ((COALESCE(it.type, (0)::numeric))::integer = 552) THEN 7
            WHEN ((COALESCE(it.kind, (0)::numeric))::integer = 6) THEN 3
            WHEN ((COALESCE(it.kind, (0)::numeric))::integer = 14) THEN 14
            ELSE 5
        END AS item_type,
    29 AS template_table_id,
    'item_template'::text AS template_table_name,
    (COALESCE(it.type, (0)::numeric))::integer AS template_type,
    (COALESCE(it.use_type, (0)::numeric))::integer AS use_type,
    (COALESCE(it.kind, (0)::numeric))::integer AS kind,
    (COALESCE(it.bind_type, (0)::numeric))::integer AS bind_type,
    (COALESCE(it.tradable, (0)::numeric))::integer AS tradable,
    (COALESCE(it.item_level, (0)::numeric))::integer AS template_level,
    it.name,
    COALESCE(NULLIF(it.description, ''::text), it.info, ''::text) AS description,
    (COALESCE(it.icon_code, (0)::numeric))::bigint AS icon_id,
    (COALESCE(it.req_level, (0)::numeric))::integer AS required_level,
    (COALESCE(it.price, (0)::numeric))::bigint AS price,
    GREATEST((COALESCE(it.stack_max, (1)::numeric))::integer, 1) AS max_stack,
    0 AS dungeon_id,
    jsonb_build_object('color', (COALESCE(it.color_code, it.color, (0)::numeric))::integer, 'quality', (COALESCE(it.item_level, it.color, it.color_code, (0)::numeric))::integer, 'item_type', (COALESCE(it.type, (0)::numeric))::integer, 'set_id', 0, 'socket_count', 0, 'bind_prop_num', 0, 'endure_max', 0, 'expire_minutes', (COALESCE(it.t, (0)::numeric))::bigint, 'active_equip_id', 0, 'random_quality', '', 'type', (COALESCE(it.type, (0)::numeric))::integer, 'level',
        CASE
            WHEN ((COALESCE(it.type, (0)::numeric))::integer = 503) THEN GREATEST((COALESCE(it.propl_num, (0)::numeric))::integer, (COALESCE(it.level, (0)::numeric))::integer)
            ELSE (COALESCE(it.level, (0)::numeric))::integer
        END, 'stat_1', (COALESCE(it.prop_type, (0)::numeric))::integer, 'value_1', (COALESCE(it.propl_num, (0)::numeric))::integer, 'stat_type_1', (COALESCE(it.prop_type, (0)::numeric))::integer, 'stat_value_1', (COALESCE(it.propl_num, (0)::numeric))::integer, 'growth_1', 0) AS meta,
    COALESCE(it.req_class, ''::text) AS req_class,
    ((EXISTS ( SELECT 1
           FROM data.data_tbl_item_award a
          WHERE (a.item_id = (it.id)::numeric))) OR (((COALESCE(it.type, (0)::numeric))::integer = ANY (ARRAY[500, 508, 550])) AND ((COALESCE(it.use_type, (0)::numeric))::integer = 1) AND ((COALESCE(it.i1, (0)::numeric))::integer > 0))) AS is_box
   FROM data.data_tbl_item_template it;

CREATE INDEX idx_data_tbl_item_award_item_id ON data.data_tbl_item_award USING btree (item_id);

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."vw_item_source" TO "anon", "authenticated";

REVOKE ALL ON TABLE "public"."vw_item_source" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."vw_item_source" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."vw_item_source" TO "service_role";
