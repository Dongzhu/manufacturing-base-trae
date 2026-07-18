import os
import json
import csv
import io
from datetime import datetime, timedelta
from pathlib import Path
from typing import List, Dict, Optional, Any
from collections import deque
import threading


class LogsService:
    def __init__(self, settings):
        self.settings = settings
        self._lock = threading.Lock()
        self._memory_logs: deque = deque(maxlen=10000)
        self._log_dir = Path(settings.project_root) / "logs"
        self._log_dir.mkdir(parents=True, exist_ok=True)
        self._current_log_file = self._log_dir / f"devops-{datetime.now().strftime('%Y-%m-%d')}.log"

    def add_log(self, level: str, message: str, service: str = "system", extra: Dict = None) -> None:
        entry = {
            "timestamp": datetime.now().isoformat(),
            "level": level.upper(),
            "service": service,
            "message": message,
            "extra": extra or {}
        }
        
        with self._lock:
            self._memory_logs.append(entry)
            self._write_to_file(entry)

    def _write_to_file(self, entry: Dict) -> None:
        try:
            today_file = self._log_dir / f"devops-{datetime.now().strftime('%Y-%m-%d')}.log"
            
            with open(today_file, "a", encoding="utf-8") as f:
                f.write(json.dumps(entry, ensure_ascii=False) + "\n")
        except Exception:
            pass

    def get_logs(
        self,
        level: Optional[str] = None,
        service: Optional[str] = None,
        keyword: Optional[str] = None,
        limit: int = 100,
        since_minutes: Optional[int] = None
    ) -> List[Dict]:
        with self._lock:
            logs = list(self._memory_logs)
        
        if since_minutes:
            cutoff = datetime.now() - timedelta(minutes=since_minutes)
            logs = [
                l for l in logs
                if datetime.fromisoformat(l["timestamp"]) >= cutoff
            ]
        
        if level:
            logs = [l for l in logs if l["level"] == level.upper()]
        
        if service:
            logs = [l for l in logs if l["service"] == service]
        
        if keyword:
            kw = keyword.lower()
            logs = [
                l for l in logs
                if kw in l["message"].lower() or kw in str(l.get("extra", {})).lower()
            ]
        
        return sorted(logs, key=lambda x: x["timestamp"], reverse=True)[:limit]

    def get_stats(self) -> Dict[str, Any]:
        with self._lock:
            logs = list(self._memory_logs)
        
        levels = {}
        services = {}
        for log in logs:
            levels[log["level"]] = levels.get(log["level"], 0) + 1
            services[log["service"]] = services.get(log["service"], 0) + 1
        
        return {
            "total": len(logs),
            "by_level": levels,
            "by_service": services,
            "log_dir": str(self._log_dir),
            "memory_capacity": self._memory_logs.maxlen
        }

    def get_log_files(self) -> List[Dict]:
        files = []
        try:
            for f in sorted(self._log_dir.glob("*.log"), reverse=True):
                stat = f.stat()
                files.append({
                    "name": f.name,
                    "path": str(f),
                    "size": stat.st_size,
                    "modified": datetime.fromtimestamp(stat.st_mtime).isoformat()
                })
        except Exception:
            pass
        return files

    def export_logs(self, fmt: str = "text", level: Optional[str] = None) -> str:
        logs = self.get_logs(level=level, limit=10000)
        
        if fmt == "json":
            return json.dumps(logs, ensure_ascii=False, indent=2)
        
        elif fmt == "csv":
            output = io.StringIO()
            writer = csv.writer(output)
            writer.writerow(["Timestamp", "Level", "Service", "Message"])
            for log in logs:
                writer.writerow([
                    log["timestamp"],
                    log["level"],
                    log["service"],
                    log["message"]
                ])
            return output.getvalue()
        
        else:
            lines = []
            for log in logs:
                lines.append(
                    f"[{log['timestamp']}] [{log['level']}] [{log['service']}] {log['message']}"
                )
            return "\n".join(lines)

    def cleanup_old_logs(self, days: int = 30) -> Dict[str, Any]:
        cutoff = datetime.now() - timedelta(days=days)
        removed = 0
        removed_size = 0
        
        try:
            for f in self._log_dir.glob("*.log"):
                try:
                    mtime = datetime.fromtimestamp(f.stat().st_mtime)
                    if mtime < cutoff:
                        size = f.stat().st_size
                        f.unlink()
                        removed += 1
                        removed_size += size
                except Exception:
                    pass
        except Exception:
            pass
        
        return {
            "removed_files": removed,
            "removed_entries": removed * 1000,
            "removed_size_bytes": removed_size
        }
