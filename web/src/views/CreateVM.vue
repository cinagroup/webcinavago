<template>
  <div class="create-vm">
    <el-card>
      <template #header>
        <div class="card-header">
          <h2>创建虚拟机</h2>
          <el-button @click="$router.push('/vms')">
            <el-icon><Back /></el-icon>
            返回
          </el-button>
        </div>
      </template>

      <el-steps :active="currentStep" finish-status="success" align-center>
        <el-step title="基本信息" />
        <el-step title="操作系统" />
        <el-step title="硬件配置" />
        <el-step title="硬盘配置" />
        <el-step title="网络配置" />
        <el-step title="确认创建" />
      </el-steps>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="120px"
        style="margin-top: 30px"
      >
        <!-- 步骤 1: 基本信息 -->
        <el-form-item
          v-show="currentStep === 0"
          label="虚拟机名称"
          prop="name"
          required
        >
          <el-input
            v-model="form.name"
            placeholder="请输入虚拟机名称"
            style="width: 400px"
          />
          <div class="form-tip">给虚拟机起一个容易识别的名字</div>
        </el-form-item>

        <!-- 步骤 2: 操作系统 -->
        <el-form-item
          v-show="currentStep === 1"
          label="操作系统类型"
          prop="os_type_id"
          required
        >
          <el-select
            v-model="form.os_type_id"
            placeholder="请选择操作系统"
            filterable
            style="width: 400px"
            @change="handleOSTypeChange"
          >
            <el-option
              v-for="os in osTypes"
              :key="os.id"
              :label="`${os.description} (${os.family_desc})`"
              :value="os.id"
            />
          </el-select>
          <div class="form-tip" v-if="selectedOS">
            推荐配置：{{ selectedOS.recommended_ram }} MB 内存，{{ formatBytes(selectedOS.recommended_hdd) }} 硬盘
          </div>
        </el-form-item>

        <!-- 步骤 3: 硬件配置 -->
        <el-form-item
          v-show="currentStep === 2"
          label="内存大小"
          prop="memory_size"
          required
        >
          <el-input-number
            v-model="form.memory_size"
            :min="4"
            :max="1048576"
            :step="128"
            style="width: 200px"
          />
          <span style="margin-left: 10px">MB</span>
          <div class="form-tip">
            推荐值：{{ selectedOS?.recommended_ram || 512 }} MB
          </div>
        </el-form-item>

        <el-form-item
          v-show="currentStep === 2"
          label="处理器数量"
          prop="cpu_count"
          required
        >
          <el-input-number
            v-model="form.cpu_count"
            :min="1"
            :max="32"
            :step="1"
            style="width: 200px"
          />
          <span style="margin-left: 10px">核</span>
        </el-form-item>

        <el-form-item
          v-show="currentStep === 2"
          label="显存大小"
          prop="vram_size"
        >
          <el-input-number
            v-model="form.vram_size"
            :min="4"
            :max="256"
            :step="4"
            style="width: 200px"
          />
          <span style="margin-left: 10px">MB</span>
        </el-form-item>

        <!-- 步骤 4: 硬盘配置 -->
        <el-form-item
          v-show="currentStep === 3"
          label="硬盘配置"
          prop="hard_disk_size"
        >
          <el-radio-group v-model="hardDiskMode">
            <el-radio label="create">创建新硬盘</el-radio>
            <el-radio label="existing">使用现有硬盘</el-radio>
            <el-radio label="none">不添加硬盘</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item
          v-show="currentStep === 3 && hardDiskMode === 'create'"
          label="硬盘大小"
          prop="hard_disk_size"
        >
          <el-input-number
            v-model="form.hard_disk_size"
            :min="1"
            :max="1048576"
            :step="1"
            style="width: 200px"
          />
          <span style="margin-left: 10px">GB</span>
          <div class="form-tip">
            推荐值：{{ formatBytes(selectedOS?.recommended_hdd || 10737418240) }}
          </div>
        </el-form-item>

        <el-form-item
          v-show="currentStep === 3 && hardDiskMode === 'existing'"
          label="选择硬盘"
        >
          <el-select placeholder="请选择硬盘文件" style="width: 400px">
            <el-option label="disk1.vdi" value="disk1.vdi" />
            <el-option label="disk2.vmdk" value="disk2.vmdk" />
          </el-select>
          <div class="form-tip">硬盘文件功能开发中</div>
        </el-form-item>

        <!-- 步骤 5: 网络配置 -->
        <el-form-item
          v-show="currentStep === 4"
          label="网络连接"
          prop="network_attachment"
        >
          <el-select
            v-model="form.network_attachment"
            placeholder="请选择网络连接方式"
            style="width: 300px"
          >
            <el-option label="NAT" value="NAT" />
            <el-option label="桥接网卡" value="Bridged" />
            <el-option label="内部网络" value="Internal" />
            <el-option label="仅主机" value="HostOnly" />
            <el-option label="不连接" value="Null" />
          </el-select>
          <div class="form-tip">
            NAT: 虚拟机可以访问外网，外部无法访问虚拟机<br>
            桥接：虚拟机和主机在同一网络，可以互相访问
          </div>
        </el-form-item>

        <!-- 步骤 6: 确认 -->
        <el-form-item
          v-show="currentStep === 5"
          label="配置摘要"
        >
          <el-descriptions :column="1" border>
            <el-descriptions-item label="虚拟机名称">{{ form.name }}</el-descriptions-item>
            <el-descriptions-item label="操作系统">{{ getOSName(form.os_type_id) }}</el-descriptions-item>
            <el-descriptions-item label="内存">{{ form.memory_size }} MB</el-descriptions-item>
            <el-descriptions-item label="处理器">{{ form.cpu_count }} 核</el-descriptions-item>
            <el-descriptions-item label="显存">{{ form.vram_size }} MB</el-descriptions-item>
            <el-descriptions-item label="硬盘">
              {{ hardDiskMode === 'create' ? `${form.hard_disk_size} GB (新创建)` : hardDiskMode === 'none' ? '无' : '使用现有' }}
            </el-descriptions-item>
            <el-descriptions-item label="网络">{{ form.network_attachment }}</el-descriptions-item>
          </el-descriptions>
        </el-form-item>
      </el-form>

      <div class="form-footer">
        <el-button @click="handlePrev" :disabled="currentStep === 0">
          <el-icon><Back /></el-icon>
          上一步
        </el-button>
        <el-button
          type="primary"
          @click="handleNext"
          :loading="creating"
        >
          {{ currentStep === steps.length - 1 ? '创建' : '下一步' }}
          <el-icon v-if="currentStep < steps.length - 1"><Right /></el-icon>
        </el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useVMsStore } from '@/stores/vms'
