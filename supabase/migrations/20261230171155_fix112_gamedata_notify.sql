SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION public.notify_gamedata_change()
  RETURNS TRIGGER
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
begin
    perform pg_notify('config_change', '{"table":"gamedata"}');
    return null;
end;
$function$;

REVOKE ALL ON FUNCTION "public"."notify_gamedata_change"() FROM PUBLIC, "anon", "authenticated";

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_activity
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_artifact
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_awakening
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_boss_loot
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_buff
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_creature
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_creature_loot
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_creature_skill
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_credit
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_deco_hole
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_equipt_template
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_item_award
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_item_template
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_map
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_maze
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_mount
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_npc
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_plan
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_quest
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_recipe_plan
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_sceneitem_instance
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_schedule_boss
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_shop
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_shop_slot
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_skill
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_sublimation
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_sublimation_pet
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

CREATE TRIGGER trg_gamedata_change
  AFTER INSERT OR DELETE OR UPDATE ON data.data_tbl_title
  FOR EACH STATEMENT
  EXECUTE FUNCTION public.notify_gamedata_change();

REVOKE ALL ON FUNCTION "public"."notify_gamedata_change"() FROM "postgres";

GRANT EXECUTE ON FUNCTION "public"."notify_gamedata_change"() TO "postgres";

GRANT EXECUTE ON FUNCTION "public"."notify_gamedata_change"() TO "service_role";
