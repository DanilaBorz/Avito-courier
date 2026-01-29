-- +goose Up
-- Усскорит FindLeastLoadedAvailable -фильтрация по статусу
CREATE INDEX IF NOT EXISTS idx_couriers_status ON couriers(status);

-- Ускорит подзапрос COUNT(*) в FindLeastLoadedAvailable
CREATE INDEX IF NOT EXISTS idx_delivery_courier_deadline ON delivery(courier_id, deadline);

-- Ускорит ReleaseOverdueCouriers - поиск просроченных доставок
CREATE INDEX IF NOT EXISTS idx_delivery_deadline ON delivery(deadline);

-- +goose Down
DROP INDEX IF EXISTS idx_couriers_status;
DROP INDEX IF EXISTS idx_delivery_courier_deadline;
DROP INDEX IF EXISTS idx_delivery_deadline;