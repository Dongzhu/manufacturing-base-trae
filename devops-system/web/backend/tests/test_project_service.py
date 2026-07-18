import pytest
import json

from app.services.project_service import ProjectService, DEFAULT_PROJECT


class TestProjectServiceInitialization:
    def test_service_initializes_with_default_project(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        projects = service.list_projects()
        assert len(projects) == 1
        assert projects[0]["id"] == "manufacturing-main"
        assert projects[0]["name"] == "智能制造主系统"

    def test_service_loads_from_file(self, temp_data_dir):
        projects_file = temp_data_dir / "projects.json"
        test_project = {
            "test-project-1": {
                "id": "test-project-1",
                "name": "Test Project",
                "root_path": "../",
                "type": "docker-compose",
                "description": "Test",
                "services": [],
                "env": {},
                "created_at": "2024-01-01T00:00:00",
                "updated_at": "2024-01-01T00:00:00"
            }
        }
        with open(projects_file, "w", encoding="utf-8") as f:
            json.dump(test_project, f)

        service = ProjectService(str(temp_data_dir))
        projects = service.list_projects()
        assert len(projects) == 1
        assert projects[0]["id"] == "test-project-1"


class TestProjectServiceCRUD:
    def test_list_projects_returns_all(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        projects = service.list_projects()
        assert isinstance(projects, list)
        assert len(projects) >= 1

    def test_get_project_existing(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        project = service.get_project("manufacturing-main")
        assert project is not None
        assert project["id"] == "manufacturing-main"

    def test_get_project_nonexistent(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        project = service.get_project("nonexistent")
        assert project is None

    def test_create_project_success(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        project_data = {
            "id": "new-project",
            "name": "New Project",
            "description": "A new test project"
        }
        project = service.create_project(project_data)
        assert project is not None
        assert project["id"] == "new-project"
        assert project["name"] == "New Project"
        assert "created_at" in project
        assert "updated_at" in project

    def test_create_project_duplicate_id(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        project_data = {
            "id": "manufacturing-main",
            "name": "Duplicate"
        }
        with pytest.raises(ValueError, match="项目ID已存在"):
            service.create_project(project_data)

    def test_update_project_success(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        updates = {
            "name": "Updated Name",
            "description": "Updated description"
        }
        project = service.update_project("manufacturing-main", updates)
        assert project is not None
        assert project["name"] == "Updated Name"
        assert project["description"] == "Updated description"

    def test_update_project_nonexistent(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        project = service.update_project("nonexistent", {"name": "Test"})
        assert project is None

    def test_delete_project_success(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        project_data = {"id": "delete-me", "name": "To Delete"}
        service.create_project(project_data)

        result = service.delete_project("delete-me")
        assert result is True
        assert service.get_project("delete-me") is None

    def test_delete_project_nonexistent(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        result = service.delete_project("nonexistent")
        assert result is False


class TestProjectServiceServices:
    def test_add_service(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        service_data = {
            "name": "test-service",
            "type": "service",
            "port": 8080,
            "description": "Test Service"
        }
        added_service = service.add_service("manufacturing-main", service_data)
        assert added_service is not None
        assert added_service["name"] == "test-service"
        assert added_service["port"] == 8080

    def test_add_service_to_nonexistent_project(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        service_data = {"name": "test"}
        result = service.add_service("nonexistent", service_data)
        assert result is None

    def test_list_services(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        services = service.list_services("manufacturing-main")
        assert isinstance(services, list)
        assert len(services) > 0

    def test_list_services_nonexistent_project(self, temp_data_dir):
        service = ProjectService(str(temp_data_dir))
        services = service.list_services("nonexistent")
        assert services == []