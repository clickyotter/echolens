<div align="center">
<img src="docs/voice.webp" width="310" alt="EchoLens 蓝色声波气泡">

# EchoLens · 回声镜

**从 B 站评论和弹幕里，找到下一期值得拍的内容。**

[互动复盘](https://clickyotter.github.io/echolens/) · [快速开始](#快速开始) · [API 契约](docs/api-contract.md) · [反馈问题](https://github.com/clickyotter/echolens/issues)

[![CI](https://github.com/clickyotter/echolens/actions/workflows/ci.yml/badge.svg)](https://github.com/clickyotter/echolens/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.25-007d9c)
![Extension](https://img.shields.io/badge/Chrome-Manifest_V3-2654eb)
</div>

观众说「这里能不能慢放一下」，是哪一步没看清？回声镜把创作者、视频和反馈关联起来，支持导入公开视频信息、查看语料、发起分析。弹幕目前按文本导入，网页示例中的时间点仅用于演示。你可以从浏览器扩展跟踪任务，也可以在 DeepSeek Harness 里调用工具。

> 想先看效果？[切换三份模拟报告](https://clickyotter.github.io/echolens/#report)，对照观众原话与选题建议。网页使用独立的示例数据，不会连接你的账号或本地服务。

## 快速开始

只需 **Git 和 Go 1.25**。第一次启动需要下载 Go 依赖。先留空数据库、队列和模型配置，体验内存模式。

```sh
git clone https://github.com/clickyotter/echolens.git
cd echolens/backend
go run ./cmd/echolens-server
```

保持进程运行，另开一个终端，或在浏览器中访问下列地址。

```sh
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/v1/providers
curl http://127.0.0.1:8080/v1/analysis/run-demo/report
```

最后一个请求应返回 `run-demo` 的示例报告。没有配置真实模型时，服务使用 `mock`，可用于打通流程。示例结论不能用来判断真实观众的偏好。

## 选择入口

| 入口 | 能做什么 | 从哪里开始 |
| --- | --- | --- |
| Go API | 导入、语料查询、报告、对话与任务进度 | [服务入口](backend/cmd/echolens-server) · [端点清单](docs/api-contract.md) |
| Chrome 扩展 | 在弹窗或侧栏中操作本地任务、查看进度和管理提供商密钥 | [Vue 源码](extension/src) |
| DeepSeek Harness | 从对话中调用分析、进度、报告和模型工具 | [插件说明](packages/dsh-plugin/README.md) · [工具实现](packages/dsh-plugin/index.js) |

### 加载浏览器扩展

在仓库根目录运行，开发环境与 CI 一致，使用 Node.js 24 和 pnpm 11。

```sh
pnpm install --frozen-lockfile
pnpm --filter @echolens/chrome-extension build
```

在 `chrome://extensions` 打开开发者模式，选择「加载已解压的扩展程序」，指定 `extension/dist`。保持后端运行。扩展请求 `127.0.0.1:8080`，改动地址时要同步检查扩展请求地址与主机权限。

## 从样例切换到自己的数据

1. 向 `POST /v1/import?uid=<UID>&corpusLimit=3` 传入创作者 UID。导入依赖平台可用性和访问范围。
2. 用 `GET /v1/creators/<UID>/videos` 确定视频，再通过 [语料接口](docs/api-contract.md) 核对实际采集到的内容。
3. 向 `POST /v1/analysis` 提交 JSON `{"bvid":"你的视频编号","includeFeedback":true}`。这是明确允许把反馈样本发送给已配置模型的开关。每类最多 20 条，每条最多 200 个字符，原文可能含个人信息，请先核对。没有反馈会返回 `422 NO_FEEDBACK`。省略开关时不发送观众原文。
4. 核对响应中的 `provider` 与 `feedbackCount`，按返回的运行 ID 读取 `GET /v1/analysis/<runId>/report`。样本只反映部分观众的声音。

当前为开发版。部分路径包含演示数据，真实接口的返回量、权限和模型可用性会影响结果。不要把样例、缺失的语料或模拟回退当作真实统计。

## 运行配置

在启动进程的环境中设置变量，字段见 [backend/.env.example](backend/.env.example)。服务读取环境变量，单独复制文件不会自动加载。

| 变量 | 留空时 | 配置后 |
| --- | --- | --- |
| `ECHOLENS_ADDR` | `127.0.0.1:8080` | 变更监听地址 |
| `ECHOLENS_DATABASE_URL` | 内存数据，重启丢失 | 连接 PostgreSQL 并执行迁移 |
| `ECHOLENS_REDIS_URL` | 本地处理任务 | 启动 Redis 队列及工作进程 |
| `ECHOLENS_KEY_ENCRYPTION_SECRET` | 每次启动生成临时密钥 | 必须恰好 32 字节，长度错误会中止启动 |

真实模型按需设置 `DEEPSEEK_API_KEY`、`OPENAI_API_KEY`、`ANTHROPIC_API_KEY`、`GOOGLE_API_KEY` 或 `OLLAMA_API_KEY`，具体路由见 [模型配置](backend/internal/ai/config.go)。请求可能回退到模拟提供商。使用 [Compose](docker-compose.yml) 时需先设置 `POSTGRES_PASSWORD`，另行给后端提供连接地址。

**数据边界**　服务默认供本机开发使用，未提供完整的公网访问控制。启用外部模型会把请求所需内容发给对应服务。只处理有权使用的资料，提交日志或问题前请移除密钥、用户标识和原始评论。

## 开发与验证

在根目录执行。扩展构建和插件依赖使用上面的 pnpm 安装步骤。

```sh
cd backend
go vet ./...
go test ./...
cd ..
node packages/dsh-plugin/test.mjs
pnpm --filter @echolens/chrome-extension build
```

- **连接失败**　先访问 `/healthz`，再核对端口与扩展加载目录。
- **报告一直是样例**　检查 `/v1/providers`、启动进程的环境变量和运行 ID。`run-demo` 是固定样例。
- **提交改动**　请附最小复现、脱敏的输入与预期输出。修改端点时同步更新 API 契约与测试。

## 许可

仓库暂未指定开源许可证。如需复制、修改后分发或商用，请先联系维护者确认授权。
