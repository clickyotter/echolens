# EchoLens

EchoLens（回声镜）是一个面向内容创作者的观众记忆与视频复盘工作台。

## Packages

- `backend`：Go API、任务队列和多 AI Provider
- `packages/sdk`：共享协议类型
- `extension`：Chrome Manifest V3 前端
- `web`：完整网页端工作台
- `packages/dsh-plugin`：DeepSeek Harness Plugin（私有安装）

## Quick start

```bash
cd backend && go run ./cmd/echolens-server
```

网页端：`cd web && pnpm dev`，默认运行在 `http://127.0.0.1:5174`。Chrome Extension 构建：`pnpm --filter @echolens/chrome-extension build`。DSH Plugin 仅用于私有 Harness profile：`dsh plugin --profile web add ./packages/dsh-plugin`。所有密钥通过环境变量或本地配置提供，不提交到 Git。
