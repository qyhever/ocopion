import { createRouter, createWebHistory } from 'vue-router'
import type { RouteLocationNormalized } from 'vue-router'
import { useUserStore } from '@/stores/user'
import LoginView from '../views/LoginView.vue'
import BasicLayout from '../layouts/BasicLayout.vue'

const HOME_PATH = '/home'
const LOGIN_PATH = '/signin'

declare module 'vue-router' {
  interface RouteMeta {
    authKey?: string
    activeMenu?: string
  }
}

const basicRoutes = [
  {
    path: '/speedtest',
    name: 'speedtest',
    component: () => import('../views/speedtest/SpeedtestView.vue'),
    meta: { title: 'VPS 测速' },
  },
  {
    path: '/txt-video',
    name: 'txt-video',
    component: () => import('../views/txt-video/TxtVideoView.vue'),
    meta: { title: '文案转视频' },
  },
  {
    path: '/cloudflare/speed-test',
    name: 'cloudflare-speed-test',
    component: () => import('../views/cloudflare/SpeedTestView.vue'),
    meta: { title: 'Cloudflare 优选' },
  },
  {
    path: HOME_PATH,
    name: 'home',
    component: () => import('../views/HomeView.vue'),
  },
  {
    path: '/attach/simple-upload',
    name: 'simple-upload',
    component: () => import('../views/attach/SimpleUploadView.vue'),
    meta: {
      title: '常规上传',
    },
  },
  {
    path: '/attach/chunk-upload',
    name: 'chunk-upload',
    component: () => import('../views/attach/ChunkUploadView.vue'),
    meta: {
      title: '分片上传',
    },
  },
  {
    path: '/mail/send',
    name: 'mail-send',
    component: () => import('../views/mail/SendMail.vue'),
    meta: {
      title: '发送邮件',
    },
  },
  {
    path: '/notification/tg',
    name: 'telegram-send',
    component: () => import('../views/telegram/SendTelegram.vue'),
    meta: {
      title: '发送Telegram消息',
    },
  },
  {
    path: '/project-manage',
    name: 'project-manage',
    component: () => import('../views/project-manage/ProjectManageView.vue'),
    meta: {
      title: '项目管理',
    },
  },
  {
    path: '/project-manage/add',
    name: 'project-manage-add',
    component: () => import('../views/project-manage/ProjectAddOrEditView.vue'),
    props: { isCreate: true },
    meta: {
      title: '新增项目',
    },
  },
  {
    path: '/project-manage/edit',
    name: 'project-manage-edit',
    component: () => import('../views/project-manage/ProjectAddOrEditView.vue'),
    props: (route: RouteLocationNormalized) => {
      const id = route.query.id
      const projectId = typeof id === 'string' && /^\d+$/.test(id) ? Number(id) : NaN
      return { projectId: Number.isSafeInteger(projectId) && projectId > 0 ? projectId : undefined }
    },
    meta: {
      title: '编辑项目',
    },
  },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      redirect: HOME_PATH,
    },
    {
      path: LOGIN_PATH,
      name: 'signin',
      component: LoginView,
    },
    {
      path: '/',
      component: BasicLayout,
      children: basicRoutes,
    },
    {
      path: '/forbidden',
      component: () => import('@/views/result/ForbiddenView.vue'),
    },
    {
      path: '/notfound',
      component: () => import('@/views/result/NotfoundView.vue'),
    },
    {
      path: '/:pathMatch(.*)*',
      component: () => import('@/views/result/NotfoundView.vue'),
    },
    {
      path: '/about',
      name: 'about',
      // route level code-splitting
      // this generates a separate chunk (About.[hash].js) for this route
      // which is lazy-loaded when the route is visited.
      component: () => import('../views/AboutView.vue'),
    },
  ],
})

// 仅允许已注册的站内页面，避免外部地址、登录页和兜底 404。
export function getLoginRedirect(value: unknown): string {
  if (typeof value !== 'string' || !value.startsWith('/') || /^\/\/|[\\\s]/.test(value)) {
    return HOME_PATH
  }
  const target = router.resolve(value)
  if (
    !target.matched.length ||
    target.matched.some(
      (record) =>
        [LOGIN_PATH, '/notfound'].includes(record.path) || record.path.includes(':pathMatch'),
    )
  ) {
    return HOME_PATH
  }
  return target.fullPath
}

router.beforeEach(async (to) => {
  const userStore = useUserStore()
  const isLoginPage = to.name === 'signin' || to.path === LOGIN_PATH
  const loginTarget = {
    path: LOGIN_PATH,
    query: to.fullPath === HOME_PATH ? undefined : { redirect: to.fullPath },
  }

  if (!userStore.accessToken) return isLoginPage ? true : loginTarget

  if (!userStore.userInfo) {
    try {
      await userStore.fetchUserInfo()
    } catch {
      // 请求层在认证失败时清理会话；网络异常保留 Token 并中止导航。
      if (!userStore.accessToken) return isLoginPage ? true : loginTarget
      return false
    }
  }

  if (!userStore.accessToken) return isLoginPage ? true : loginTarget
  return isLoginPage ? getLoginRedirect(to.query.redirect) : true
})

export const getActive = (maxLevel = 3): string => {
  // 非组件内调用必须通过Router实例获取当前路由
  const route = router.currentRoute.value

  if (!route.path) {
    return ''
  }
  if (route.meta?.activeMenu) {
    return route.meta.activeMenu
  }
  const ret = route.path
    .split('/')
    .filter((_item: string, index: number) => index <= maxLevel && index > 0)
    .map((item: string) => `/${item}`)
    .join('')

  return ret
}

export default router
