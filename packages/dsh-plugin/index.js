import { defineTool } from '@deepseek-ai/dsh-tools'

export const name = 'echolens'
export const inject = ['tools']
export const Config = {}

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
export function apply(ctx, config = {}) {
  const tools = [
    tool('echolens_get_task', '查询 EchoLens 内容导入或分析任务进度。', schema({ taskId: { type: 'string', description: 'EchoLens task id' } }, ['taskId']), args => request(config, '/v1/tasks/' + encodeURIComponent(args.taskId))),
    tool('echolens_list_providers', '列出当前 EchoLens 可用的 AI Provider。', schema({}), () => request(config, '/v1/providers')),
    tool('echolens_list_videos', '查询指定 UP 主的视频列表。', schema({ creatorUid: { type: 'string' } }, ['creatorUid']), args => request(config, '/v1/creators/' + encodeURIComponent(args.creatorUid) + '/videos')),
    tool('echolens_get_report', '读取指定分析运行的复盘报告。', schema({ runId: { type: 'string' } }, ['runId']), args => request(config, '/v1/analysis/' + encodeURIComponent(args.runId) + '/report')),
  ]
  const disposers = tools.map(item => ctx.tools.register(item))
  return () => disposers.forEach(dispose => dispose?.())
}
export default apply
