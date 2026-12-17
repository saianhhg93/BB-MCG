SET local check_function_bodies = off;

CREATE SEQUENCE "player"."brotherhoods_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;

CREATE SEQUENCE "player"."gm_reports_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;

CREATE SEQUENCE "player"."proposals_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;

CREATE SEQUENCE "player"."wedding_bookings_id_seq" AS bigint INCREMENT BY 1 MINVALUE 1 MAXVALUE 9223372036854775807 START WITH 1 CACHE 1 NO CYCLE;

CREATE TABLE "player"."brotherhood_members" (
  "brotherhood_id" bigint                   NOT NULL,
  "character_id"   bigint                   NOT NULL,
  "joined_at"      timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "brotherhood_members_character_id_key" UNIQUE (character_id),
  CONSTRAINT "brotherhood_members_pkey" PRIMARY KEY (brotherhood_id, character_id)
);

CREATE TABLE "player"."brotherhoods" (
  "id"         bigint                   NOT NULL DEFAULT nextval('player.brotherhoods_id_seq'::regclass),
  "leader_id"  bigint                   NOT NULL,
  "title"      character varying(50)    NOT NULL DEFAULT ''::character varying,
  "created_at" timestamp with time zone NOT NULL DEFAULT now(),
  "updated_at" timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "brotherhoods_pkey" PRIMARY KEY (id)
);

CREATE TABLE "player"."chat_mutes" (
  "character_id"  bigint                   NOT NULL,
  "muted_by_cid"  bigint,
  "muted_by_name" character varying(50)    NOT NULL DEFAULT ''::character varying,
  "ban12_flag"    smallint                 NOT NULL DEFAULT 0,
  "expires_at"    timestamp with time zone NOT NULL,
  "created_at"    timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "chat_mutes_pkey" PRIMARY KEY (character_id)
);

CREATE TABLE "player"."gm_reports" (
  "id"           bigint                   NOT NULL DEFAULT nextval('player.gm_reports_id_seq'::regclass),
  "character_id" bigint                   NOT NULL,
  "kind"         character varying(32)    NOT NULL,
  "payload"      jsonb                    NOT NULL DEFAULT '{}'::jsonb,
  "created_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "gm_reports_pkey" PRIMARY KEY (id)
);

CREATE TABLE "player"."proposals" (
  "id"            bigint                   NOT NULL DEFAULT nextval('player.proposals_id_seq'::regclass),
  "sender_cid"    bigint                   NOT NULL,
  "sender_name"   character varying(50)    NOT NULL,
  "sender_gender" integer                  NOT NULL DEFAULT 0,
  "target_cid"    bigint,
  "target_name"   character varying(50)    NOT NULL,
  "target_gender" integer                  NOT NULL DEFAULT 0,
  "words"         character varying(120)   NOT NULL,
  "times"         integer                  NOT NULL DEFAULT 1,
  "created_at"    timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "proposals_pkey" PRIMARY KEY (id)
);

CREATE TABLE "player"."showtime_votes" (
  "candidate_id" bigint                   NOT NULL,
  "area"         character varying(64)    NOT NULL DEFAULT ''::character varying,
  "name"         character varying(50)    NOT NULL DEFAULT ''::character varying,
  "picture"      character varying(255)   NOT NULL DEFAULT ''::character varying,
  "votes"        bigint                   NOT NULL DEFAULT 0,
  "updated_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "showtime_votes_pkey" PRIMARY KEY (candidate_id)
);

CREATE TABLE "player"."social_inviters" (
  "character_id" bigint                   NOT NULL,
  "server_id"    integer                  NOT NULL,
  "inviter_cid"  bigint,
  "inviter_name" character varying(50)    NOT NULL,
  "created_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "social_inviters_pkey" PRIMARY KEY (character_id)
);

CREATE TABLE "player"."voice_messages" (
  "id"           character(32)            NOT NULL,
  "character_id" bigint                   NOT NULL,
  "mime"         character varying(64)    NOT NULL,
  "duration_sec" smallint                 NOT NULL,
  "size_bytes"   integer                  NOT NULL,
  "audio_data"   bytea                    NOT NULL,
  "created_at"   timestamp with time zone NOT NULL DEFAULT now(),
  "expires_at"   timestamp with time zone NOT NULL,
  CONSTRAINT "voice_messages_pkey" PRIMARY KEY (id)
);

