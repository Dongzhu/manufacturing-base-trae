CREATE TABLE IF NOT EXISTS approval_records (
    id CHAR(36) PRIMARY KEY,
    entity_type VARCHAR(50) NOT NULL,
    entity_id CHAR(36) NOT NULL,
    action VARCHAR(50) NOT NULL,
    from_status VARCHAR(50) NOT NULL,
    to_status VARCHAR(50) NOT NULL,
    actor_id CHAR(36) NOT NULL,
    comment TEXT NULL,
    created_at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
    INDEX idx_approval_entity (entity_type, entity_id),
    INDEX idx_approval_actor (actor_id)
);
