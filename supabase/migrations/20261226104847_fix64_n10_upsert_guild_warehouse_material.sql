set check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.upsert_guild_warehouse_material (
  p_guild_id    bigint,
  p_template_id integer,
  p_count       integer
)
  RETURNS TABLE (
    id          bigint,
    guild_id    bigint,
    slot_index  integer,
    template_id integer,
    stack_count integer
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_id bigint;
    v_slot_index integer;
    v_stack integer;
BEGIN
    PERFORM 1 FROM player.guilds g WHERE g.id = p_guild_id FOR UPDATE;

    UPDATE player.guild_warehouse AS w
    SET stack_count = w.stack_count + p_count
    WHERE w.guild_id = p_guild_id AND w.template_id = p_template_id
    RETURNING w.id, w.slot_index, w.stack_count
    INTO v_id, v_slot_index, v_stack;

    IF FOUND THEN
        id := v_id;
        guild_id := p_guild_id;
        slot_index := v_slot_index;
        template_id := p_template_id;
        stack_count := v_stack;
        RETURN NEXT;
        RETURN;
    END IF;

    SELECT COALESCE(MIN(s), 0)
    FROM generate_series(0, COALESCE((SELECT MAX(w.slot_index) FROM player.guild_warehouse w WHERE w.guild_id = p_guild_id) + 1, 0)) AS s
    WHERE s NOT IN (SELECT w.slot_index FROM player.guild_warehouse w WHERE w.guild_id = p_guild_id)
    INTO v_slot_index;

    INSERT INTO player.guild_warehouse (guild_id, slot_index, template_id, stack_count)
    VALUES (p_guild_id, v_slot_index, p_template_id, p_count)
    RETURNING player.guild_warehouse.id, player.guild_warehouse.slot_index, player.guild_warehouse.stack_count
    INTO v_id, v_slot_index, v_stack;

    id := v_id;
    guild_id := p_guild_id;
    slot_index := v_slot_index;
    template_id := p_template_id;
    stack_count := v_stack;
    RETURN NEXT;
END;
$function$;
