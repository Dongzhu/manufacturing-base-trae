import os
import re
import shutil
import subprocess
import threading
from datetime import datetime
from pathlib import Path
from typing import Any, Dict, List, Optional
from app.core.config import settings
from app.core.logger import get_logger

logger = get_logger(__name__)

# 安全：Git 分支名白名单，与 app/api/deploy.py 保持一致，防止 git argument injection。
_BRANCH_RE = re.compile(r"^[A-Za-z0-9._/-]{1,100}$")


class DeployService:
    def __init__(self, project_root: str, data_dir: str):
        self.project_root = project_root
        self.data_dir = Path(data_dir)
        self.backup_dir = self.data_dir / "backups"
        self.history_file = self.data_dir / "deploy_history.json"
        self._deploy_lock = threading.Lock()
        self._deploying = False
        self._current_deploy = None
        self._history: List[Dict[str, Any]] = []
        
        self._ensure_dirs()
        self._load_history()

    def _ensure_dirs(self) -> None:
        self.data_dir.mkdir(parents=True, exist_ok=True)
        self.backup_dir.mkdir(parents=True, exist_ok=True)

    def _load_history(self) -> None:
        try:
            if self.history_file.exists():
                import json
                with open(self.history_file, "r", encoding="utf-8") as f:
                    self._history = json.load(f)
        except Exception as e:
            logger.error(f"加载部署历史失败: {e}")
            self._history = []

    def _save_history(self) -> None:
        try:
            import json
            with open(self.history_file, "w", encoding="utf-8") as f:
                json.dump(self._history, f, ensure_ascii=False, indent=2)
        except Exception as e:
            logger.error(f"保存部署历史失败: {e}")

    def is_deploying(self) -> bool:
        return self._deploying

    def get_current_deploy(self) -> Optional[Dict[str, Any]]:
        return self._current_deploy

    def create_backup(self, backup_type: str = "full") -> Dict[str, Any]:
        timestamp = datetime.now().strftime("%Y%m%d-%H%M%S")
        backup_path = self.backup_dir / f"{backup_type}-{timestamp}"
        backup_path.mkdir(parents=True, exist_ok=True)
        
        try:
            go_bin = Path(self.project_root) / "backend-go" / "bin"
            if go_bin.exists():
                shutil.copytree(go_bin, backup_path / "bin", dirs_exist_ok=True)
            
            vue_dist = Path(self.project_root) / "frontend-vue" / "dist"
            if vue_dist.exists():
                shutil.copytree(vue_dist, backup_path / "dist", dirs_exist_ok=True)
            
            env_file = Path(self.project_root) / ".env"
            if env_file.exists():
                shutil.copy2(env_file, backup_path / ".env")
            
            import tarfile
            archive_path = self.backup_dir / f"{backup_type}-{timestamp}.tar.gz"
            with tarfile.open(archive_path, "w:gz") as tar:
                tar.add(backup_path, arcname=backup_path.name)
            
            shutil.rmtree(backup_path)
            
            backup_info = {
                "id": timestamp,
                "type": backup_type,
                "path": str(archive_path),
                "timestamp": datetime.now().isoformat(),
                "size": archive_path.stat().st_size if archive_path.exists() else 0
            }
            
            self._save_last_backup(backup_info)
            logger.info(f"备份创建成功: {archive_path}")
            return {"success": True, "backup": backup_info}
            
        except Exception as e:
            logger.error(f"备份失败: {e}")
            return {"success": False, "error": str(e)}

    def _save_last_backup(self, backup_info: Dict[str, Any]) -> None:
        last_file = self.data_dir / "last_backup.txt"
        with open(last_file, "w") as f:
            f.write(backup_info["path"])

    def list_backups(self) -> List[Dict[str, Any]]:
        backups = []
        for f in self.backup_dir.glob("*.tar.gz"):
            backups.append({
                "id": f.stem.replace(".tar", ""),
                "name": f.name,
                "path": str(f),
                "size": f.stat().st_size,
                "size_human": self._format_size(f.stat().st_size),
                "created_at": datetime.fromtimestamp(f.stat().st_mtime).isoformat()
            })
        backups.sort(key=lambda x: x["created_at"], reverse=True)
        return backups

    def _format_size(self, size: int) -> str:
        for unit in ["B", "KB", "MB", "GB"]:
            if size < 1024:
                return f"{size:.1f} {unit}"
            size /= 1024
        return f"{size:.1f} TB"

    def restore_backup(self, backup_path: str) -> Dict[str, Any]:
        # 安全：backup_path 必须位于 backup_dir 之内，防止路径遍历攻击。
        # 使用 resolve() 规范化路径后用 is_relative_to 校验归属关系。
        try:
            backup_file = Path(backup_path).resolve()
        except (OSError, ValueError) as e:
            return {"success": False, "error": f"无效的备份路径: {e}"}

        backup_root = self.backup_dir.resolve()
        try:
            # Python 3.9+ 使用 is_relative_to
            if not backup_file.is_relative_to(backup_root):
                return {"success": False, "error": "备份文件不在允许的目录内"}
        except AttributeError:
            # Python 3.8 兼容：手动比较
            try:
                backup_file.relative_to(backup_root)
            except ValueError:
                return {"success": False, "error": "备份文件不在允许的目录内"}

        if not backup_file.exists() or not backup_file.is_file():
            return {"success": False, "error": "备份文件不存在"}

        # 仅允许 .tar.gz 后缀，防止解压非预期文件类型
        if not (backup_file.name.endswith(".tar.gz") or backup_file.name.endswith(".tgz")):
            return {"success": False, "error": "仅允许恢复 .tar.gz 备份文件"}

        try:
            import tempfile
            with tempfile.TemporaryDirectory() as tmpdir:
                import tarfile

                def _is_safe_member(member: "tarfile.TarInfo", base: str) -> bool:
                    """校验 tar 成员路径不包含 .. 且解析后在 base 目录内，防止 Zip Slip。"""
                    member_path = Path(base) / member.name
                    try:
                        member_path.resolve().relative_to(Path(base).resolve())
                        return True
                    except (ValueError, OSError):
                        return False

                with tarfile.open(backup_file, "r:gz") as tar:
                    # 安全：Python 3.12+ 使用 filter="data" 自动过滤危险成员；
                    # 低版本则手动校验每个成员路径，防止路径遍历（Zip Slip）。
                    try:
                        tar.extractall(tmpdir, filter="data")
                    except TypeError:
                        # filter 参数在 3.12 之前不存在，回退到手动校验
                        safe_members = [
                            m for m in tar.getmembers()
                            if _is_safe_member(m, tmpdir) and (m.isfile() or m.isdir())
                        ]
                        tar.extractall(tmpdir, members=safe_members)

                extracted = list(Path(tmpdir).iterdir())
                if not extracted:
                    return {"success": False, "error": "备份文件内容无效"}

                backup_content = extracted[0]

                bin_src = backup_content / "bin"
                bin_dst = Path(self.project_root) / "backend-go" / "bin"
                if bin_src.exists():
                    if bin_dst.exists():
                        shutil.rmtree(bin_dst)
                    shutil.copytree(bin_src, bin_dst)

                dist_src = backup_content / "dist"
                dist_dst = Path(self.project_root) / "frontend-vue" / "dist"
                if dist_src.exists():
                    if dist_dst.exists():
                        shutil.rmtree(dist_dst)
                    shutil.copytree(dist_src, dist_dst)

            logger.info(f"备份恢复成功: {backup_file}")
            return {"success": True}

        except Exception as e:
            logger.error(f"恢复备份失败: {e}")
            return {"success": False, "error": str(e)}

    def delete_backup(self, backup_id: str) -> Dict[str, Any]:
        try:
            for f in self.backup_dir.glob(f"*{backup_id}*"):
                if f.is_file():
                    f.unlink()
            return {"success": True}
        except Exception as e:
            return {"success": False, "error": str(e)}

    def deploy(self, deploy_type: str = "full", branch: str = "main", services: Optional[List[str]] = None) -> Dict[str, Any]:
        # 安全：防御深度 —— 即使 API 层校验被绕过，service 层也拒绝非法 branch。
        # 防止 git argument injection（branch="--upload-pack=/tmp/evil.sh"）。
        if not _BRANCH_RE.match(branch):
            return {"success": False, "error": f"非法分支名: {branch}"}
        if not self._deploy_lock.acquire(blocking=False):
            return {"success": False, "error": "已有部署任务在进行中"}
        
        self._deploying = True
        deploy_id = datetime.now().strftime("%Y%m%d-%H%M%S")
        self._current_deploy = {
            "id": deploy_id,
            "type": deploy_type,
            "branch": branch,
            "status": "running",
            "started_at": datetime.now().isoformat(),
            "logs": []
        }
        
        try:
            def deploy_task():
                try:
                    self._current_deploy["logs"].append("开始部署流程...")
                    
                    self._current_deploy["logs"].append("创建备份...")
                    self.create_backup("pre-deploy")
                    
                    if os.path.exists(os.path.join(self.project_root, ".git")):
                        self._current_deploy["logs"].append(f"拉取代码 (分支: {branch})...")
                        result = subprocess.run(
                            ["git", "pull", "origin", branch],
                            cwd=self.project_root,
                            capture_output=True, text=True, timeout=120
                        )
                        self._current_deploy["logs"].append(result.stdout or result.stderr)
                    
                    deploy_services = services or ["frontend", "backend"]
                    
                    if "frontend" in deploy_services:
                        vue_dir = os.path.join(self.project_root, "frontend-vue")
                        if os.path.exists(os.path.join(vue_dir, "package.json")):
                            self._current_deploy["logs"].append("构建前端...")
                            subprocess.run(["npm", "install"], cwd=vue_dir, capture_output=True, text=True, timeout=300)
                            subprocess.run(["npm", "run", "build"], cwd=vue_dir, capture_output=True, text=True, timeout=300)
                    
                    if "backend" in deploy_services:
                        go_dir = os.path.join(self.project_root, "backend-go")
                        if os.path.exists(os.path.join(go_dir, "go.mod")):
                            self._current_deploy["logs"].append("构建后端...")
                            bin_dir = os.path.join(go_dir, "bin")
                            os.makedirs(bin_dir, exist_ok=True)
                            subprocess.run(["go", "build", "-o", "bin/server", "./cmd/server"], cwd=go_dir, capture_output=True, text=True, timeout=300)
                    
                    self._current_deploy["status"] = "success"
                    self._current_deploy["completed_at"] = datetime.now().isoformat()
                    self._current_deploy["logs"].append("部署完成!")
                    
                except Exception as e:
                    self._current_deploy["status"] = "failed"
                    self._current_deploy["error"] = str(e)
                    self._current_deploy["logs"].append(f"部署失败: {e}")
                    logger.error(f"部署失败: {e}")
                finally:
                    self._history.append(self._current_deploy.copy())
                    if len(self._history) > 100:
                        self._history = self._history[-100:]
                    self._save_history()
                    self._deploying = False
                    self._current_deploy = None
                    self._deploy_lock.release()
            
            thread = threading.Thread(target=deploy_task, daemon=True)
            thread.start()
            
            return {"success": True, "deploy_id": deploy_id, "status": "started"}
            
        except Exception as e:
            self._deploying = False
            self._deploy_lock.release()
            return {"success": False, "error": str(e)}

    def get_deploy_history(self, limit: int = 20) -> List[Dict[str, Any]]:
        return list(reversed(self._history[-limit:]))

    def get_deploy_status(self, deploy_id: str) -> Optional[Dict[str, Any]]:
        if self._current_deploy and self._current_deploy.get("id") == deploy_id:
            return self._current_deploy
        
        for deploy in self._history:
            if deploy.get("id") == deploy_id:
                return deploy
        
        return None
