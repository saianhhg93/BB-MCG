SET local check_function_bodies = off;

CREATE TABLE "player"."instance_run_members" (
  "run_id"       bigint  NOT NULL,
  "character_id" bigint  NOT NULL,
  "join_order"   integer NOT NULL,
  "status"       text    NOT NULL DEFAULT 'in'::text,
  "reward_state" text    NOT NULL DEFAULT 'none'::text,
  "reward"       jsonb   NOT NULL DEFAULT '{}'::jsonb,
  CONSTRAINT "instance_run_members_pkey" PRIMARY KEY (run_id, character_id),
  CONSTRAINT "instance_run_members_reward_state_check" CHECK ((reward_state = ANY (ARRAY['none'::text, 'pending'::text, 'claimed'::text]))),
  CONSTRAINT "instance_run_members_status_check" CHECK ((status = ANY (ARRAY['in'::text, 'left'::text])))
);

ALTER TABLE "player"."instance_run_members"
  ENABLE ROW LEVEL SECURITY;

CREATE TABLE "player"."instance_runs" (
  "id"         bigint                   GENERATED ALWAYS AS IDENTITY NOT NULL,
  "dungeon"    text                     NOT NULL,
  "leader_id"  bigint                   NOT NULL,
  "channel_id" integer                  NOT NULL,
  "difficulty" integer                  NOT NULL DEFAULT 1,
  "started_at" timestamp with time zone NOT NULL DEFAULT now(),
  "end_at"     timestamp with time zone NOT NULL,
  "status"     text                     NOT NULL DEFAULT 'active'::text,
  "progress"   jsonb                    NOT NULL DEFAULT '{}'::jsonb,
  CONSTRAINT "instance_runs_pkey" PRIMARY KEY (id),
  CONSTRAINT "instance_runs_status_check" CHECK ((status = ANY (ARRAY['active'::text, 'ended'::text])))
);

