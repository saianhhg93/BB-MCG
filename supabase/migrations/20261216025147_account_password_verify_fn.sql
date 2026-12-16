SET local check_function_bodies = off;

CREATE EXTENSION IF NOT EXISTS "pg_net" SCHEMA "extensions";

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
        FROM public.accounts a
        WHERE lower(a.username) = lower(p_username)
          AND (
              a.password_hash = p_md5_password
              OR (
                  a.password_hash LIKE '$2%'
                  AND extensions.crypt(p_md5_password, a.password_hash) = a.password_hash
              )
          )
    );
$function$;

REVOKE ALL ON FUNCTION "public"."verify_account_password"(text, text) FROM PUBLIC, "anon", "authenticated";

COMMENT ON EXTENSION "pg_net" IS 'Async HTTP';

REVOKE ALL ON FUNCTION "public"."verify_account_password"(text, text) FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."verify_account_password"(text, text) TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."verify_account_password"(text, text) TO "service_role";
