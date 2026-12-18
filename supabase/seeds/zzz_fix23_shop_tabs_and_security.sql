-- FIX_23: Populate System Gold Shop special tabs (Hot st=1, Discount st=2, LimitTime st=3, New st=4)
-- and apply RLS + service_role-only GRANT hardening to FIX_22 player tables/functions.
BEGIN;

WITH ranked_gold_slots AS (
    SELECT
        id,
        ROW_NUMBER() OVER (PARTITION BY sid ORDER BY position ASC, id ASC) AS rn
    FROM "data"."data_tbl_shop_slot"
    WHERE id >= 2000000
      AND sid IN (35, 36, 65, 66, 67, 81, 88, 89)
)
UPDATE "data"."data_tbl_shop_slot" AS s
SET
    st = CASE
        WHEN r.rn IN (1, 2) THEN 1
        WHEN r.rn IN (3, 4) THEN 2
        WHEN r.rn = 5 THEN 3
        WHEN r.rn IN (6, 7) THEN 4
        ELSE 0
    END,
    sale = CASE
        WHEN r.rn IN (3, 4) THEN 1
        ELSE 0
    END,
    amount = CASE
        WHEN r.rn = 5 THEN 99
        ELSE -1
    END
FROM ranked_gold_slots AS r
WHERE s.id = r.id;

ALTER TABLE "player"."gift_codes" ENABLE ROW LEVEL SECURITY;
REVOKE ALL ON TABLE "player"."gift_codes" FROM PUBLIC, anon, authenticated;
GRANT ALL ON TABLE "player"."gift_codes" TO service_role;

REVOKE ALL ON FUNCTION "player"."add_character_daily_act_online_seconds"(bigint, date, integer) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."add_character_daily_act_online_seconds"(bigint, date, integer) TO service_role;

REVOKE ALL ON FUNCTION "player"."upsert_guild_skill"(bigint, integer, integer) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."upsert_guild_skill"(bigint, integer, integer) TO service_role;

REVOKE ALL ON FUNCTION "player"."get_guild_buildings"(bigint) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."get_guild_buildings"(bigint) TO service_role;

REVOKE ALL ON FUNCTION "player"."set_guild_buildings"(bigint, jsonb) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."set_guild_buildings"(bigint, jsonb) TO service_role;

REVOKE ALL ON FUNCTION "player"."add_marriage_intimacy"(bigint, integer) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."add_marriage_intimacy"(bigint, integer) TO service_role;

REVOKE ALL ON FUNCTION "player"."divorce_marriage"(bigint) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."divorce_marriage"(bigint) TO service_role;

REVOKE ALL ON FUNCTION "player"."upgrade_marriage_ring"(bigint, integer) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."upgrade_marriage_ring"(bigint, integer) TO service_role;

REVOKE ALL ON FUNCTION "player"."ppve_challenge_next_floor"(bigint, integer, integer, text) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."ppve_challenge_next_floor"(bigint, integer, integer, text) TO service_role;

REVOKE ALL ON FUNCTION "player"."list_character_rankings"(text, integer) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."list_character_rankings"(text, integer) TO service_role;

REVOKE ALL ON FUNCTION "player"."transfer_character_pet"(bigint, bigint, bigint) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."transfer_character_pet"(bigint, bigint, bigint) TO service_role;

REVOKE ALL ON FUNCTION "player"."redeem_gift_code_v2"(text, bigint) FROM PUBLIC, anon, authenticated;
GRANT EXECUTE ON FUNCTION "player"."redeem_gift_code_v2"(text, bigint) TO service_role;

COMMIT;
