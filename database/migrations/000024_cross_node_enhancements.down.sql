DROP TABLE IF EXISTS transfer_orders;

ALTER TABLE inventory_transactions
  DROP INDEX idx_inv_tx_batch,
  DROP INDEX idx_inv_tx_project,
  DROP COLUMN batch_id,
  DROP COLUMN project_id;

ALTER TABLE purchase_orders
  DROP INDEX idx_po_parent,
  DROP COLUMN parent_order_id;
