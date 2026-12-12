import assert from 'node:assert/strict';
import { readFile, mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { createServer } from 'node:net';
import { Client } from 'pg';
import EmbeddedPostgres from 'embedded-postgres';
import { test } from 'vitest';

test('集群配置迁移、唯一约束和 RLS', async () => {
  const socket = createServer();
  await new Promise((resolve) => socket.listen(0, '127.0.0.1', resolve));
  const port = socket.address().port;
  await new Promise((resolve) => socket.close(resolve));
  const directory = await mkdtemp(join(tmpdir(), 'balgass-clusters-pg-'));
  const embedded = new EmbeddedPostgres({
    databaseDir: join(directory, 'data'), user: 'postgres', password: 'test-password',
    port, persistent: false, onLog: () => {}, onError: () => {},
  });
  let db;
  const clients = [];
  try {
    await embedded.initialise();
    await embedded.start();
    db = new Client({ connectionString: `postgresql://postgres:test-password@127.0.0.1:${port}/postgres` });
    await db.connect();
    await db.query(`do $$ begin
      if not exists(select 1 from pg_roles where rolname='anon') then create role anon; end if;
      if not exists(select 1 from pg_roles where rolname='authenticated') then create role authenticated; end if;
      if not exists(select 1 from pg_roles where rolname='service_role') then create role service_role bypassrls; end if;
    end $$;
    create schema auth;
    create table auth.users(id uuid primary key);
    create function auth.uid() returns uuid language sql stable as $$ select nullif(current_setting('request.jwt.claim.sub',true),'')::uuid $$;
    grant usage on schema auth to authenticated, anon;
    grant execute on function auth.uid() to authenticated, anon;`);
    for (const file of [
      '20260928000100_create_profiles.sql',
      '20261212000100_create_game_clusters.sql',
    ]) await db.query(await readFile(new URL(`../supabase/migrations/${file}`, import.meta.url), 'utf8'));
    const migration = await readFile(new URL('../supabase/migrations/20261212000100_create_game_clusters.sql', import.meta.url), 'utf8');
    await db.query(migration);
    assert.equal((await db.query("select count(*)::integer as n from public.migrations where id='20261212000100'")).rows[0].n, 1);

    await db.query(
      "insert into public.game_clusters(name_zh,name_en,name_es,domain,caddy_user,caddy_password,is_default) values('国际服','Global','Global','game.r2f2.com','nextjs','secret',true)",
    );
    await db.query(
      "insert into public.game_clusters(name_zh,name_en,name_es,domain,is_default) values('测试服','Test','Pruebas','localhost',false)",
    );
    await db.query(
      "insert into public.game_clusters(name_zh,name_en,name_es,domain,is_default) values('美服','US','EE. UU.','us.r2f2.com',false)",
    );

    await assert.rejects(
      db.query("insert into public.game_clusters(name_zh,name_en,name_es,domain,is_default) values('重复','Dup','Dup','game.r2f2.com',false)"),
      /unique constraint/,
    );
    await assert.rejects(
      db.query("insert into public.game_clusters(name_zh,name_en,name_es,domain,is_default) values('第二个默认','Second','Segundo','eu.r2f2.com',true)"),
      /unique constraint/,
    );
    await assert.rejects(
      db.query("insert into public.game_clusters(name_zh,name_en,name_es,domain) values('   ','Blank','Blanco','jp.r2f2.com')"),
      /check constraint/,
    );

    async function asRole(role) {
      const client = new Client({ connectionString: `postgresql://postgres:test-password@127.0.0.1:${port}/postgres` });
      await client.connect();
      clients.push(client);
      await client.query(`set role ${role}`);
      return client;
    }
    const anon = await asRole('anon');
    const authenticated = await asRole('authenticated');
    const service = await asRole('service_role');

    for (const client of [anon, authenticated]) {
      await assert.rejects(client.query('select * from public.game_clusters'), /permission denied/);
      await assert.rejects(
        client.query("insert into public.game_clusters(name_zh,name_en,name_es,domain) values('越权','Hack','Hack','hack.example')"),
        /permission denied/,
      );
      await assert.rejects(client.query("update public.game_clusters set domain='hack.example'"), /permission denied/);
      await assert.rejects(client.query('delete from public.game_clusters'), /permission denied/);
    }
    assert.equal((await service.query('select * from public.game_clusters')).rows.length, 3);
    console.log('game_clusters database checks passed.');
  } finally {
    await Promise.all(clients.map((client) => client.end()));
    if (db) await db.end();
    await embedded.stop();
    await rm(directory, { recursive: true, force: true });
  }
}, 60000);
