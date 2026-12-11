<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { message, Modal } from 'ant-design-vue'
import { PlusOutlined, SearchOutlined, StarFilled, StarOutlined, EditOutlined, DeleteOutlined, LinkOutlined, TeamOutlined } from '@ant-design/icons-vue'
import { systemsApi, usersApi, type SystemItem, type UserItem } from './api'
import { authApi } from './api'

const systems = ref<SystemItem[]>([])
const authenticated = ref(Boolean(localStorage.getItem('ops_nav_user')))
const currentUsername = ref(localStorage.getItem('ops_nav_user') || '')
const currentRole = ref(localStorage.getItem('ops_nav_role') || 'member')
const loginLoading = ref(false)
const loginError = ref('')
const loginForm = reactive({ username: '', password: '' })
const loading = ref(false)
const search = ref('')
const onlyFavorites = ref(false)
const modalOpen = ref(false)
const editingID = ref(0)
const form = reactive({ name: '', url: '', icon_url: '', description: '', owner_name: '', group_name: '', status: 'active', visibility: 'private', tags: [] as string[] })
const groupOptions = ref<string[]>([])
const roleOptions = [{ label: '管理员', value: 'admin' }, { label: '普通用户', value: 'member' }]
const visibilityOptions = [{ label: '公开（所有人可见）', value: 'public' }, { label: '私有（仅自己和管理员）', value: 'private' }]
const view = ref<'home' | 'users'>('home')
const userColumns = [
  { title: '用户名', dataIndex: 'username', key: 'username' },
  { title: '显示名', dataIndex: 'display_name', key: 'display_name' },
  { title: '角色', key: 'role', width: 140 },
  { title: '操作', key: 'action', width: 180 },
]
const users = ref<UserItem[]>([])
const usersLoading = ref(false)
const iconMode = ref<'text' | 'url' | 'upload'>('text')
const iconUploading = ref(false)
const groupTypeaheadOptions = computed(() => groupOptions.value.map((name) => ({ value: name })))
async function loadGroups() { try { groupOptions.value = (await systemsApi.groups()).data } catch (error) { message.error((error as Error).message) } }
const activeGroup = ref('')
const visibleSystems = computed(() => {
  let list = systems.value
  if (onlyFavorites.value) list = list.filter((item) => item.is_favorite)
  if (activeGroup.value) list = list.filter((item) => (item.group_name || '未分组') === activeGroup.value)
  return list
})
const groupTabs = computed(() => {
  const remaining = new Set<string>()
  for (const item of systems.value) remaining.add(item.group_name || '未分组')
  const ordered: string[] = []
  for (const name of groupOptions.value) {
    if (remaining.has(name)) { ordered.push(name); remaining.delete(name) }
  }
  for (const name of remaining) ordered.push(name)
  return ordered
})

async function load() { loading.value = true; try { systems.value = (await systemsApi.list({ search: search.value })).data } catch (error) { message.error((error as Error).message) } finally { loading.value = false } }
async function login() { loginLoading.value = true; loginError.value = ''; try { const result = (await authApi.login(loginForm)).data; localStorage.setItem('ops_nav_user', result.username); localStorage.setItem('ops_nav_role', result.role || 'member'); currentUsername.value = result.username; currentRole.value = result.role || 'member'; authenticated.value = true; await load(); await loadGroups() } catch (error) { loginError.value = (error as Error).message } finally { loginLoading.value = false } }
function logout() { localStorage.removeItem('ops_nav_user'); localStorage.removeItem('ops_nav_role'); currentUsername.value = ''; currentRole.value = 'member'; authenticated.value = false; systems.value = [] }
function resetForm() { Object.assign(form, { name: '', url: '', icon_url: '', description: '', owner_name: '', group_name: '', status: 'active', visibility: 'private', tags: [] }); iconMode.value = 'text'; editingID.value = 0 }
function openCreate() { resetForm(); if (currentRole.value !== 'admin') form.owner_name = currentUsername.value; modalOpen.value = true }
function openEdit(item: SystemItem) { editingID.value = item.id; Object.assign(form, { ...item, tags: [...item.tags] }); if (item.icon_url.startsWith('/uploads/')) iconMode.value = 'upload'; else if (item.icon_url) iconMode.value = 'url'; else iconMode.value = 'text'; modalOpen.value = true }
async function handleIconUpload(options: any) { iconUploading.value = true; try { const { data } = await systemsApi.uploadIcon(options.file as File); form.icon_url = data.url; options.onSuccess?.(data); message.success('图标上传成功') } catch (error) { options.onError?.(error); message.error((error as Error).message) } finally { iconUploading.value = false } }
async function save() { try { if (editingID.value) await systemsApi.update(editingID.value, form); else await systemsApi.create(form); modalOpen.value = false; await load(); await loadGroups(); message.success('系统信息已保存') } catch (error) { message.error((error as Error).message) } }
async function toggleFavorite(item: SystemItem) { if (item.is_favorite) await systemsApi.unfavorite(item.id); else await systemsApi.favorite(item.id); item.is_favorite = !item.is_favorite }
function remove(item: SystemItem) { Modal.confirm({ title: `删除「${item.name}」？`, content: '删除后系统入口不会再出现在导航中心。', onOk: async () => { await systemsApi.remove(item.id); await load(); message.success('已删除') } }) }
async function loadUsers() { usersLoading.value = true; try { users.value = (await usersApi.list()).data } catch (error) { message.error((error as Error).message) } finally { usersLoading.value = false } }
function goUsers() { view.value = 'users'; loadUsers() }
async function setRole(user: UserItem, role: string) { try { await usersApi.updateRole(user.id, role); user.role = role; message.success(`${user.username} 已设为${role === 'admin' ? '管理员' : '普通用户'}`) } catch (error) { message.error((error as Error).message) } }
onMounted(() => { if (authenticated.value) { load(); loadGroups() } })
</script>

