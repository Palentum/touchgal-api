package syncsvc

const sourceGamesColumnsSQL = `
SELECT id, unique_id, name, coalesce(introduction, ''), coalesce(banner, ''), coalesce(released, 'unknown'),
       coalesce(content_limit, ''), coalesce(type, '{}'), coalesce(language, '{}'), coalesce(platform, '{}'),
       created, updated, resource_update_time
FROM game`

const fullSourceGamesPageSQL = sourceGamesColumnsSQL + `
WHERE id > $1
ORDER BY id
LIMIT $2`

const incrementalSourceGamesPageSQL = `
WITH changed AS (
  (SELECT id FROM game WHERE updated >= $1 AND id > $2 ORDER BY id LIMIT $3)
  UNION
  (SELECT id FROM game WHERE resource_update_time >= $1 AND id > $2 ORDER BY id LIMIT $3)
)
SELECT g.id, g.unique_id, g.name, coalesce(g.introduction, ''), coalesce(g.banner, ''), coalesce(g.released, 'unknown'),
       coalesce(g.content_limit, ''), coalesce(g.type, '{}'), coalesce(g.language, '{}'), coalesce(g.platform, '{}'),
       g.created, g.updated, g.resource_update_time
FROM game g
JOIN changed c ON c.id = g.id
ORDER BY g.id
LIMIT $3`

const sourceAliasesByGameIDsSQL = `
SELECT game_id, name
FROM game_alias
WHERE game_id = ANY($1::int[])
ORDER BY game_id, name`

const sourceTagsByGameIDsSQL = `
SELECT r.game_id, t.name, coalesce(t.alias, '{}'), coalesce(t.source, '')
FROM game_tag_relation r
JOIN game_tag t ON t.id = r.tag_id
WHERE r.game_id = ANY($1::int[])`

const sourceCompaniesByGameIDsSQL = `
SELECT r.game_id, c.name, coalesce(c.alias, '{}'), coalesce(c.official_website, '{}'), coalesce(c.primary_language, '{}'), coalesce(c.parent_brand, '{}')
FROM game_company_relation r
JOIN game_company c ON c.id = r.company_id
WHERE r.game_id = ANY($1::int[])`

const sourceRatingsByGameIDsSQL = `
SELECT game_id, coalesce(avg_overall, 0), coalesce(count, 0), coalesce(rec_strong_no, 0), coalesce(rec_no, 0),
       coalesce(rec_neutral, 0), coalesce(rec_yes, 0), coalesce(rec_strong_yes, 0),
       coalesce(o1, 0), coalesce(o2, 0), coalesce(o3, 0), coalesce(o4, 0), coalesce(o5, 0),
       coalesce(o6, 0), coalesce(o7, 0), coalesce(o8, 0), coalesce(o9, 0), coalesce(o10, 0)
FROM game_rating_stat
WHERE game_id = ANY($1::int[])`

const sourceResourcesByGameIDsSQL = `
SELECT r.game_id,
       r.id,
       coalesce(r.name, ''),
       coalesce(r.note, ''),
       coalesce(r.type, '{}'::text[]),
       coalesce(r.section, ''),
       coalesce(link_sizes.sizes, '{}'::text[]),
       r.created,
       r.updated
FROM game_resource r
LEFT JOIN LATERAL (
  SELECT array_agg(size ORDER BY first_sort_order, first_id) AS sizes
  FROM (
    SELECT btrim(l.size) AS size, min(l.sort_order) AS first_sort_order, min(l.id) AS first_id
    FROM game_resource_link l
    WHERE l.resource_id = r.id AND btrim(l.size) <> ''
    GROUP BY btrim(l.size)
  ) s
) link_sizes ON true
WHERE r.game_id = ANY($1::int[]) AND r.status = 0
ORDER BY r.game_id, r.created DESC, r.id DESC`
