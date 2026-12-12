-- 在 Supabase Dashboard SQL Editor 中按文件名顺序执行。
begin;

lock table public.migrations in exclusive mode;

do $$
begin
  if not exists (select 1 from public.migrations where id = '20261212000100') then
    create table public.game_clusters (
      id uuid primary key default gen_random_uuid(),
      name_zh text not null check (length(btrim(name_zh)) > 0),
      name_en text not null check (length(btrim(name_en)) > 0),
      name_es text not null check (length(btrim(name_es)) > 0),
      domain text not null unique check (length(btrim(domain)) > 0),
      caddy_user text,
      caddy_password text,
      is_default boolean not null default false,
      created_at timestamptz not null default now(),
      updated_at timestamptz not null default now()
    );

    create unique index game_clusters_single_default_idx
      on public.game_clusters (is_default) where is_default;
    create index game_clusters_created_idx on public.game_clusters (created_at, id);
    alter table public.game_clusters enable row level security;
    revoke all on public.game_clusters from public, anon, authenticated;
    grant select, insert, update, delete on public.game_clusters to service_role;

    insert into public.migrations (id, filename)
      values ('20261212000100', '20261212000100_create_game_clusters.sql');
  end if;
end $$;

notify pgrst, 'reload schema';
commit;
