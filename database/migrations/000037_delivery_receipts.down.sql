DELETE FROM entity_links
WHERE source_entity_type = 'project' AND target_entity_type = 'delivery_receipt';

DELETE FROM entity_capabilities
WHERE entity_type = 'delivery_receipt';

DROP TABLE IF EXISTS delivery_receipts;
