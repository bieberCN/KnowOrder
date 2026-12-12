import axios from 'axios'

const CHUNK_SIZE = 2 * 1024 * 1024 // 2MB per chunk

interface UploadOptions {
  file: File
  onProgress?: (percent: number) => void
  onSuccess?: (fileUrl: string) => void
  onError?: (error: Error) => void
}

export class UploadManager {
  private file: File
  private fileHash: string = ''
  private chunks: Blob[] = []
  private uploadedChunks: Set<number> = new Set()
  private onProgress?: (percent: number) => void
  private onSuccess?: (fileUrl: string) => void
  private onError?: (error: Error) => void

  constructor(options: UploadOptions) {
    this.file = options.file
    this.onProgress = options.onProgress
    this.onSuccess = options.onSuccess
    this.onError = options.onError
  }

  // 计算文件 hash (简化版，用文件大小+名称+修改时间)
  async calculateHash(): Promise<string> {
    const str = `${this.file.name}-${this.file.size}-${this.file.lastModified}`

    const encoder = new TextEncoder()
    const data = encoder.encode(str)
    const hashBuffer = await crypto.subtle.digest('SHA-256', data)
    const hashArray = Array.from(new Uint8Array(hashBuffer))
    const hashHex = hashArray.map(b => b.toString(16).padStart(2, '0')).join('')

    this.fileHash = hashHex.slice(0, 16)
    return this.fileHash
  }

  // 分片
  createChunks() {
    const count = Math.ceil(this.file.size / CHUNK_SIZE)
    this.chunks = []

    for (let i = 0; i < count; i++) {
      const start = i * CHUNK_SIZE
      const end = Math.min(start + CHUNK_SIZE, this.file.size)
      this.chunks.push(this.file.slice(start, end))
    }
  }

  // 检查已上传的分片（断点续传）
  async checkUploadedChunks(): Promise<void> {
    try {
      const response = await axios.get('/api/v1/campus/files/check-chunks', {
        params: {
          fileHash: this.fileHash,
          totalChunks: this.chunks.length
        }
      })

      this.uploadedChunks = new Set(response.data.uploadedChunks || [])

      console.log(`Resume upload: ${this.uploadedChunks.size}/${this.chunks.length} chunks uploaded`)

    } catch (error) {
      console.warn('Check uploaded chunks failed, starting from scratch')
      this.uploadedChunks.clear()
    }
  }

  // 上传单个分片
  async uploadChunk(index: number): Promise<void> {
    if (this.uploadedChunks.has(index)) {
      return // 已上传，跳过
    }

    const formData = new FormData()
    formData.append('file', this.chunks[index])
    formData.append('fileHash', this.fileHash)
    formData.append('chunkIndex', index.toString())
    formData.append('totalChunks', this.chunks.length.toString())
    formData.append('fileName', this.file.name)

    try {
      await axios.post('/api/v1/campus/files/upload-chunk', formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
        timeout: 60000
      })

      this.uploadedChunks.add(index)

      // 保存进度到 localStorage
      this.saveProgress()

      // 更新进度
      const percent = Math.round((this.uploadedChunks.size / this.chunks.length) * 100)
      this.onProgress?.(percent)

    } catch (error) {
      console.error(`Upload chunk ${index} failed:`, error)
      throw error
    }
  }

  // 保存上传进度
  saveProgress() {
    const progress = {
      fileHash: this.fileHash,
      fileName: this.file.name,
      fileSize: this.file.size,
      uploadedChunks: Array.from(this.uploadedChunks),
      totalChunks: this.chunks.length
    }
    localStorage.setItem(`upload_${this.fileHash}`, JSON.stringify(progress))
  }

  // 合并分片
  async mergeChunks(): Promise<string> {
    try {
      const response = await axios.post('/api/v1/campus/files/merge-chunks', {
        fileHash: this.fileHash,
        fileName: this.file.name,
        totalChunks: this.chunks.length
      })

      // 清理进度
      localStorage.removeItem(`upload_${this.fileHash}`)

      return response.data.fileUrl

    } catch (error) {
      console.error('Merge chunks failed:', error)
      throw error
    }
  }

  // 执行上传
  async upload(): Promise<void> {
    try {
      this.onProgress?.(0)

      // 1. 计算文件 hash
      await this.calculateHash()

      // 2. 分片
      this.createChunks()

      // 3. 检查已上传的分片
      await this.checkUploadedChunks()

      // 4. 并发上传分片（同时上传3个）
      const concurrency = 3
      for (let i = 0; i < this.chunks.length; i += concurrency) {
        const batch = []
        for (let j = 0; j < concurrency && i + j < this.chunks.length; j++) {
          batch.push(this.uploadChunk(i + j))
        }
        await Promise.all(batch)
      }

      // 5. 合并分片
      this.onProgress?.(99)
      const fileUrl = await this.mergeChunks()

      this.onProgress?.(100)
      this.onSuccess?.(fileUrl)

    } catch (error) {
      this.onError?.(error as Error)
    }
  }
}

// 便捷函数
export async function uploadFile(
  file: File,
  onProgress?: (percent: number) => void
): Promise<string> {
  return new Promise((resolve, reject) => {
    const manager = new UploadManager({
      file,
      onProgress,
      onSuccess: resolve,
      onError: reject
    })

    manager.upload()
  })
}
