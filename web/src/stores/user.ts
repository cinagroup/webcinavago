import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { auth } from '@/api'

export interface UserInfo {
  id: string
  username: string
  admin: boolean
}

export const useUserStore = defineStore('user', () => {
  const user = ref<UserInfo | null>(null)
  const sessionId = ref<string>(localStorage.getItem('session_id') || '')

  const isLoggedIn = computed(() => !!user.value)
  const isAdmin = computed(() => user.value?.admin ?? false)

  async function login(username: string, password: string) {
    const response = await auth.login(username, password)
    if (response.data.success) {
      sessionId.value = response.data.data.session_id
      user.value = response.data.data.user as UserInfo
      localStorage.setItem('session_id', sessionId.value)
    }
  }

  async function logout() {
    try {
      await auth.logout()
    } finally {
      user.value = null
      sessionId.value = ''
      localStorage.removeItem('session_id')
    }
  }

  async function fetchUser() {
    try {
      const userInfo = await auth.getUser()
      user.value = userInfo as unknown as UserInfo
    } catch {
      user.value = null
    }
  }

  function setSessionId(id: string) {
    sessionId.value = id
    localStorage.setItem('session_id', id)
  }

  function clearSession() {
    user.value = null
    sessionId.value = ''
    localStorage.removeItem('session_id')
  }

  return {
    user,
    sessionId,
    isLoggedIn,
    isAdmin,
    login,
    logout,
    fetchUser,
    setSessionId,
    clearSession,
  }
})
