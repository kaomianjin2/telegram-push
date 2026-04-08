import { useState } from 'react'
import { Image, Video, Music, FileText, X, CheckCircle2, Search, Sparkles, Monitor } from 'lucide-react'
import MusicSearch from './components/MusicSearch'
import AIGenerator from './components/AIGenerator'
import VideoManager from './components/VideoManager'

type MediaType = 'image' | 'video' | 'audio' | 'text' | 'music' | 'ai' | 'video-manager'

interface UploadedFile {
  file: File
  preview?: string
}

function App() {
  const [activeTab, setActiveTab] = useState<MediaType>('video')
  const [files, setFiles] = useState<UploadedFile[]>([])
  const [caption, setCaption] = useState('')
  const [uploading, setUploading] = useState(false)

  // 渲染当前标签页内容
  const renderTabContent = () => {
    switch (activeTab) {
      case 'music':
        return <MusicSearch />
      case 'ai':
        return <AIGenerator />
      case 'video-manager':
        return <VideoManager />
      default:
        return null
    }
  }

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault()
    const droppedFiles = Array.from(e.dataTransfer.files)
    validateAndAddFiles(droppedFiles)
  }

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files) {
      const selectedFiles = Array.from(e.target.files)
      validateAndAddFiles(selectedFiles)
    }
  }

  const validateAndAddFiles = (newFiles: File[]) => {
    const validFiles: UploadedFile[] = []

    newFiles.forEach((file) => {
      if (file.size > 50 * 1024 * 1024) {
        alert(`${file.name}: 文件大小超过 50MB`)
        return
      }

      const preview = getFilePreview(file)
      validFiles.push({ file, preview })
    })

    setFiles([...files, ...validFiles])
  }

  const getFilePreview = (file: File): string | undefined => {
    if (file.type.startsWith('image/')) {
      return URL.createObjectURL(file)
    }
    if (file.type.startsWith('video/')) {
      return URL.createObjectURL(file)
    }
    if (file.type.startsWith('audio/')) {
      return undefined
    }
    return undefined
  }

  const removeFile = (index: number) => {
    setFiles(files.filter((_, i) => i !== index))
  }

  const handleSend = async () => {
    if (files.length === 0 && !caption.trim()) {
      alert('请选择文件或输入文本')
      return
    }

    setUploading(true)

    try {
      const formData = new FormData()

      for (const item of files) {
        formData.append('files', item.file)
      }

      if (caption.trim()) {
        formData.append('caption', caption)
      }

      formData.append('type', activeTab)

      const response = await fetch('/api/push', {
        method: 'POST',
        body: formData
      })

      const data = await response.json()

      if (!response.ok) {
        throw new Error(data.message || '推送失败')
      }

      setFiles([])
      setCaption('')
      alert('推送成功!')
    } catch (err) {
      console.error('推送失败:', err)
      alert('推送失败，请稍后重试')
    } finally {
      setUploading(false)
    }
  }

  const tabs = [
    { id: 'image', label: '图片', icon: Image },
    { id: 'video', label: '视频', icon: Video },
    { id: 'audio', label: '音乐', icon: Music },
    { id: 'text', label: '文本', icon: FileText },
    { id: 'music', label: '音乐搜索', icon: Search },
    { id: 'ai', label: 'AI 绘图', icon: Sparkles },
    { id: 'video-manager', label: '视频管理', icon: Monitor },
  ]

  const uploadHint = {
    image: 'JPG/PNG/GIF · 最大 50MB',
    video: 'MP4/AVI/MOV · 最大 50MB',
    audio: 'MP3/WAV/FLAC · 最大 50MB',
    text: '',
  }

  const uploadIcon = {
    image: <Image className="w-8 h-8" />,
    video: <Video className="w-8 h-8" />,
    audio: <Music className="w-8 h-8" />,
    text: <FileText className="w-8 h-8" />,
  }

  return (
    <div className="min-h-screen bg-neutral-950 p-4">
      <div className="max-w-md mx-auto">
        {/* Header */}
        <div className="text-center py-8">
          <h1 className="text-lg font-semibold tracking-widest text-white">TG PUSH</h1>
          <p className="text-sm text-neutral-500 mt-1">
            消息推送 Web 控制台 · 一键发送多媒体
          </p>
        </div>

        {/* Status */}
        <div className="flex items-center justify-center gap-2 px-4 py-2 bg-neutral-900 border border-neutral-800 rounded-lg mb-6">
          <CheckCircle2 className="w-4 h-4 text-green-500" />
          <span className="text-sm text-green-400">已连接 · Bot Token 有效</span>
        </div>

        {/* Tabs */}
        <div className="flex gap-2 border-b border-neutral-800 mb-8 overflow-x-auto">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              onClick={() => setActiveTab(tab.id as MediaType)}
              className={`px-4 py-2 text-sm transition-colors relative whitespace-nowrap ${
                activeTab === tab.id
                  ? 'text-white'
                  : 'text-neutral-500 hover:text-neutral-400'
              }`}
            >
              {tab.label}
              {activeTab === tab.id && (
                <div className="absolute bottom-0 left-0 right-0 h-0.5 bg-white" />
              )}
            </button>
          ))}
        </div>

        {/* 新功能标签页内容 */}
        {activeTab === 'music' || activeTab === 'ai' || activeTab === 'video-manager' ? (
          renderTabContent()
        ) : (
          <>

        {/* Main Card */}
        <div className="bg-neutral-900 border border-neutral-800 rounded-xl p-6 mb-4">
          <h2 className="text-sm font-medium text-neutral-400 mb-4">上传文件</h2>

          <input
            type="file"
            accept={activeTab === 'image' ? 'image/*' : activeTab === 'video' ? 'video/*' : activeTab === 'audio' ? 'audio/*' : undefined}
            onChange={handleFileSelect}
            className="hidden"
            id="file-input"
            multiple
            disabled={uploading}
          />

          <label
            htmlFor="file-input"
            onDragOver={(e) => e.preventDefault()}
            onDrop={uploading ? undefined : handleDrop}
            className={`border border-dashed border-neutral-700 rounded-lg p-8 text-center cursor-pointer transition-all min-h-[160px] flex flex-col items-center justify-center ${
              uploading
                ? 'opacity-50 cursor-not-allowed bg-neutral-800/30'
                : 'hover:border-neutral-600 hover:bg-neutral-800/50'
            }`}
          >
            <div className="text-neutral-500 mb-2">{uploadIcon[activeTab]}</div>
            <div className="text-sm text-neutral-400">点击选择或拖拽文件</div>
            {uploadHint[activeTab] && (
              <div className="text-xs text-neutral-600 mt-1">{uploadHint[activeTab]}</div>
            )}
          </label>

          {/* File List */}
          {files.length > 0 && (
            <div className="mt-4 space-y-2">
              {files.map((item, index) => (
                <div key={index} className="flex items-center gap-3 p-3 bg-neutral-950 border border-neutral-800 rounded-lg">
                  {item.preview ? (
                    item.file.type.startsWith('image/') ? (
                      <img src={item.preview} alt="" className="w-10 h-10 object-cover rounded-lg flex-shrink-0" />
                    ) : item.file.type.startsWith('video/') ? (
                      <video src={item.preview} className="w-10 h-10 object-cover rounded-lg flex-shrink-0" />
                    ) : (
                      <div className="w-10 h-10 bg-neutral-800 rounded-lg flex items-center justify-center flex-shrink-0">
                        <Music className="w-5 h-5 text-neutral-500" />
                      </div>
                    )
                  ) : (
                    <div className="w-10 h-10 bg-neutral-800 rounded-lg flex items-center justify-center flex-shrink-0">
                      <FileText className="w-5 h-5 text-neutral-500" />
                    </div>
                  )}
                  <div className="flex-1 min-w-0">
                    <div className="text-sm text-neutral-300 truncate">{item.file.name}</div>
                    <div className="text-xs text-neutral-600">
                      {(item.file.size / 1024 / 1024).toFixed(1)} MB
                    </div>
                  </div>
                  <button
                    onClick={() => removeFile(index)}
                    className="p-1 text-neutral-600 hover:text-red-400 hover:bg-red-400/10 rounded transition-colors"
                  >
                    <X className="w-4 h-4" />
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Caption Card */}
        <div className="bg-neutral-900 border border-neutral-800 rounded-xl p-6 mb-4">
          <h2 className="text-sm font-medium text-neutral-400 mb-3">附加文本（可选）</h2>
          <textarea
            placeholder="输入标题、说明文字等... 支持 Markdown 格式"
            value={caption}
            onChange={(e) => setCaption(e.target.value)}
            className="w-full bg-neutral-950 border border-neutral-800 rounded-lg p-3 text-sm text-neutral-200 placeholder:text-neutral-600 focus:outline-none focus:border-neutral-600 resize-none h-[85px]"
          />
        </div>

        {/* Send Button */}
        <button
          onClick={handleSend}
          disabled={uploading || (files.length === 0 && !caption.trim())}
          className="w-full py-3 bg-white text-neutral-950 font-medium rounded-xl hover:opacity-85 disabled:opacity-40 disabled:cursor-not-allowed transition-all"
        >
          {uploading ? '推送中...' : '推送至 Telegram'}
        </button>
          </>
        )}

        {/* Footer */}
        <div className="text-center py-4 text-xs text-neutral-600">
          Powered by TG PUSH · Go Backend
        </div>
      </div>
    </div>
  )
}

export default App