import { osTypes as osTypesApi } from '@/api'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Back, Right } from '@element-plus/icons-vue'

const router = useRouter()
const vmsStore = useVMsStore()

const formRef = ref<FormInstance>()
const currentStep = ref(0)
const creating = ref(false)
const osTypes = ref<any[]>([])
const hardDiskMode = ref('create')

const form = reactive({
  name: '',
  os_type_id: '',
  memory_size: 512,
  cpu_count: 1,
  vram_size: 16,
  hard_disk_size: 20,
  network_attachment: 'NAT',
})

const rules: FormRules = {
  name: [
    { required: true, message: '请输入虚拟机名称', trigger: 'blur' },
    { min: 1, max: 64, message: '长度在 1 到 64 个字符', trigger: 'blur' },
  ],
  os_type_id: [
    { required: true, message: '请选择操作系统', trigger: 'change' },
  ],
  memory_size: [
    { required: true, message: '请输入内存大小', trigger: 'blur' },
  ],
  cpu_count: [
    { required: true, message: '请输入处理器数量', trigger: 'blur' },
  ],
}

const steps = [0, 1, 2, 3, 4, 5]

const selectedOS = computed(() => {
  return osTypes.value.find(os => os.id === form.os_type_id)
})

const getOSName = (id: string) => {
  const os = osTypes.value.find(o => o.id === id)
  return os ? os.description : id
}

const formatBytes = (bytes: number) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const handleOSTypeChange = () => {
  if (selectedOS.value) {
    form.memory_size = selectedOS.value.recommended_ram || 512
  }
}

const handlePrev = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const handleNext = async () => {
  if (currentStep.value < steps.length - 1) {
    // 验证当前步骤的表单
    const fieldsToValidate: string[] = []
    if (currentStep.value === 0) fieldsToValidate.push('name')
    if (currentStep.value === 1) fieldsToValidate.push('os_type_id')
    if (currentStep.value === 2) {
      fieldsToValidate.push('memory_size', 'cpu_count')
    }

    if (fieldsToValidate.length > 0) {
      const valid = await formRef.value?.validateField(fieldsToValidate).catch(() => false)
      if (!valid) return
    }

    currentStep.value++
  } else {
    // 创建虚拟机
    await submitForm()
  }
}

const submitForm = async () => {
  try {
    await formRef.value?.validate()
    creating.value = true

    const config: any = {
      name: form.name,
      os_type_id: form.os_type_id,
      memory_size: form.memory_size,
      vram_size: form.vram_size,
      cpu_count: form.cpu_count,
      cpu_execution_cap: 100,
      hard_disks: hardDiskMode.value === 'create' ? [{
        controller: 'SATA',
        port: 0,
        device: 0,
        size: form.hard_disk_size * 1024 * 1024 * 1024,
      }] : [],
      network_adapters: [{
        slot: 0,
        enabled: form.network_attachment !== 'Null',
        attachment: form.network_attachment,
      }],
    }

    await vmsStore.createVM(config)
    ElMessage.success('虚拟机创建成功')
    router.push('/vms')
  } catch (e: any) {
    ElMessage.error(e.message || '创建失败')
  } finally {
    creating.value = false
  }
}

const fetchOSTypes = async () => {
  try {
    const result = await osTypesApi.list()
    osTypes.value = result as unknown as any[]
  } catch (e: any) {
    ElMessage.error('获取操作系统列表失败')
  }
}

onMounted(() => {
  fetchOSTypes()
})
</script>

<style scoped>
.create-vm {
  padding: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header h2 {
  margin: 0;
}

.form-footer {
  display: flex;
  justify-content: center;
  gap: 20px;
  margin-top: 30px;
  padding-top: 20px;
  border-top: 1px solid #EBEEF5;
}

.form-tip {
  margin-top: 5px;
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
}
</style>
