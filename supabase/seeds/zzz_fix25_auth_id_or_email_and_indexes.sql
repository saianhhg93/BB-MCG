-- FIX_25: Harden ID/Email login lookup with trimming, deterministic ordering, case-insensitive exists check, and indexes.
CREATE OR REPLACE FUNCTION "public"."get_account_by_username"("p_username" text)
  RETURNS SETOF "public"."accounts"
  LANGUAGE "sql"
  STABLE
  SET "search_path" TO ''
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

CREATE OR REPLACE FUNCTION "public"."verify_account_password"("p_username" text, "p_md5_password" text)
  RETURNS boolean
  LANGUAGE "sql"
  SET "search_path" TO ''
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

CREATE OR REPLACE FUNCTION "public"."account_exists_by_username"("p_username" text)
  RETURNS boolean
  LANGUAGE "sql"
  STABLE
  SET "search_path" TO ''
AS $function$
    SELECT EXISTS (
        SELECT 1
        FROM "public"."accounts"
        WHERE lower("username") = lower(btrim("p_username"))
           OR ("email" IS NOT NULL AND btrim("email") <> '' AND lower(btrim("email")) = lower(btrim("p_username")))
    );
$function$;

CREATE INDEX IF NOT EXISTS "idx_accounts_username_lower"
  ON "public"."accounts" (lower("username"));

CREATE INDEX IF NOT EXISTS "idx_accounts_email_lower"
  ON "public"."accounts" (lower(btrim("email")))
  WHERE "email" IS NOT NULL AND btrim("email") <> '';

UPDATE "public"."accounts"
SET "email" = 'admin1@example.com'
WHERE "id" = '00000000-0000-0000-0000-000000000001' AND "email" = 'admin@example.com';

UPDATE "public"."accounts"
SET "email" = 'admin2@example.com'
WHERE "id" = '00000000-0000-0000-0000-000000000002' AND "email" = 'admin@example.com';
