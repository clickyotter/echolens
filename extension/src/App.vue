<script setup lang="ts">
import { computed, ref } from 'vue'

type Stage = { label: string; icon: string }
const stages: Stage[] = [
  { label: '发现视频', icon: '◈' }, { label: '整理评论', icon: '✦' }, { label: '提取字幕', icon: '▣' }, { label: '生成记忆', icon: '★' }
]
const activeNav = ref('视频')
const creator = ref('影视飓风')
const importing = ref(false)
const progress = ref(72)
const stageIndex = ref(2)
const taskState = ref('正在整理第 216 / 300 个视频')
const providers = ref([{ name: 'DeepSeek', model: 'deepseek-chat', state: '主力' }, { name: 'OpenRouter', model: '备用线路', state: '备用' }])
const videos = ref([
  { title: '如果把城市装进一台相机，会发生什么？', meta: '18:42 · 2,184 条反馈', score: '8.7', status: '已完成' },
  { title: '我们用 72 小时穿过一座陌生城市', meta: '24:16 · 4,932 条反馈', score: '9.1', status: '已完成' },
  { title: '一场关于未来生活的真实实验', meta: '16:08 · 正在整理语料', score: '—', status: '分析中' }
])
const currentStage = computed(() => stages[stageIndex.value])
function startImport() { importing.value = true; taskState.value = '小机器人正在整理观众回声' }
function finishImport() { importing.value = false; progress.value = 100; stageIndex.value = 3; taskState.value = '语料已就绪，可以开始复盘' }
</script>
<template>
  <main class="shell">
    <header class="topbar">
      <div class="brand"><span class="brand-mark">E</span><div><strong>EchoLens</strong><small>回声镜 · audience memory</small></div></div>
      <div class="top-actions"><button class="icon-btn" title="AI Provider 设置">⌘</button><span class="quota"><i></i> 12 次分析</span><span class="avatar">F</span></div>
    </header>
    <section class="memory-trail"><span class="trail-node active">{{ creator }}</span><b>›</b><span :class="['trail-node', {active: activeNav === '报告'}]">内容记忆</span><b>›</b><span :class="['trail-node', {active: activeNav === '对话'}]">{{ activeNav === '对话' ? '观众对话' : '视频复盘' }}</span></section>
    <nav class="nav"><button v-for="item in ['视频','报告','对话','概览']" :key="item" :class="{active: activeNav === item}" @click="activeNav = item">{{ item }}</button></nav>
    <section class="creator-strip"><div class="creator-avatar">影</div><div><small>当前 UP 主</small><strong>{{ creator }}</strong></div><span class="ready-dot">已就绪</span><button class="switch-btn">切换</button></section>
    <section v-if="importing" class="import-console">
      <div class="console-head"><div><span class="eyebrow">CONTENT ARCHAEOLOGY</span><h1>正在认识「{{ creator }}」</h1></div><span class="robot">▣</span></div>
      <div class="progress-wrap"><div class="progress-label"><strong>{{ progress }}%</strong><span>{{ taskState }}</span></div><div class="progress-track"><div class="progress-fill" :style="{width: progress + '%'}"><span class="runner">●</span></div></div></div>
      <div class="stats"><span><b>12,480</b> 评论</span><span><b>3,210</b> 弹幕</span><span><b>184</b> 字幕摘要</span></div>
      <div class="stage-row"><span v-for="(stage, i) in stages" :key="stage.label" :class="['stage', {done: i < stageIndex, current: i === stageIndex}]"><i>{{ i < stageIndex ? '✓' : stage.icon }}</i>{{ stage.label }}</span></div>
      <div class="console-foot"><span>当前线路：<b>DeepSeek</b> · {{ currentStage.label }}</span><button class="text-btn" @click="finishImport">完成演示</button></div>
    </section>
    <section v-else class="workspace">
      <div class="section-heading"><div><span class="eyebrow">VIDEO LIBRARY</span><h1>视频回声</h1></div><button class="primary" @click="startImport">＋ 导入 UP 主</button></div>
      <div class="filter-row"><button class="filter active">全部视频</button><button class="filter">待分析 1</button><button class="filter">已完成 2</button><span class="spacer"></span><button class="icon-btn">⌕</button></div>
      <div class="video-list"><article v-for="video in videos" :key="video.title" class="video-row"><div class="cover">▶</div><div class="video-info"><strong>{{ video.title }}</strong><small>{{ video.meta }}</small></div><span class="score">{{ video.score }}</span><span :class="['status', video.status === '分析中' ? 'working' : '']">{{ video.status }}</span><button class="row-action">{{ video.status === '已完成' ? '查看报告' : '查看任务' }} ›</button></article></div>
      <div class="provider-line"><span class="tiny-robot">✦</span><span>AI 线路</span><b>{{ providers[0].name }}</b><small>{{ providers[0].model }}</small><span class="line">↔</span><b>{{ providers[1].name }}</b><small>{{ providers[1].state }}</small><button class="link-btn">管理线路</button></div>
    </section>
  </main>
</template>