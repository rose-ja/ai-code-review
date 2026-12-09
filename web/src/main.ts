type Health = { status: string; service: string; version: string; time: string }
type Version = { version: string; commit: string }

const app = document.querySelector<HTMLDivElement>("#app")!
app.innerHTML = `
  <main>
    <h1>AI Code Review</h1>
    <p id="health">检查后端状态...</p>
    <p id="version">版本：加载中...</p>
  </main>
`

async function checkHealth(): Promise<void> {
    const el = document.querySelector<HTMLParagraphElement>("#health")!
    try {
        const res = await fetch("/healthz")
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        const data = (await res.json()) as Health
        el.textContent = `${data.service} ${data.version} · ${data.status} · ${data.time}`
    } catch (err) {
        el.textContent = `后端未启动：${(err as Error).message}`
    }
}

async function checkVersion(): Promise<void> {
    const el = document.querySelector<HTMLParagraphElement>("#version")!
    try {
        const res = await fetch("/version")
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        const data = (await res.json()) as Version
        el.textContent = `版本：${data.version} · commit ${data.commit}`
    } catch (err) {
        el.textContent = `版本获取失败：${(err as Error).message}`
    }
}

void checkHealth()
void checkVersion()