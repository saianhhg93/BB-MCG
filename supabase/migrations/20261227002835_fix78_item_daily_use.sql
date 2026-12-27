SET local check_function_bodies = off;

CREATE TABLE "player"."character_item_daily_use" (
  "character_id" bigint  NOT NULL,
  "item_id"      integer NOT NULL,
  "day"          date    NOT NULL,
  "used"         integer NOT NULL DEFAULT 0,
  CONSTRAINT "character_item_daily_use_pkey" PRIMARY KEY (character_id, item_id, day)
);

ALTER TABLE "player"."character_item_daily_use"
  ENABLE ROW LEVEL SECURITY;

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

CREATE POLICY "character_item_daily_use_service_role" ON "player"."character_item_daily_use"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

REVOKE ALL ON FUNCTION "player"."consume_item_daily_use"(bigint, integer, date, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."consume_item_daily_use"(bigint, integer, date, integer) TO "service_role";

REVOKE ALL ON FUNCTION "player"."refund_item_daily_use"(bigint, integer, date, integer) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."refund_item_daily_use"(bigint, integer, date, integer) TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "player"."character_item_daily_use" TO "service_role";
