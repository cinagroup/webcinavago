<template>
  <div class="vm-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>虚拟机管理</span>
          <div class="header-actions">
            <el-input
              v-model="searchText"
              placeholder="搜索虚拟机..."
              :prefix-icon="Search"
              style="width: 200px"
              clearable
            />
            <el-button type="primary" @click="$router.push('/vms/create')">
              <el-icon><Plus /></el-icon>
              新建虚拟机
            </el-button>
          </div>
        </div>
      </template>

      <!-- 视图切换 -->
      <div class="view-toggle">
        <el-radio-group v-model="viewMode" size="small">
          <el-radio-button label="list">
            <el-icon><List /></el-icon>
            列表
          </el-radio-button>
          <el-radio-button label="grid">
            <el-icon><Grid /></el-icon>
            网格
          </el-radio-button>
        </el-radio-group>
      </div>

      <!-- 列表视图 -->
      <el-table
        v-if="viewMode === 'list'"
        :data="filteredVMs"
        v-loading="vmsStore.loading"
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="name" label="名称" min-width="200">
          <template #default="{ row }">
            <el-link type="primary" @click="viewDetail(row.id)">{{ row.name }}</el-link>
          </template>
        </el-table-column>
        <el-table-column prop="os_type_id" label="操作系统" width="150" />
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getStateType(row.state)" size="small">
              {{ getStateText(row.state) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="CPU" width="80">
          <template #default="{ row }">{{ row.cpu_count }} 核</template>
        </el-table-column>
        <el-table-column label="内存" width="100">
          <template #default="{ row }">{{ row.memory_size }} MB</template>
        </el-table-column>
        <el-table-column label="组" width="150">
          <template #default="{ row }">
            <el-tag
              v-for="group in row.groups"
              :key="group"
              size="small"
              style="margin-right: 5px"
            >
              {{ group }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="320" fixed="right">
          <template #default="{ row }">
            <el-button-group>
              <el-button
                v-if="row.state === 'Running'"
                type="warning"
                size="small"
                @click="handlePause(row)"
              >
                <el-icon><VideoPause /></el-icon>
              </el-button>
              <el-button
                v-else-if="row.state === 'Paused'"
                type="success"
                size="small"
                @click="handleResume(row)"
              >
                <el-icon><VideoPlay /></el-icon>
              </el-button>
              <el-button
                v-else
                type="success"
                size="small"
                @click="handleStart(row)"
                :disabled="['Starting', 'Stopping'].includes(row.state)"
              >
                <el-icon><VideoPlay /></el-icon>
              </el-button>
              
              <el-button
                type="danger"
                size="small"
                @click="handleStop(row)"
                :disabled="!['Running', 'Paused'].includes(row.state)"
              >
                <el-icon><SwitchButton /></el-icon>
              </el-button>
              
              <el-button
                type="primary"
                size="small"
                @click="viewDetail(row.id)"
              >
                <el-icon><View /></el-icon>
              </el-button>
            </el-button-group>
          </template>
        </el-table-column>
      </el-table>

      <!-- 网格视图 -->
      <div v-else class="grid-view">
        <el-row :gutter="20">
          <el-col
            v-for="vm in filteredVMs"
            :key="vm.id"
            :xs="24"
            :sm="12"
            :md="8"
            :lg="6"
          >
            <el-card class="vm-card" :class="{ 'vm-running': vm.state === 'Running' }">
              <div class="vm-card-header">
                <div class="vm-status">
                  <el-tag :type="getStateType(vm.state)" size="small">
                    {{ getStateText(vm.state) }}
                  </el-tag>
                </div>
                <el-dropdown>
                  <el-icon class="more-btn"><MoreFilled /></el-icon>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item @click="viewDetail(vm.id)">详情</el-dropdown-item>
                      <el-dropdown-item @click="handleClone(vm)">克隆</el-dropdown-item>
                      <el-dropdown-item divided @click="handleDelete(vm)">删除</el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
              
              <div class="vm-card-body">
                <div class="vm-name">{{ vm.name }}</div>
                <div class="vm-os">{{ vm.os_type_id }}</div>
                <div class="vm-specs">
                  <span><el-icon><Cpu /></el-icon> {{ vm.cpu_count }} 核</span>
                  <span><el-icon><Monitor /></el-icon> {{ vm.memory_size }} MB</span>
                </div>
              </div>
              
              <div class="vm-card-actions">
                <el-button
                  v-if="vm.state === 'Running'"
                  type="warning"
                  size="small"
                  @click="handlePause(vm)"
                >
                  暂停
                </el-button>
                <el-button
                  v-else-if="vm.state === 'Paused'"
                  type="success"
                  size="small"
                  @click="handleResume(vm)"
                >
                  恢复
                </el-button>
                <el-button
                  v-else
                  type="success"
                  size="small"
                  @click="handleStart(vm)"
                  :disabled="['Starting', 'Stopping'].includes(vm.state)"
                >
                  启动
                </el-button>
                
                <el-button
                  type="danger"
                  size="small"
                  @click="handleStop(vm)"
                  :disabled="!['Running', 'Paused'].includes(vm.state)"
                >
                  停止
                </el-button>
              </div>
            </el-card>
          </el-col>
        </el-row>
      </div>

      <!-- 批量操作 -->
      <div v-if="selectedVMs.length > 0" class="batch-actions">
        <span>已选择 {{ selectedVMs.length }} 个虚拟机</span>
        <el-button type="success" size="small" @click="batchStart">批量启动</el-button>
        <el-button type="danger" size="small" @click="batchStop">批量停止</el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useVMsStore, type VM } from '@/stores/vms'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Search,
  Plus,
  List,
  Grid,
  VideoPlay,
  VideoPause,
  SwitchButton,
  View,
  MoreFilled,
  Cpu,
} from '@element-plus/icons-vue'

const router = useRouter()
const vmsStore = useVMsStore()

const viewMode = ref<'list' | 'grid'>('list')
const searchText = ref('')
const selectedVMs = ref<VM[]>([])

const filteredVMs = computed(() => {
  if (!searchText.value) return vmsStore.vms
  return vmsStore.vms.filter(vm =>
    vm.name.toLowerCase().includes(searchText.value.toLowerCase()) ||
    vm.os_type_id?.toLowerCase().includes(searchText.value.toLowerCase())
  )
})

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

const handleSelectionChange = (selection: VM[]) => {
  selectedVMs.value = selection
}

const viewDetail = (id: string) => {
  router.push(`/vms/${id}`)
}

const handleStart = async (vm: VM) => {
  try {
    await vmsStore.startVM(vm.id)
    ElMessage.success('虚拟机启动成功')
    vmsStore.fetchVMs()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handleStop = async (vm: VM) => {
  try {
    await vmsStore.stopVM(vm.id)
    ElMessage.success('虚拟机关闭成功')
    vmsStore.fetchVMs()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handlePause = async (vm: VM) => {
  try {
    await vmsStore.pauseVM(vm.id)
    ElMessage.success('虚拟机已暂停')
    vmsStore.fetchVMs()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handleResume = async (vm: VM) => {
  try {
    await vmsStore.resumeVM(vm.id)
    ElMessage.success('虚拟机已恢复')
    vmsStore.fetchVMs()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const handleClone = (_vm: VM) => {
  ElMessage.info('克隆功能开发中')
}

const handleDelete = async (vm: VM) => {
  try {
    await ElMessageBox.confirm(`确定要删除虚拟机 "${vm.name}" 吗？`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })
    await vmsStore.deleteVM(vm.id)
    ElMessage.success('删除成功')
  } catch (e: any) {
    if (e !== 'cancel') {
      ElMessage.error(e.message)
    }
  }
}

const batchStart = async () => {
  try {
    for (const vm of selectedVMs.value) {
      await vmsStore.startVM(vm.id)
    }
    ElMessage.success(`已启动 ${selectedVMs.value.length} 个虚拟机`)
    vmsStore.fetchVMs()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const batchStop = async () => {
  try {
    for (const vmItem of selectedVMs.value) {
      await vmsStore.stopVM(vmItem.id)
    }
    ElMessage.success(`已停止 ${selectedVMs.value.length} 个虚拟机`)
    vmsStore.fetchVMs()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

onMounted(() => {
  vmsStore.fetchVMs()
})
</script>

<style scoped>
.vm-list {
  padding: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 10px;
  align-items: center;
}

.view-toggle {
  margin-bottom: 15px;
}

.grid-view {
  padding: 10px 0;
}

.vm-card {
  margin-bottom: 20px;
  transition: all 0.3s;
}

.vm-card:hover {
  transform: translateY(-3px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.vm-card.vm-running {
  border-left: 3px solid #67C23A;
}

.vm-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.more-btn {
  font-size: 18px;
  cursor: pointer;
  color: #909399;
}

.more-btn:hover {
  color: #409EFF;
}

.vm-card-body {
  margin-bottom: 15px;
}

.vm-name {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 5px;
}

.vm-os {
  font-size: 13px;
  color: #909399;
  margin-bottom: 10px;
}

.vm-specs {
  display: flex;
  gap: 15px;
  font-size: 13px;
  color: #606266;
}

.vm-specs span {
  display: flex;
  align-items: center;
  gap: 5px;
}

.vm-card-actions {
  display: flex;
  gap: 10px;
  padding-top: 15px;
  border-top: 1px solid #EBEEF5;
}

.batch-actions {
  margin-top: 15px;
  padding: 10px 15px;
  background-color: #F5F7FA;
  border-radius: 4px;
  display: flex;
  align-items: center;
  gap: 10px;
}
</style>