CREATE TABLE "player"."wedding_bookings" (
  "id"           bigint                   NOT NULL DEFAULT nextval('player.wedding_bookings_id_seq'::regclass),
  "host_cid"     bigint                   NOT NULL,
  "partner_cid"  bigint                   NOT NULL,
  "host_name"    character varying(50)    NOT NULL,
  "partner_name" character varying(50)    NOT NULL,
  "line_id"      integer                  NOT NULL DEFAULT 1,
  "map_id"       integer                  NOT NULL DEFAULT 64,
  "wedding_type" integer                  NOT NULL DEFAULT 1,
  "scheduled_at" timestamp with time zone NOT NULL,
  "entry_flag"   integer                  NOT NULL DEFAULT 0,
  "created_at"   timestamp with time zone NOT NULL DEFAULT now(),
  CONSTRAINT "wedding_bookings_host_cid_key" UNIQUE (host_cid),
  CONSTRAINT "wedding_bookings_partner_cid_key" UNIQUE (partner_cid),
  CONSTRAINT "wedding_bookings_pkey" PRIMARY KEY (id)
);

ALTER SEQUENCE "player"."brotherhoods_id_seq" OWNED BY "player"."brotherhoods"."id";

ALTER SEQUENCE "player"."gm_reports_id_seq" OWNED BY "player"."gm_reports"."id";

ALTER SEQUENCE "player"."proposals_id_seq" OWNED BY "player"."proposals"."id";

ALTER SEQUENCE "player"."wedding_bookings_id_seq" OWNED BY "player"."wedding_bookings"."id";

CREATE OR REPLACE FUNCTION player.cancel_wedding_booking (
  p_char_id bigint
)
  RETURNS boolean
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_cnt int;
BEGIN
    DELETE FROM "player"."wedding_bookings"
    WHERE host_cid = p_char_id OR partner_cid = p_char_id;
    GET DIAGNOSTICS v_cnt = ROW_COUNT;
    RETURN v_cnt > 0;
END;
$function$;

