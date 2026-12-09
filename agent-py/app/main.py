from datetime import datetime, timezone
import os

from fastapi import FastAPI

app = FastAPI(title="ai-code-review-agent", version="0.1.0")

@app.get("/healthz")
def healthz() -> dict[str, str]:
    return {
        "status": "ok",
        "service": "agent-py",
        "version": app.version,
        "time": datetime.now(timezone.utc).isoformat(),
    }

if __name__ == "__main__":
    import uvicorn

    uvicorn.run(
        "app.main:app",
        host="0.0.0.0",
        port=int(os.getenv("AGENT_PORT", "8000")),
        reload=True,
    )