<template>
  <div class="host-info">
    <el-row :gutter="20">
      <!-- 基本信息 -->
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>系统信息</span>
              <el-button type="primary" size="small" @click="fetchHostInfo">刷新</el-button>
            </div>
          </template>
          <el-descriptions :column="1" border v-if="hostInfo">
            <el-descriptions-item label="操作系统">{{ hostInfo.os }}</el-descriptions-item>
            <el-descriptions-item label="版本">{{ hostInfo.os_version }}</el-descriptions-item>
            <el-descriptions-item label="架构">{{ hostInfo.architecture }}</el-descriptions-item>
            <el-descriptions-item label="VirtualBox 版本">{{ hostInfo.vbox_version }}</el-descriptions-item>
            <el-descriptions-item label="VirtualBox 修订版">{{ hostInfo.vbox_revision }}</el-descriptions-item>
          </el-descriptions>
          <el-empty v-else description="无法获取主机信息" />
        </el-card>
      </el-col>

      <!-- CPU 信息 -->
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>CPU 信息</span>
          </template>
          <el-descriptions :column="1" border v-if="hostInfo">
            <el-descriptions-item label="处理器数量">{{ hostInfo.cpu_count }} 核</el-descriptions-item>
            <el-descriptions-item label="处理器频率">{{ hostInfo.cpu_speed }} MHz</el-descriptions-item>
          </el-descriptions>
          <el-empty v-else description="无法获取 CPU 信息" />
        </el-card>
      </el-col>
    </el-row>

    <!-- 内存信息 -->
    <el-card style="margin-top: 20px">
      <template #header>
        <span>内存信息</span>
      </template>
      <el-row :gutter="20" v-if="hostInfo">
        <el-col :span="8">
          <el-progress
            type="dashboard"
            :percentage="memoryUsagePercent"
            :color="memoryColor"
            :format="() => formatBytes(hostInfo.memory_size - hostInfo.memory_available)"
          />
          <div class="progress-label">已使用</div>
        </el-col>
        <el-col :span="8">
          <el-progress
            type="dashboard"
            :percentage="100 - memoryUsagePercent"
            :color="'#67C23A'"
            :format="() => formatBytes(hostInfo.memory_available)"
          />
          <div class="progress-label">可用</div>
        </el-col>
        <el-col :span="8">
          <el-descriptions :column="1" border>
            <el-descriptions-item label="总内存">{{ formatBytes(hostInfo.memory_size) }}</el-descriptions-item>
            <el-descriptions-item label="已使用">{{ formatBytes(hostInfo.memory_size - hostInfo.memory_available) }}</el-descriptions-item>
            <el-descriptions-item label="可用">{{ formatBytes(hostInfo.memory_available) }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
      </el-row>
      <el-empty v-else description="无法获取内存信息" />
    </el-card>

    <!-- 网络接口 -->
    <el-card style="margin-top: 20px">
      <template #header>
        <span>网络接口</span>
      </template>
      <el-table :data="networkInterfaces" stripe v-if="networkInterfaces.length > 0">
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="ip_address" label="IP 地址" />
        <el-table-column prop="netmask" label="子网掩码" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'Up' ? 'success' : 'info'" size="small">
              {{ row.status === 'Up' ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="type" label="类型" />
      </el-table>
      <el-empty v-else description="暂无网络接口信息" />
    </el-card>

    <!-- 存储设备 -->
    <el-card style="margin-top: 20px">
      <template #header>
        <span>存储设备</span>
      </template>
      <el-table :data="hardDisks" stripe v-if="hardDisks.length > 0">
        <el-table-column prop="path" label="路径" />
        <el-table-column prop="filesystem" label="文件系统" />
        <el-table-column label="总大小" width="150">
          <template #default="{ row }">{{ formatBytes(row.size) }}</template>
        </el-table-column>
        <el-table-column label="可用空间" width="150">
          <template #default="{ row }">{{ formatBytes(row.free) }}</template>
        </el-table-column>
        <el-table-column label="使用率" width="150">
          <template #default="{ row }">
            <el-progress
              :percentage="row.usage"
              :color="row.usage > 80 ? '#F56C6C' : row.usage > 60 ? '#E6A23C' : '#67C23A'"
              :stroke-width="10"
            />
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-else description="暂无存储设备信息" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { host as hostApi } from '@/api'
import { ElMessage } from 'element-plus'

const hostInfo = ref<any>(null)
const networkInterfaces = ref<any[]>([])
const hardDisks = ref<any[]>([])

const memoryUsagePercent = computed(() => {
  if (!hostInfo.value) return 0
  const used = hostInfo.value.memory_size - hostInfo.value.memory_available
  return Math.round((used / hostInfo.value.memory_size) * 100)
})

const memoryColor = computed(() => {
  if (memoryUsagePercent.value > 80) return '#F56C6C'
  if (memoryUsagePercent.value > 60) return '#E6A23C'
  return '#67C23A'
})

const formatBytes = (bytes: number) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const fetchHostInfo = async () => {
  try {
    hostInfo.value = await hostApi.getInfo()
    // TODO: 解析网络接口和硬盘信息
    networkInterfaces.value = hostInfo.value.network_interfaces || []
    hardDisks.value = hostInfo.value.hard_disks || []
  } catch (e: any) {
    ElMessage.error('获取主机信息失败')
  }
}

onMounted(() => {
  fetchHostInfo()
})
</script>

<style scoped>
.host-info {
  padding: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.progress-label {
  text-align: center;
  margin-top: 10px;
  color: #606266;
  font-size: 14px;
}
</style>
