<template>
  <div class="settings">
    <el-card>
      <template #header>
        <span>设置</span>
      </template>

      <el-tabs v-model="activeTab" type="border-card">
        <!-- 账户设置 -->
        <el-tab-pane label="账户" name="account">
          <el-descriptions :column="1" border>
            <el-descriptions-item label="用户名">{{ userStore.user?.username }}</el-descriptions-item>
            <el-descriptions-item label="管理员">
              <el-tag :type="userStore.user?.admin ? 'success' : 'info'">
                {{ userStore.user?.admin ? '是' : '否' }}
              </el-tag>
            </el-descriptions-item>
          </el-descriptions>

          <el-divider>修改密码</el-divider>

          <el-form
            ref="passwordFormRef"
            :model="passwordForm"
            :rules="passwordRules"
            label-width="100px"
            style="max-width: 400px"
          >
            <el-form-item label="当前密码" prop="oldPassword">
              <el-input
                v-model="passwordForm.oldPassword"
                type="password"
                placeholder="请输入当前密码"
                show-password
              />
            </el-form-item>

            <el-form-item label="新密码" prop="newPassword">
              <el-input
                v-model="passwordForm.newPassword"
                type="password"
                placeholder="请输入新密码"
                show-password
              />
            </el-form-item>

            <el-form-item label="确认密码" prop="confirmPassword">
              <el-input
                v-model="passwordForm.confirmPassword"
                type="password"
                placeholder="请再次输入新密码"
                show-password
              />
            </el-form-item>

            <el-form-item>
              <el-button type="primary" @click="handleChangePassword" :loading="changingPassword">
                修改密码
              </el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <!-- 系统设置 -->
        <el-tab-pane label="系统" name="system">
          <el-form label-width="150px">
            <el-form-item label="语言">
              <el-select value="zh-cn" disabled>
                <el-option label="简体中文" value="zh-cn" />
              </el-select>
              <div class="form-tip">多语言支持开发中</div>
            </el-form-item>

            <el-form-item label="主题">
              <el-radio-group value="light">
                <el-radio label="light">浅色</el-radio>
                <el-radio label="dark">深色</el-radio>
              </el-radio-group>
              <div class="form-tip">主题切换开发中</div>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <!-- 关于 -->
        <el-tab-pane label="关于" name="about">
          <div class="about-content">
            <div class="logo">
              <el-icon :size="64"><Monitor /></el-icon>
            </div>
            <h2>Go VirtualBox Web</h2>
            <p class="version">版本：0.1.0</p>
            <p class="description">
              基于 Go 语言重写的 VirtualBox Web 管理界面
            </p>
            <el-descriptions :column="1" border style="margin-top: 20px">
              <el-descriptions-item label="技术栈">
                Go 1.24 + Vue 3 + Element Plus
              </el-descriptions-item>
              <el-descriptions-item label="许可证">
                GPLv3
              </el-descriptions-item>
              <el-descriptions-item label="GitHub">
                <el-link type="primary" href="https://github.com/go-virtualbox-web" target="_blank">
                  github.com/go-virtualbox-web
                </el-link>
              </el-descriptions-item>
            </el-descriptions>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useUserStore } from '@/stores/user'
import { auth } from '@/api'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Monitor } from '@element-plus/icons-vue'

const userStore = useUserStore()
const activeTab = ref('account')
const changingPassword = ref(false)

const passwordFormRef = ref<FormInstance>()

const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
})

const passwordRules: FormRules = {
  oldPassword: [
    { required: true, message: '请输入当前密码', trigger: 'blur' },
  ],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于 6 位', trigger: 'blur' },
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    {
      validator: (_rule, value, callback) => {
        if (value !== passwordForm.newPassword) {
          callback(new Error('两次输入的密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur',
    },
  ],
}

const handleChangePassword = async () => {
  try {
    await passwordFormRef.value?.validate()
    changingPassword.value = true

    await auth.changePassword(passwordForm.oldPassword, passwordForm.newPassword)
    ElMessage.success('密码修改成功')

    passwordForm.oldPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirmPassword = ''
  } catch (e: any) {
    ElMessage.error(e.message || '密码修改失败')
  } finally {
    changingPassword.value = false
  }
}
</script>

<style scoped>
.settings {
  padding: 0;
}

.about-content {
  text-align: center;
  padding: 20px 0;
}

.logo {
  margin-bottom: 20px;
  color: #409EFF;
}

.about-content h2 {
  margin: 10px 0;
  color: #303133;
}

.version {
  color: #909399;
  margin-bottom: 10px;
}

.description {
  color: #606266;
  max-width: 400px;
  margin: 0 auto;
}

.form-tip {
  margin-top: 5px;
  font-size: 12px;
  color: #909399;
}
</style>
