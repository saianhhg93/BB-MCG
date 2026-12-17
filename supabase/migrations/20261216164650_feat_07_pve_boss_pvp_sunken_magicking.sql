SET local check_function_bodies = off;

CREATE SEQUENCE "player"."cross_pk_teams_team_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;

CREATE SEQUENCE "player"."sunken_runs_run_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;

CREATE TABLE "player"."bloody_battle_scores" (
  "session_date" date                     NOT NULL,
  "character_id" bigint                   NOT NULL,
  "char_name"    text                     NOT NULL DEFAULT ''::text,
  "score"        bigint                   NOT NULL DEFAULT 0,
  "kills"        integer                  NOT NULL DEFAULT 0,
  "assists"      integer                  NOT NULL DEFAULT 0,
  "exp_earned"   bigint                   NOT NULL DEFAULT 0,
  "updated_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "bloody_battle_scores_pkey" PRIMARY KEY (session_date, character_id)
);

CREATE TABLE "player"."cross_contention_points" (
  "map_id"       integer                  NOT NULL,
  "area_id"      integer                  NOT NULL,
  "osid"         integer                  NOT NULL DEFAULT 0,
  "state1"       integer                  NOT NULL DEFAULT 0,
  "state2"       integer                  NOT NULL DEFAULT 0,
  "members_json" jsonb                    NOT NULL DEFAULT '[]'::jsonb,
  "occupied_at"  timestamp with time zone NOT NULL DEFAULT now(),
  "updated_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "cross_contention_points_pkey" PRIMARY KEY (map_id, area_id)
);

CREATE TABLE "player"."cross_pk_teams" (
  "team_id"       bigint                   NOT NULL DEFAULT nextval('player.cross_pk_teams_team_id_seq'::regclass),
  "season_key"    text                     NOT NULL,
  "group_code"    text                     NOT NULL DEFAULT 'A'::text,
  "leader_id"     bigint                   NOT NULL,
  "team_name"     text                     NOT NULL,
  "member_ids"    jsonb                    NOT NULL DEFAULT '[]'::jsonb,
  "votes"         bigint                   NOT NULL DEFAULT 0,
  "wins"          integer                  NOT NULL DEFAULT 0,
  "status"        integer                  NOT NULL DEFAULT 0,
  "award_tier"    integer                  NOT NULL DEFAULT 0,
  "award_claimed" boolean                  NOT NULL DEFAULT false,
  "created_at"    timestamp with time zone NOT NULL DEFAULT now(),
  "updated_at"    timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "cross_pk_teams_pkey" PRIMARY KEY (team_id),
  CONSTRAINT "cross_pk_teams_season_key_leader_id_key" UNIQUE (season_key, leader_id)
);

CREATE TABLE "player"."gift_code_redemptions" (
  "code"         text                     NOT NULL,
  "character_id" bigint                   NOT NULL,
  "redeemed_at"  timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "gift_code_redemptions_pkey" PRIMARY KEY (code, character_id)
);

CREATE TABLE "player"."magic_king_entries" (
  "season_key"    text                     NOT NULL,
  "character_id"  bigint                   NOT NULL,
  "group_code"    text                     NOT NULL DEFAULT 'A'::text,
  "char_name"     text                     NOT NULL DEFAULT ''::text,
  "char_level"    integer                  NOT NULL DEFAULT 1,
  "icon_code"     integer                  NOT NULL DEFAULT 0,
  "enrolled"      boolean                  NOT NULL DEFAULT false,
  "fight_pid"     bigint                   NOT NULL DEFAULT 0,
  "seats_json"    jsonb                    NOT NULL DEFAULT '[]'::jsonb,
  "swapped"       boolean                  NOT NULL DEFAULT false,
  "locked"        boolean                  NOT NULL DEFAULT false,
  "award_tier"    integer                  NOT NULL DEFAULT 0,
  "award_claimed" boolean                  NOT NULL DEFAULT false,
  "worship_count" integer                  NOT NULL DEFAULT 0,
  "updated_at"    timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "magic_king_entries_pkey" PRIMARY KEY (season_key, character_id)
);

