-- Seed: the 20 articles that were hardcoded in web/app/composables/useArticles.ts.
--
-- Authors are FKs now, so the mock's author_username strings had to land on
-- real tbl_users rows. Where the mock name exists as an account it keeps it
-- (leng, phea_ot_cute); the rest were invented names with no account behind
-- them, so they are dealt round-robin across real users. The displayed author
-- therefore differs from the mock for those articles — the mock was never
-- referring to anybody real.
--
-- Idempotent: re-running replaces the seeded rows rather than duplicating
-- them, keyed on the title.
--
-- The like and comment counts in the mock were decoration. Rather than fake
-- rows in tbl_article_likes, articles start with none, and view_count keeps
-- the mock's figure so the list has something to sort by.

BEGIN;

-- pool of real accounts to attribute to, in a fixed order so a re-run lands
-- the same way
WITH pool AS (
    SELECT id, username, ROW_NUMBER() OVER (ORDER BY id) - 1 AS n,
           COUNT(*) OVER () AS total
    FROM tbl_users
    WHERE deleted_at IS NULL
),
seed (idx, title, thumb, wanted_author, view_count, days_ago, content) AS (
    VALUES
    (0, 'Getting Started with Flutter State Management', 1, 'vik',
     842, 19,
     E'State management is one of the first big decisions you''ll make in a Flutter project...\n\nWe''ll walk through setState, Provider, and Riverpod, and when each one actually makes sense for your app''s size.'),
    (1, 'Why We Chose Go + Fiber for Kaifinn', 2, 'leng',
     2140, 21,
     E'When picking a backend stack for Kaifinn, performance and developer speed both mattered...\n\nHere''s a look at our layered architecture and why it''s scaled well so far.'),
    (2, 'Designing a Minimal Social Feed', 3, 'phea_ot_cute',
     531, 24,
     E'Minimal doesn''t mean empty — it means every element earns its place...\n\nHere''s how we approached spacing, typography, and motion for Kaifinn''s feed.'),
    (3, 'Postgres Indexes That Actually Earn Their Keep', 4, NULL,
     3070, 25,
     E'An unused index is pure write overhead...\n\nWe walk through pg_stat_user_indexes, find the dead weight, and cover when a partial index beats a composite one.'),
    (4, 'Nuxt 4 Composables: Patterns Worth Copying', 5, NULL,
     1685, 27,
     E'Composables are where Nuxt apps either stay tidy or quietly rot...\n\nNaming, return shapes, and knowing when state belongs in a store instead.'),
    (5, 'JWT Auth Without the Footguns', 6, 'leng',
     4920, 28,
     E'Most JWT bugs come down to three things: expiry, storage, and revocation...\n\nHere''s the setup we landed on, and the shortcuts we regretted.'),
    (6, 'Tailwind at Scale: Taming Utility Soup', 7, 'phea_ot_cute',
     1230, 29,
     E'Long class strings aren''t the problem — inconsistency is...\n\nExtracting component classes, and when @apply is the wrong answer.'),
    (7, 'Understanding Go Contexts', 8, NULL,
     3640, 30,
     E'context.Context shows up in nearly every Go signature, and it''s often misused...\n\nCancellation, deadlines, and why you shouldn''t stash values in there.'),
    (8, 'Image Uploads: Validate Before You Store', 9, 'vik',
     1975, 31,
     E'Trusting a file extension is how you end up serving something unpleasant...\n\nSniffing content types, capping sizes, and generating safe filenames.'),
    (9, 'A Practical Guide to Redis Caching', 10, NULL,
     3310, 32,
     E'Caching is easy until invalidation shows up...\n\nTTL strategy, cache stampedes, and what genuinely belongs in Redis.'),
    (10, 'Writing SQL Your Teammates Can Read', 1, NULL,
     1460, 33,
     E'Clever SQL is a maintenance bill you pay later...\n\nCTEs over nested subqueries, consistent aliasing, and commenting the tricky joins.'),
    (11, 'Dark Mode Without Regret', 2, NULL,
     2580, 34,
     E'Inverting colours is not dark mode...\n\nToken-based theming, contrast targets, and handling images that assume a light page.'),
    (12, 'Structuring a Go Project by Feature', 3, 'leng',
     4180, 35,
     E'Folders named after layers age badly...\n\nWhy we group by feature — auth, posts, courses — and keep handler, service and repo together.'),
    (13, 'Pagination That Survives Real Data', 4, NULL,
     1720, 36,
     E'OFFSET works fine until page 400...\n\nKeyset pagination, stable sort keys, and what to return when rows shift mid-scroll.'),
    (14, 'Micro-interactions Worth the Effort', 5, NULL,
     990, 37,
     E'A good transition tells you what just happened...\n\nWhich animations pull their weight, and which ones only slow people down.'),
    (15, 'Error Responses Your Frontend Can Use', 6, 'vik',
     3890, 38,
     E'"Something went wrong" helps nobody...\n\nStable message IDs, consistent envelopes, and separating user-facing text from debug detail.'),
    (16, 'Soft Deletes: Worth It or Not?', 7, 'dymond.C',
     2260, 39,
     E'deleted_at looks harmless until every query needs to remember it...\n\nWhere soft deletes pay off, and where they just hide bugs.'),
    (17, 'Debugging Slow Endpoints Methodically', 8, 'lyheng',
     2870, 40,
     E'Guessing is the slowest debugging strategy...\n\nTiming middleware, query logs, and narrowing down before you optimise anything.'),
    (18, 'Git Habits That Prevent Lost Work', 9, NULL,
     5640, 41,
     E'Branches are just labels, and labels can move...\n\nWhy reflog is your safety net, and small habits that keep commits reachable.'),
    (19, 'Shipping a Feature End to End', 10, 'phea_ot_cute',
     2015, 42,
     E'The gap between "works locally" and "shipped" is where most time goes...\n\nA walkthrough from schema to endpoint to page, using our profile feed as the example.')
),
resolved AS (
    SELECT
        s.title,
        s.content,
        '/articles/article' || s.thumb || '.png' AS thumbnail_url,
        s.view_count,
        s.days_ago,
        -- the named account when it exists, otherwise deal from the pool
        COALESCE(
            (SELECT p.id FROM pool p WHERE p.username = s.wanted_author),
            (SELECT p.id FROM pool p WHERE p.n = s.idx % p.total)
        ) AS author_id
    FROM seed s
),
-- a re-run should update in place, so the ids the clients may already hold
-- stay pointing at the same article
updated AS (
    UPDATE tbl_articles a
    SET content = r.content,
        thumbnail_url = r.thumbnail_url,
        author_id = r.author_id,
        view_count = r.view_count,
        updated_at = NOW()
    FROM resolved r
    WHERE a.title = r.title
    RETURNING a.title
)
INSERT INTO tbl_articles (title, content, thumbnail_url, author_id, view_count, created_by, created_at)
SELECT r.title, r.content, r.thumbnail_url, r.author_id, r.view_count, r.author_id,
       NOW() - (r.days_ago || ' days')::interval
FROM resolved r
WHERE r.title NOT IN (SELECT title FROM updated);

COMMIT;
