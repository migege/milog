-- Back up the database before applying this one-time Beego v2 migration.

-- Legacy MySQL schemas used a zero-date default on author_registered_time.
-- Temporarily remove only the zero-date checks while widening the password
-- column, then restore the caller's exact session mode.
SET @milog_previous_sql_mode := @@SESSION.sql_mode;
SET SESSION sql_mode = TRIM(BOTH ',' FROM REPLACE(
    REPLACE(
        CONCAT(',', @milog_previous_sql_mode, ','),
        ',NO_ZERO_DATE,',
        ','
    ),
    ',NO_ZERO_IN_DATE,',
    ','
));

ALTER TABLE t_authors
    MODIFY COLUMN author_password VARCHAR(128) NOT NULL;

SET SESSION sql_mode = @milog_previous_sql_mode;

-- MiLog has existed with two legacy t_post_views layouts: one used post_id as
-- its primary key, while the production layout already had a composite unique
-- index and no primary key. Add the composite index first so both layouts can
-- be upgraded without losing the human/bot rows for a post.
SET @milog_has_post_view_unique := (
    SELECT COUNT(*)
    FROM (
        SELECT index_name
        FROM information_schema.statistics
        WHERE table_schema = DATABASE()
          AND table_name = 't_post_views'
          AND non_unique = 0
        GROUP BY index_name
        HAVING GROUP_CONCAT(column_name ORDER BY seq_in_index) = 'post_id,viewed_by'
    ) AS milog_matching_indexes
);
SET @milog_add_post_view_unique_sql := IF(
    @milog_has_post_view_unique > 0,
    'SELECT 1',
    'ALTER TABLE t_post_views ADD UNIQUE KEY uq_post_views_post_viewer (post_id, viewed_by)'
);
PREPARE milog_add_post_view_unique FROM @milog_add_post_view_unique_sql;
EXECUTE milog_add_post_view_unique;
DEALLOCATE PREPARE milog_add_post_view_unique;

SET @milog_has_post_view_id := (
    SELECT COUNT(*)
    FROM information_schema.columns
    WHERE table_schema = DATABASE()
      AND table_name = 't_post_views'
      AND column_name = 'post_view_id'
);
SET @milog_has_post_view_primary := (
    SELECT COUNT(*)
    FROM information_schema.table_constraints
    WHERE table_schema = DATABASE()
      AND table_name = 't_post_views'
      AND constraint_type = 'PRIMARY KEY'
);
SET @milog_add_post_view_id_sql := IF(
    @milog_has_post_view_id > 0,
    'SELECT 1',
    IF(
        @milog_has_post_view_primary > 0,
        'ALTER TABLE t_post_views DROP PRIMARY KEY, ADD COLUMN post_view_id INT NOT NULL AUTO_INCREMENT FIRST, ADD PRIMARY KEY (post_view_id)',
        'ALTER TABLE t_post_views ADD COLUMN post_view_id INT NOT NULL AUTO_INCREMENT FIRST, ADD PRIMARY KEY (post_view_id)'
    )
);
PREPARE milog_add_post_view_id FROM @milog_add_post_view_id_sql;
EXECUTE milog_add_post_view_id;
DEALLOCATE PREPARE milog_add_post_view_id;

-- Legacy MiLog password digests cannot be converted back to passwords. Generate
-- a bcrypt hash with `milog hash-password`, then update every account explicitly:
-- UPDATE t_authors SET author_password = '<bcrypt-hash>' WHERE author_name = '<name>';
