SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.claim_mail_for_update (
  p_mail_id      bigint,
  p_recipient_id bigint
)
  RETURNS SETOF player.mails
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
    v_row "player"."mails"%rowtype;
begin
    select *
    into v_row
    from "player"."mails"
    where id = p_mail_id
      and recipient_id = p_recipient_id
    for update;

    if not found then
        return;
    end if;

    if coalesce(v_row.attachments_claimed, false) then
        return;
    end if;

    update "player"."mails"
    set attachments_claimed = true,
        is_read = true,
        read_at = coalesce(read_at, now()),
        money = 0,
        gold = 0,
        cod_price = 0,
        cod_currency = 0,
        has_attachments = false
    where id = p_mail_id
      and recipient_id = p_recipient_id;

    return next v_row;
end;
$function$;

CREATE OR REPLACE FUNCTION player.count_character_mails (
  p_recipient_id bigint
)
  RETURNS integer
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    select count(*)::integer
    from "player"."mails"
    where recipient_id = p_recipient_id
      and (expires_at is null or expires_at > now());
$function$;

CREATE OR REPLACE FUNCTION player.delete_mail_for_recipient (
  p_mail_id      bigint,
  p_recipient_id bigint
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with del as (
        delete from "player"."mails"
        where id = p_mail_id
          and recipient_id = p_recipient_id
        returning 1
    )
    select exists (select 1 from del);
$function$;

CREATE OR REPLACE FUNCTION player.get_character_names (
  p_ids bigint[]
)
  RETURNS TABLE (
    id   bigint,
    name character varying
  )
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    select c.id, c.name
    from "player"."characters" c
    where c.id = any(p_ids);
$function$;

CREATE OR REPLACE FUNCTION player.get_mail_for_recipient (
  p_mail_id      bigint,
  p_recipient_id bigint
)
  RETURNS SETOF player.mails
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    select *
    from "player"."mails"
    where id = p_mail_id
      and recipient_id = p_recipient_id
    limit 1;
$function$;

CREATE OR REPLACE FUNCTION player.insert_auction (
  p_seller_id       bigint,
  p_template_id     integer,
  p_stack_count     integer,
  p_item_properties jsonb,
  p_start_price     bigint,
  p_buyout_price    bigint,
  p_currency_type   integer,
  p_expires_at      timestamp with time zone
)
  RETURNS bigint
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    insert into "player"."auctions" (
        seller_id, template_id, stack_count, item_properties,
        start_price, buyout_price, current_bid, currency_type, expires_at, status
    )
    values (
        p_seller_id, p_template_id, p_stack_count, coalesce(p_item_properties, '{}'::jsonb),
        p_start_price, p_buyout_price, p_start_price, p_currency_type, p_expires_at, 0
    )
    returning id;
$function$;

CREATE OR REPLACE FUNCTION player.insert_mail (
  p_sender_id       bigint,
  p_sender_name     character varying,
  p_recipient_id    bigint,
  p_mail_type       integer,
  p_title           character varying,
  p_content         text,
  p_money           bigint,
  p_gold            integer,
  p_cod_price       bigint,
  p_cod_currency    integer,
  p_has_attachments boolean,
  p_expires_at      timestamp with time zone,
  p_template_id     integer
)
  RETURNS bigint
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    insert into "player"."mails" (
        sender_id, sender_name, recipient_id, mail_type, title, content,
        money, gold, cod_price, cod_currency, has_attachments, attachments_claimed,
        expires_at, template_id
    )
    values (
        p_sender_id, p_sender_name, p_recipient_id, p_mail_type, p_title, p_content,
        p_money, p_gold, p_cod_price, p_cod_currency, p_has_attachments, false,
        p_expires_at, p_template_id
    )
    returning id;
$function$;

CREATE OR REPLACE FUNCTION player.insert_mail_attachment (
  p_mail_id     bigint,
  p_slot_index  integer,
  p_template_id integer,
  p_stack_count integer,
  p_is_bound    boolean,
  p_properties  jsonb
)
  RETURNS bigint
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    insert into "player"."mail_attachments" (
        mail_id, slot_index, template_id, stack_count, is_bound, properties
    )
    values (
        p_mail_id, p_slot_index, p_template_id, p_stack_count, p_is_bound, coalesce(p_properties, '{}'::jsonb)
    )
    returning id;
$function$;

CREATE OR REPLACE FUNCTION player.list_active_auctions (
  p_limit integer
)
  RETURNS SETOF player.auctions
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    select *
    from "player"."auctions"
    where status = 0
      and expires_at > now()
    order by created_at desc
    limit greatest(1, least(coalesce(p_limit, 200), 500));
$function$;

CREATE OR REPLACE FUNCTION player.list_character_mails (
  p_recipient_id bigint
)
  RETURNS SETOF player.mails
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    select *
    from "player"."mails"
    where recipient_id = p_recipient_id
      and (expires_at is null or expires_at > now())
    order by created_at desc
    limit 120;
$function$;

CREATE OR REPLACE FUNCTION player.list_mail_attachments (
  p_mail_ids bigint[]
)
  RETURNS SETOF player.mail_attachments
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    select *
    from "player"."mail_attachments"
    where mail_id = any(p_mail_ids)
    order by mail_id asc, slot_index asc;
$function$;

CREATE OR REPLACE FUNCTION player.lock_active_auction (
  p_auction_id bigint
)
  RETURNS SETOF player.auctions
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
begin
    return query
    select *
    from "player"."auctions"
    where id = p_auction_id
      and status = 0
    for update;
end;
$function$;

CREATE OR REPLACE FUNCTION player.mark_mail_read (
  p_mail_id      bigint,
  p_recipient_id bigint
)
  RETURNS timestamp WITH time zone
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    update "player"."mails"
    set is_read = true,
        read_at = coalesce(read_at, now())
    where id = p_mail_id
      and recipient_id = p_recipient_id
    returning read_at;
$function$;

CREATE OR REPLACE FUNCTION player.update_auction_status (
  p_auction_id      bigint,
  p_expected_status integer,
  p_new_status      integer
)
  RETURNS boolean
  LANGUAGE sql
  SET search_path TO ''
  AS $function$
    with upd as (
        update "player"."auctions"
        set status = p_new_status
        where id = p_auction_id
          and status = p_expected_status
        returning 1
    )
    select exists (select 1 from upd);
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
