-- 修复 PostgreSQL 自增序列未推进导致的主键冲突
--
-- 背景：
-- 初始化迁移时 admin_users / menu / api 等表使用了显式 ID（如 1、2），
-- PostgreSQL 的自增序列不会因为显式写入 ID 而自动推进，因此后续插入
-- （例如新增管理员、菜单、API）会触发 admin_users_pkey 等主键冲突。
--
-- 使用方式：
--   psql -h <host> -U <user> -d <database> -f scripts/fix_postgres_sequences.sql
--
-- 注意：此脚本仅重置序列，不会删除任何业务数据。

DO $$
DECLARE
    tbl    text;
    seq    text;
    max_id bigint;
BEGIN
    FOREACH tbl IN ARRAY ARRAY[
        'admin_users',
        'menu',
        'roles',
        'api',
        'classes',
        'students',
        'deduction_records',
        'study_attendances',
        'api_keys',
        'weekly_reports',
        'admin_user_classes',
        'messages',
        'starters'
    ] LOOP
        seq := pg_get_serial_sequence(tbl, 'id');
        IF seq IS NOT NULL THEN
            EXECUTE format('SELECT COALESCE(MAX(id), 0) FROM %I', tbl) INTO max_id;
            PERFORM setval(seq::regclass, max_id + 1, false);
            RAISE NOTICE 'reset sequence for % (%) to %', tbl, seq, max_id + 1;
        END IF;
    END LOOP;
END $$;