CREATE TABLE "player"."pvp_rankings" (
  "season_key"     text                     NOT NULL,
  "mode"           text                     NOT NULL,
  "character_id"   bigint                   NOT NULL,
  "char_name"      text                     NOT NULL DEFAULT ''::text,
  "char_level"     integer                  NOT NULL DEFAULT 1,
  "points"         integer                  NOT NULL DEFAULT 0,
  "assassinations" integer                  NOT NULL DEFAULT 0,
  "wins"           integer                  NOT NULL DEFAULT 0,
  "losses"         integer                  NOT NULL DEFAULT 0,
  "updated_at"     timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "pvp_rankings_pkey" PRIMARY KEY (season_key, mode, character_id)
);

CREATE TABLE "player"."sunken_runs" (
  "run_id"            bigint                   NOT NULL DEFAULT nextval('player.sunken_runs_run_id_seq'::regclass),
  "week_key"          text                     NOT NULL,
  "leader_id"         bigint                   NOT NULL,
  "member_json"       jsonb                    NOT NULL DEFAULT '[]'::jsonb,
  "stage"             integer                  NOT NULL DEFAULT 1,
  "floor"             integer                  NOT NULL DEFAULT 1,
  "lives"             integer                  NOT NULL DEFAULT 5,
  "duration_ms"       bigint                   NOT NULL DEFAULT 0,
  "curse"             integer                  NOT NULL DEFAULT 0,
  "cleared"           boolean                  NOT NULL DEFAULT false,
  "top_award_claimed" boolean                  NOT NULL DEFAULT false,
  "created_at"        timestamp with time zone NOT NULL DEFAULT now(),
  "updated_at"        timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "sunken_runs_pkey" PRIMARY KEY (run_id)
);

CREATE TABLE "player"."world_boss_progress" (
  "event_date"    date                     NOT NULL,
  "character_id"  bigint                   NOT NULL,
  "char_name"     text                     NOT NULL DEFAULT ''::text,
  "class_id"      integer                  NOT NULL DEFAULT 1,
  "damage"        bigint                   NOT NULL DEFAULT 0,
  "strong_level"  integer                  NOT NULL DEFAULT 0,
  "auto_battle"   boolean                  NOT NULL DEFAULT false,
  "award_claimed" boolean                  NOT NULL DEFAULT false,
  "updated_at"    timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "world_boss_progress_pkey" PRIMARY KEY (event_date, character_id)
);

ALTER SEQUENCE "player"."cross_pk_teams_team_id_seq" OWNED BY "player"."cross_pk_teams"."team_id";

ALTER SEQUENCE "player"."sunken_runs_run_id_seq" OWNED BY "player"."sunken_runs"."run_id";

CREATE OR REPLACE FUNCTION player.add_cross_pk_votes (
  p_season  text,
  p_team_id bigint,
  p_delta   bigint
)
  RETURNS bigint
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_votes BIGINT;
BEGIN
    UPDATE player.cross_pk_teams
    SET votes = GREATEST(0, votes + p_delta),
        updated_at = pg_catalog.now()
    WHERE season_key = p_season AND team_id = p_team_id
    RETURNING votes INTO v_votes;
    RETURN COALESCE(v_votes, 0);
END;
$function$;

CREATE OR REPLACE FUNCTION player.get_bloody_battle_score (
  p_session_date date,
  p_character_id bigint
)
  RETURNS bigint
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT COALESCE((
        SELECT b.score FROM player.bloody_battle_scores b
        WHERE b.session_date = p_session_date AND b.character_id = p_character_id
    ), 0);
$function$;

