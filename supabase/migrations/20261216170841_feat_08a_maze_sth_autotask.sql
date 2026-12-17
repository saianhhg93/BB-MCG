SET local check_function_bodies = off;

CREATE TABLE "player"."sth_rankings" (
  "week_key"      text                     NOT NULL,
  "character_id"  bigint                   NOT NULL,
  "char_name"     text                     NOT NULL DEFAULT ''::text,
  "score"         integer                  NOT NULL DEFAULT 0,
  "best_time_sec" integer                  NOT NULL DEFAULT 0,
  "updated_at"    timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "sth_rankings_pkey" PRIMARY KEY (week_key, character_id)
);

CREATE OR REPLACE FUNCTION player.list_sth_score_ranks (
  p_week  text,
  p_limit integer DEFAULT 20
)
  RETURNS TABLE (
    character_id bigint,
    char_name    text,
    score        integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT r.character_id, r.char_name, r.score
    FROM player.sth_rankings r
    WHERE r.week_key = p_week AND r.score > 0
    ORDER BY r.score DESC, r.character_id ASC
    LIMIT GREATEST(1, LEAST(COALESCE(p_limit, 20), 50));
$function$;

CREATE OR REPLACE FUNCTION player.list_sth_speed_ranks (
  p_week  text,
  p_limit integer DEFAULT 20
)
  RETURNS TABLE (
    character_id  bigint,
    char_name     text,
    best_time_sec integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT r.character_id, r.char_name, r.best_time_sec
    FROM player.sth_rankings r
    WHERE r.week_key = p_week AND r.best_time_sec > 0
    ORDER BY r.best_time_sec ASC, r.character_id ASC
    LIMIT GREATEST(1, LEAST(COALESCE(p_limit, 20), 50));
$function$;

CREATE OR REPLACE FUNCTION player.upsert_sth_ranking (
  p_week        text,
  p_char_id     bigint,
  p_char_name   text,
  p_score_delta integer,
  p_best_time   integer DEFAULT 0
)
  RETURNS void
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
BEGIN
    INSERT INTO player.sth_rankings (week_key, character_id, char_name, score, best_time_sec)
    VALUES (
        p_week, p_char_id, p_char_name,
        GREATEST(0, p_score_delta),
        CASE WHEN p_best_time > 0 THEN p_best_time ELSE 0 END
    )
    ON CONFLICT (week_key, character_id) DO UPDATE SET
        char_name = EXCLUDED.char_name,
        score = player.sth_rankings.score + GREATEST(0, p_score_delta),
        best_time_sec = CASE
            WHEN p_best_time > 0 AND (player.sth_rankings.best_time_sec = 0 OR p_best_time < player.sth_rankings.best_time_sec)
                THEN p_best_time
            ELSE player.sth_rankings.best_time_sec
        END,
        updated_at = pg_catalog.now();
END;
$function$;

CREATE INDEX idx_sth_rankings_score ON player.sth_rankings USING btree (week_key, score DESC, character_id);

CREATE INDEX idx_sth_rankings_speed ON player.sth_rankings USING btree (week_key, best_time_sec, character_id);
