# EchoLens API Contract

## Runtime

- Health: GET /healthz
- Provider discovery: GET /v1/providers
- Provider keys: GET/POST/DELETE /v1/ai/keys
- Creator import: POST /v1/import?uid=<uid>&corpusLimit=<1..10>
- Creators: GET /v1/creators and /v1/creators/:uid/videos
- Corpus: GET /v1/videos/:bvid/corpus/:kind
- Analysis: POST /v1/analysis, GET /v1/analysis/:runId/report
- Conversations: POST /v1/conversations, POST /v1/conversations/stream, GET /v1/conversations/:id
- Tasks: POST /v1/tasks, GET /v1/tasks/:id, GET /v1/tasks/:id/events
- Task actions: POST /v1/tasks/:id/pause|resume|cancel|retry

## Events

Task SSE emits task.snapshot, task.done, and task.keepalive. Conversation SSE emits conversation.started, conversation.delta, conversation.done, and conversation.error.

## Provider policy

AI requests route through the configured provider list and fall back to the mock provider for local development. API keys are accepted only by the backend and responses contain masked keys and fingerprints, never plaintext secrets.