ALTER TABLE "player"."instance_runs"
  ENABLE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION player.claim_instance_run_member_reward (
  p_run_id       bigint,
  p_character_id bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
  UPDATE "player"."instance_run_members"
  SET "reward_state" = 'claimed'
  WHERE "run_id" = p_run_id
    AND "character_id" = p_character_id
    AND "reward_state" = 'pending';

  RETURN FOUND;
END;
$function$;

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

CREATE OR REPLACE FUNCTION player.create_instance_run (
  p_dungeon    text,
  p_leader_id  bigint,
  p_channel_id integer,
  p_difficulty integer,
  p_started_at timestamp with time zone,
  p_end_at     timestamp with time zone,
  p_member_ids bigint[]
)
  RETURNS bigint
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
  v_run_id bigint;
  v_member_id bigint;
  v_order integer := 0;
BEGIN
  INSERT INTO "player"."instance_runs" (
    "dungeon",
    "leader_id",
    "channel_id",
    "difficulty",
    "started_at",
    "end_at",
    "status",
    "progress"
  )
  VALUES (
    p_dungeon,
    p_leader_id,
    p_channel_id,
    coalesce(nullif(p_difficulty, 0), 1),
    coalesce(p_started_at, now()),
    p_end_at,
    'active',
    '{}'::jsonb
  )
  RETURNING "id" INTO v_run_id;

  IF p_member_ids IS NOT NULL THEN
    FOREACH v_member_id IN ARRAY p_member_ids LOOP
      v_order := v_order + 1;
      INSERT INTO "player"."instance_run_members" (
        "run_id",
        "character_id",
        "join_order",
        "status",
        "reward_state",
        "reward"
      )
      VALUES (
        v_run_id,
        v_member_id,
        v_order,
        'in',
        'none',
        '{}'::jsonb
      );
    END LOOP;
  END IF;

  RETURN v_run_id;
END;
$function$;

CREATE OR REPLACE FUNCTION player.end_instance_run (
  p_run_id bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
  v_updated boolean := false;
BEGIN
  UPDATE "player"."instance_runs"
  SET "status" = 'ended'
  WHERE "id" = p_run_id
    AND "status" = 'active';

  v_updated := FOUND;

  UPDATE "player"."instance_run_members"
  SET "status" = 'left'
  WHERE "run_id" = p_run_id
    AND "status" = 'in';

  RETURN v_updated;
END;
$function$;

CREATE OR REPLACE FUNCTION player.list_active_instance_runs()
  RETURNS TABLE (
    run_id     bigint,
    dungeon    text,
    leader_id  bigint,
    channel_id integer,
    difficulty integer,
    started_at timestamp with time zone,
    end_at     timestamp with time zone,
    status     text,
    progress   jsonb,
    members    jsonb
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  SELECT
    r."id" AS run_id,
    r."dungeon",
    r."leader_id",
    r."channel_id",
    r."difficulty",
    r."started_at",
    r."end_at",
    r."status",
    r."progress",
    coalesce(
      (
        SELECT jsonb_agg(
          jsonb_build_object(
            'runId', m."run_id",
            'characterId', m."character_id",
            'joinOrder', m."join_order",
            'status', m."status",
            'rewardState', m."reward_state",
            'reward', m."reward"
          )
          ORDER BY m."join_order" ASC
        )
        FROM "player"."instance_run_members" m
        WHERE m."run_id" = r."id"
      ),
      '[]'::jsonb
    ) AS members
  FROM "player"."instance_runs" r
  WHERE r."status" = 'active'
  ORDER BY r."id" ASC;
$function$;

CREATE OR REPLACE FUNCTION player.list_pending_instance_run_rewards (
  p_character_id bigint
)
  RETURNS TABLE (
    run_id  bigint,
    dungeon text,
    reward  jsonb
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
  SELECT
    m."run_id",
    r."dungeon",
    m."reward"
  FROM "player"."instance_run_members" m
  INNER JOIN "player"."instance_runs" r ON r."id" = m."run_id"
  WHERE m."character_id" = p_character_id
    AND m."reward_state" = 'pending'
  ORDER BY m."run_id" ASC;
$function$;

CREATE OR REPLACE FUNCTION player.mark_instance_run_member_left (
  p_run_id       bigint,
  p_character_id bigint
)
  RETURNS TABLE (
    marked        boolean,
    new_leader_id bigint,
    run_ended     boolean
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
  v_cur_leader bigint;
  v_run_status text;
  v_next_leader bigint;
  v_in_count integer;
BEGIN
  SELECT r."leader_id", r."status"
  INTO v_cur_leader, v_run_status
  FROM "player"."instance_runs" r
  WHERE r."id" = p_run_id
  FOR UPDATE;

  IF NOT FOUND THEN
    RETURN QUERY SELECT false, 0::bigint, false;
    RETURN;
  END IF;

  UPDATE "player"."instance_run_members"
  SET "status" = 'left'
  WHERE "run_id" = p_run_id
    AND "character_id" = p_character_id
    AND "status" = 'in';

  IF NOT FOUND THEN
    RETURN QUERY SELECT false, v_cur_leader, (v_run_status = 'ended');
    RETURN;
  END IF;

  SELECT count(*)::integer
  INTO v_in_count
  FROM "player"."instance_run_members"
  WHERE "run_id" = p_run_id
    AND "status" = 'in';

  IF v_in_count = 0 THEN
    UPDATE "player"."instance_runs"
    SET "status" = 'ended'
    WHERE "id" = p_run_id;
    RETURN QUERY SELECT true, 0::bigint, true;
    RETURN;
  END IF;

  v_next_leader := v_cur_leader;
  IF v_cur_leader = p_character_id THEN
    SELECT m."character_id"
    INTO v_next_leader
    FROM "player"."instance_run_members" m
    WHERE m."run_id" = p_run_id
      AND m."status" = 'in'
    ORDER BY m."join_order" ASC
    LIMIT 1;

    UPDATE "player"."instance_runs"
    SET "leader_id" = v_next_leader
    WHERE "id" = p_run_id;
  END IF;

  RETURN QUERY SELECT true, v_next_leader, false;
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

CREATE OR REPLACE FUNCTION player.revert_instance_run_member_reward_pending (
  p_run_id       bigint,
  p_character_id bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
  UPDATE "player"."instance_run_members"
  SET "reward_state" = 'pending'
  WHERE "run_id" = p_run_id
    AND "character_id" = p_character_id
    AND "reward_state" = 'claimed';

  RETURN FOUND;
END;
$function$;

CREATE OR REPLACE FUNCTION player.set_instance_run_leader (
  p_run_id        bigint,
  p_new_leader_id bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM "player"."instance_run_members" m
    WHERE m."run_id" = p_run_id
      AND m."character_id" = p_new_leader_id
      AND m."status" = 'in'
  ) THEN
    RETURN false;
  END IF;

  UPDATE "player"."instance_runs"
  SET "leader_id" = p_new_leader_id
  WHERE "id" = p_run_id
    AND "status" = 'active';

  RETURN FOUND;
END;
$function$;

CREATE OR REPLACE FUNCTION player.set_instance_run_member_pending_reward (
  p_run_id       bigint,
  p_character_id bigint,
  p_reward       jsonb
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
  UPDATE "player"."instance_run_members"
  SET
    "reward_state" = 'pending',
    "reward" = coalesce(p_reward, '{}'::jsonb)
  WHERE "run_id" = p_run_id
    AND "character_id" = p_character_id
    AND "reward_state" = 'none';

  RETURN FOUND;
END;
$function$;

CREATE OR REPLACE FUNCTION player.update_instance_run_progress (
  p_run_id   bigint,
  p_progress jsonb
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
  WITH upd AS (
    UPDATE "player"."instance_runs"
    SET "progress" = coalesce(p_progress, '{}'::jsonb)
    WHERE "id" = p_run_id
      AND "status" = 'active'
    RETURNING 1
  )
  SELECT EXISTS (SELECT 1 FROM upd);
$function$;

ALTER TABLE "player"."instance_run_members"
  ADD CONSTRAINT "instance_run_members_run_id_fkey" FOREIGN KEY (run_id) REFERENCES player.instance_runs(id) ON DELETE CASCADE;

CREATE UNIQUE INDEX idx_instance_run_members_one_active_in ON player.instance_run_members USING btree (character_id)
  WHERE (status = 'in'::text);

CREATE INDEX idx_instance_run_members_pending ON player.instance_run_members USING btree (character_id)
  WHERE (reward_state = 'pending'::text);

CREATE INDEX idx_instance_runs_active_end ON player.instance_runs USING btree (end_at)
  WHERE (status = 'active'::text);

CREATE POLICY "instance_run_members_service_role" ON "player"."instance_run_members"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

CREATE POLICY "instance_runs_service_role" ON "player"."instance_runs"
  FOR ALL
  TO "service_role"
  USING (true)
  WITH CHECK (true);

REVOKE ALL ON FUNCTION "player"."claim_instance_run_member_reward"(bigint, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."claim_instance_run_member_reward"(bigint, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."create_instance_run"(text, bigint, integer, integer, timestamp WITH time zone, timestamp WITH time zone, bigint[]) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."create_instance_run"(text, bigint, integer, integer, timestamp WITH time zone, timestamp WITH time zone, bigint[]) TO "service_role";

REVOKE ALL ON FUNCTION "player"."end_instance_run"(bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."end_instance_run"(bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."list_active_instance_runs"() FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."list_active_instance_runs"() TO "service_role";

REVOKE ALL ON FUNCTION "player"."list_pending_instance_run_rewards"(bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."list_pending_instance_run_rewards"(bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."mark_instance_run_member_left"(bigint, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."mark_instance_run_member_left"(bigint, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."revert_instance_run_member_reward_pending"(bigint, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."revert_instance_run_member_reward_pending"(bigint, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."set_instance_run_leader"(bigint, bigint) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."set_instance_run_leader"(bigint, bigint) TO "service_role";

REVOKE ALL ON FUNCTION "player"."set_instance_run_member_pending_reward"(bigint, bigint, jsonb) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."set_instance_run_member_pending_reward"(bigint, bigint, jsonb) TO "service_role";

REVOKE ALL ON FUNCTION "player"."update_instance_run_progress"(bigint, jsonb) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."update_instance_run_progress"(bigint, jsonb) TO "service_role";

GRANT SELECT, USAGE ON SEQUENCE "player"."instance_runs_id_seq" TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "player"."instance_run_members" TO "service_role";

GRANT DELETE, INSERT, MAINTAIN, REFERENCES, SELECT, TRIGGER, TRUNCATE, UPDATE ON TABLE "player"."instance_runs" TO "service_role";
