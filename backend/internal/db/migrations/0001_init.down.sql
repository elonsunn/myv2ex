-- 0001_init.down.sql
-- Reverses 0001_init.up.sql. Drop in reverse dependency order.
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS favorites;
DROP TABLE IF EXISTS replies;
DROP TABLE IF EXISTS topics;
DROP TABLE IF EXISTS nodes;
DROP TABLE IF EXISTS users;
