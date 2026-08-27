export type EchoLensClient = { request(path: string, init?: RequestInit): Promise<unknown> }
export function createEchoLensTools(client: EchoLensClient) {
  return {
    echolens_list_videos: (creatorUid?: string) => client.request('/v1/creators/' + (creatorUid ?? '') + '/videos'),
    echolens_get_report: (runId: string) => client.request('/v1/analysis/' + runId + '/report'),
    echolens_get_task: (taskId: string) => client.request('/v1/tasks/' + taskId),
    echolens_start_conversation: (creatorUid: string, personaId: string) => client.request('/v1/conversations', {method:'POST', headers:{'content-type':'application/json'}, body:JSON.stringify({creatorUid, personaId})}),
  }
}
export default { name: 'echolens', createEchoLensTools }
