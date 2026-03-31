<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <!-- 统计卡片 -->
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon total">
              <el-icon :size="32"><Monitor /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ vmsStore.vms.length }}</div>
              <div class="stat-label">虚拟机总数</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon running">
              <el-icon :size="32"><VideoPlay /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ vmsStore.runningVMs.length }}</div>
              <div class="stat-label">运行中</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon stopped">
              <el-icon :size="32"><VideoPause /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ vmsStore.stoppedVMs.length }}</div>
              <div class="stat-label">已停止</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon host">
              <el-icon :size="32"><Monitor /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ hostInfo ? '在线' : '离线' }}</div>
              <div class="stat-label">主机状态</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 主机信息 -->
    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>主机信息</span>
              <el-button type="primary" size="small" @click="fetchHostInfo">刷新</el-button>
            </div>
          </template>
          <el-descriptions :column="2" v-if="hostInfo">
            <el-descriptions-item label="操作系统">{{ hostInfo.os }}</el-descriptions-item>
            <el-descriptions-item label="版本">{{ hostInfo.os_version }}</el-descriptions-item>
            <el-descriptions-item label="架构">{{ hostInfo.architecture }}</el-descriptions-item>
            <el-descriptions-item label="VirtualBox">{{ hostInfo.vbox_version }}</el-descriptions-item>
            <el-descriptions-item label="CPU 核心">{{ hostInfo.cpu_count }}</el-descriptions-item>
            <el-descriptions-item label="CPU 频率">{{ hostInfo.cpu_speed }} MHz</el-descriptions-item>
            <el-descriptions-item label="总内存">{{ formatBytes(hostInfo.memory_size) }}</el-descriptions-item>
            <el-descriptions-item label="可用内存">{{ formatBytes(hostInfo.memory_available) }}</el-descriptions-item>
          </el-descriptions>
          <el-empty v-else description="无法获取主机信息" />
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>资源使用</span>
            </div>
          </template>
          <div class="resource-chart">
            <el-progress
              type="dashboard"
              :percentage="memoryUsage"
              :color="memoryColor"
              :format="() => formatBytes(hostInfo?.memory_size || 0 - hostInfo?.memory_available || 0)"
            />
            <div class="chart-label">内存使用</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 虚拟机列表 -->
    <el-card style="margin-top: 20px">
      <template #header>
        <div class="card-header">
          <span>虚拟机列表</span>
          <el-button type="primary" @click="$router.push('/vms/create')">
            <el-icon><Plus /></el-icon>
            新建虚拟机
          </el-button>
        </div>
      </template>

      <el-table :data="vmsStore.vms" v-loading="vmsStore.loading" stripe>
        <el-table-column prop="name" label="名称" min-width="200" />
        <el-table-column prop="os_type_id" label="操作系统" width="150" />
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getStateType(row.state)">{{ getStateText(row.state) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="CPU" width="80">
          <template #default="{ row }">{{ row.cpu_count }} 核</template>
        </el-table-column>
        <el-table-column label="内存" width="100">
          <template #default="{ row }">{{ row.memory_size }} MB</template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="row.state === 'Running'"
              type="warning"
              size="small"
              @click="handlePause(row)"
            >
              暂停
            </el-button>
            <el-button
              v-else-if="row.state === 'Paused'"
              type="success"
              size="small"
              @click="handleResume(row)"
            >
              恢复
            </el-button>
            <el-button
              v-else
              type="success"
              size="small"
              @click="handleStart(row)"
              :disabled="row.state === 'Starting'"
            >
              启动
            </el-button>
            
            <el-button
              type="danger"
              size="small"
              @click="handleStop(row)"
              :disabled="!['Running', 'Paused'].includes(row.state)"
            >
              停止
            </el-button>
            
            <el-button
              type="primary"
              size="small"
              @click="$router.push(`/vms/${row.id}`)"
            >
              详情
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useVMsStore } from '@/stores/vms'
import { host as hostApi } from '@/api'
import { useWebSocket, type VMStateChange } from '@/utils/websocket'
import { ElMessage } from 'element-plus'
import {
  Monitor,
  VideoPlay,
  VideoPause,
  Plus,
} from '@element-plus/icons-vue'

const vmsStore = useVMsStore()
const hostInfo = ref<any>(null)

const memoryUsage = computed(() => {
  if (!hostInfo.value) return 0
  const used = hostInfo.value.memory_size - hostInfo.value.memory_available
  return Math.round((used / hostInfo.value.memory_size) * 100)
})

const memoryColor = computed(() => {
  if (memoryUsage.value > 80) return '#F56C6C'
  if (memoryUsage.value > 60) return '#E6A23C'
  return '#67C23A'
})

const formatBytes = (bytes: number) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const getStateType = (state: string) => {
  const typeMap: Record<string, any> = {
    'Running': 'success',
    'Paused': 'warning',
    'PoweredOff': 'info',
    'Saved': 'warning',
    'Starting': '',
    'Stopping': '',
    'Saving': '',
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
    'Saving': '保存中',
  }
  return textMap[state] || state
}

const fetchHostInfo = async () => {
  try {
    hostInfo.value = await hostApi.getInfo()
  } catch (e: any) {
    ElMessage.error('获取主机信息失败')
  }
}

const handleStart = async (vm: any) => {
  try {
    await vmsStore.startVM(vm.id)
    ElMessage.success('虚拟机启动成功')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handleStop = async (vm: any) => {
  try {
    await vmsStore.stopVM(vm.id)
    ElMessage.success('虚拟机关闭成功')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handlePause = async (vm: any) => {
  try {
    await vmsStore.pauseVM(vm.id)
    ElMessage.success('虚拟机已暂停')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handleResume = async (vm: any) => {
  try {
    await vmsStore.resumeVM(vm.id)
    ElMessage.success('虚拟机已恢复')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

// WebSocket 连接
let wsUnsubscribe: (() => void) | null = null

const handleVMStateChange = (change: VMStateChange) => {
  vmsStore.updateVMState(change.vm_id, change.new_state)
  ElMessage.info(`虚拟机 "${change.name}" 状态变更：${change.old_state} → ${change.new_state}`)
}

onMounted(() => {
  vmsStore.fetchVMs()
  fetchHostInfo()
  
  // 连接 WebSocket
  const ws = useWebSocket()
  wsUnsubscribe = ws.onVMStateChange(handleVMStateChange)
})

onUnmounted(() => {
  if (wsUnsubscribe) {
    wsUnsubscribe()
  }
})
</script>

<style scoped>
.dashboard {
  padding: 0;
}

.stat-card {
  cursor: pointer;
  transition: transform 0.3s;
}

.stat-card:hover {
  transform: translateY(-5px);
}

.stat-content {
  display: flex;
  align-items: center;
  gap: 15px;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.stat-icon.total {
  background: linear-gradient(135deg, #667eea, #764ba2);
}

.stat-icon.running {
  background: linear-gradient(135deg, #11998e, #38ef7d);
}

.stat-icon.stopped {
  background: linear-gradient(135deg, #eb3349, #f45c43);
}

.stat-icon.host {
  background: linear-gradient(135deg, #4facfe, #00f2fe);
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #303133;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 5px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.resource-chart {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px 0;
}

.chart-label {
  margin-top: 10px;
  color: #606266;
}
</style>
