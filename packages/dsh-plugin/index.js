function defineTool(options) {
  return { ...options, async execute(args, exec) { return options.execute(args, exec) } }
}

const inject = ['tools']

function schema(properties, required = []) {
  return { type: 'object', properties, required, additionalProperties: false }
}
function request(config, path, init = {}) {
  const base = String(config?.baseUrl || 'http://127.0.0.1:8080').replace(/\/$/, '')
  return fetch(base + path, { ...init, headers: { accept: 'application/json', ...(init.headers || {}) } }).then(async response => {
    const data = await response.json()
    if (!response.ok) throw new Error(data.error?.message || data.error || 'EchoLens request failed')
    return data
  })
}
function tool(name, description, parameters, execute) {
  return defineTool({ name, description, parameters, output: { schema: { type: 'object', additionalProperties: true }, render: (_args, value) => [{ type: 'text', text: JSON.stringify(value) }] }, execute })
}
function apply(ctx, config = {}) {
  const tools = [
    tool('echolens_get_task', '查询 EchoLens 内容导入或分析任务进度。', schema({ taskId: { type: 'string', description: 'EchoLens task id' } }, ['taskId']), args => request(config, '/v1/tasks/' + encodeURIComponent(args.taskId))),
    tool('echolens_list_providers', '列出当前 EchoLens 可用的 AI Provider。', schema({}), () => request(config, '/v1/providers')),
    tool('echolens_list_videos', '查询指定 UP 主的视频列表。', schema({ creatorUid: { type: 'string' } }, ['creatorUid']), args => request(config, '/v1/creators/' + encodeURIComponent(args.creatorUid) + '/videos')),
    tool('echolens_analyze_video', '启动一个视频的 AI 复盘分析。', schema({ bvid: { type: 'string' }, creatorUid: { type: 'string' } }, ['bvid']), args => request(config, '/v1/analysis', { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify(args) })),
    tool('echolens_get_report', '读取指定分析运行的复盘报告。', schema({ runId: { type: 'string' } }, ['runId']), args => request(config, '/v1/analysis/' + encodeURIComponent(args.runId) + '/report')),
    tool('echolens_list_personas', '查询 UP 主的观众画像。', schema({ creatorUid: { type: 'string' } }, ['creatorUid']), args => request(config, '/v1/creators/' + encodeURIComponent(args.creatorUid) + '/personas')),
    tool('echolens_get_overview', '查询 UP 主的历史分析概览。', schema({ creatorUid: { type: 'string' } }, ['creatorUid']), args => request(config, '/v1/overview?creatorUid=' + encodeURIComponent(args.creatorUid))),
    tool('echolens_get_history', '查询 UP 主的历史分析记录。', schema({ creatorUid: { type: 'string' } }, ['creatorUid']), args => request(config, '/v1/history?creatorUid=' + encodeURIComponent(args.creatorUid))),
    tool('echolens_start_conversation', '基于观众画像开始一次 EchoLens 对话。', schema({ creatorUid: { type: 'string' }, personaId: { type: 'string' }, message: { type: 'string' } }, ['creatorUid', 'personaId']), args => request(config, '/v1/conversations', { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify(args) })),
    tool('echolens_get_corpus', '查询视频的评论、弹幕和字幕语料。', schema({ bvid: { type: 'string' }, kind: { type: 'string' } }, ['bvid']), args => request(config, '/v1/videos/' + encodeURIComponent(args.bvid) + '/corpus' + (args.kind ? '/' + encodeURIComponent(args.kind) : ''))),
  ]
  const disposers = tools.map(item => ctx.tools.register(item))
  return () => disposers.forEach(dispose => dispose?.())
}
apply.inject = inject
export default apply
