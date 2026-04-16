<template>
  <div class="page enterprise-shell">
    <aside class="sidebar">
      <div>
        <p class="eyebrow">Operations Center</p>
        <h1>商品销售后台</h1>
        <p class="subtitle">面向商品、订单和库存的企业级管理入口。</p>
      </div>
      <nav class="menu">
        <RouterLink class="menu-item" to="/dashboard">总览</RouterLink>
        <RouterLink class="menu-item" to="/products">商品管理</RouterLink>
        <RouterLink class="menu-item" to="/orders">订单管理</RouterLink>
      </nav>
      <div class="sidebar-meta">
        <div><span>页面</span><strong>{{ currentOrigin }}</strong></div>
        <div><span>API</span><strong>{{ apiBaseUrl }}</strong></div>
      </div>
    </aside>

    <main class="workspace">
      <header class="topbar card">
        <div>
          <p class="eyebrow">Vue 3 + TypeScript + Go + MySQL</p>
          <h2>企业级商品销售管理系统</h2>
        </div>
        <div class="hero-actions">
          <button class="secondary" @click="refreshAll" :disabled="loading">
            {{ loading ? '加载中…' : '刷新数据' }}
          </button>
        </div>
      </header>

      <RouterView />

      <p class="message" v-if="message">{{ message }}</p>
      <p class="message error" v-if="error">{{ error }}</p>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, provide, ref } from 'vue'
import { RouterLink, RouterView } from 'vue-router'
import { api, apiBaseUrl } from './services/api'
import { useSalesData } from './composables/useSalesData'

provide('api', api)

const currentOrigin = window.location.origin
const { loading, message, error, refreshAll } = useSalesData()

onMounted(async () => {
  await refreshAll()
})
</script>
