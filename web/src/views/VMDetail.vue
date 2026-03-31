<template>
  <div class="vm-detail" v-loading="loading">
    <el-card v-if="vm">
      <template #header>
        <div class="card-header">
          <div class="vm-title">
            <el-icon :size="24"><Monitor /></el-icon>
            <h2>{{ vm.name }}</h2>
            <el-tag :type="getStateType(vm.state)" style="margin-left: 10px">
              {{ getStateText(vm.state) }}
            </el-tag>
          </div>
          <div class="vm-actions">
            <el-button
              v-if="vm.state === 'Running'"
              type="warning"
              @click="handlePause"
            >
              <el-icon><VideoPause /></el-icon>
              暂停
            </el-button>
            <el-button
              v-else-if="vm.state === 'Paused'"
              type="success"
              @click="handleResume"
            >
              <el-icon><VideoPlay /></el-icon>
              恢复
            </el-button>
            <el-button
              v-else
              type="success"
              @click="handleStart"
              :disabled="['Starting', 'Stopping'].includes(vm.state)"
            >
              <el-icon><VideoPlay /></el-icon>
              启动
            </el-button>
            
            <el-button
              type="danger"
              @click="handleStop"
              :disabled="!['Running', 'Paused'].includes(vm.state)"
            >
              <el-icon><SwitchButton /></el-icon>
              停止
            </el-button>
            
            <el-button type="primary" @click="$router.push('/vms')">
              <el-icon><Back /></el-icon>
              返回
            </el-button>
          </div>
        </div>
      </template>

      <el-tabs v-model="activeTab" type="border-card">
        <!-- 基本信息 -->
        <el-tab-pane label="基本信息" name="basic">
          <el-descriptions :column="2" border>
            <el-descriptions-item label="虚拟机 ID">{{ vm.id }}</el-descriptions-item>
            <el-descriptions-item label="名称">{{ vm.name }}</el-descriptions-item>
            <el-descriptions-item label="操作系统">{{ vm.os_type_id }}</el-descriptions-item>
            <el-descriptions-item label="状态">
              <el-tag :type="getStateType(vm.state)">{{ getStateText(vm.state) }}</el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="CPU">{{ vm.cpu_count }} 核</el-descriptions-item>
            <el-descriptions-item label="CPU 执行上限">{{ vm.cpu_execution_cap }}%</el-descriptions-item>
            <el-descriptions-item label="内存">{{ vm.memory_size }} MB</el-descriptions-item>
            <el-descriptions-item label="显存">{{ vm.vram_size }} MB</el-descriptions-item>
            <el-descriptions-item label="客户机增强">
              {{ vm.guest_additions || '未安装' }}
            </el-descriptions-item>
            <el-descriptions-item label="状态变化时间">
              {{ formatTime(vm.state_change_time) }}
            </el-descriptions-item>
          </el-descriptions>
        </el-tab-pane>

        <!-- 网络配置 -->
        <el-tab-pane label="网络配置" name="network">
          <el-table :data="vm.network_adapters" stripe>
            <el-table-column prop="slot" label="插槽" width="80" />
            <el-table-column label="启用" width="80">
              <template #default="{ row }">
                <el-tag :type="row.enabled ? 'success' : 'info'" size="small">
                  {{ row.enabled ? '是' : '否' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="type" label="适配器类型" />
            <el-table-column label="连接方式">
              <template #default="{ row }">
                {{ getAttachmentText(row.attachment) }}
              </template>
            </el-table-column>
            <el-table-column prop="mac_address" label="MAC 地址" width="180" />
            <el-table-column label="网线连接" width="100">
              <template #default="{ row }">
                <el-tag :type="row.cable_connected ? 'success' : 'info'" size="small">
                  {{ row.cable_connected ? '已连接' : '未连接' }}
                </el-tag>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <!-- 存储配置 -->
        <el-tab-pane label="存储配置" name="storage">
          <el-empty v-if="!vm.hard_disks || vm.hard_disks.length === 0" description="暂无硬盘" />
          <el-table v-else :data="vm.hard_disks" stripe>
            <el-table-column prop="location" label="位置" />
            <el-table-column prop="format" label="格式" width="100" />
            <el-table-column label="大小" width="150">
              <template #default="{ row }">{{ formatBytes(row.size) }}</template>
            </el-table-column>
            <el-table-column prop="type" label="类型" width="120" />
          </el-table>
        </el-tab-pane>

        <!-- 快照 -->
        <el-tab-pane label="快照" name="snapshots">
          <div class="snapshot-actions">
            <el-button type="primary" @click="showCreateSnapshot = true">
              <el-icon><Camera /></el-icon>
              创建快照
            </el-button>
          </div>
          <el-tree
            v-if="snapshots.length > 0"
            :data="snapshots"
            node-key="id"
            default-expand-all
          >
            <template #default="{ data }">
              <div class="snapshot-node">
                <span>{{ data.name }}</span>
                <span class="snapshot-time">{{ formatTime(data.timestamp) }}</span>
                <div class="snapshot-actions">
                  <el-button type="primary" size="small" @click="handleRestoreSnapshot(data)">
                    恢复
                  </el-button>
                  <el-button type="danger" size="small" @click="handleDeleteSnapshot(data)">
                    删除
                  </el-button>
                </div>
              </div>
            </template>
          </el-tree>
          <el-empty v-else description="暂无快照" />
        </el-tab-pane>

        <!-- 组 -->
        <el-tab-pane label="组" name="groups">
          <div class="groups-list">
            <el-tag
              v-for="group in vm.groups"
              :key="group"
              style="margin-right: 10px"
            >
              {{ group }}
            </el-tag>
            <el-tag v-if="!vm.groups || vm.groups.length === 0" type="info">
              未分组
            </el-tag>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 创建快照对话框 -->
    <el-dialog
      v-model="showCreateSnapshot"
      title="创建快照"
      width="400px"
    >
      <el-form :model="snapshotForm" label-width="80px">
        <el-form-item label="名称" required>
          <el-input v-model="snapshotForm.name" placeholder="快照名称" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input
            v-model="snapshotForm.description"
            type="textarea"
            placeholder="快照描述（可选）"
            :rows="3"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateSnapshot = false">取消</el-button>
        <el-button type="primary" @click="handleCreateSnapshot" :loading="creatingSnapshot">
          确定
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useVMsStore, type VM, type Snapshot } from '@/stores/vms'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Monitor,
  VideoPlay,
  VideoPause,
  SwitchButton,
  Back,
  Camera,
} from '@element-plus/icons-vue'

