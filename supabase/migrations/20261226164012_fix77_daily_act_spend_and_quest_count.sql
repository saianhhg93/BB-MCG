SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.count_quest_completions_since (
  p_character_id bigint,
  p_since        timestamp with time zone
)
  RETURNS TABLE (
    quest_id integer,
    count    integer
  )
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    select "quest_id", count(*)::integer as "count"
    from "player"."quest_history"
    where "character_id" = p_character_id
      and "completed_at" >= p_since
    group by "quest_id"
    order by "quest_id";
$function$;

CREATE OR REPLACE FUNCTION player.refund_character_daily_act (
  p_character_id bigint,
  p_day          date,
  p_amount       integer
)
  RETURNS integer
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
    v_vitality integer;
    v_task_counts jsonb;
    v_spent integer;
    v_new_spent integer;
begin
    if p_amount is null or p_amount <= 0 then
        return 0;
    end if;

    select "vitality_points", "task_counts"
    into v_vitality, v_task_counts
    from "player"."character_daily_act"
    where "character_id" = p_character_id and "day" = p_day
    for update;

    if not found then
        return 0;
    end if;

    v_task_counts := coalesce(v_task_counts, '{}'::jsonb);
    v_spent := coalesce((v_task_counts ->> 'spent')::integer, 0);
    v_new_spent := greatest(0, v_spent - p_amount);

    update "player"."character_daily_act"
    set "task_counts" = v_task_counts || jsonb_build_object('spent', v_new_spent),
        "updated_at" = now()
    where "character_id" = p_character_id and "day" = p_day;

    return greatest(0, v_vitality - v_new_spent);
end;
$function$;

CREATE OR REPLACE FUNCTION player.spend_character_daily_act (
  p_character_id bigint,
  p_day          date,
  p_amount       integer
)
  RETURNS TABLE (
    success   boolean,
    remaining integer
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
    v_vitality integer;
    v_task_counts jsonb;
    v_spent integer;
    v_rem integer;
begin
    if p_amount is null or p_amount <= 0 then
        return query select false, 0;
        return;
    end if;

    select "vitality_points", "task_counts"
    into v_vitality, v_task_counts
    from "player"."character_daily_act"
    where "character_id" = p_character_id and "day" = p_day
    for update;

    if not found then
        return query select false, 0;
        return;
    end if;

    v_task_counts := coalesce(v_task_counts, '{}'::jsonb);
    v_spent := coalesce((v_task_counts ->> 'spent')::integer, 0);
    v_rem := v_vitality - v_spent;
    if v_rem < p_amount then
        return query select false, greatest(0, v_rem);
        return;
    end if;

    update "player"."character_daily_act"
    set "task_counts" = v_task_counts || jsonb_build_object('spent', v_spent + p_amount),
        "updated_at" = now()
    where "character_id" = p_character_id and "day" = p_day;

    return query select true, (v_rem - p_amount);
end;
$function$;

CREATE OR REPLACE FUNCTION public.account_exists_by_username (
  p_username text
)
  RETURNS boolean
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT EXISTS (
        SELECT 1
        FROM "public"."accounts"
        WHERE lower("username") = lower(btrim("p_username"))
           OR ("email" IS NOT NULL AND btrim("email") <> '' AND lower(btrim("email")) = lower(btrim("p_username")))
    );
$function$;

CREATE OR REPLACE FUNCTION public.get_account_by_username (
  p_username text
)
  RETURNS SETOF public.accounts
  LANGUAGE sql
  STABLE
  SET search_path TO ''
  AS $function$
    SELECT *
    FROM "public"."accounts"
    WHERE lower("username") = lower(btrim("p_username"))
       OR ("email" IS NOT NULL AND btrim("email") <> '' AND lower(btrim("email")) = lower(btrim("p_username")))
    ORDER BY
        CASE WHEN lower("username") = lower(btrim("p_username")) THEN 0 ELSE 1 END,
        "created_at" ASC,
        "id" ASC
    LIMIT 1;
$function$;

CREATE OR REPLACE FUNCTION public.list_gift_boxes (
  p_q      text    DEFAULT ''::text,
  p_limit  integer DEFAULT 20,
  p_offset integer DEFAULT 0
)
  RETURNS TABLE (
    id           integer,
    name         text,
    description  text,
    type         numeric,
    kind         numeric,
    use_type     numeric,
    color        numeric,
    icon_code    numeric,
    res_code     numeric,
    i1           numeric,
    i2           numeric,
    i3           numeric,
    t            numeric,
    award_count  bigint,
    i1_item_name text,
    total_count  bigint
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with matched as (
        select
            t.id,
            t.name,
            t.description,
            t.type,
            t.kind,
            t.use_type,
            t.color,
            t.icon_code,
            t.res_code,
            t.i1,
            t.i2,
            t.i3,
            t.t,
            (
                select count(*)
                from "data"."data_tbl_item_award" a
                where a.item_id = t.id
            ) as award_count,
            (
                select i.name
                from "data"."data_tbl_item_template" i
                where i.id = t.i1::integer
                limit 1
            ) as i1_item_name
        from "data"."data_tbl_item_template" t
        where (
            exists (
                select 1
                from "data"."data_tbl_item_award" a
                where a.item_id = t.id
            )
            or (t.use_type = 1 and t.i1 > 0)
        )
        and (
            coalesce(btrim(p_q), '') = ''
            or (
                btrim(p_q) ~ '^\d+$'
                and t.id = btrim(p_q)::integer
            )
            or t.name ilike '%' || btrim(p_q) || '%'
        )
    )
    select
        m.id,
        m.name,
        m.description,
        m.type,
        m.kind,
        m.use_type,
        m.color,
        m.icon_code,
        m.res_code,
        m.i1,
        m.i2,
        m.i3,
        m.t,
        m.award_count,
        m.i1_item_name,
        count(*) over() as total_count
    from matched m
    order by m.id asc
    limit greatest(1, least(coalesce(p_limit, 20), 100))
    offset greatest(0, coalesce(p_offset, 0));
$function$;

CREATE OR REPLACE FUNCTION public.verify_account_password (
  p_username     text,
  p_md5_password text
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    SELECT EXISTS (
        SELECT 1
        FROM "public"."accounts" a
        WHERE (
            lower(a."username") = lower(btrim("p_username"))
            OR (a."email" IS NOT NULL AND btrim(a."email") <> '' AND lower(btrim(a."email")) = lower(btrim("p_username")))
        )
          AND (
              a."password_hash" = "p_md5_password"
              OR (
                  a."password_hash" LIKE '$2%'
                  AND extensions.crypt("p_md5_password", a."password_hash") = a."password_hash"
              )
          )
    );
$function$;
