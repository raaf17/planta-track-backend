ALTER TABLE aktivitas_kebun DROP CONSTRAINT IF EXISTS fk_aktivitas_work_order;
DROP TABLE IF EXISTS work_orders;
DROP TYPE IF EXISTS work_order_priority;
DROP TYPE IF EXISTS work_order_status;