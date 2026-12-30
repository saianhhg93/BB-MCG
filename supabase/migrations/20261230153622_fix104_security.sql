SET local check_function_bodies = off;

ALTER DEFAULT PRIVILEGES FOR ROLE "postgres" IN SCHEMA "public" REVOKE ALL ON SEQUENCES FROM "anon";

ALTER DEFAULT PRIVILEGES FOR ROLE "postgres" IN SCHEMA "public" REVOKE ALL ON SEQUENCES FROM "authenticated";

ALTER DEFAULT PRIVILEGES FOR ROLE "postgres" IN SCHEMA "public" REVOKE ALL ON FUNCTIONS FROM "anon";

ALTER DEFAULT PRIVILEGES FOR ROLE "postgres" IN SCHEMA "public" REVOKE ALL ON FUNCTIONS FROM "authenticated";

ALTER DEFAULT PRIVILEGES FOR ROLE "postgres" IN SCHEMA "public" REVOKE ALL ON TABLES FROM "anon";

ALTER DEFAULT PRIVILEGES FOR ROLE "postgres" IN SCHEMA "public" REVOKE ALL ON TABLES FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."account_exists_by_username"(text) FROM "anon";

REVOKE ALL ON FUNCTION "public"."account_exists_by_username"(text) FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."delete_gateway_config"(smallint) FROM "anon";

REVOKE ALL ON FUNCTION "public"."delete_gateway_config"(smallint) FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."delete_kv_setting"(text, text) FROM "anon";

REVOKE ALL ON FUNCTION "public"."delete_kv_setting"(text, text) FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."list_game_tuning"() FROM "anon";

REVOKE ALL ON FUNCTION "public"."list_game_tuning"() FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."list_gateway_config"() FROM "anon";

REVOKE ALL ON FUNCTION "public"."list_gateway_config"() FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."list_gift_boxes"(text, integer, integer) FROM "anon";

REVOKE ALL ON FUNCTION "public"."list_gift_boxes"(text, integer, integer) FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."list_gm_settings"() FROM "anon";

REVOKE ALL ON FUNCTION "public"."list_gm_settings"() FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."list_server_settings"() FROM "anon";

REVOKE ALL ON FUNCTION "public"."list_server_settings"() FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."notify_config_change"() FROM "anon";

REVOKE ALL ON FUNCTION "public"."notify_config_change"() FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."set_kv_setting"(text, text, jsonb, text, text) FROM "anon";

REVOKE ALL ON FUNCTION "public"."set_kv_setting"(text, text, jsonb, text, text) FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."touch_updated_at"() FROM "anon";

REVOKE ALL ON FUNCTION "public"."touch_updated_at"() FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."update_account_last_login"(uuid, timestamp WITH time zone) FROM "anon";

REVOKE ALL ON FUNCTION "public"."update_account_last_login"(uuid, timestamp WITH time zone) FROM "authenticated";

REVOKE ALL ON FUNCTION "public"."upsert_gateway_config"(smallint, text, text, integer, boolean, boolean, text, smallint) FROM "anon";

REVOKE ALL ON FUNCTION "public"."upsert_gateway_config"(smallint, text, text, integer, boolean, boolean, text, smallint) FROM "authenticated";

REVOKE ALL ON TABLE "public"."game_tuning" FROM "anon";

REVOKE ALL ON TABLE "public"."game_tuning" FROM "authenticated";

REVOKE ALL ON TABLE "public"."gateway_config" FROM "anon";

REVOKE ALL ON TABLE "public"."gateway_config" FROM "authenticated";

REVOKE ALL ON TABLE "public"."gm_settings" FROM "anon";

REVOKE ALL ON TABLE "public"."gm_settings" FROM "authenticated";

REVOKE ALL ON TABLE "public"."server_settings" FROM "anon";

REVOKE ALL ON TABLE "public"."server_settings" FROM "authenticated";

