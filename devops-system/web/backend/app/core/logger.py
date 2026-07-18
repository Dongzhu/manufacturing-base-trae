import logging
import sys
from pathlib import Path
from typing import Optional

from app.core.config import settings


def setup_logger(name: str, log_file: Optional[str] = None, level: Optional[str] = None) -> logging.Logger:
    logger = logging.getLogger(name)
    log_level = getattr(logging, (level or settings.logging.level).upper(), logging.INFO)
    logger.setLevel(log_level)

    if logger.handlers:
        return logger

    formatter = logging.Formatter(
        "%(asctime)s - %(name)s - %(levelname)s - %(message)s",
        datefmt="%Y-%m-%d %H:%M:%S"
    )

    console_handler = logging.StreamHandler(sys.stdout)
    console_handler.setFormatter(formatter)
    console_handler.setLevel(log_level)
    logger.addHandler(console_handler)

    if log_file or settings.logging.file:
        log_path = Path(log_file or settings.logging.file)
        log_path.parent.mkdir(parents=True, exist_ok=True)
        file_handler = logging.FileHandler(str(log_path), encoding="utf-8")
        file_handler.setFormatter(formatter)
        file_handler.setLevel(log_level)
        logger.addHandler(file_handler)

    return logger


def get_logger(name: str) -> logging.Logger:
    log_dir = Path(settings.logging.file).parent if settings.logging.file else Path("logs")
    log_dir.mkdir(parents=True, exist_ok=True)
    return setup_logger(name)


def log_request(method: str, path: str, status_code: int, duration: float) -> None:
    logger = get_logger("request")
    logger.info(f"{method} {path} - {status_code} - {duration:.3f}s")
