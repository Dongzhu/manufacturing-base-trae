ALTER TABLE customs_payment_certificates
    DROP INDEX idx_customs_payment_correlation,
    DROP INDEX idx_customs_payment_project,
    DROP COLUMN correlation_id,
    DROP COLUMN project_id;
