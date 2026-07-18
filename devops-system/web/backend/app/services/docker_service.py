import os
import subprocess
from typing import Any, Dict, List, Optional
from app.core.logger import get_logger

logger = get_logger(__name__)


class DockerService:
    def __init__(self, project_root: str):
        self.project_root = project_root
        self.compose_file = os.path.join(project_root, "deploy", "docker-compose.dev.yml")
        self._docker_available = None

    def is_available(self) -> bool:
        if self._docker_available is not None:
            return self._docker_available
        try:
            result = subprocess.run(
                ["docker", "--version"],
                capture_output=True, text=True, timeout=5
            )
            self._docker_available = result.returncode == 0
        except Exception:
            self._docker_available = False
        return self._docker_available

    def _run_compose(self, *args: str) -> Dict[str, Any]:
        if not self.is_available():
            return {"success": False, "error": "Docker不可用"}
        
        cmd = ["docker", "compose", "-f", self.compose_file] + list(args)
        try:
            result = subprocess.run(cmd, capture_output=True, text=True, cwd=self.project_root, timeout=60)
            return {
                "success": result.returncode == 0,
                "stdout": result.stdout,
                "stderr": result.stderr,
                "returncode": result.returncode
            }
        except subprocess.TimeoutExpired:
            return {"success": False, "error": "命令超时"}
        except Exception as e:
            return {"success": False, "error": str(e)}

    def list_containers(self) -> List[Dict[str, Any]]:
        if not self.is_available():
            return []
        
        result = self._run_compose("ps", "--format", "json")
        if not result["success"]:
            result = self._run_compose("ps")
            if not result["success"]:
                return []
            return self._parse_ps_output(result["stdout"])
        
        containers = []
        for line in result["stdout"].strip().split("\n"):
            if line.strip():
                try:
                    import json
                    containers.append(json.loads(line))
                except Exception:
                    pass
        return containers if containers else self._parse_ps_output(self._run_compose("ps")["stdout"])

    def _parse_ps_output(self, output: str) -> List[Dict[str, Any]]:
        containers = []
        lines = output.strip().split("\n")
        if len(lines) < 2:
            return containers
        
        for line in lines[1:]:
            if not line.strip():
                continue
            parts = line.split()
            if len(parts) >= 4:
                containers.append({
                    "name": parts[0],
                    "status": parts[1] if len(parts) > 1 else "unknown",
                    "ports": " ".join(parts[3:]) if len(parts) > 3 else ""
                })
        return containers

    def start_service(self, service: str) -> Dict[str, Any]:
        return self._run_compose("up", "-d", service)

    def stop_service(self, service: str) -> Dict[str, Any]:
        return self._run_compose("stop", service)

    def restart_service(self, service: str) -> Dict[str, Any]:
        return self._run_compose("restart", service)

    def start_all(self) -> Dict[str, Any]:
        return self._run_compose("up", "-d")

    def stop_all(self) -> Dict[str, Any]:
        return self._run_compose("down")

    def get_logs(self, service: Optional[str] = None, tail: int = 100) -> str:
        args = ["logs", "--tail", str(tail)]
        if service:
            args.append(service)
        result = self._run_compose(*args)
        return result.get("stdout", result.get("error", ""))

    def get_stats(self) -> Dict[str, Any]:
        if not self.is_available():
            return {}
        try:
            result = subprocess.run(
                ["docker", "stats", "--no-stream", "--format", "{{.Name}}|{{.CPUPerc}}|{{.MemUsage}}|{{.NetIO}}"],
                capture_output=True, text=True, timeout=10
            )
            stats = {}
            for line in result.stdout.strip().split("\n"):
                if line.strip() and "|" in line:
                    parts = line.split("|")
                    stats[parts[0]] = {
                        "cpu": parts[1] if len(parts) > 1 else "",
                        "memory": parts[2] if len(parts) > 2 else "",
                        "network": parts[3] if len(parts) > 3 else ""
                    }
            return stats
        except Exception as e:
            logger.error(f"获取Docker统计失败: {e}")
            return {}