CREATE OR REPLACE FUNCTION player.get_magic_king_entry (
  p_season       text,
  p_character_id bigint
)
  RETURNS TABLE (
    character_id  bigint,
    group_code    text,
    char_name     text,
    char_level    integer,
    icon_code     integer,
    enrolled      boolean,
    fight_pid     bigint,
    seats_json    jsonb,
    swapped       boolean,
    locked        boolean,
    award_tier    integer,
    award_claimed boolean,
    worship_count integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT m.character_id, m.group_code, m.char_name, m.char_level, m.icon_code,
           m.enrolled, m.fight_pid, m.seats_json, m.swapped, m.locked, m.award_tier, m.award_claimed, m.worship_count
    FROM player.magic_king_entries m
    WHERE m.season_key = p_season AND m.character_id = p_character_id;
$function$;

CREATE OR REPLACE FUNCTION player.list_bloody_battle_ranks (
  p_session_date date,
  p_limit        integer DEFAULT 20
)
  RETURNS TABLE (
    character_id bigint,
    char_name    text,
    score        bigint,
    kills        integer,
    assists      integer,
    exp_earned   bigint
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT b.character_id, b.char_name, b.score, b.kills, b.assists, b.exp_earned
    FROM player.bloody_battle_scores b
    WHERE b.session_date = p_session_date
    ORDER BY b.score DESC, b.character_id ASC
    LIMIT GREATEST(1, LEAST(COALESCE(p_limit, 20), 100));
$function$;

CREATE OR REPLACE FUNCTION player.list_cross_contention_map (
  p_map_id integer
)
  RETURNS TABLE (
    map_id       integer,
    area_id      integer,
    osid         integer,
    state1       integer,
    state2       integer,
    members_json jsonb,
    occupied_at  timestamp with time zone
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT c.map_id, c.area_id, c.osid, c.state1, c.state2, c.members_json, c.occupied_at
    FROM player.cross_contention_points c
    WHERE c.map_id = p_map_id
    ORDER BY c.area_id ASC;
$function$;

CREATE OR REPLACE FUNCTION player.list_cross_pk_votes (
  p_season text
)
  RETURNS TABLE (
    team_id       bigint,
    group_code    text,
    leader_id     bigint,
    team_name     text,
    member_ids    jsonb,
    votes         bigint,
    wins          integer,
    status        integer,
    award_tier    integer,
    award_claimed boolean
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT t.team_id, t.group_code, t.leader_id, t.team_name, t.member_ids, t.votes, t.wins, t.status, t.award_tier, t.award_claimed
    FROM player.cross_pk_teams t
    WHERE t.season_key = p_season
    ORDER BY t.votes DESC, t.team_id ASC
    LIMIT 100;
$function$;

CREATE OR REPLACE FUNCTION player.list_magic_king_entries (
  p_season     text,
  p_group_code text DEFAULT ''::text
)
  RETURNS TABLE (
    character_id  bigint,
    group_code    text,
    char_name     text,
    char_level    integer,
    icon_code     integer,
    enrolled      boolean,
    fight_pid     bigint,
    seats_json    jsonb,
    swapped       boolean,
    locked        boolean,
    award_tier    integer,
    award_claimed boolean,
    worship_count integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT m.character_id, m.group_code, m.char_name, m.char_level, m.icon_code,
           m.enrolled, m.fight_pid, m.seats_json, m.swapped, m.locked, m.award_tier, m.award_claimed, m.worship_count
    FROM player.magic_king_entries m
    WHERE m.season_key = p_season
      AND (COALESCE(p_group_code, '') = '' OR m.group_code = p_group_code)
    ORDER BY m.char_level DESC, m.character_id ASC
    LIMIT 128;
$function$;

CREATE OR REPLACE FUNCTION player.list_pvp_rankings_safe (
  p_season      text,
  p_mode        text,
  p_name_filter text    DEFAULT ''::text,
  p_limit       integer DEFAULT 30
)
  RETURNS TABLE (
    character_id   bigint,
    char_name      text,
    char_level     integer,
    points         integer,
    assassinations integer,
    wins           integer,
    losses         integer
  )
  LANGUAGE plpgsql
  STABLE
  SET search_path TO ''
  AS $function$
DECLARE
    v_pattern TEXT := '';
    v_lim INT := GREATEST(1, LEAST(COALESCE(p_limit, 30), 100));
BEGIN
    IF pg_catalog.btrim(COALESCE(p_name_filter, '')) <> '' THEN
        v_pattern := '%' || pg_catalog.replace(pg_catalog.replace(pg_catalog.replace(
            pg_catalog.btrim(p_name_filter), '\', '\\'), '%', '\%'), '_', '\_') || '%';
    END IF;
    RETURN QUERY
    SELECT r.character_id, r.char_name, r.char_level, r.points, r.assassinations, r.wins, r.losses
    FROM player.pvp_rankings r
    WHERE r.season_key = p_season
      AND r.mode = p_mode
      AND (v_pattern = '' OR r.char_name ILIKE v_pattern ESCAPE '\')
    ORDER BY r.points DESC, r.assassinations DESC, r.char_level DESC, r.character_id ASC
    LIMIT v_lim;
END;
$function$;

CREATE OR REPLACE FUNCTION player.list_sunken_ranks (
  p_week_key text,
  p_limit    integer DEFAULT 20
)
  RETURNS TABLE (
    run_id            bigint,
    leader_id         bigint,
    member_json       jsonb,
    stage             integer,
    floor             integer,
    lives             integer,
    duration_ms       bigint,
    curse             integer,
    cleared           boolean,
    top_award_claimed boolean
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT s.run_id, s.leader_id, s.member_json, s.stage, s.floor, s.lives, s.duration_ms, s.curse, s.cleared, s.top_award_claimed
    FROM player.sunken_runs s
    WHERE s.week_key = p_week_key AND s.cleared = TRUE
    ORDER BY s.lives DESC, s.duration_ms ASC, s.run_id ASC
    LIMIT GREATEST(1, LEAST(COALESCE(p_limit, 20), 50));
$function$;

CREATE OR REPLACE FUNCTION player.list_world_boss_ranks (
  p_event_date date,
  p_limit      integer DEFAULT 20
)
  RETURNS TABLE (
    character_id  bigint,
    char_name     text,
    class_id      integer,
    damage        bigint,
    strong_level  integer,
    auto_battle   boolean,
    award_claimed boolean
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT w.character_id, w.char_name, w.class_id, w.damage, w.strong_level, w.auto_battle, w.award_claimed
    FROM player.world_boss_progress w
    WHERE w.event_date = p_event_date
    ORDER BY w.damage DESC, w.character_id ASC
    LIMIT GREATEST(1, LEAST(COALESCE(p_limit, 20), 100));
$function$;

CREATE OR REPLACE FUNCTION player.redeem_gift_code (
  p_code    text,
  p_char_id bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_norm TEXT := pg_catalog.upper(pg_catalog.btrim(COALESCE(p_code, '')));
BEGIN
    IF pg_catalog.char_length(v_norm) < 6 OR pg_catalog.char_length(v_norm) > 12 THEN
        RETURN FALSE;
    END IF;
    INSERT INTO player.gift_code_redemptions (code, character_id)
    VALUES (v_norm, p_char_id)
    ON CONFLICT (code, character_id) DO NOTHING;
    RETURN FOUND;
END;
$function$;

CREATE OR REPLACE FUNCTION player.upsert_bloody_battle_score (
  p_session_date  date,
  p_character_id  bigint,
  p_char_name     text,
  p_score_delta   bigint,
  p_kills_delta   integer,
  p_assists_delta integer,
  p_exp_delta     bigint
)
  RETURNS bigint
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_score BIGINT;
BEGIN
    INSERT INTO player.bloody_battle_scores (
        session_date, character_id, char_name, score, kills, assists, exp_earned
    ) VALUES (
        p_session_date, p_character_id, p_char_name,
        GREATEST(0, p_score_delta), GREATEST(0, p_kills_delta), GREATEST(0, p_assists_delta), GREATEST(0, p_exp_delta)
    )
    ON CONFLICT (session_date, character_id) DO UPDATE SET
        char_name = EXCLUDED.char_name,
        score = player.bloody_battle_scores.score + GREATEST(0, p_score_delta),
        kills = player.bloody_battle_scores.kills + GREATEST(0, p_kills_delta),
        assists = player.bloody_battle_scores.assists + GREATEST(0, p_assists_delta),
        exp_earned = player.bloody_battle_scores.exp_earned + GREATEST(0, p_exp_delta),
        updated_at = pg_catalog.now()
    RETURNING player.bloody_battle_scores.score INTO v_score;
    RETURN COALESCE(v_score, 0);
END;
$function$;

CREATE OR REPLACE FUNCTION player.upsert_cross_contention_point (
  p_map_id       integer,
  p_area_id      integer,
  p_osid         integer,
  p_state1       integer,
  p_state2       integer,
  p_members_json jsonb
)
  RETURNS void
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
    INSERT INTO player.cross_contention_points (
        map_id, area_id, osid, state1, state2, members_json
    ) VALUES (
        p_map_id, p_area_id, p_osid, p_state1, p_state2, COALESCE(p_members_json, '[]'::jsonb)
    )
    ON CONFLICT (map_id, area_id) DO UPDATE SET
        osid = EXCLUDED.osid,
        state1 = EXCLUDED.state1,
        state2 = EXCLUDED.state2,
        members_json = EXCLUDED.members_json,
        updated_at = pg_catalog.now();
END;
$function$;

CREATE OR REPLACE FUNCTION player.upsert_cross_pk_team (
  p_season        text,
  p_group_code    text,
  p_leader_id     bigint,
  p_team_name     text,
  p_member_ids    jsonb,
  p_status        integer DEFAULT 1,
  p_award_tier    integer DEFAULT 0,
  p_award_claimed boolean DEFAULT false
)
  RETURNS bigint
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_tid BIGINT;
BEGIN
    INSERT INTO player.cross_pk_teams (
        season_key, group_code, leader_id, team_name, member_ids, status, award_tier, award_claimed
    ) VALUES (
        p_season, p_group_code, p_leader_id, p_team_name, COALESCE(p_member_ids, '[]'::jsonb), p_status, p_award_tier, p_award_claimed
    )
    ON CONFLICT (season_key, leader_id) DO UPDATE SET
        group_code = EXCLUDED.group_code,
        team_name = EXCLUDED.team_name,
        member_ids = EXCLUDED.member_ids,
        status = EXCLUDED.status,
        award_tier = GREATEST(player.cross_pk_teams.award_tier, EXCLUDED.award_tier),
        award_claimed = player.cross_pk_teams.award_claimed OR EXCLUDED.award_claimed,
        updated_at = pg_catalog.now()
    RETURNING player.cross_pk_teams.team_id INTO v_tid;
    RETURN v_tid;
END;
$function$;

CREATE OR REPLACE FUNCTION player.upsert_magic_king_entry (
  p_season        text,
  p_character_id  bigint,
  p_group_code    text,
  p_char_name     text,
  p_char_level    integer,
  p_icon_code     integer,
  p_enrolled      boolean,
  p_fight_pid     bigint,
  p_seats_json    jsonb,
  p_swapped       boolean,
  p_locked        boolean,
  p_award_tier    integer,
  p_award_claimed boolean,
  p_worship_delta integer DEFAULT 0
)
  RETURNS void
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
    INSERT INTO player.magic_king_entries (
        season_key, character_id, group_code, char_name, char_level, icon_code,
        enrolled, fight_pid, seats_json, swapped, locked, award_tier, award_claimed, worship_count
    ) VALUES (
        p_season, p_character_id, p_group_code, p_char_name, p_char_level, p_icon_code,
        p_enrolled, p_fight_pid, COALESCE(p_seats_json, '[]'::jsonb),
        p_swapped, p_locked, p_award_tier, p_award_claimed, GREATEST(0, p_worship_delta)
    )
    ON CONFLICT (season_key, character_id) DO UPDATE SET
        group_code = EXCLUDED.group_code,
        char_name = EXCLUDED.char_name,
        char_level = EXCLUDED.char_level,
        icon_code = EXCLUDED.icon_code,
        enrolled = player.magic_king_entries.enrolled OR EXCLUDED.enrolled,
        fight_pid = CASE WHEN EXCLUDED.fight_pid > 0 THEN EXCLUDED.fight_pid ELSE player.magic_king_entries.fight_pid END,
        seats_json = CASE WHEN pg_catalog.jsonb_array_length(EXCLUDED.seats_json) > 0 THEN EXCLUDED.seats_json ELSE player.magic_king_entries.seats_json END,
        swapped = EXCLUDED.swapped,
        locked = EXCLUDED.locked,
        award_tier = GREATEST(player.magic_king_entries.award_tier, EXCLUDED.award_tier),
        award_claimed = player.magic_king_entries.award_claimed OR EXCLUDED.award_claimed,
        worship_count = player.magic_king_entries.worship_count + GREATEST(0, p_worship_delta),
        updated_at = pg_catalog.now();
END;
$function$;

CREATE OR REPLACE FUNCTION player.upsert_pvp_ranking (
  p_season       text,
  p_mode         text,
  p_character_id bigint,
  p_char_name    text,
  p_char_level   integer,
  p_points_delta integer,
  p_assasi_delta integer,
  p_wins_delta   integer,
  p_losses_delta integer
)
  RETURNS integer
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_points INT;
BEGIN
    INSERT INTO player.pvp_rankings (
        season_key, mode, character_id, char_name, char_level, points, assassinations, wins, losses
    ) VALUES (
        p_season, p_mode, p_character_id, p_char_name, GREATEST(1, p_char_level),
        GREATEST(0, p_points_delta), GREATEST(0, p_assasi_delta), GREATEST(0, p_wins_delta), GREATEST(0, p_losses_delta)
    )
    ON CONFLICT (season_key, mode, character_id) DO UPDATE SET
        char_name = EXCLUDED.char_name,
        char_level = GREATEST(player.pvp_rankings.char_level, EXCLUDED.char_level),
        points = GREATEST(0, player.pvp_rankings.points + p_points_delta),
        assassinations = GREATEST(0, player.pvp_rankings.assassinations + p_assasi_delta),
        wins = GREATEST(0, player.pvp_rankings.wins + p_wins_delta),
        losses = GREATEST(0, player.pvp_rankings.losses + p_losses_delta),
        updated_at = pg_catalog.now()
    RETURNING player.pvp_rankings.points INTO v_points;
    RETURN COALESCE(v_points, 0);
END;
$function$;

CREATE OR REPLACE FUNCTION player.upsert_sunken_run (
  p_run_id      bigint,
  p_week_key    text,
  p_leader_id   bigint,
  p_member_json jsonb,
  p_stage       integer,
  p_floor       integer,
  p_lives       integer,
  p_duration_ms bigint,
  p_curse       integer,
  p_cleared     boolean,
  p_top_claimed boolean
)
  RETURNS bigint
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_id BIGINT;
BEGIN
    IF p_run_id > 0 THEN
        UPDATE player.sunken_runs SET
            stage = p_stage,
            floor = p_floor,
            lives = p_lives,
            duration_ms = p_duration_ms,
            curse = p_curse,
            cleared = p_cleared,
            top_award_claimed = top_award_claimed OR p_top_claimed,
            member_json = COALESCE(p_member_json, member_json),
            updated_at = pg_catalog.now()
        WHERE run_id = p_run_id
        RETURNING run_id INTO v_id;
        IF v_id IS NOT NULL THEN
            RETURN v_id;
        END IF;
    END IF;
    INSERT INTO player.sunken_runs (
        week_key, leader_id, member_json, stage, floor, lives, duration_ms, curse, cleared, top_award_claimed
    ) VALUES (
        p_week_key, p_leader_id, COALESCE(p_member_json, '[]'::jsonb),
        p_stage, p_floor, p_lives, p_duration_ms, p_curse, p_cleared, p_top_claimed
    ) RETURNING run_id INTO v_id;
    RETURN v_id;
END;
$function$;

CREATE OR REPLACE FUNCTION player.upsert_world_boss_progress (
  p_event_date    date,
  p_character_id  bigint,
  p_char_name     text,
  p_class_id      integer,
  p_damage_delta  bigint,
  p_strong_level  integer,
  p_auto_battle   boolean,
  p_award_claimed boolean
)
  RETURNS TABLE (
    damage        bigint,
    strong_level  integer,
    auto_battle   boolean,
    award_claimed boolean
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
    INSERT INTO player.world_boss_progress (
        event_date, character_id, char_name, class_id, damage, strong_level, auto_battle, award_claimed
    ) VALUES (
        p_event_date, p_character_id, p_char_name, p_class_id,
        GREATEST(0, p_damage_delta), GREATEST(0, p_strong_level), p_auto_battle, p_award_claimed
    )
    ON CONFLICT (event_date, character_id) DO UPDATE SET
        char_name = EXCLUDED.char_name,
        class_id = EXCLUDED.class_id,
        damage = player.world_boss_progress.damage + GREATEST(0, p_damage_delta),
        strong_level = GREATEST(player.world_boss_progress.strong_level, p_strong_level),
        auto_battle = p_auto_battle,
        award_claimed = player.world_boss_progress.award_claimed OR p_award_claimed,
        updated_at = pg_catalog.now();
    RETURN QUERY
    SELECT w.damage, w.strong_level, w.auto_battle, w.award_claimed
    FROM player.world_boss_progress w
    WHERE w.event_date = p_event_date AND w.character_id = p_character_id;
END;
$function$;

CREATE INDEX idx_bloody_battle_scores_rank ON player.bloody_battle_scores USING btree (session_date, score DESC);

CREATE INDEX idx_cross_pk_teams_group ON player.cross_pk_teams USING btree (season_key, group_code);

CREATE INDEX idx_magic_king_entries_group ON player.magic_king_entries USING btree (season_key, group_code, enrolled);

CREATE INDEX idx_pvp_rankings_rank ON player.pvp_rankings USING btree (season_key, mode, points DESC);

CREATE INDEX idx_sunken_runs_rank ON player.sunken_runs USING btree (week_key, cleared, lives DESC, duration_ms);

CREATE INDEX idx_world_boss_progress_rank ON player.world_boss_progress USING btree (event_date, damage DESC);
