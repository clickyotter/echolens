import http from 'node:http'
import plugin from './index.js'
const server = http.createServer((req,res)=>{res.setHeader('content-type','application/json');if(req.url==='/v1/overview?creatorUid=946974'){res.end(JSON.stringify({analyzedVideoCount:2}))}else if(req.url==='/v1/analysis'){res.end(JSON.stringify({runId:'run-test',state:'completed'}))}else{res.statusCode=404;res.end(JSON.stringify({error:'not found'}))}})
await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve))
const port=server.address().port
const tools=[]
const dispose=plugin({tools:{register(tool){tools.push(tool);return()=>{}}}},{baseUrl:'http://127.0.0.1:'+port})
const overview=tools.find(tool=>tool.name==='echolens_get_overview')
const result=await overview.execute({creatorUid:'946974'},{})
if(result.analyzedVideoCount!==2)throw new Error('overview tool failed')
dispose();server.close()
console.log('DSH tool execution passed')
