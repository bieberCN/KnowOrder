<template>
  <div class="student-import">
    <div class="import-header">
      <h1 class="page-title">批量导入学生</h1>
      <p class="page-subtitle">支持Excel格式（.xlsx），需包含学号、姓名、班级字段</p>
    </div>

    <!-- 学校选择 -->
    <div class="form-section">
      <label class="form-label">选择学校 *</label>
      <select v-model="selectedSchool" class="form-select" @change="onSchoolChange">
        <option value="">请选择学校</option>
        <option v-for="role in campusRoles" :key="role.school_id" :value="role.school_id">
          {{ role.school_name }}
        </option>
      </select>
    </div>

    <!-- 班级选择（可选） -->
    <div class="form-section" v-if="selectedSchool">
      <label class="form-label">选择班级（可选）</label>
      <select v-model="selectedClass" class="form-select">
        <option value="">不指定班级</option>
        <option v-for="cls in classes" :key="cls.id" :value="cls.id">
          {{ cls.name }} - {{ cls.major }} ({{ cls.admission_year }}级)
        </option>
      </select>
      <p class="form-hint">如果Excel中已包含班级信息，可不指定</p>
    </div>

    <!-- 文件上传区域 -->
    <div class="form-section" v-if="selectedSchool">
      <label class="form-label">上传Excel文件 *</label>
      <div
        class="upload-area"
        :class="{ 'drag-over': isDragging, 'has-file': selectedFile }"
        @dragover.prevent="isDragging = true"
        @dragleave.prevent="isDragging = false"
        @drop.prevent="handleDrop"
        @click="triggerFileInput"
      >
        <input
          ref="fileInput"
          type="file"
          accept=".xlsx,.xls"
          @change="handleFileSelect"
          style="display: none"
        />
        <div v-if="!selectedFile" class="upload-placeholder">
          <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/>
            <polyline points="17 8 12 3 7 8"/>
            <line x1="12" y1="3" x2="12" y2="15"/>
          </svg>
          <p class="upload-text">点击或拖拽Excel文件到此处</p>
          <p class="upload-hint">支持 .xlsx 和 .xls 格式</p>
        </div>
        <div v-else class="file-selected">
          <div class="file-icon">📄</div>
          <div class="file-info">
            <p class="file-name">{{ selectedFile.name }}</p>
            <p class="file-size">{{ formatFileSize(selectedFile.size) }}</p>
          </div>
          <button @click.stop="clearFile" class="btn-clear">✕</button>
        </div>
      </div>
    </div>

    <!-- 下载模板 -->
    <div class="form-section" v-if="selectedSchool">
      <div class="template-hint">
        <span>📥 需要模板？</span>
        <a href="/docs/计科2606班花名册.xlsx" download class="link-download">下载Excel模板</a>
      </div>
    </div>

    <!-- 操作按钮 -->
    <div class="form-actions" v-if="selectedSchool">
      <button
        @click="handleImport"
        :disabled="!selectedFile || isImporting"
        class="btn-primary"
      >
        {{ isImporting ? '导入中...' : '开始导入' }}
      </button>
      <button @click="reset" class="btn-secondary" :disabled="isImporting">
        重置
      </button>
    </div>

    <!-- 导入进度 -->
    <div class="import-progress" v-if="isImporting">
      <div class="progress-bar">
        <div class="progress-fill" :style="{ width: '100%' }"></div>
      </div>
      <p class="progress-text">正在解析并导入学生数据...</p>
    </div>

    <!-- 导入结果 -->
    <div class="import-result" v-if="importResult">
      <div class="result-header" :class="{ 'success': importResult.failed === 0, 'warning': importResult.failed > 0 }">
        <svg v-if="importResult.failed === 0" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/>
          <polyline points="22 4 12 14.01 9 11.01"/>
        </svg>
        <svg v-else width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10"/>
          <line x1="12" y1="8" x2="12" y2="12"/>
          <line x1="12" y1="16" x2="12.01" y2="16"/>
        </svg>
        <span v-if="importResult.failed === 0">导入完成</span>
        <span v-else>导入完成（部分失败）</span>
      </div>

      <div class="result-stats">
        <div class="stat-item">
          <span class="stat-label">总计</span>
          <span class="stat-value">{{ importResult.total }}</span>
        </div>
        <div class="stat-item success">
          <span class="stat-label">成功</span>
          <span class="stat-value">{{ importResult.success }}</span>
        </div>
        <div class="stat-item failed" v-if="importResult.failed > 0">
          <span class="stat-label">失败</span>
          <span class="stat-value">{{ importResult.failed }}</span>
        </div>
      </div>

      <!-- 错误详情 -->
      <div class="error-details" v-if="importResult.errors && importResult.errors.length > 0">
        <h3 class="error-title">失败记录详情</h3>
        <div class="error-list">
          <div class="error-item" v-for="(error, index) in importResult.errors" :key="index">
            <div class="error-row">第 {{ error.row }} 行</div>
            <div class="error-info">
              <span class="error-name">{{ error.name || '未知' }}</span>
              <span class="error-no">学号: {{ error.student_no || '未知' }}</span>
            </div>
            <div class="error-message">{{ error.message }}</div>
          </div>
        </div>
      </div>

      <div class="result-actions">
        <button @click="reset" class="btn-primary">导入更多学生</button>
        <router-link to="/campus" class="btn-secondary">返回首页</router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { campusAPI, type CampusRole, type CampusClass, type ImportResult } from '@/api/campus'