CREATE OR REPLACE FUNCTION player.count_recent_voice_messages (
  p_char_id bigint
)
  RETURNS TABLE (
    recent_count      bigint,
    latest_created_at timestamp with time zone
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT count(*)::bigint, max(created_at)
    FROM "player"."voice_messages"
    WHERE character_id = p_char_id AND created_at > now() - interval '1 hour';
$function$;

CREATE OR REPLACE FUNCTION player.count_social_invites (
  p_inviter_cid bigint
)
  RETURNS integer
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT count(*)::int FROM "player"."social_inviters" WHERE inviter_cid = p_inviter_cid;
$function$;

CREATE OR REPLACE FUNCTION player.create_brotherhood (
  p_leader_id  bigint,
  p_member_ids bigint[]
)
  RETURNS bigint
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_id bigint;
    v_cid bigint;
BEGIN
    INSERT INTO "player"."brotherhoods" (leader_id) VALUES (p_leader_id) RETURNING id INTO v_id;
    FOREACH v_cid IN ARRAY p_member_ids LOOP
        INSERT INTO "player"."brotherhood_members" (brotherhood_id, character_id)
        VALUES (v_id, v_cid);
    END LOOP;
    RETURN v_id;
END;
$function$;

CREATE OR REPLACE FUNCTION player.delete_chat_mute (
  p_char_id bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    DELETE FROM "player"."chat_mutes" WHERE character_id = p_char_id;
$function$;

CREATE OR REPLACE FUNCTION player.get_active_chat_mute (
  p_char_id bigint
)
  RETURNS TABLE (
    character_id  bigint,
    muted_by_cid  bigint,
    muted_by_name text,
    ban12_flag    smallint,
    expires_at    timestamp with time zone
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT character_id, muted_by_cid, muted_by_name::text, ban12_flag, expires_at
    FROM "player"."chat_mutes"
    WHERE character_id = p_char_id AND expires_at > now();
$function$;

CREATE OR REPLACE FUNCTION player.get_character_brotherhood (
  p_char_id bigint
)
  RETURNS TABLE (
    brotherhood_id bigint,
    leader_id      bigint,
    title          text,
    member_ids     bigint[]
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT b.id, b.leader_id, b.title::text,
           (SELECT array_agg(bm2.character_id ORDER BY bm2.joined_at)
            FROM "player"."brotherhood_members" bm2
            WHERE bm2.brotherhood_id = b.id)
    FROM "player"."brotherhoods" b
    JOIN "player"."brotherhood_members" bm ON bm.brotherhood_id = b.id
    WHERE bm.character_id = p_char_id
    LIMIT 1;
$function$;

CREATE OR REPLACE FUNCTION player.get_proposals_rank()
  RETURNS TABLE (
    rank_kind   integer,
    name        text,
    gender      integer,
    total_score bigint
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    (
        SELECT 1 AS rank_kind, sender_name::text AS name, max(sender_gender) AS gender, sum(times)::bigint AS total_score
        FROM "player"."proposals"
        GROUP BY sender_cid, sender_name
        ORDER BY total_score DESC
        LIMIT 1
    )
    UNION ALL
    (
        SELECT 2 AS rank_kind, p1.sender_name::text AS name, max(p1.sender_gender) AS gender,
               least(sum(p1.times), coalesce(max(rev.r_times), 0))::bigint AS total_score
        FROM "player"."proposals" p1
        JOIN (
            SELECT sender_cid, target_cid, sum(times) AS r_times
            FROM "player"."proposals"
            WHERE target_cid IS NOT NULL
            GROUP BY sender_cid, target_cid
        ) rev ON rev.sender_cid = p1.target_cid AND rev.target_cid = p1.sender_cid
        GROUP BY p1.sender_cid, p1.sender_name
        ORDER BY total_score DESC
        LIMIT 1
    )
    UNION ALL
    (
        SELECT 3 AS rank_kind, target_name::text AS name, max(target_gender) AS gender, sum(times)::bigint AS total_score
        FROM "player"."proposals"
        GROUP BY target_name
        ORDER BY total_score DESC
        LIMIT 1
    );
$function$;

CREATE OR REPLACE FUNCTION player.get_voice_message (
  p_id text
)
  RETURNS TABLE (
    id           text,
    character_id bigint,
    mime         text,
    duration_sec smallint,
    size_bytes   integer,
    audio_data   bytea,
    expires_at   timestamp with time zone
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT id::text, character_id, mime::text, duration_sec, size_bytes, audio_data, expires_at
    FROM "player"."voice_messages"
    WHERE id = p_id AND expires_at > now();
$function$;

CREATE OR REPLACE FUNCTION player.insert_gm_report (
  p_char_id bigint,
  p_kind    text,
  p_payload jsonb
)
  RETURNS bigint
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    INSERT INTO "player"."gm_reports" (character_id, kind, payload)
    VALUES (p_char_id, p_kind, coalesce(p_payload, '{}'::jsonb))
    RETURNING id;
$function$;

CREATE OR REPLACE FUNCTION player.insert_proposal (
  p_sender_cid    bigint,
  p_sender_name   text,
  p_sender_gender integer,
  p_target_cid    bigint,
  p_target_name   text,
  p_target_gender integer,
  p_words         text,
  p_times         integer
)
  RETURNS bigint
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    INSERT INTO "player"."proposals" (sender_cid, sender_name, sender_gender, target_cid, target_name, target_gender, words, times)
    VALUES (p_sender_cid, p_sender_name, p_sender_gender, p_target_cid, p_target_name, p_target_gender, p_words, p_times)
    RETURNING id;
$function$;

CREATE OR REPLACE FUNCTION player.list_proposals_for_char (
  p_char_id bigint
)
  RETURNS TABLE (
    id            bigint,
    sender_cid    bigint,
    sender_name   text,
    sender_gender integer,
    target_cid    bigint,
    target_name   text,
    target_gender integer,
    words         text,
    times         integer,
    created_at    timestamp with time zone
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT id, sender_cid, sender_name::text, sender_gender, target_cid, target_name::text, target_gender, words::text, times, created_at
    FROM "player"."proposals"
    WHERE sender_cid = p_char_id OR target_cid = p_char_id
    ORDER BY created_at DESC
    LIMIT 100;
$function$;

CREATE OR REPLACE FUNCTION player.list_showtime_votes()
  RETURNS TABLE (
    candidate_id bigint,
    area         text,
    name         text,
    picture      text,
    votes        bigint
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT candidate_id, area::text, name::text, picture::text, votes
    FROM "player"."showtime_votes"
    ORDER BY votes DESC, candidate_id ASC
    LIMIT 100;
$function$;

CREATE OR REPLACE FUNCTION player.list_wedding_bookings()
  RETURNS TABLE (
    id           bigint,
    host_cid     bigint,
    partner_cid  bigint,
    host_name    text,
    partner_name text,
    line_id      integer,
    map_id       integer,
    wedding_type integer,
    scheduled_at timestamp with time zone,
    entry_flag   integer
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT id, host_cid, partner_cid, host_name::text, partner_name::text, line_id, map_id, wedding_type, scheduled_at, entry_flag
    FROM "player"."wedding_bookings"
    ORDER BY scheduled_at ASC;
$function$;

CREATE OR REPLACE FUNCTION player.save_voice_message (
  p_id         text,
  p_char_id    bigint,
  p_mime       text,
  p_dur        smallint,
  p_size       integer,
  p_data       bytea,
  p_expires_at timestamp with time zone
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    INSERT INTO "player"."voice_messages" (id, character_id, mime, duration_sec, size_bytes, audio_data, expires_at)
    VALUES (p_id, p_char_id, p_mime, p_dur, p_size, p_data, p_expires_at)
    ON CONFLICT (id) DO NOTHING;
$function$;

CREATE OR REPLACE FUNCTION player.search_guilds_safe (
  p_keyword text,
  p_limit   integer
)
  RETURNS TABLE (
    id             bigint,
    name           text,
    leader_id      bigint,
    level          integer,
    population     integer,
    max_population integer,
    announcement   text,
    description    text
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT g.id, g.name::text, g.leader_id, g.level, g.population, g.max_population, g.announcement::text, g.description::text
    FROM "player"."guilds" g
    WHERE coalesce(p_keyword, '') = ''
       OR g.name ILIKE '%' || replace(replace(replace(p_keyword, '\', '\\'), '%', '\%'), '_', '\_') || '%' ESCAPE '\'
    ORDER BY g.level DESC, g.experience DESC, g.id ASC
    LIMIT greatest(1, least(coalesce(p_limit, 50), 200));
$function$;

CREATE OR REPLACE FUNCTION player.submit_social_inviter (
  p_char_id      bigint,
  p_server_id    integer,
  p_inviter_cid  bigint,
  p_inviter_name text
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    INSERT INTO "player"."social_inviters" (character_id, server_id, inviter_cid, inviter_name)
    VALUES (p_char_id, p_server_id, p_inviter_cid, p_inviter_name)
    ON CONFLICT (character_id) DO NOTHING;
$function$;

CREATE OR REPLACE FUNCTION player.update_brotherhood_title (
  p_char_id bigint,
  p_title   text
)
  RETURNS TABLE (
    brotherhood_id bigint,
    member_ids     bigint[]
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_bid bigint;
BEGIN
    SELECT bm.brotherhood_id INTO v_bid
    FROM "player"."brotherhood_members" bm
    WHERE bm.character_id = p_char_id
    LIMIT 1;
    IF v_bid IS NULL THEN
        RETURN;
    END IF;
    UPDATE "player"."brotherhoods" SET title = p_title, updated_at = now() WHERE id = v_bid;
    RETURN QUERY
    SELECT v_bid, array_agg(bm.character_id ORDER BY bm.joined_at)
    FROM "player"."brotherhood_members" bm
    WHERE bm.brotherhood_id = v_bid;
END;
$function$;

CREATE OR REPLACE FUNCTION player.upsert_chat_mute (
  p_char_id    bigint,
  p_by_cid     bigint,
  p_by_name    text,
  p_ban12      smallint,
  p_expires_at timestamp with time zone
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    INSERT INTO "player"."chat_mutes" (character_id, muted_by_cid, muted_by_name, ban12_flag, expires_at)
    VALUES (p_char_id, p_by_cid, coalesce(p_by_name, ''), coalesce(p_ban12, 0), p_expires_at)
    ON CONFLICT (character_id) DO UPDATE
    SET muted_by_cid = EXCLUDED.muted_by_cid,
        muted_by_name = EXCLUDED.muted_by_name,
        ban12_flag = EXCLUDED.ban12_flag,
        expires_at = EXCLUDED.expires_at,
        created_at = now();
$function$;

CREATE OR REPLACE FUNCTION player.upsert_showtime_vote (
  p_candidate_id bigint,
  p_count        bigint
)
  RETURNS void
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    INSERT INTO "player"."showtime_votes" (candidate_id, name, area, votes, updated_at)
    VALUES (p_candidate_id, coalesce((SELECT c.name FROM "player"."characters" c WHERE c.id = p_candidate_id), 'ID ' || p_candidate_id::text), 'S1', greatest(0, p_count), now())
    ON CONFLICT (candidate_id) DO UPDATE
    SET votes = "player"."showtime_votes".votes + greatest(0, EXCLUDED.votes),
        updated_at = now();
$function$;

CREATE OR REPLACE FUNCTION player.upsert_wedding_booking (
  p_host_cid     bigint,
  p_partner_cid  bigint,
  p_host_name    text,
  p_partner_name text,
  p_line_id      integer,
  p_map_id       integer,
  p_wedding_type integer,
  p_scheduled_at timestamp with time zone,
  p_entry_flag   integer
)
  RETURNS bigint
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_id bigint;
BEGIN
    DELETE FROM "player"."wedding_bookings"
    WHERE host_cid IN (p_host_cid, p_partner_cid) OR partner_cid IN (p_host_cid, p_partner_cid);
    INSERT INTO "player"."wedding_bookings"
        (host_cid, partner_cid, host_name, partner_name, line_id, map_id, wedding_type, scheduled_at, entry_flag)
    VALUES
        (p_host_cid, p_partner_cid, p_host_name, p_partner_name, p_line_id, p_map_id, p_wedding_type, p_scheduled_at, p_entry_flag)
    RETURNING id INTO v_id;
    RETURN v_id;
END;
$function$;

ALTER TABLE "player"."brotherhood_members"
  ADD CONSTRAINT "brotherhood_members_character_id_fkey" FOREIGN KEY (character_id) REFERENCES player.characters(id) ON DELETE CASCADE;

ALTER TABLE "player"."brotherhoods"
  ADD CONSTRAINT "brotherhoods_leader_id_fkey" FOREIGN KEY (leader_id) REFERENCES player.characters(id) ON DELETE CASCADE;

ALTER TABLE "player"."brotherhood_members"
  ADD CONSTRAINT "brotherhood_members_brotherhood_id_fkey" FOREIGN KEY (brotherhood_id) REFERENCES player.brotherhoods(id) ON DELETE CASCADE;

ALTER TABLE "player"."chat_mutes"
  ADD CONSTRAINT "chat_mutes_character_id_fkey" FOREIGN KEY (character_id) REFERENCES player.characters(id) ON DELETE CASCADE;

ALTER TABLE "player"."chat_mutes"
  ADD CONSTRAINT "chat_mutes_muted_by_cid_fkey" FOREIGN KEY (muted_by_cid) REFERENCES player.characters(id) ON DELETE SET NULL;

ALTER TABLE "player"."gm_reports"
  ADD CONSTRAINT "gm_reports_character_id_fkey" FOREIGN KEY (character_id) REFERENCES player.characters(id) ON DELETE CASCADE;

ALTER TABLE "player"."proposals"
  ADD CONSTRAINT "proposals_sender_cid_fkey" FOREIGN KEY (sender_cid) REFERENCES player.characters(id) ON DELETE CASCADE;

ALTER TABLE "player"."proposals"
  ADD CONSTRAINT "proposals_target_cid_fkey" FOREIGN KEY (target_cid) REFERENCES player.characters(id) ON DELETE SET NULL;

ALTER TABLE "player"."social_inviters"
  ADD CONSTRAINT "social_inviters_character_id_fkey" FOREIGN KEY (character_id) REFERENCES player.characters(id) ON DELETE CASCADE;

ALTER TABLE "player"."social_inviters"
  ADD CONSTRAINT "social_inviters_inviter_cid_fkey" FOREIGN KEY (inviter_cid) REFERENCES player.characters(id) ON DELETE SET NULL;

ALTER TABLE "player"."voice_messages"
  ADD CONSTRAINT "voice_messages_character_id_fkey" FOREIGN KEY (character_id) REFERENCES player.characters(id) ON DELETE CASCADE;

ALTER TABLE "player"."wedding_bookings"
  ADD CONSTRAINT "wedding_bookings_host_cid_fkey" FOREIGN KEY (host_cid) REFERENCES player.characters(id) ON DELETE CASCADE;

ALTER TABLE "player"."wedding_bookings"
  ADD CONSTRAINT "wedding_bookings_partner_cid_fkey" FOREIGN KEY (partner_cid) REFERENCES player.characters(id) ON DELETE CASCADE;

CREATE INDEX idx_proposals_sender ON player.proposals USING btree (sender_cid, created_at DESC);

CREATE INDEX idx_proposals_target ON player.proposals USING btree (target_cid, created_at DESC);

CREATE INDEX idx_social_inviters_inviter ON player.social_inviters USING btree (inviter_cid);

CREATE INDEX idx_voice_messages_char_created ON player.voice_messages USING btree (character_id, created_at DESC);
