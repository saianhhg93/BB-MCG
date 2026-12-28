SET local check_function_bodies = off;

CREATE OR REPLACE FUNCTION player.place_auction_bid (
  p_auction_id           bigint,
  p_bidder_id            bigint,
  p_bid_amount           bigint,
  p_expected_prev_bid    bigint,
  p_expected_prev_bidder bigint,
  p_refund_title         character varying,
  p_refund_content       text
)
  RETURNS TABLE (
    ok              boolean,
    reject_code     text,
    new_current_bid bigint,
    new_bidder_id   bigint,
    new_bid_count   integer,
    prev_bidder_id  bigint,
    prev_bid_amount bigint,
    refund_mail_id  bigint
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
    v_row "player"."auctions"%rowtype;
    v_step bigint;
    v_prev_bidder bigint;
    v_prev_bid bigint;
    v_refund_mail_id bigint := 0;
    v_money bigint := 0;
    v_gold integer := 0;
begin
    select *
    into v_row
    from "player"."auctions"
    where id = p_auction_id
    for update;

    if not found then
        return query select false, 'not_found'::text, 0::bigint, 0::bigint, 0::integer, 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    if v_row.status <> 0 then
        return query select false, 'not_active'::text, coalesce(v_row.current_bid, 0), coalesce(v_row.bidder_id, 0), coalesce(v_row.bid_count, 0), 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    if v_row.expires_at <= now() then
        return query select false, 'expired'::text, coalesce(v_row.current_bid, 0), coalesce(v_row.bidder_id, 0), coalesce(v_row.bid_count, 0), 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    if v_row.seller_id = p_bidder_id then
        return query select false, 'self_bid'::text, coalesce(v_row.current_bid, 0), coalesce(v_row.bidder_id, 0), coalesce(v_row.bid_count, 0), 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    if v_row.currency_type not in (1, 2) then
        return query select false, 'invalid_currency'::text, coalesce(v_row.current_bid, 0), coalesce(v_row.bidder_id, 0), coalesce(v_row.bid_count, 0), 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    if p_bid_amount <= 0 then
        return query select false, 'bid_too_low'::text, coalesce(v_row.current_bid, 0), coalesce(v_row.bidder_id, 0), coalesce(v_row.bid_count, 0), 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    if v_row.currency_type = 2 and p_bid_amount > 2147483647 then
        return query select false, 'amount_overflow'::text, coalesce(v_row.current_bid, 0), coalesce(v_row.bidder_id, 0), coalesce(v_row.bid_count, 0), 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    v_prev_bidder := coalesce(v_row.bidder_id, 0);
    v_prev_bid := coalesce(v_row.current_bid, v_row.start_price, 0);

    if p_expected_prev_bidder = p_bidder_id then
        if v_prev_bidder <> p_bidder_id or v_prev_bid <> p_expected_prev_bid then
            return query select false, 'state_changed'::text, v_prev_bid, v_prev_bidder, coalesce(v_row.bid_count, 0), 0::bigint, 0::bigint, 0::bigint;
            return;
        end if;
    elsif p_expected_prev_bidder = 0 and v_prev_bidder = p_bidder_id then
        return query select false, 'state_changed'::text, v_prev_bid, v_prev_bidder, coalesce(v_row.bid_count, 0), 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    if coalesce(v_row.buyout_price, 0) > 0 and p_bid_amount >= v_row.buyout_price then
        return query select false, 'use_buyout'::text, v_prev_bid, v_prev_bidder, coalesce(v_row.bid_count, 0), 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    v_step := case when v_row.currency_type = 2 then 1::bigint else 10::bigint end;
    if p_bid_amount < (v_prev_bid + v_step) then
        return query select false, 'bid_too_low'::text, v_prev_bid, v_prev_bidder, coalesce(v_row.bid_count, 0), 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    update "player"."auctions"
    set current_bid = p_bid_amount,
        bidder_id = p_bidder_id,
        bid_count = coalesce(bid_count, 0) + 1
    where id = p_auction_id;

    insert into "player"."auction_bids" (auction_id, bidder_id, bid_amount)
    values (p_auction_id, p_bidder_id, p_bid_amount);

    if v_prev_bidder > 0 and v_prev_bidder <> p_bidder_id and v_prev_bid > 0 then
        if v_row.currency_type = 2 then
            v_gold := v_prev_bid::integer;
        else
            v_money := v_prev_bid;
        end if;
        v_refund_mail_id := "player"."insert_mail"(
            null::bigint,
            'Hệ Thống',
            v_prev_bidder,
            1,
            p_refund_title,
            p_refund_content,
            v_money,
            v_gold,
            0,
            0,
            false,
            now() + interval '30 days',
            null::integer
        );
    end if;

    return query select
        true,
        ''::text,
        p_bid_amount,
        p_bidder_id,
        coalesce(v_row.bid_count, 0) + 1,
        v_prev_bidder,
        v_prev_bid,
        v_refund_mail_id;
end;
$function$;

CREATE OR REPLACE FUNCTION player.settle_auction (
  p_auction_id           bigint,
  p_mode                 text,
  p_actor_id             bigint,
  p_expected_prev_bidder bigint,
  p_expected_prev_bid    bigint,
  p_deliver_item_by_mail boolean,
  p_item_title           character varying,
  p_item_content         text,
  p_seller_title         character varying,
  p_seller_content       text,
  p_refund_title         character varying,
  p_refund_content       text
)
  RETURNS TABLE (
    ok              boolean,
    reject_code     text,
    new_status      integer,
    final_price     bigint,
    net_proceeds    bigint,
    winner_id       bigint,
    seller_id       bigint,
    prev_bidder_id  bigint,
    prev_bid_amount bigint,
    item_mail_id    bigint,
    seller_mail_id  bigint,
    refund_mail_id  bigint
  )
  LANGUAGE plpgsql
  SET search_path TO ''
  AS $function$
declare
    v_row "player"."auctions"%rowtype;
    v_att_props jsonb;
    v_prev_bidder bigint;
    v_prev_bid bigint;
    v_price bigint := 0;
    v_net bigint := 0;
    v_money bigint := 0;
    v_gold integer := 0;
    v_item_mail_id bigint := 0;
    v_seller_mail_id bigint := 0;
    v_refund_mail_id bigint := 0;
    v_new_status integer := 0;
    v_winner_id bigint := 0;
begin
    select *
    into v_row
    from "player"."auctions"
    where id = p_auction_id
    for update;

    if not found then
        return query select false, 'not_found'::text, 0, 0::bigint, 0::bigint, 0::bigint, 0::bigint, 0::bigint, 0::bigint, 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    if v_row.status <> 0 then
        return query select false, 'not_active'::text, coalesce(v_row.status, 0), 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, 0::bigint, 0::bigint, 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    v_att_props := coalesce(v_row.item_properties, '{}'::jsonb) - 'wants';
    v_prev_bidder := coalesce(v_row.bidder_id, 0);
    v_prev_bid := coalesce(v_row.current_bid, v_row.start_price, 0);

    if p_mode = 'buyout' then
        if v_row.seller_id = p_actor_id then
            return query select false, 'self_buy'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
            return;
        end if;
        if v_row.expires_at <= now() then
            return query select false, 'expired'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
            return;
        end if;
        if v_row.currency_type not in (1, 2) then
            return query select false, 'invalid_currency'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
            return;
        end if;
        if coalesce(v_row.buyout_price, 0) <= 0 then
            return query select false, 'no_buyout'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
            return;
        end if;
        if v_row.currency_type = 2 and v_row.buyout_price > 2147483647 then
            return query select false, 'amount_overflow'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
            return;
        end if;
        if p_expected_prev_bidder = p_actor_id then
            if v_prev_bidder <> p_actor_id or v_prev_bid <> p_expected_prev_bid then
                return query select false, 'state_changed'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
                return;
            end if;
        elsif p_expected_prev_bidder = 0 and v_prev_bidder = p_actor_id then
            return query select false, 'state_changed'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
            return;
        end if;

        v_price := v_row.buyout_price;
        v_net := v_price - (v_price * 5 / 100);
        if v_net < 1 and v_price > 0 then
            v_net := v_price;
        end if;
        v_new_status := 1;
        v_winner_id := p_actor_id;

        update "player"."auctions"
        set status = 1,
            current_bid = v_price,
            bidder_id = p_actor_id
        where id = p_auction_id;

        if v_prev_bidder > 0 and v_prev_bidder <> p_actor_id and v_prev_bid > 0 then
            v_money := 0;
            v_gold := 0;
            if v_row.currency_type = 2 then
                v_gold := v_prev_bid::integer;
            else
                v_money := v_prev_bid;
            end if;
            v_refund_mail_id := "player"."insert_mail"(
                null::bigint,
                'Hệ Thống',
                v_prev_bidder,
                1,
                p_refund_title,
                p_refund_content,
                v_money,
                v_gold,
                0,
                0,
                false,
                now() + interval '30 days',
                null::integer
            );
        end if;

        v_money := 0;
        v_gold := 0;
        if v_row.currency_type = 2 then
            v_gold := v_net::integer;
        else
            v_money := v_net;
        end if;
        v_seller_mail_id := "player"."insert_mail"(
            null::bigint,
            'Hệ Thống',
            v_row.seller_id,
            1,
            p_seller_title,
            p_seller_content,
            v_money,
            v_gold,
            0,
            0,
            false,
            now() + interval '30 days',
            null::integer
        );

        if p_deliver_item_by_mail then
            v_item_mail_id := "player"."insert_mail"(
                null::bigint,
                'Hệ Thống',
                p_actor_id,
                1,
                p_item_title,
                p_item_content,
                0,
                0,
                0,
                0,
                true,
                now() + interval '30 days',
                null::integer
            );
            perform "player"."insert_mail_attachment"(
                v_item_mail_id,
                0,
                v_row.template_id,
                coalesce(v_row.stack_count, 1),
                false,
                v_att_props
            );
        end if;

    elsif p_mode = 'cancel' then
        if v_row.seller_id <> p_actor_id then
            return query select false, 'not_owner'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
            return;
        end if;
        if coalesce(v_row.bid_count, 0) > 0 or v_row.bidder_id is not null then
            return query select false, 'has_bids'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
            return;
        end if;

        v_new_status := 2;
        update "player"."auctions"
        set status = 2
        where id = p_auction_id;

        v_item_mail_id := "player"."insert_mail"(
            null::bigint,
            'Hệ Thống',
            v_row.seller_id,
            1,
            p_item_title,
            p_item_content,
            0,
            0,
            0,
            0,
            true,
            now() + interval '30 days',
            null::integer
        );
        perform "player"."insert_mail_attachment"(
            v_item_mail_id,
            0,
            v_row.template_id,
            coalesce(v_row.stack_count, 1),
            false,
            v_att_props
        );

    elsif p_mode = 'expire' then
        if v_row.expires_at > now() then
            return query select false, 'not_expired'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
            return;
        end if;

        if v_row.bidder_id is not null and coalesce(v_row.bid_count, 0) > 0 then
            v_price := coalesce(v_row.current_bid, 0);
            if v_row.currency_type = 2 and v_price > 2147483647 then
                return query select false, 'amount_overflow'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
                return;
            end if;
            v_net := v_price - (v_price * 5 / 100);
            if v_net < 1 and v_price > 0 then
                v_net := v_price;
            end if;
            v_new_status := 1;
            v_winner_id := v_row.bidder_id;

            update "player"."auctions"
            set status = 1
            where id = p_auction_id;

            v_item_mail_id := "player"."insert_mail"(
                null::bigint,
                'Hệ Thống',
                v_winner_id,
                1,
                p_item_title,
                p_item_content,
                0,
                0,
                0,
                0,
                true,
                now() + interval '30 days',
                null::integer
            );
            perform "player"."insert_mail_attachment"(
                v_item_mail_id,
                0,
                v_row.template_id,
                coalesce(v_row.stack_count, 1),
                false,
                v_att_props
            );

            v_money := 0;
            v_gold := 0;
            if v_row.currency_type = 2 then
                v_gold := v_net::integer;
            else
                v_money := v_net;
            end if;
            v_seller_mail_id := "player"."insert_mail"(
                null::bigint,
                'Hệ Thống',
                v_row.seller_id,
                1,
                p_seller_title,
                p_seller_content,
                v_money,
                v_gold,
                0,
                0,
                false,
                now() + interval '30 days',
                null::integer
            );
        else
            v_new_status := 3;
            update "player"."auctions"
            set status = 3
            where id = p_auction_id;

            v_item_mail_id := "player"."insert_mail"(
                null::bigint,
                'Hệ Thống',
                v_row.seller_id,
                1,
                p_item_title,
                p_item_content,
                0,
                0,
                0,
                0,
                true,
                now() + interval '30 days',
                null::integer
            );
            perform "player"."insert_mail_attachment"(
                v_item_mail_id,
                0,
                v_row.template_id,
                coalesce(v_row.stack_count, 1),
                false,
                v_att_props
            );
        end if;
    else
        return query select false, 'invalid_mode'::text, 0, 0::bigint, 0::bigint, 0::bigint, v_row.seller_id, v_prev_bidder, v_prev_bid, 0::bigint, 0::bigint, 0::bigint;
        return;
    end if;

    return query select
        true,
        ''::text,
        v_new_status,
        v_price,
        v_net,
        v_winner_id,
        v_row.seller_id,
        v_prev_bidder,
        v_prev_bid,
        v_item_mail_id,
        v_seller_mail_id,
        v_refund_mail_id;
end;
$function$;

REVOKE ALL ON FUNCTION "player"."place_auction_bid"(bigint, bigint, bigint, bigint, bigint, character varying, text) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION "player"."place_auction_bid"(bigint, bigint, bigint, bigint, bigint, character varying, text) TO "service_role";

REVOKE ALL
  ON FUNCTION "player"."settle_auction"(bigint, text, bigint, bigint, bigint, boolean, character varying, text, character varying, text, character varying, text)
  FROM PUBLIC;

GRANT EXECUTE
  ON FUNCTION "player"."settle_auction"(bigint, text, bigint, bigint, bigint, boolean, character varying, text, character varying, text, character varying, text)
  TO "service_role";