<template>
  <div v-if="!authenticated" class="login-shell"><div class="login-card"><span class="corner tl"></span><span class="corner tr"></span><span class="corner bl"></span><span class="corner br"></span><div class="brand login-brand"><span class="brand-mark">⌁</span><div><strong>CHAN NAV</strong><small>CHAN导航中心</small></div></div><span class="eyebrow">SECURE ACCESS / LDAP</span><h1>欢迎回来</h1><p>使用内部账号登录 CHAN导航中心</p><a-form :model="loginForm" layout="vertical" @finish="login"><a-form-item label="用户名"><a-input v-model:value="loginForm.username" size="large" placeholder="请输入用户名"/></a-form-item><a-form-item label="密码"><a-input-password v-model:value="loginForm.password" size="large" placeholder="请输入密码"/></a-form-item><a-button block type="primary" size="large" html-type="submit" :loading="loginLoading">登录</a-button></a-form><a-alert v-if="loginError" class="login-error" type="error" :message="loginError" show-icon/><small class="login-note">账号由 LDAP 统一维护，平台不提供注册入口。</small></div></div>
  <div v-else class="app-shell">
    <header class="topbar"><div class="brand"><span class="brand-mark">⌁</span><div><strong>CHAN NAV</strong><small>CHAN导航中心</small></div></div><div class="top-status"><i></i> SYSTEMS ONLINE <span>·</span> {{ systems.length }} 个系统</div><div class="top-actions"><a-button type="primary" size="small" @click="openCreate"><PlusOutlined /> 添加系统</a-button><a-button v-if="currentRole === 'admin'" size="small" @click="goUsers"><TeamOutlined /> 用户管理</a-button></div><div class="profile">{{ currentUsername }} <span class="role-badge" :class="currentRole">{{ currentRole === 'admin' ? '管理员' : '普通用户' }}</span><button class="logout" @click="logout">退出</button><span class="avatar">{{ (currentUsername || 'D').slice(0, 1).toUpperCase() }}</span></div></header>
    <main class="workspace">
      <template v-if="view === 'home'">
      <section class="hero"><div class="hero-main"><span class="eyebrow">INTERNAL SYSTEM DIRECTORY / 01</span><h1>你的运维入口，<em>一站抵达</em></h1><p>收藏、维护并快速访问公司内部系统。</p></div><div class="hero-side"><div class="hero-stat"><span class="hero-stat-label">NODE LINK / 在线</span><span class="hero-stat-num">{{ systems.length.toString().padStart(2, '0') }}</span><div class="bars"><i></i><i></i><i></i><i></i><i></i></div></div><div class="hero-stat blue"><span class="hero-stat-label">GROUPS / 分组</span><span class="hero-stat-num">{{ groupTabs.length.toString().padStart(2, '0') }}</span><div class="bars"><i></i><i></i><i></i></div></div></div></section>
      <section class="toolbar"><a-input v-model:value="search" class="search-box" size="large" placeholder="搜索系统名称、描述或负责人" @press-enter="load"><template #prefix><SearchOutlined /></template></a-input><a-button size="large" :type="onlyFavorites ? 'primary' : 'default'" @click="onlyFavorites = !onlyFavorites"><StarFilled /> 我的收藏</a-button></section>
      <div class="group-tabs"><button class="gtab" :class="{ active: activeGroup === '' }" @click="activeGroup = ''">全部</button><button v-for="name in groupTabs" :key="name" class="gtab" :class="{ active: activeGroup === name }" @click="activeGroup = name">{{ name }} <span class="gtab-count">({{ systems.filter((i) => (i.group_name || '未分组') === name).length }})</span></button></div>
      <div class="section-heading"><div><span class="eyebrow">SYSTEMS / {{ visibleSystems.length.toString().padStart(2, '0') }}</span><h2>系统目录</h2></div><span class="hint">点击卡片访问系统 · 收藏常用入口</span></div>
      <a-spin :spinning="loading"><section class="system-grid"><article v-for="item in visibleSystems" :key="item.id" class="system-card"><div class="card-glow"></div><div class="card-head"><div class="system-icon" :style="item.icon_url ? { backgroundImage: `url(${item.icon_url})` } : {}">{{ item.name.slice(0, 1) }}</div><a-tag :color="item.status === 'active' ? 'green' : 'orange'">{{ item.status === 'active' ? '运行中' : '维护中' }}</a-tag></div><a :href="item.url" target="_blank" class="system-link"><h3>{{ item.name }} <LinkOutlined /></h3></a><p>{{ item.description || '暂无系统描述' }}</p><div class="meta"><span>负责人：{{ item.owner_name || '未设置' }}</span><span>分组：{{ item.group_name || '未分组' }}</span><span v-if="item.visibility === 'public'" class="meta-public">公开</span></div><div class="card-actions"><button @click.prevent="toggleFavorite(item)"><StarFilled v-if="item.is_favorite" class="star-on"/><StarOutlined v-else/> {{ item.is_favorite ? '已收藏' : '收藏' }}</button><span class="action-separator"></span><button v-if="currentRole === 'admin' || item.owner_name === currentUsername" @click.prevent="openEdit(item)"><EditOutlined /> 编辑</button><button v-if="currentRole === 'admin' || item.owner_name === currentUsername" class="danger-action" @click.prevent="remove(item)"><DeleteOutlined /></button></div></article><div v-if="visibleSystems.length === 0" class="empty"><div>⌁</div><h3>还没有系统入口</h3><p>点击右上角“添加系统”，建立你的第一条运维导航。</p></div></section></a-spin>
      </template>
      <template v-else>
        <div class="users-page">
          <div class="section-heading"><div><span class="eyebrow">ACCESS CONTROL / 权限</span><h2>用户管理</h2></div><a-button @click="view = 'home'">← 返回导航</a-button></div>
          <p class="user-tip">普通用户仅可浏览和收藏；管理员可增删改系统并分配权限。不能修改自己的角色。</p>
          <a-table :data-source="users" :columns="userColumns" :loading="usersLoading" :pagination="{ pageSize: 10, showSizeChanger: false }" row-key="id" size="middle"><template #bodyCell="{ column, record }"><template v-if="column.key === 'role'"><span class="user-role" :class="record.role">{{ record.role === 'admin' ? '管理员' : '普通用户' }}</span></template><template v-else-if="column.key === 'action'"><a-select :value="record.role" size="small" :options="roleOptions" :disabled="record.username === currentUsername" @change="(value: string) => setRole(record, value)"/></template></template></a-table>
        </div>
      </template>
    </main>
    <a-modal v-model:open="modalOpen" :title="editingID ? '编辑系统入口' : '添加系统入口'" ok-text="保存" cancel-text="取消" @ok="save"><a-form layout="vertical"><a-form-item label="系统名称" required><a-input v-model:value="form.name" placeholder="例如：监控平台"/></a-form-item><a-form-item label="访问地址" required><a-input v-model:value="form.url" placeholder="https://..."/></a-form-item><a-form-item label="图标"><a-radio-group v-model:value="iconMode" size="small"><a-radio-button value="text">文字</a-radio-button><a-radio-button value="url">URL</a-radio-button><a-radio-button value="upload">上传</a-radio-button></a-radio-group><div class="icon-field" v-if="iconMode === 'text'"><span class="icon-hint">使用系统名称首字作为图标</span></div><div class="icon-field" v-else-if="iconMode === 'url'"><a-input v-model:value="form.icon_url" placeholder="https://... 图标地址"/></div><div class="icon-field" v-else><a-upload :show-upload-list="false" :custom-request="handleIconUpload" accept="image/*"><a-button :loading="iconUploading">上传图片</a-button></a-upload><img v-if="form.icon_url" :src="form.icon_url" class="icon-preview"/></div></a-form-item><a-form-item label="系统描述"><a-textarea v-model:value="form.description" placeholder="简要说明系统用途"/></a-form-item><a-row :gutter="12"><a-col :span="12"><a-form-item label="分组"><a-auto-complete v-model:value="form.group_name" :options="groupTypeaheadOptions" placeholder="输入或选择分组（例如：客服平台 / 外网）"/></a-form-item></a-col><a-col :span="12"><a-form-item label="负责人"><a-input v-model:value="form.owner_name" placeholder="姓名" :disabled="currentRole !== 'admin'"/></a-form-item></a-col></a-row><a-form-item v-if="currentRole === 'admin'" label="可见范围"><a-select v-model:value="form.visibility" :options="visibilityOptions"/></a-form-item></a-form></a-modal>
  </div>
</template>
