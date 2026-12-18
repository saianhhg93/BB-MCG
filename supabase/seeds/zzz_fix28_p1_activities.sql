create table if not exists "player"."guild_war_ranks" (
    "gid" bigint primary key,
    "guild_name" text not null default '',
    "level" integer not null default 1,
    "leader_name" text not null default '',
    "total_time" bigint not null default 0,
    "win_num" integer not null default 0,
    "updated_at" timestamptz not null default now()
);

create or replace function "player"."list_guild_war_ranks"(p_limit integer default 50)
returns table (
    "gid" bigint,
    "guild_name" text,
    "level" integer,
    "leader_name" text,
    "total_time" bigint,
    "win_num" integer
)
language sql
security invoker
set search_path to ''
as $$
    select g."gid", g."guild_name", g."level", g."leader_name", g."total_time", g."win_num"
    from "player"."guild_war_ranks" g
    order by g."win_num" desc, g."total_time" asc, g."gid" asc
    limit greatest(1, least(coalesce(p_limit, 50), 200));
$$;

create or replace function "player"."record_guild_war_result"(
    p_gid bigint,
    p_guild_name text,
    p_level integer,
    p_leader_name text,
    p_duration_sec bigint,
    p_won boolean
)
returns void
language sql
security invoker
set search_path to ''
as $$
    insert into "player"."guild_war_ranks" (
        "gid", "guild_name", "level", "leader_name", "total_time", "win_num", "updated_at"
    )
    values (
        p_gid,
        coalesce(p_guild_name, ''),
        greatest(1, coalesce(p_level, 1)),
        coalesce(p_leader_name, ''),
        greatest(0, coalesce(p_duration_sec, 0)),
        case when coalesce(p_won, false) then 1 else 0 end,
        now()
    )
    on conflict ("gid") do update set
        "guild_name" = excluded."guild_name",
        "level" = excluded."level",
        "leader_name" = excluded."leader_name",
        "total_time" = "player"."guild_war_ranks"."total_time" + excluded."total_time",
        "win_num" = "player"."guild_war_ranks"."win_num" + excluded."win_num",
        "updated_at" = now();
$$;

insert into "public"."server_settings" ("key", "value", "description")
values ('server_open_date', '"2026-01-01"'::jsonb, 'Server launch date (ICT YYYY-MM-DD) for NewServerAct 7-day window')
on conflict ("key") do nothing;

insert into "public"."game_tuning" ("key", "value", "category", "description")
values ('worldboss_strict_window', 'false'::jsonb, 'events', 'Restrict WorldBoss entry to the strict 19:00-19:30 ICT schedule window when true')
on conflict ("key") do nothing;

update "data"."data_tbl_activity"
set "type" = 0, "flag" = 1
where "id" in (16, 22, 25, 32, 34, 38, 41, 44, 55, 79);

update "data"."data_tbl_activity"
set "type" = 3, "flag" = 1
where "id" = 17;

update "data"."data_tbl_achievement" set "reward_type" = 4, "reward_id" = 514, "reward_qty" = 1 where "id" = 2044 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 4, "reward_id" = 336, "reward_qty" = 1 where "id" = 6203 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 4, "reward_id" = 337, "reward_qty" = 1 where "id" = 6204 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 4, "reward_id" = 338, "reward_qty" = 1 where "id" = 6205 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 4, "reward_id" = 339, "reward_qty" = 1 where "id" = 6206 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 4, "reward_id" = 340, "reward_qty" = 1 where "id" = 6207 and "reward_type" is null;

update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 3984, "reward_qty" = 2 where "id" in (1008, 4004, 6103, 6172) and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 3984, "reward_qty" = 3 where "id" in (6170, 6191) and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 3984, "reward_qty" = 1 where "id" in (6187, 6190) and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 4029, "reward_qty" = 5 where "id" = 6192 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 4134, "reward_qty" = 1 where "id" in (6208, 6210) and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 4134, "reward_qty" = 2 where "id" = 6212 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 4155, "reward_qty" = 3 where "id" = 6209 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 4155, "reward_qty" = 1 where "id" = 6211 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 4846, "reward_qty" = 1 where "id" = 6245 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 6787, "reward_qty" = 1 where "id" = 6428 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 1335, "reward_qty" = 1 where "id" = 6432 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 1333, "reward_qty" = 1 where "id" = 6433 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 1332, "reward_qty" = 1 where "id" = 6434 and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 408, "reward_qty" = 1 where "id" in (6435, 6436, 6437) and "reward_type" is null;
update "data"."data_tbl_achievement" set "reward_type" = 3, "reward_id" = 6216, "reward_qty" = 1 where "id" = 2012 and "reward_type" is null;

update "data"."data_tbl_achievement"
set "reward_type" = 5, "reward_id" = 0, "reward_qty" = 50000
where "id" in (6066, 6248, 1015, 1032, 1035, 2015, 2019, 2032, 6026, 6096, 6102, 6150, 6153)
  and "reward_type" is null;
