import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
  },
  {
    path: '/',
    name: 'Layout',
    component: () => import('@/layouts/MainLayout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/Dashboard.vue'),
        meta: { title: '仪表盘' },
      },
      {
        path: 'vms',
        name: 'VMs',
        component: () => import('@/views/VMList.vue'),
        meta: { title: '虚拟机' },
      },
      {
        path: 'vms/:id',
        name: 'VMDetail',
        component: () => import('@/views/VMDetail.vue'),
        meta: { title: '虚拟机详情' },
      },
      {
        path: 'vms/create',
        name: 'CreateVM',
        component: () => import('@/views/CreateVM.vue'),
        meta: { title: '创建虚拟机' },
      },
      {
        path: 'host',
        name: 'Host',
        component: () => import('@/views/HostInfo.vue'),
        meta: { title: '主机信息' },
      },
      {
        path: 'settings',
        name: 'Settings',
        component: () => import('@/views/Settings.vue'),
        meta: { title: '设置' },
      },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('session_id')
  
  if (to.path !== '/login' && !token) {
    next('/login')
  } else if (to.path === '/login' && token) {
    next('/')
  } else {
    next()
  }
})

export default router
