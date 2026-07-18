import logging
import os
import sys
import uvicorn

logging.basicConfig(level=logging.WARNING)
for logger_name in ['sqlalchemy.engine', 'sqlalchemy', 'aiosqlite']:
    logging.getLogger(logger_name).setLevel(logging.WARNING)

os.chdir(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

port = int(os.environ.get("SERVER_PORT", "8081"))
print(f"Python backend starting on http://0.0.0.0:{port}", flush=True)
uvicorn.run("app.main:app", host="0.0.0.0", port=port, log_level="info")
