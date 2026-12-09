import { defineConfig } from "vite"

export default defineConfig({
    server: {
        port: 5173,
        proxy: {
            "/healthz": "http://localhost:8080",
            "/version": "http://localhost:8080",
            "/api": {
                target: "http://localhost:8080",
                changeOrigin: true,
            },
        },
    },
})