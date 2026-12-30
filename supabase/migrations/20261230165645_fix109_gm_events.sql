SET local check_function_bodies = off;

CREATE TABLE "public"."gm_events" (
  "id"                 bigint                   GENERATED ALWAYS AS IDENTITY NOT NULL,
  "name"               text                     NOT NULL,
  "message"            text                     NOT NULL DEFAULT ''::text,
  "starts_at"          timestamp with time zone NOT NULL,
  "ends_at"            timestamp with time zone NOT NULL,
  "repeat_days"        smallint                 NOT NULL DEFAULT 0,
  "repeat_until"       timestamp with time zone,
  "exp_multiplier"     numeric(4,2)             NOT NULL DEFAULT 1,
  "silver_multiplier"  numeric(4,2)             NOT NULL DEFAULT 1,
  "drop_multiplier"    numeric(4,2)             NOT NULL DEFAULT 1,
  "upgrade_multiplier" numeric(4,2)             NOT NULL DEFAULT 1,
  "shop_discount"      smallint                 NOT NULL DEFAULT 0,
  "enabled"            boolean                  NOT NULL DEFAULT true,
  "created_at"         timestamp with time zone NOT NULL DEFAULT now(),
  "updated_at"         timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "gm_events_drop_multiplier_check" CHECK (((drop_multiplier >= (1)::numeric) AND (drop_multiplier <= (10)::numeric))),
  CONSTRAINT "gm_events_exp_multiplier_check" CHECK (((exp_multiplier >= (1)::numeric) AND (exp_multiplier <= (10)::numeric))),
  CONSTRAINT "gm_events_message_check" CHECK ((char_length(message) <= 200)),
  CONSTRAINT "gm_events_name_check" CHECK (((char_length(btrim(name)) >= 1) AND (char_length(btrim(name)) <= 80))),
  CONSTRAINT "gm_events_pkey" PRIMARY KEY (id),
  CONSTRAINT "gm_events_repeat_days_check" CHECK ((repeat_days = ANY (ARRAY[0, 1, 7]))),
  CONSTRAINT "gm_events_repeat_until" CHECK (((repeat_until IS NULL) OR (repeat_until > starts_at))),
  CONSTRAINT "gm_events_repeat_window" CHECK (((repeat_days = 0) OR ((ends_at - starts_at) <= make_interval(days => (repeat_days)::integer)))),
  CONSTRAINT "gm_events_shop_discount_check" CHECK (((shop_discount >= 0) AND (shop_discount <= 90))),
  CONSTRAINT "gm_events_silver_multiplier_check" CHECK (((silver_multiplier >= (1)::numeric) AND (silver_multiplier <= (10)::numeric))),
  CONSTRAINT "gm_events_upgrade_multiplier_check" CHECK (((upgrade_multiplier >= (1)::numeric) AND (upgrade_multiplier <= (3)::numeric))),
  CONSTRAINT "gm_events_window" CHECK ((ends_at > starts_at))
);

ALTER TABLE "public"."gm_events"
  ENABLE ROW LEVEL SECURITY;

REVOKE ALL ON TABLE "public"."gm_events" FROM "anon", "authenticated";

REVOKE ALL ON SEQUENCE "public"."gm_events_id_seq" FROM "anon";

REVOKE ALL ON SEQUENCE "public"."gm_events_id_seq" FROM "authenticated";

CREATE OR REPLACE FUNCTION public.delete_gm_event (
  p_id bigint
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with gone as (delete from "public"."gm_events" where "id" = p_id returning 1)
    select exists(select 1 from gone);
$function$;

REVOKE ALL ON FUNCTION "public"."delete_gm_event"(bigint) FROM PUBLIC, "anon", "authenticated";

CREATE OR REPLACE FUNCTION public.list_gm_events()
  RETURNS SETOF public.gm_events
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    select * from "public"."gm_events" order by "starts_at" desc, "id" desc;
$function$;

REVOKE ALL ON FUNCTION "public"."list_gm_events"() FROM PUBLIC, "anon", "authenticated";

CREATE OR REPLACE FUNCTION public.save_gm_event (
  p_id    bigint,
  p_event jsonb
)
  RETURNS SETOF public.gm_events
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
    v public.gm_events := jsonb_populate_record(null::public.gm_events, p_event);
begin
    if p_id is null then
        return query
        insert into "public"."gm_events" ("name", "message", "starts_at", "ends_at", "repeat_days", "repeat_until",
            "exp_multiplier", "silver_multiplier", "drop_multiplier", "upgrade_multiplier", "shop_discount", "enabled")
        values (v.name, coalesce(v.message, ''), v.starts_at, v.ends_at, coalesce(v.repeat_days, 0::smallint), v.repeat_until,
            coalesce(v.exp_multiplier, 1), coalesce(v.silver_multiplier, 1), coalesce(v.drop_multiplier, 1),
            coalesce(v.upgrade_multiplier, 1), coalesce(v.shop_discount, 0::smallint), coalesce(v.enabled, true))
        returning *;
    else
        return query
        update "public"."gm_events" e
        set "name" = v.name, "message" = coalesce(v.message, ''), "starts_at" = v.starts_at, "ends_at" = v.ends_at,
            "repeat_days" = coalesce(v.repeat_days, 0::smallint), "repeat_until" = v.repeat_until,
            "exp_multiplier" = coalesce(v.exp_multiplier, 1), "silver_multiplier" = coalesce(v.silver_multiplier, 1),
            "drop_multiplier" = coalesce(v.drop_multiplier, 1), "upgrade_multiplier" = coalesce(v.upgrade_multiplier, 1),
            "shop_discount" = coalesce(v.shop_discount, 0::smallint), "enabled" = coalesce(v.enabled, true)
        where e."id" = p_id
        returning e.*;
    end if;
end;
$function$;

REVOKE ALL ON FUNCTION "public"."save_gm_event"(bigint, jsonb) FROM PUBLIC, "anon", "authenticated";

CREATE TRIGGER trg_gm_events_notify
  AFTER INSERT OR DELETE OR UPDATE ON public.gm_events
  FOR EACH ROW
  EXECUTE FUNCTION public.notify_config_change();

CREATE TRIGGER trg_gm_events_touch
  BEFORE UPDATE ON public.gm_events
  FOR EACH ROW
  EXECUTE FUNCTION public.touch_updated_at();

REVOKE ALL ON FUNCTION "public"."delete_gm_event"(bigint) FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."delete_gm_event"(bigint) TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."delete_gm_event"(bigint) TO "service_role";

REVOKE ALL ON FUNCTION "public"."list_gm_events"() FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."list_gm_events"() TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."list_gm_events"() TO "service_role";

REVOKE ALL ON FUNCTION "public"."save_gm_event"(bigint, jsonb) FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."save_gm_event"(bigint, jsonb) TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."save_gm_event"(bigint, jsonb) TO "service_role";

REVOKE ALL ON SEQUENCE "public"."gm_events_id_seq" FROM "postgres";

GRANT SELECT, UPDATE, USAGE ON SEQUENCE "public"."gm_events_id_seq" TO "postgres";

REVOKE ALL ON SEQUENCE "public"."gm_events_id_seq" FROM "service_role";

GRANT SELECT, UPDATE, USAGE ON SEQUENCE "public"."gm_events_id_seq" TO "service_role";

REVOKE ALL ON TABLE "public"."gm_events" FROM "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."gm_events" TO "postgres";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "public"."gm_events" TO "service_role";