const route = useRoute()
const vmsStore = useVMsStore()

const loading = ref(true)
const vm = ref<VM | null>(null)
const activeTab = ref('basic')
const snapshots = ref<Snapshot[]>([])
const showCreateSnapshot = ref(false)
const creatingSnapshot = ref(false)

const snapshotForm = reactive({
  name: '',
  description: '',
})

const getStateType = (state: string) => {
  const typeMap: Record<string, any> = {
    'Running': 'success',
    'Paused': 'warning',
    'PoweredOff': 'info',
    'Saved': 'warning',
  }
  return typeMap[state] || 'info'
}

const getStateText = (state: string) => {
  const textMap: Record<string, string> = {
    'Running': '运行中',
    'Paused': '已暂停',
    'PoweredOff': '已关闭',
    'Saved': '已保存',
    'Starting': '启动中',
    'Stopping': '停止中',
  }
  return textMap[state] || state
}

const getAttachmentText = (attachment: string) => {
  const textMap: Record<string, string> = {
    'Null': '未连接',
    'NAT': 'NAT',
    'Bridged': '桥接',
    'Internal': '内部网络',
    'HostOnly': '仅主机',
    'NATNetwork': 'NAT 网络',
  }
  return textMap[attachment] || attachment
}

const formatTime = (timeStr: string) => {
  if (!timeStr) return '-'
  const date = new Date(timeStr)
  return date.toLocaleString('zh-CN')
}

const formatBytes = (bytes: number) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const fetchVM = async () => {
  loading.value = true
  try {
    const vmResult = await vmsStore.fetchVM(route.params.id as string)
    vm.value = vmResult as any
    const snapshotResult = await vmsStore.fetchSnapshots(route.params.id as string)
    snapshots.value = Array.isArray(snapshotResult) ? snapshotResult : []
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}

const handleStart = async () => {
  try {
    await vmsStore.startVM(vm.value!.id)
    ElMessage.success('虚拟机启动成功')
    fetchVM()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handleStop = async () => {
  try {
    await vmsStore.stopVM(vm.value!.id)
    ElMessage.success('虚拟机关闭成功')
    fetchVM()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handlePause = async () => {
  try {
    await vmsStore.pauseVM(vm.value!.id)
    ElMessage.success('虚拟机已暂停')
    fetchVM()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handleResume = async () => {
  try {
    await vmsStore.resumeVM(vm.value!.id)
    ElMessage.success('虚拟机已恢复')
    fetchVM()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handleCreateSnapshot = async () => {
  if (!snapshotForm.name) {
    ElMessage.warning('请输入快照名称')
    return
  }

  creatingSnapshot.value = true
  try {
    await vmsStore.createSnapshot(vm.value!.id, snapshotForm.name, snapshotForm.description)
    ElMessage.success('快照创建成功')
    showCreateSnapshot.value = false
    snapshotForm.name = ''
    snapshotForm.description = ''
    fetchVM()
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    creatingSnapshot.value = false
  }
}

const handleRestoreSnapshot = async (snapshot: Snapshot) => {
  try {
    await ElMessageBox.confirm(`确定要恢复到快照 "${snapshot.name}" 吗？`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await vmsStore.restoreSnapshot(vm.value!.id, snapshot.id)
    ElMessage.success('快照恢复成功')
    fetchVM()
  } catch (e: any) {
    if (e !== 'cancel') {
      ElMessage.error(e.message)
    }
  }
}

const handleDeleteSnapshot = async (snapshot: Snapshot) => {
  try {
    await ElMessageBox.confirm(`确定要删除快照 "${snapshot.name}" 吗？`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await vmsStore.deleteSnapshot(vm.value!.id, snapshot.id)
    ElMessage.success('快照删除成功')
    fetchVM()
  } catch (e: any) {
    if (e !== 'cancel') {
      ElMessage.error(e.message)
    }
  }
}

onMounted(() => {
  fetchVM()
})
</script>

<style scoped>
.vm-detail {
  padding: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.vm-title {
  display: flex;
  align-items: center;
  gap: 10px;
}

.vm-title h2 {
  margin: 0;
  font-size: 20px;
}

.vm-actions {
  display: flex;
  gap: 10px;
}

.snapshot-actions {
  margin-bottom: 15px;
}

.snapshot-node {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
}

.snapshot-time {
  color: #909399;
  font-size: 12px;
  margin: 0 15px;
}

.groups-list {
  padding: 10px 0;
}
</style>
