DROP TABLE IF EXISTS project_relations;

ALTER TABLE projects
  DROP FOREIGN KEY fk_project_parent,
  DROP INDEX idx_projects_parent,
  DROP COLUMN parent_project_id;
