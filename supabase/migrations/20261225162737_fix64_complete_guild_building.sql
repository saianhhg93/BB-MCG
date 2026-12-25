SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.complete_guild_building (
  p_guild_id        bigint,
  p_extend_id       integer,
  p_expected_tid    integer,
  p_target_tid      integer,
  p_money_cost      bigint,
  p_exp_cost        bigint,
  p_gen_cost        integer,
  p_rare_cost       integer,
  p_sp_cost         integer,
  p_new_guild_level integer
)
  RETURNS TABLE (
    ok           boolean,
    reason       text,
    slot_changes jsonb
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
  v_funds bigint;
  v_exp bigint;
  v_level integer;
  v_buildings jsonb;
  v_cur_tid integer;
  v_gen_have bigint;
  v_rare_have bigint;
  v_sp_have bigint;
  v_tid integer;
  v_remaining integer;
  v_row record;
  v_new_stack integer;
  v_changes jsonb := '[]'::jsonb;
  v_pairs integer[][];
  v_idx integer;
BEGIN
  IF p_money_cost < 0 OR p_exp_cost < 0 OR p_gen_cost < 0 OR p_rare_cost < 0 OR p_sp_cost < 0 THEN
    RETURN QUERY SELECT false, 'invalid_cost'::text, '[]'::jsonb;
    RETURN;
  END IF;

  SELECT g."funds", g."experience", g."level", COALESCE(g."buildings", '{}'::jsonb)
  INTO v_funds, v_exp, v_level, v_buildings
  FROM "player"."guilds" g
  WHERE g."id" = p_guild_id
  FOR UPDATE;

  IF NOT FOUND THEN
    RETURN QUERY SELECT false, 'guild_not_found'::text, '[]'::jsonb;
    RETURN;
  END IF;

  v_cur_tid := COALESCE((v_buildings ->> p_extend_id::text)::integer, 0);
  IF v_cur_tid <> p_expected_tid THEN
    RETURN QUERY SELECT false, 'slot_state_changed'::text, '[]'::jsonb;
    RETURN;
  END IF;

  IF v_funds < p_money_cost OR v_exp < p_exp_cost THEN
    RETURN QUERY SELECT false, 'insufficient_funds'::text, '[]'::jsonb;
    RETURN;
  END IF;

  PERFORM 1
  FROM "player"."guild_warehouse" w
  WHERE w."guild_id" = p_guild_id
  FOR UPDATE;

  SELECT
    COALESCE(SUM(CASE WHEN w."template_id" = 2026 THEN w."stack_count" ELSE 0 END), 0),
    COALESCE(SUM(CASE WHEN w."template_id" = 2027 THEN w."stack_count" ELSE 0 END), 0),
    COALESCE(SUM(CASE WHEN w."template_id" = 2039 THEN w."stack_count" ELSE 0 END), 0)
  INTO v_gen_have, v_rare_have, v_sp_have
  FROM "player"."guild_warehouse" w
  WHERE w."guild_id" = p_guild_id;

  IF v_gen_have < p_gen_cost OR v_rare_have < p_rare_cost OR v_sp_have < p_sp_cost THEN
    RETURN QUERY SELECT false, 'insufficient_materials'::text, '[]'::jsonb;
    RETURN;
  END IF;

  v_pairs := ARRAY[
    ARRAY[2026, p_gen_cost],
    ARRAY[2027, p_rare_cost],
    ARRAY[2039, p_sp_cost]
  ];

  FOR v_idx IN 1..3 LOOP
    v_tid := v_pairs[v_idx][1];
    v_remaining := v_pairs[v_idx][2];
    IF v_remaining <= 0 THEN
      CONTINUE;
    END IF;

    FOR v_row IN
      SELECT w."id", w."slot_index", COALESCE(w."stack_count", 0) AS "stack_count"
      FROM "player"."guild_warehouse" w
      WHERE w."guild_id" = p_guild_id AND w."template_id" = v_tid
      ORDER BY w."slot_index" ASC, w."id" ASC
    LOOP
      EXIT WHEN v_remaining <= 0;
      IF v_row."stack_count" <= 0 THEN
        CONTINUE;
      END IF;

      IF v_row."stack_count" <= v_remaining THEN
        DELETE FROM "player"."guild_warehouse" WHERE "id" = v_row."id";
        v_changes := v_changes || jsonb_build_array(
          jsonb_build_object(
            'id', v_row."id",
            'sid', 500 + v_row."slot_index" + 1,
            'stackNum', 0,
            'deleted', true
          )
        );
        v_remaining := v_remaining - v_row."stack_count";
      ELSE
        v_new_stack := v_row."stack_count" - v_remaining;
        UPDATE "player"."guild_warehouse"
        SET "stack_count" = v_new_stack
        WHERE "id" = v_row."id";
        v_changes := v_changes || jsonb_build_array(
          jsonb_build_object(
            'id', v_row."id",
            'sid', 500 + v_row."slot_index" + 1,
            'stackNum', v_new_stack,
            'deleted', false
          )
        );
        v_remaining := 0;
      END IF;
    END LOOP;
  END LOOP;

  UPDATE "player"."guilds"
  SET "funds" = "funds" - p_money_cost,
      "experience" = "experience" - p_exp_cost,
      "level" = CASE WHEN p_new_guild_level > "level" THEN p_new_guild_level ELSE "level" END,
      "buildings" = COALESCE("buildings", '{}'::jsonb) || jsonb_build_object(p_extend_id::text, p_target_tid),
      "updated_at" = now()
  WHERE "id" = p_guild_id;

  RETURN QUERY SELECT true, ''::text, v_changes;
END;
$function$;
