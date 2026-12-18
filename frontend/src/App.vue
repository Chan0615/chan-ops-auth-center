<template>
  <main class="shell">
    <header><div class="brand"><b>CO</b><span><strong>CHAN OPS</strong><small>AUTH CENTER / CONTROL PLANE</small></span></div><i>PROJECT FIRST / SYSTEM READY</i></header>
    <section v-if="loading" class="state"><p class="eyebrow">SESSION CHECK</p><h1>正在检查<br /><em>登录状态。</em></h1></section>
    <section v-else-if="!user" class="state"><p class="eyebrow">AUTHENTICATION REQUIRED</p><h1>先登录，<br /><em>再进入控制台。</em></h1><p>认证中心使用 Chan Ops SSO 统一登录，LDAP 账号由 SSO 服务验证。</p><a class="login-button" :href="loginURL">前往统一登录 <b>↗</b></a></section>
    <template v-else>
      <section class="hero"><div><p>IDENTITY / ACCESS / AUDIT</p><h1>权限边界，<em>清晰可见。</em></h1><span>欢迎，{{ user.display_name || user.username }}。统一管理用户、角色、菜单、项目与 SSO 客户端。</span></div><button class="logout" @click="logout">退出登录</button></section>
      <section class="grid"><article v-for="item in items" :key="item.code"><small>{{ item.code }}</small><h2>{{ item.title }}</h2><p>{{ item.text }}</p><b>↗</b></article></section>
    </template>
    <footer>CHAN-OPS / AUTH CENTER <span>{{ user ? 'SESSION ACTIVE · LDAP VERIFIED' : '统一身份认证入口' }}</span></footer>
  </main>
</template>
<script setup lang="ts">
import { onMounted, ref } from 'vue'

type User = { username: string; display_name: string; email: string }
const user = ref<User | null>(null)
const loading = ref(true)
const loginURL = 'http://localhost:18083/?return_to=' + encodeURIComponent('http://localhost:18081/')
const items = [
  { code: '01', title: 'Projects', text: '接入项目、状态与授权边界。' },
  { code: '02', title: 'Identity', text: '用户、角色和项目成员关系。' },
  { code: '03', title: 'SSO Clients', text: 'OIDC 客户端与回调地址。' },
  { code: '04', title: 'Audit', text: '关键变更与访问行为留痕。' },
]
onMounted(async () => {
  try {
    const response = await fetch('http://localhost:18082/api/auth/me', { credentials: 'include' })
    if (response.ok) user.value = await response.json()
  } finally { loading.value = false }
})
async function logout() {
  await fetch('http://localhost:18082/api/auth/logout', { method: 'POST', credentials: 'include' })
  user.value = null
}
</script>
<style>
:global(*){box-sizing:border-box}:global(body){margin:0;background:#f2efe8;color:#17201d;font-family:Inter,ui-sans-serif,system-ui,sans-serif}.shell{max-width:1180px;margin:auto;padding:28px 34px}.shell header,footer{display:flex;justify-content:space-between;align-items:center;border-bottom:1px solid #b9b7ad;padding-bottom:18px}.brand{display:flex;gap:12px;align-items:center}.brand>b{display:grid;place-items:center;width:42px;height:42px;background:#f4512d;color:#fff;border:2px solid #17201d;box-shadow:3px 3px #17201d}.brand strong,.brand small{display:block}.brand strong{letter-spacing:.12em}.brand small,.shell header>i,footer{font:10px ui-monospace,monospace;letter-spacing:.1em;color:#77766e}.state{padding:110px 0 150px;max-width:760px}.eyebrow,.hero>div>p,article small{color:#f4512d;font:11px ui-monospace,monospace;letter-spacing:.12em}.state h1,.hero h1{font-size:clamp(48px,8vw,94px);line-height:.92;letter-spacing:-.07em;margin:18px 0 24px}.state em,.hero em{font-style:normal;color:#f4512d}.state>p:not(.eyebrow){font-size:19px;color:#5d625b;line-height:1.6;max-width:560px}.login-button,.logout{display:inline-flex;justify-content:space-between;align-items:center;margin-top:28px;min-width:220px;padding:15px 18px;border:2px solid #17201d;background:#f4512d;color:#fff;text-decoration:none;font-weight:800;cursor:pointer}.login-button b{font-size:20px}.hero{display:flex;justify-content:space-between;align-items:end;padding:90px 0 70px;border-bottom:1px solid #b9b7ad}.hero>div>span{font-size:20px;color:#5d625b}.logout{margin:0;background:transparent;color:#17201d;min-width:auto}.grid{display:grid;grid-template-columns:repeat(4,1fr);gap:14px;padding:28px 0 90px}.grid article{position:relative;min-height:210px;background:#fff;border:1px solid #b9b7ad;padding:22px;transition:.2s}.grid article:hover{transform:translate(-3px,-3px);box-shadow:5px 5px #f4512d}.grid h2{margin-top:52px}.grid p{color:#6a6d67;line-height:1.5}.grid article>b{position:absolute;right:20px;bottom:17px;font-size:24px}footer{border-top:1px solid #b9b7ad;border-bottom:0;padding-top:18px}@media(max-width:760px){.shell{padding:20px}.grid{grid-template-columns:1fr 1fr}.shell header>i{display:none}.hero{display:block}.logout{margin-top:28px}}@media(max-width:480px){.grid{grid-template-columns:1fr}}
</style>