const campusRoles = ref<CampusRole[]>([])
const classes = ref<CampusClass[]>([])
const selectedSchool = ref<string>('')
const selectedClass = ref<string>('')
const selectedFile = ref<File | null>(null)
const isDragging = ref(false)
const isImporting = ref(false)
const importResult = ref<ImportResult | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)

onMounted(async () => {
  try {
    const me = await campusAPI.me()
    campusRoles.value = me.roles.filter(r => r.role === 'academic')

    // Auto-select if only one school
    if (campusRoles.value.length === 1) {
      selectedSchool.value = campusRoles.value[0].school_id
      await loadClasses()
    }
  } catch (error) {
    console.error('Failed to load campus roles:', error)
  }
})

const onSchoolChange = async () => {
  selectedClass.value = ''
  classes.value = []
  if (selectedSchool.value) {
    await loadClasses()
  }
}

const loadClasses = async () => {
  try {
    classes.value = await campusAPI.classes(selectedSchool.value)
  } catch (error) {
    console.error('Failed to load classes:', error)
  }
}

const triggerFileInput = () => {
  fileInput.value?.click()
}

const handleFileSelect = (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files && target.files.length > 0) {
    selectedFile.value = target.files[0]
    importResult.value = null
  }
}

const handleDrop = (event: DragEvent) => {
  isDragging.value = false
  if (event.dataTransfer?.files && event.dataTransfer.files.length > 0) {
    selectedFile.value = event.dataTransfer.files[0]
    importResult.value = null
  }
}

const clearFile = () => {
  selectedFile.value = null
  if (fileInput.value) {
    fileInput.value.value = ''
  }
}

const formatFileSize = (bytes: number): string => {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(2) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(2) + ' MB'
}

const handleImport = async () => {
  if (!selectedFile.value || !selectedSchool.value) return

  isImporting.value = true
  importResult.value = null

  try {
    const result = await campusAPI.importStudents(
      selectedSchool.value,
      selectedFile.value,
      selectedClass.value || undefined
    )
    importResult.value = result
  } catch (error: any) {
    alert('导入失败: ' + (error.message || '未知错误'))
  } finally {
    isImporting.value = false
  }
}

const reset = () => {
  selectedFile.value = null
  selectedClass.value = ''
  importResult.value = null
  if (fileInput.value) {
    fileInput.value.value = ''
  }
}
</script>

<style scoped>
.student-import {
  max-width: 800px;
  margin: 0 auto;
  padding: 24px;
}

.import-header {
  margin-bottom: 32px;
}

.page-title {
  font-size: 28px;
  font-weight: 600;
  color: #1a1a1a;
  margin-bottom: 8px;
}

.page-subtitle {
  font-size: 14px;
  color: #666;
}

.form-section {
  margin-bottom: 24px;
}

.form-label {
  display: block;
  font-size: 14px;
  font-weight: 500;
  color: #333;
  margin-bottom: 8px;
}

.form-select {
  width: 100%;
  padding: 10px 12px;
  font-size: 14px;
  border: 1px solid #d9d9d9;
  border-radius: 6px;
  background: white;
  cursor: pointer;
  transition: border-color 0.2s;
}

.form-select:hover {
  border-color: #1890ff;
}

.form-select:focus {
  outline: none;
  border-color: #1890ff;
  box-shadow: 0 0 0 2px rgba(24, 144, 255, 0.1);
}

.form-hint {
  margin-top: 6px;
  font-size: 12px;
  color: #999;
}

