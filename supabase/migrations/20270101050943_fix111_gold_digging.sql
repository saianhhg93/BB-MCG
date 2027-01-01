SET local check_function_bodies = off;

CREATE TABLE "data"."data_tbl_gold_digging" (
  "item_id"    integer NOT NULL,
  "amount"     integer NOT NULL DEFAULT 1,
  "price"      integer NOT NULL DEFAULT 0,
  "weight"     numeric NOT NULL,
  "is_enabled" boolean NOT NULL DEFAULT true,
  CONSTRAINT "data_tbl_gold_digging_amount_check" CHECK (((amount >= 1) AND (amount <= 999))),
  CONSTRAINT "data_tbl_gold_digging_pkey" PRIMARY KEY (item_id),
  CONSTRAINT "data_tbl_gold_digging_price_check" CHECK ((price >= 0)),
  CONSTRAINT "data_tbl_gold_digging_weight_check" CHECK ((weight > (0)::numeric))
);

ALTER TABLE "data"."data_tbl_gold_digging"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."gold_digging_shelves" (
  "character_id" bigint  NOT NULL,
  "day"          date    NOT NULL,
  "free_used"    integer NOT NULL DEFAULT 0,
  "slots"        jsonb   NOT NULL DEFAULT '[]'::jsonb,
  CONSTRAINT "gold_digging_shelves_pkey" PRIMARY KEY (character_id)
);

ALTER TABLE "player"."gold_digging_shelves"
  ENABLE ROW LEVEL SECURITY;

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

ALTER TABLE "player"."gold_digging_shelves"
  ADD CONSTRAINT "gold_digging_shelves_character_id_fkey" FOREIGN KEY (character_id) REFERENCES player.characters(id) ON DELETE CASCADE;

REVOKE ALL ON FUNCTION "data"."gold_digging_goods"() FROM PUBLIC;

REVOKE ALL ON FUNCTION "player"."gold_digging_shelf"(bigint) FROM PUBLIC;

REVOKE ALL ON FUNCTION "player"."save_gold_digging_shelf"(bigint, text, integer, jsonb) FROM PUBLIC;

GRANT DELETE, INSERT, SELECT, UPDATE ON TABLE "data"."data_tbl_gold_digging" TO "service_role";
