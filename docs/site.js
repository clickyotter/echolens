const examples = [
  [
    '手机怎么拍出雨夜霓虹？',
    1280,
    [68, 23, 9],
    ['弹幕 00:42', '灯牌的字居然还看得清！'],
    ['弹幕 01:16', '曝光拉到多少？这里能慢放一下吗'],
    ['评论', '想看同一条街开关夜景模式的区别。'],
    '同一条夜街，三档曝光怎么选？',
    '观众喜欢灯牌细节，却没看清操作。用同一个机位对拍三档曝光，把参数和画面一起留在屏幕上。',
  ],
  [
    '我给游戏里的猫做了一个家',
    846,
    [77, 18, 5],
    ['弹幕 00:27', '它还会自己找有太阳的地方睡觉！'],
    ['评论', '两只猫抢同一个垫子会怎么样？'],
    ['弹幕 02:08', '能看看猫眼里的房间吗？'],
    '两只猫，一块垫子，谁能抢到？',
    '大家对猫怎么做决定最感兴趣。先拍一场抢垫子比赛，再切换到猫的视角，逐条揭晓判断条件。',
  ],
  [
    '从市区骑到海边要多久？',
    632,
    [55, 31, 14],
    ['评论', '海边那段太漂亮了，想跟着骑一遍。'],
    ['弹幕 01:53', '这里是不是不能左转？'],
    ['评论', '新手求补水点和回程地铁站！'],
    '新手骑到海边，沿途在哪儿休息？',
    '风景让人想出发，路线细节让人犹豫。按路口、补给站和返程点划分章节，每一站都留一张可暂停的地图。',
  ],
]
const get = (id) => document.getElementById(id)
const buttons = [...get('tabs').children]
function select(n) {
  const [title, count, values, a, b, c, hook, why] = examples[n]
  buttons.forEach((el, i) => el.setAttribute('aria-pressed', i === n))
  get('count').textContent = count.toLocaleString('zh-CN') + ' 条'
  get('title').textContent = title
  get('rail').innerHTML = values.map((v) => '<i style="width:' + v + '%"></i>').join('')
  get('key').innerHTML = values
    .map((v, i) => '<span>' + ['正向', '中性', '负向'][i] + ' ' + v + '%</span>')
    .join('')
  get('comments').innerHTML = [a, b, c].map(([t, q]) => '<li><b>' + t + '</b>' + q + '</li>').join('')
  get('hook').textContent = hook
  get('why').textContent = why
  get('copyIdea').textContent = '复制选题　⧉'
}
buttons.forEach((b, i) => (b.onclick = () => select(i)))
select(0)
for (const [id, content] of [
  ['copyIdea', 'hook'],
  ['copyCode', 'cmd'],
]) {
  const b = get(id),
    label = b.textContent
  let timer
  b.onclick = async () => {
    try {
      await navigator.clipboard.writeText(get(content).textContent)
      b.textContent = '已复制 ✓'
    } catch {
      getSelection().selectAllChildren(get(content))
      b.textContent = '已选中，请手动复制'
    }
    clearTimeout(timer)
    timer = setTimeout(() => (b.textContent = label), 1800)
  }
}
