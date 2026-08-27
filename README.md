# EchoLens

EchoLens（回声镜）是一个面向内容创作者的观众记忆与视频复盘工作台。

## Packages

- `backend`：Go API、任务队列和多 AI Provider
- `packages/sdk`：共享协议类型
- `extension`：Chrome Manifest V3 前端
- `packages/dsh-plugin`：DeepSeek Harness Plugin

## Quick start

```bash
cd backend && go run ./cmd/echolens-server
```

浏览器扩展开发和 DSH Plugin 安装说明将在对应阶段补充。所有密钥通过环境变量或本地配置提供，不提交到 Git。
