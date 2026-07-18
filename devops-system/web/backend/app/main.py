import asyncio
import time
import uuid
from contextlib import asynccontextmanager
from pathlib import Path
from typing import Any, Callable

from fastapi import FastAPI, Request, Response
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import HTMLResponse, JSONResponse, RedirectResponse
from fastapi.staticfiles import StaticFiles
from fastapi.templating import Jinja2Templates
from starlette.exceptions import HTTPException as StarletteHTTPException
from starlette.middleware.base import BaseHTTPMiddleware

from app.api import auth, backup, deploy, logs, monitor, projects
from app.api.deps import get_services
from app.core.config import settings
from app.core.logger import get_logger, log_request

logger = get_logger(__name__)

BASE_DIR = Path(__file__).resolve().parent.parent
FRONTEND_ROOT = BASE_DIR.parent / "frontend"
STATIC_DIR = FRONTEND_ROOT / "static"
TEMPLATES_DIR = FRONTEND_ROOT / "templates"


class RequestTimingMiddleware(BaseHTTPMiddleware):
    async def dispatch(self, request: Request, call_next: Callable) -> Response:
        start_time = time.time()
        response = await call_next(request)
        duration = time.time() - start_time
        response.headers["X-Process-Time"] = f"{duration:.3f}"
        log_request(request.method, request.url.path, response.status_code, duration)
        return response


_monitor_task: asyncio.Task | None = None


async def monitor_loop() -> None:
    services = get_services()
    interval = settings.monitoring.interval
    while True:
        try:
            services.monitor.get_system_metrics()
        except Exception as e:
            logger.error(f"Monitor loop error: {e}")
        await asyncio.sleep(interval)


@asynccontextmanager
async def lifespan(app: FastAPI):
    global _monitor_task

    logger.info("Starting up DevOps Monitoring System...")

    services = get_services()
    logger.info("Services initialized")

    if settings.monitoring.interval > 0:
        _monitor_task = asyncio.create_task(monitor_loop())
        logger.info(f"Background monitor started with interval {settings.monitoring.interval}s")

    yield

    logger.info("Shutting down...")
    if _monitor_task:
        _monitor_task.cancel()
        try:
            await _monitor_task
        except asyncio.CancelledError:
            pass
    logger.info("Shutdown complete")


app = FastAPI(
    title=settings.app_name,
    version=settings.app_version,
    description=settings.app_description,
    lifespan=lifespan,
    docs_url="/api/docs",
    redoc_url="/api/redoc",
    openapi_url="/api/openapi.json",
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=settings.security.cors_origins,
    allow_credentials=settings.security.cors_allow_credentials,
    allow_methods=["*"],
    allow_headers=["*"],
)

app.add_middleware(RequestTimingMiddleware)

app.include_router(auth.router)
app.include_router(monitor.router)
app.include_router(deploy.router)
app.include_router(backup.router)
app.include_router(logs.router)
app.include_router(projects.router)


if STATIC_DIR.exists():
    app.mount("/static", StaticFiles(directory=str(STATIC_DIR)), name="static")
if TEMPLATES_DIR.exists():
    templates = Jinja2Templates(directory=str(TEMPLATES_DIR))
else:
    templates = None
    logger.info("Frontend templates directory not found, running in API-only mode")


@app.get("/", include_in_schema=False)
async def root() -> Any:
    index_file = TEMPLATES_DIR / "index.html"
    if index_file.exists():
        return RedirectResponse(url="/dashboard", status_code=307)
    return RedirectResponse(url="/api/docs", status_code=307)


@app.get("/dashboard", include_in_schema=False)
async def dashboard(request: Request) -> Any:
    index_file = TEMPLATES_DIR / "index.html"
    if index_file.exists():
        return templates.TemplateResponse("index.html", {"request": request})
    return RedirectResponse(url="/api/docs", status_code=307)


@app.get("/api/info", summary="获取系统信息")
async def get_info() -> Any:
    services = get_services()
    summary = services.monitor.get_resource_summary()
    return {
        "name": settings.app_name,
        "version": settings.app_version,
        "description": settings.app_description,
        "status": "running",
        "uptime": summary.get("uptime_seconds", 0),
        "uptime_human": summary.get("uptime_human", ""),
        "docker_available": services.docker.is_available(),
    }


@app.exception_handler(StarletteHTTPException)
async def http_exception_handler(request: Request, exc: StarletteHTTPException) -> JSONResponse:
    return JSONResponse(
        status_code=exc.status_code,
        content={
            "error": True,
            "detail": exc.detail,
            "status_code": exc.status_code,
            "path": str(request.url.path),
        },
    )


@app.exception_handler(Exception)
async def general_exception_handler(request: Request, exc: Exception) -> JSONResponse:
    logger.error(f"Unhandled exception: {exc}", exc_info=True)
    error_id = str(uuid.uuid4())[:8]
    return JSONResponse(
        status_code=500,
        content={
            "error": True,
            "detail": "Internal server error",
            "error_id": error_id,
            "status_code": 500,
        },
    )


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(
        "app.main:app",
        host=settings.server.host,
        port=settings.server.port,
        reload=settings.server.reload,
        workers=settings.server.workers if not settings.server.reload else 1,
    )