CREATE TABLE "public"."dashboard_admins" (
  "user_id"    uuid                     NOT NULL,
  "created_at" timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "dashboard_admins_pkey" PRIMARY KEY (user_id)
);

ALTER TABLE "public"."dashboard_admins"
  ENABLE ROW LEVEL SECURITY;

REVOKE ALL ON TABLE "public"."dashboard_admins" FROM "anon", "authenticated";

ALTER TABLE "public"."game_tuning"
  ENABLE ROW LEVEL SECURITY;

ALTER TABLE "public"."gateway_config"
  ENABLE ROW LEVEL SECURITY;

ALTER TABLE "public"."gm_settings"
  ENABLE ROW LEVEL SECURITY;

ALTER TABLE "public"."server_settings"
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

CREATE OR REPLACE FUNCTION public.change_account_password (
  p_username text,
  p_old_md5  text,
  p_new_md5  text
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with "target" as (
        select "id", "password_hash" from "public"."get_account_by_username"("p_username")
    ), "upd" as (
        update "public"."accounts" "a"
        set "password_hash" = "p_new_md5"
        from "target" "t"
        where "a"."id" = "t"."id"
          and (
              "t"."password_hash" = "p_old_md5"
              or ("t"."password_hash" like '$2%' and "extensions"."crypt"("p_old_md5", "t"."password_hash") = "t"."password_hash")
          )
        returning 1
    )
    select exists (select 1 from "upd");
$function$;

REVOKE ALL ON FUNCTION "public"."change_account_password"(text, text, text) FROM PUBLIC, "anon", "authenticated";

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

CREATE OR REPLACE FUNCTION public.grant_dashboard_admin (
  p_email text
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with "u" as (
        select "id" from "auth"."users"
        where lower("email") = lower(btrim("p_email")) and "email_confirmed_at" is not null
    ), "ins" as (
        insert into "public"."dashboard_admins" ("user_id")
        select "id" from "u"
        on conflict ("user_id") do nothing
    )
    select exists (select 1 from "u");
$function$;

REVOKE ALL ON FUNCTION "public"."grant_dashboard_admin"(text) FROM PUBLIC, "anon", "authenticated";

CREATE OR REPLACE FUNCTION public.is_admin()
  RETURNS boolean
  LANGUAGE sql
  STABLE
  SECURITY DEFINER
  SET search_path TO ''
  AS $function$
    select exists (
        select 1 from "public"."dashboard_admins" where "user_id" = (select "auth"."uid"())
    );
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

ALTER TABLE "public"."dashboard_admins"
  ADD CONSTRAINT "dashboard_admins_user_id_fkey" FOREIGN KEY (user_id) REFERENCES auth.users(id) ON DELETE CASCADE;

REVOKE ALL ON FUNCTION "public"."account_exists_by_username"(text) FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."change_account_password"(text, text, text) FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."change_account_password"(text, text, text) TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."change_account_password"(text, text, text) TO "service_role";

REVOKE ALL ON FUNCTION "public"."delete_gateway_config"(smallint) FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."delete_kv_setting"(text, text) FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."grant_dashboard_admin"(text) FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."grant_dashboard_admin"(text) TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."grant_dashboard_admin"(text) TO "service_role";

REVOKE ALL ON FUNCTION "public"."list_game_tuning"() FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."list_gateway_config"() FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."list_gift_boxes"(text, integer, integer) FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."list_gm_settings"() FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."list_server_settings"() FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."notify_config_change"() FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."set_kv_setting"(text, text, jsonb, text, text) FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."touch_updated_at"() FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."update_account_last_login"(uuid, timestamp WITH time zone) FROM PUBLIC;

REVOKE ALL ON FUNCTION "public"."upsert_gateway_config"(smallint, text, text, integer, boolean, boolean, text, smallint) FROM PUBLIC;

REVOKE ALL ON TABLE "public"."dashboard_admins" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."dashboard_admins" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."dashboard_admins" TO "service_role";
