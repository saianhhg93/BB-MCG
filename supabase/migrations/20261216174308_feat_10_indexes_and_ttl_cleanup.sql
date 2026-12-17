SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.cleanup_expired_runtime_data (
  p_voice_days   integer DEFAULT 7,
  p_gm_days      integer DEFAULT 90,
  p_auction_days integer DEFAULT 14
)
  RETURNS TABLE (
    deleted_voices   integer,
    deleted_reports  integer,
    deleted_auctions integer
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
DECLARE
    v_voices   integer := 0;
    v_reports  integer := 0;
    v_auctions integer := 0;
BEGIN
    DELETE FROM player.voice_messages
    WHERE created_at < pg_catalog.now() - (GREATEST(1, COALESCE(p_voice_days, 7)) * interval '1 day');
    GET DIAGNOSTICS v_voices = ROW_COUNT;

    DELETE FROM player.gm_reports
    WHERE created_at < pg_catalog.now() - (GREATEST(7, COALESCE(p_gm_days, 90)) * interval '1 day');
    GET DIAGNOSTICS v_reports = ROW_COUNT;

    DELETE FROM player.auctions
    WHERE status <> 0
      AND expires_at < pg_catalog.now() - (GREATEST(1, COALESCE(p_auction_days, 14)) * interval '1 day');
    GET DIAGNOSTICS v_auctions = ROW_COUNT;

    RETURN QUERY SELECT v_voices, v_reports, v_auctions;
END;
$function$;

CREATE INDEX idx_auctions_cleanup ON player.auctions USING btree (status, expires_at)
  WHERE (status <> 0);

CREATE INDEX idx_gm_reports_created ON player.gm_reports USING btree (created_at);

CREATE INDEX idx_voice_messages_created ON player.voice_messages USING btree (created_at);
