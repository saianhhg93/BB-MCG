SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.add_guild_resources (
  p_guild_id    bigint,
  p_exp_delta   bigint,
  p_funds_delta bigint
)
  RETURNS TABLE (
    ok         boolean,
    experience bigint,
    funds      bigint
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
  v_exp bigint;
  v_funds bigint;
BEGIN
  UPDATE "player"."guilds" g
  SET "experience" = GREATEST(0, g."experience" + p_exp_delta),
      "funds" = GREATEST(0, g."funds" + p_funds_delta),
      "updated_at" = now()
  WHERE g."id" = p_guild_id
  RETURNING g."experience", g."funds" INTO v_exp, v_funds;

  IF NOT FOUND THEN
    RETURN QUERY SELECT false, 0::bigint, 0::bigint;
    RETURN;
  END IF;

  RETURN QUERY SELECT true, v_exp, v_funds;
END;
$function$;

CREATE OR REPLACE FUNCTION player.develop_guild_skill (
  p_guild_id         bigint,
  p_skill_id         integer,
  p_skill_level      integer,
  p_family_skill_ids integer[],
  p_money_cost       bigint,
  p_exp_cost         bigint
)
  RETURNS TABLE (
    ok     boolean,
    reason text
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
  v_funds bigint;
  v_exp bigint;
  v_guild_level integer;
  v_cur_level integer;
BEGIN
  IF p_money_cost < 0 OR p_exp_cost < 0 OR p_skill_level < 1 OR p_skill_level > 6 THEN
    RETURN QUERY SELECT false, 'invalid_input'::text;
    RETURN;
  END IF;

  SELECT g."funds", g."experience", g."level"
  INTO v_funds, v_exp, v_guild_level
  FROM "player"."guilds" g
  WHERE g."id" = p_guild_id
  FOR UPDATE;

  IF NOT FOUND THEN
    RETURN QUERY SELECT false, 'guild_not_found'::text;
    RETURN;
  END IF;

  IF v_guild_level < p_skill_level THEN
    RETURN QUERY SELECT false, 'guild_level_too_low'::text;
    RETURN;
  END IF;

  SELECT COALESCE(MAX(gs."level"), 0)
  INTO v_cur_level
  FROM "player"."guild_skills" gs
  WHERE gs."guild_id" = p_guild_id
    AND (
      gs."skill_id" = p_skill_id
      OR gs."skill_id" = ANY(COALESCE(p_family_skill_ids, ARRAY[]::integer[]))
    );

  IF v_cur_level >= p_skill_level THEN
    RETURN QUERY SELECT false, 'already_developed'::text;
    RETURN;
  END IF;

  IF p_skill_level <> v_cur_level + 1 THEN
    RETURN QUERY SELECT false, 'invalid_skill_level_order'::text;
    RETURN;
  END IF;

  IF v_funds < p_money_cost OR v_exp < p_exp_cost THEN
    RETURN QUERY SELECT false, 'insufficient_funds'::text;
    RETURN;
  END IF;

  UPDATE "player"."guilds"
  SET "funds" = "funds" - p_money_cost,
      "experience" = "experience" - p_exp_cost,
      "updated_at" = now()
  WHERE "id" = p_guild_id;

  INSERT INTO "player"."guild_skills" ("guild_id", "skill_id", "level")
  VALUES (p_guild_id, p_skill_id, p_skill_level)
  ON CONFLICT ("guild_id", "skill_id")
  DO UPDATE SET
    "level" = GREATEST("player"."guild_skills"."level", EXCLUDED."level");

  RETURN QUERY SELECT true, ''::text;
END;
$function$;

REVOKE ALL ON FUNCTION "player"."add_guild_resources"(bigint, bigint, bigint) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION "player"."add_guild_resources"(bigint, bigint, bigint) TO "service_role";
REVOKE ALL ON FUNCTION "player"."develop_guild_skill"(bigint, integer, integer, integer[], bigint, bigint) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION "player"."develop_guild_skill"(bigint, integer, integer, integer[], bigint, bigint) TO "service_role";