.upload-area {
  border: 2px dashed #d9d9d9;
  border-radius: 8px;
  padding: 40px;
  text-align: center;
  cursor: pointer;
  transition: all 0.3s;
  background: #fafafa;
}

.upload-area:hover {
  border-color: #1890ff;
  background: #f0f8ff;
}

.upload-area.drag-over {
  border-color: #1890ff;
  background: #e6f7ff;
}

.upload-area.has-file {
  border-style: solid;
  background: white;
  padding: 20px;
}

.upload-placeholder svg {
  color: #999;
  margin-bottom: 16px;
}

.upload-text {
  font-size: 16px;
  color: #333;
  margin-bottom: 8px;
}

.upload-hint {
  font-size: 12px;
  color: #999;
}

.file-selected {
  display: flex;
  align-items: center;
  gap: 16px;
}

.file-icon {
  font-size: 32px;
}

.file-info {
  flex: 1;
  text-align: left;
}

.file-name {
  font-size: 14px;
  font-weight: 500;
  color: #333;
  margin-bottom: 4px;
}

.file-size {
  font-size: 12px;
  color: #999;
}

.btn-clear {
  width: 32px;
  height: 32px;
  border: none;
  background: #f5f5f5;
  border-radius: 50%;
  color: #999;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-clear:hover {
  background: #ff4d4f;
  color: white;
}

.template-hint {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background: #f0f8ff;
  border-radius: 6px;
  font-size: 14px;
  color: #666;
}

.link-download {
  color: #1890ff;
  text-decoration: none;
  font-weight: 500;
}

.link-download:hover {
  text-decoration: underline;
}

.form-actions {
  display: flex;
  gap: 12px;
  margin-top: 32px;
}

.btn-primary,
.btn-secondary {
  padding: 10px 24px;
  font-size: 14px;
  font-weight: 500;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-primary {
  background: #1890ff;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background: #40a9ff;
}

.btn-primary:disabled {
  background: #d9d9d9;
  cursor: not-allowed;
}

.btn-secondary {
  background: white;
  color: #666;
  border: 1px solid #d9d9d9;
}

.btn-secondary:hover:not(:disabled) {
  border-color: #1890ff;
  color: #1890ff;
}

.import-progress {
  margin-top: 24px;
  padding: 20px;
  background: #f0f8ff;
  border-radius: 8px;
}

.progress-bar {
  height: 8px;
  background: #e6f7ff;
  border-radius: 4px;
  overflow: hidden;
  margin-bottom: 12px;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #1890ff, #40a9ff);
  animation: progress 1.5s ease-in-out infinite;
}

@keyframes progress {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(100%); }
}

.progress-text {
  text-align: center;
  font-size: 14px;
  color: #666;
}

.import-result {
  margin-top: 32px;
  border: 1px solid #d9d9d9;
  border-radius: 8px;
  overflow: hidden;
}

.result-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 20px;
  font-size: 18px;
  font-weight: 600;
}

.result-header.success {
  background: #f6ffed;
  color: #52c41a;
}

.result-header.warning {
  background: #fffbe6;
  color: #faad14;
}

.result-stats {
  display: flex;
  padding: 20px;
  gap: 24px;
  border-top: 1px solid #f0f0f0;
}

.stat-item {
  flex: 1;
  text-align: center;
}

.stat-label {
  display: block;
  font-size: 12px;
  color: #999;
  margin-bottom: 8px;
}

.stat-value {
  display: block;
  font-size: 24px;
  font-weight: 600;
  color: #333;
}

.stat-item.success .stat-value {
  color: #52c41a;
}

.stat-item.failed .stat-value {
  color: #ff4d4f;
}

.error-details {
  padding: 20px;
  border-top: 1px solid #f0f0f0;
}

.error-title {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin-bottom: 16px;
}

.error-list {
  max-height: 300px;
  overflow-y: auto;
}

.error-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: #fff2f0;
  border-radius: 6px;
  margin-bottom: 8px;
  font-size: 13px;
}

.error-row {
  font-weight: 600;
  color: #ff4d4f;
  white-space: nowrap;
}

.error-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.error-name {
  font-weight: 500;
  color: #333;
}

.error-no {
  color: #666;
  font-size: 12px;
}

.error-message {
  color: #ff4d4f;
}

.result-actions {
  display: flex;
  gap: 12px;
  padding: 20px;
  border-top: 1px solid #f0f0f0;
}

.result-actions .btn-secondary {
  text-decoration: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
</style>
