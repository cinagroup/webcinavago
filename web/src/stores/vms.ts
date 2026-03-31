import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { vms as vmsApi, snapshots as snapshotsApi } from '@/api'

export interface VM {
  id: string
  name: string
  description: string
  os_type: string
  os_type_id: string
  state: string
  state_change_time: string
  memory_size: number
  vram_size: number
  cpu_count: number
  cpu_execution_cap: number
  hard_disks: any[]
  network_adapters: any[]
  snapshots: any[]
  groups: string[]
  guest_additions: string
}

export interface Snapshot {
  id: string
  name: string
  description: string
  timestamp: string
  children: Snapshot[]
}

export const useVMsStore = defineStore('vms', () => {
  const vms = ref<VM[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  const runningVMs = computed(() =>
    vms.value.filter(vm => vm.state === 'Running')
  )

  const stoppedVMs = computed(() =>
    vms.value.filter(vm => vm.state === 'PoweredOff')
  )

  async function fetchVMs() {
    loading.value = true
    error.value = null
    try {
      const result = await vmsApi.list()
      vms.value = Array.isArray(result) ? result : []
    } catch (e: any) {
      error.value = e.message
    } finally {
      loading.value = false
    }
  }

  async function fetchVM(id: string): Promise<VM> {
    const result = await vmsApi.get(id)
    return result as unknown as VM
  }

  async function createVM(config: any) {
    return await vmsApi.create(config)
  }

  async function deleteVM(id: string, removeFiles?: boolean) {
    await vmsApi.delete(id, removeFiles)
    vms.value = vms.value.filter(vm => vm.id !== id)
  }

  async function startVM(id: string) {
    await vmsApi.start(id)
    const vm = vms.value.find(v => v.id === id)
    if (vm) {
      vm.state = 'Starting'
    }
  }

  async function stopVM(id: string, force?: boolean) {
    await vmsApi.stop(id, force)
    const vm = vms.value.find(v => v.id === id)
    if (vm) {
      vm.state = 'Stopping'
    }
  }

  async function pauseVM(id: string) {
    await vmsApi.pause(id)
    const vm = vms.value.find(v => v.id === id)
    if (vm) {
      vm.state = 'Paused'
    }
  }

  async function resumeVM(id: string) {
    await vmsApi.resume(id)
    const vm = vms.value.find(v => v.id === id)
    if (vm) {
      vm.state = 'Running'
    }
  }

  async function saveVM(id: string) {
    await vmsApi.save(id)
    const vm = vms.value.find(v => v.id === id)
    if (vm) {
      vm.state = 'Saving'
    }
  }

  async function resetVM(id: string) {
    await vmsApi.reset(id)
  }

  async function fetchSnapshots(vmId: string) {
    return await snapshotsApi.list(vmId)
  }

  async function createSnapshot(vmId: string, name: string, description: string) {
    return await snapshotsApi.create(vmId, name, description)
  }

  async function deleteSnapshot(vmId: string, snapshotId: string) {
    await snapshotsApi.delete(vmId, snapshotId)
  }

  async function restoreSnapshot(vmId: string, snapshotId: string) {
    await snapshotsApi.restore(vmId, snapshotId)
  }

  function updateVMState(id: string, state: string) {
    const vm = vms.value.find(v => v.id === id)
    if (vm) {
      vm.state = state
    }
  }

  return {
    vms,
    loading,
    error,
    runningVMs,
    stoppedVMs,
    fetchVMs,
    fetchVM,
    createVM,
    deleteVM,
    startVM,
    stopVM,
    pauseVM,
    resumeVM,
    saveVM,
    resetVM,
    fetchSnapshots,
    createSnapshot,
    deleteSnapshot,
    restoreSnapshot,
    updateVMState,
  }
})
