from pathlib import Path
from typing import Any, Dict, List, Optional
from app.core.logger import get_logger

logger = get_logger(__name__)


DEFAULT_PROJECT = {
    "id": "manufacturing-main",
    "name": "智能制造主系统",
    "root_path": "../",
    "type": "docker-compose",
    "description": "智能制造MES系统",
    "services": [
        {"name": "mysql", "type": "database", "port": 3306, "description": "MySQL数据库"},
        {"name": "redis", "type": "cache", "port": 6379, "description": "Redis缓存"},
        {"name": "minio", "type": "storage", "port": 9000, "description": "MinIO对象存储"},
        {"name": "python-ocr", "type": "service", "port": 8083, "description": "Python OCR服务"},
        {"name": "backend-go", "type": "application", "port": 8088, "description": "Go后端服务"},
        {"name": "frontend-vue", "type": "frontend", "port": 5173, "description": "Vue3前端"}
    ],
    "env": {},
    "created_at": "2024-01-01T00:00:00",
    "updated_at": "2024-01-01T00:00:00"
}


class ProjectService:
    def __init__(self, data_dir: str):
        self.data_dir = Path(data_dir)
        self.projects_file = self.data_dir / "projects.json"
        self._projects: Dict[str, Dict[str, Any]] = {}
        self._ensure_dirs()
        self._load_projects()
        if not self._projects:
            self._projects[DEFAULT_PROJECT["id"]] = DEFAULT_PROJECT.copy()
            self._save_projects()

    def _ensure_dirs(self) -> None:
        self.data_dir.mkdir(parents=True, exist_ok=True)

    def _load_projects(self) -> None:
        try:
            if self.projects_file.exists():
                import json
                with open(self.projects_file, "r", encoding="utf-8") as f:
                    self._projects = json.load(f)
        except Exception as e:
            logger.error(f"加载项目配置失败: {e}")
            self._projects = {}

    def _save_projects(self) -> None:
        try:
            import json
            with open(self.projects_file, "w", encoding="utf-8") as f:
                json.dump(self._projects, f, ensure_ascii=False, indent=2)
        except Exception as e:
            logger.error(f"保存项目配置失败: {e}")

    def list_projects(self) -> List[Dict[str, Any]]:
        return list(self._projects.values())

    def get_project(self, project_id: str) -> Optional[Dict[str, Any]]:
        return self._projects.get(project_id)

    def create_project(self, project_data: Dict[str, Any]) -> Dict[str, Any]:
        from datetime import datetime
        project_id = project_data.get("id", f"project-{len(self._projects) + 1}")
        if project_id in self._projects:
            raise ValueError(f"项目ID已存在: {project_id}")
        
        project = {
            "id": project_id,
            "name": project_data.get("name", "未命名项目"),
            "root_path": project_data.get("root_path", "../"),
            "type": project_data.get("type", "docker-compose"),
            "description": project_data.get("description", ""),
            "services": project_data.get("services", []),
            "env": project_data.get("env", {}),
            "created_at": datetime.now().isoformat(),
            "updated_at": datetime.now().isoformat()
        }
        self._projects[project_id] = project
        self._save_projects()
        return project

    def update_project(self, project_id: str, project_data: Dict[str, Any]) -> Optional[Dict[str, Any]]:
        if project_id not in self._projects:
            return None
        
        from datetime import datetime
        project = self._projects[project_id]
        for key in ["name", "root_path", "type", "description", "services", "env"]:
            if key in project_data:
                project[key] = project_data[key]
        project["updated_at"] = datetime.now().isoformat()
        
        self._projects[project_id] = project
        self._save_projects()
        return project

    def delete_project(self, project_id: str) -> bool:
        if project_id in self._projects:
            del self._projects[project_id]
            self._save_projects()
            return True
        return False

    def add_service(self, project_id: str, service_data: Dict[str, Any]) -> Optional[Dict[str, Any]]:
        project = self.get_project(project_id)
        if not project:
            return None
        
        service = {
            "name": service_data.get("name"),
            "type": service_data.get("type", "service"),
            "port": service_data.get("port"),
            "description": service_data.get("description", "")
        }
        project["services"].append(service)
        self._save_projects()
        return service

    def list_services(self, project_id: str) -> List[Dict[str, Any]]:
        project = self.get_project(project_id)
        return project.get("services", []) if project else []
