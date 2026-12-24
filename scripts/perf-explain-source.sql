\if :{?source_last_id}
\else
\set source_last_id 0
\endif
\if :{?source_limit}
\else
\set source_limit 1000
\endif
\if :{?source_window}
\else
\set source_window '1 day'
\endif

BEGIN READ ONLY;
SET LOCAL statement_timeout = '30s';

\echo 'source-db full sync keyset page query'
EXPLAIN (ANALYZE, BUFFERS, FORMAT TEXT)
SELECT id, unique_id, name, coalesce(introduction, ''), coalesce(banner, ''), coalesce(released, 'unknown'),
       coalesce(content_limit, ''), coalesce(type, '{}'), coalesce(language, '{}'), coalesce(platform, '{}'),
       created, updated, resource_update_time
FROM game
WHERE id > (:'source_last_id')::int
ORDER BY id
LIMIT (:'source_limit')::int;

\echo 'source-db incremental sync changed page query'
EXPLAIN (ANALYZE, BUFFERS, FORMAT TEXT)
WITH changed AS (
  (SELECT id FROM game WHERE updated >= (now() - (:'source_window')::interval) AND id > (:'source_last_id')::int ORDER BY id LIMIT (:'source_limit')::int)
  UNION
  (SELECT id FROM game WHERE resource_update_time >= (now() - (:'source_window')::interval) AND id > (:'source_last_id')::int ORDER BY id LIMIT (:'source_limit')::int)
)
SELECT g.id, g.unique_id, g.name, coalesce(g.introduction, ''), coalesce(g.banner, ''), coalesce(g.released, 'unknown'),
       coalesce(g.content_limit, ''), coalesce(g.type, '{}'), coalesce(g.language, '{}'), coalesce(g.platform, '{}'),
       g.created, g.updated, g.resource_update_time
FROM game g
JOIN changed c ON c.id = g.id
ORDER BY g.id
LIMIT (:'source_limit')::int;

ROLLBACK;
