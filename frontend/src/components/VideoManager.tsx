import { useState, useRef } from 'react'
import { Monitor, Plus, Search, Play, Download, Trash2, RefreshCw, Send, X } from 'lucide-react'

interface VideoSource {
  id: number
  name: string
  platform: string
  keyword?: string
  status: string
  progress: string
  cronExpr?: string
}

interface Video {
  id: number
  title: string
  author: string
  platform: string
  coverUrl: string
  videoUrl?: string
  duration: string
  playCount: number
  status: string
  createdAt: string
}

export default function VideoManager() {
  const [activeTab, setActiveTab] = useState<'sources' | 'videos'>('sources')
  const [sources] = useState<VideoSource[]>([
    { id: 1, name: '美食推荐', platform: 'bilibili', keyword: '美食', status: 'paused', progress: '0/100', cronExpr: '0 */6 * * *' },
    { id: 2, name: '旅行视频', platform: 'douyin', keyword: '旅行', status: 'running', progress: '23/50', cronExpr: '0 */3 * * *' },
    { id: 3, name: '美妆教程', platform: 'xiaohongshu', keyword: '美妆', status: 'active', progress: '0/200', cronExpr: '0 9,18 * * *' }
  ])
  const [videos, setVideos] = useState<Video[]>([
    {
      id: 1,
      title: '超级美味的家常菜教程 #美食',
      author: '美食达人',
      platform: 'bilibili',
      coverUrl: 'https://picsum.photos/seed/1/300/200',
      videoUrl: 'https://www.w3schools.com/html/mov_bbb.mp4',
      duration: '12:35',
      playCount: 45678,
      status: 'pending',
      createdAt: '2026-04-02'
    },
    {
      id: 2,
      title: '云南大理旅行攻略，绝美风景 #旅行',
      author: '旅行博主',
      platform: 'douyin',
      coverUrl: 'https://picsum.photos/seed/2/300/200',
      videoUrl: 'https://www.w3schools.com/html/movie.mp4',
      duration: '8:45',
      playCount: 123456,
      status: 'downloaded',
      createdAt: '2026-04-02'
    },
    {
      id: 3,
      title: '日常妆容教程，新手也能学会 #美妆',
      author: '美妆小仙女',
      platform: 'xiaohongshu',
      coverUrl: 'https://picsum.photos/seed/3/300/200',
      videoUrl: 'https://www.w3schools.com/html/mov_bbb.mp4',
      duration: '15:20',
      playCount: 89012,
      status: 'pending',
      createdAt: '2026-04-03'
    },
    {
      id: 4,
      title: '川菜经典做法大全 #美食',
      author: '厨师老王',
      platform: 'bilibili',
      coverUrl: 'https://picsum.photos/seed/4/300/200',
      videoUrl: 'https://www.w3schools.com/html/movie.mp4',
      duration: '22:10',
      playCount: 34567,
      status: 'pending',
      createdAt: '2026-04-03'
    }
  ])
  const [showAddSource, setShowAddSource] = useState(false)
  const [platformFilter, setPlatformFilter] = useState('all')
  const [statusFilter, setStatusFilter] = useState('all')
  const [keywordFilter, setKeywordFilter] = useState('')

  const platformOptions = [
    { value: 'all', label: '全部平台', icon: Monitor },
    { value: 'bilibili', label: '哔哩哔哩', icon: Monitor },
    { value: 'douyin', label: '抖音', icon: Monitor },
    { value: 'xiaohongshu', label: '小红书', icon: Monitor }
  ]

  const statusOptions = [
    { value: 'all', label: '全部状态' },
    { value: 'pending', label: '待处理' },
    { value: 'downloading', label: '下载中' },
    { value: 'downloaded', label: '已下载' },
    { value: 'pushed', label: '已推送' }
  ]

  const getPlatformLabel = (platform: string) => {
    switch (platform) {
      case 'bilibili': return '哔哩哔哩'
      case 'douyin': return '抖音'
      case 'xiaohongshu': return '小红书'
      default: return platform
    }
  }

  const getPlatformColor = (platform: string) => {
    switch (platform) {
      case 'bilibili': return 'text-blue-400'
      case 'douyin': return 'text-pink-400'
      case 'xiaohongshu': return 'text-amber-400'
      default: return 'text-secondary'
    }
  }

  const getStatusBadge = (status: string) => {
    const configs: Record<string, { label: string; color: string }> = {
      running: { label: '🔄 运行中', color: 'bg-blue-500/20 text-blue-400' },
      paused: { label: '⏸️ 停止', color: 'bg-amber-500/20 text-amber-400' },
      active: { label: '✅ 活跃', color: 'bg-emerald-500/20 text-emerald-400' },
      pending: { label: '⏳ 待处理', color: 'bg-amber-500/20 text-amber-400' },
      downloading: { label: '⬇️ 下载中', color: 'bg-blue-500/20 text-blue-400' },
      downloaded: { label: '✅ 已下载', color: 'bg-emerald-500/20 text-emerald-400' },
      pushed: { label: '📤 已推送', color: 'bg-purple-500/20 text-purple-400' }
    }
    const config = configs[status] || { label: status, color: 'bg-white/5 text-secondary' }
    return (
      <span className={`px-3 py-1 rounded-full text-xs font-medium ${config.color}`}>
        {config.label}
      </span>
    )
  }

  const handleDownload = (video: Video) => {
    console.log('下载:', video)
    alert(`开始下载: ${video.title}`)
    // TODO: 调用下载API
  }

  const handlePush = (video: Video) => {
    console.log('推送:', video)
    alert(`推送至 Telegram: ${video.title}`)
    // TODO: 调用推送API
  }

  const handleDelete = (video: Video) => {
    if (confirm(`确定要删除 "${video.title}" 吗？`)) {
      setVideos(videos.filter(v => v.id !== video.id))
    }
  }

  const filteredVideos = videos.filter(video => {
    const platformMatch = platformFilter === 'all' || video.platform === platformFilter
    const statusMatch = statusFilter === 'all' || video.status === statusFilter
    const keywordMatch = !keywordFilter ||
      video.title.toLowerCase().includes(keywordFilter.toLowerCase()) ||
      video.author.toLowerCase().includes(keywordFilter.toLowerCase())
    return platformMatch && statusMatch && keywordMatch
  })

  const [playingVideo, setPlayingVideo] = useState<Video | null>(null)
  const videoPlayerRef = useRef<HTMLVideoElement | null>(null)

  const handleClosePlayer = () => {
    if (videoPlayerRef.current) {
      videoPlayerRef.current.pause()
    }
    setPlayingVideo(null)
  }

  return (
    <div className="space-y-8">
      {/* 标签页切换 */}
      <div>
        <div className="flex items-center gap-3 mb-6">
          <div className="h-px flex-1 bg-gradient-to-r from-accent/20 to-transparent" />
          <h2 className="text-sm font-medium text-accent uppercase tracking-wider">视频管理</h2>
          <div className="h-px flex-1 bg-gradient-to-l from-accent/20 to-transparent" />
        </div>

        <div className="bg-card/20 border border-white/5 rounded-2xl p-2 mb-6">
          <div className="flex gap-2">
            <button
              onClick={() => setActiveTab('sources')}
              className={`
                flex-1 py-3 px-4 rounded-xl text-sm font-medium transition-all duration-300
                ${activeTab === 'sources'
                  ? 'bg-primary text-bg-primary shadow-lg shadow-accent/10'
                  : 'text-secondary hover:text-primary hover:bg-white/5'
                }
              `}
            >
              <Monitor className="inline w-4 h-4 mr-2" />
              采集任务
            </button>
            <button
              onClick={() => setActiveTab('videos')}
              className={`
                flex-1 py-3 px-4 rounded-xl text-sm font-medium transition-all duration-300
                ${activeTab === 'videos'
                  ? 'bg-primary text-bg-primary shadow-lg shadow-accent/10'
                  : 'text-secondary hover:text-primary hover:bg-white/5'
                }
              `}
            >
              <Play className="inline w-4 h-4 mr-2" />
              视频列表
            </button>
          </div>
        </div>
      </div>

      {/* 采集任务 */}
      {activeTab === 'sources' && (
        <div className="space-y-6">
          {/* 新建任务按钮 */}
          <div>
            <button
              onClick={() => setShowAddSource(!showAddSource)}
              className={`
                w-full py-3 px-4 rounded-xl border-2 border-dashed border-white/10
                text-secondary hover:text-primary hover:border-accent/30
                transition-all duration-300 flex items-center justify-center gap-2
              `}
            >
              <Plus className="w-5 h-5" />
              {showAddSource ? '取消' : '新建采集任务'}
            </button>
          </div>

          {/* 任务列表 */}
          <div>
            <div className="bg-bg-secondary/30 border border-white/5 rounded-xl overflow-hidden">
              <div className="grid grid-cols-5 gap-4 p-4 bg-white/5 border-b border-white/5 font-medium text-sm text-secondary uppercase tracking-wider">
                <div>任务名</div>
                <div>平台</div>
                <div>状态</div>
                <div>进度</div>
                <div>操作</div>
              </div>

              <div className="divide-y divide-white/5">
                {sources.map((source) => (
                  <div
                    key={source.id}
                    className="grid grid-cols-5 gap-4 p-4 hover:bg-white/2 transition-colors"
                  >
                    <div className="font-medium text-primary">{source.name}</div>
                    <div className={getPlatformColor(source.platform)}>
                      {getPlatformLabel(source.platform)}
                    </div>
                    <div>{getStatusBadge(source.status)}</div>
                    <div className="text-secondary">{source.progress}</div>
                    <div className="flex items-center gap-2">
                      <button
                        className="w-8 h-8 rounded-lg flex items-center justify-center text-secondary hover:text-emerald-400 hover:bg-emerald-400/10 transition-colors"
                        title="运行/暂停"
                      >
                        <Play className="w-4 h-4" />
                      </button>
                      <button
                        className="w-8 h-8 rounded-lg flex items-center justify-center text-secondary hover:text-blue-400 hover:bg-blue-400/10 transition-colors"
                        title="编辑"
                      >
                        <RefreshCw className="w-4 h-4" />
                      </button>
                      <button
                        className="w-8 h-8 rounded-lg flex items-center justify-center text-secondary hover:text-red-400 hover:bg-red-400/10 transition-colors"
                        title="删除"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>

          {/* 新建任务表单 */}
          {showAddSource && (
            <div className="bg-bg-secondary/30 border border-white/5 rounded-xl p-6">
              <h3 className="text-lg font-medium text-primary mb-4">新建采集任务</h3>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-secondary mb-2">任务名称</label>
                  <input
                    type="text"
                    placeholder="例如：美食推荐"
                    className="w-full px-4 py-3 rounded-xl bg-card/20 border border-white/5 text-primary placeholder-secondary focus:outline-none focus:border-accent/30"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-secondary mb-2">平台</label>
                  <select className="w-full px-4 py-3 rounded-xl bg-card/20 border border-white/5 text-primary focus:outline-none focus:border-accent/30">
                    <option value="bilibili">哔哩哔哩</option>
                    <option value="douyin">抖音</option>
                    <option value="xiaohongshu">小红书</option>
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium text-secondary mb-2">关键词</label>
                  <input
                    type="text"
                    placeholder="例如：美食、旅行"
                    className="w-full px-4 py-3 rounded-xl bg-card/20 border border-white/5 text-primary placeholder-secondary focus:outline-none focus:border-accent/30"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-secondary mb-2">定时表达式</label>
                  <input
                    type="text"
                    placeholder="例如：0 */6 * * *"
                    className="w-full px-4 py-3 rounded-xl bg-card/20 border border-white/5 text-primary placeholder-secondary focus:outline-none focus:border-accent/30"
                  />
                </div>
              </div>
              <div className="mt-6 flex gap-4">
                <button className="flex-1 py-3 rounded-xl bg-gradient-to-r from-accent to-accent-hover text-white font-medium">
                  保存任务
                </button>
                <button
                  onClick={() => setShowAddSource(false)}
                  className="px-6 py-3 rounded-xl bg-white/5 text-secondary hover:text-primary hover:bg-white/10"
                >
                  取消
                </button>
              </div>
            </div>
          )}
        </div>
      )}

      {/* 视频列表 */}
      {activeTab === 'videos' && (
        <div className="space-y-6">
          {/* 筛选区域 */}
          <div>
            <div className="bg-bg-secondary/30 border border-white/5 rounded-xl p-4">
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-4">
                <div>
                  <label className="block text-sm font-medium text-secondary mb-2">平台</label>
                  <select
                    value={platformFilter}
                    onChange={(e) => setPlatformFilter(e.target.value)}
                    className="w-full px-4 py-3 rounded-xl bg-card/20 border border-white/5 text-primary focus:outline-none focus:border-accent/30"
                  >
                    {platformOptions.map(opt => (
                      <option key={opt.value} value={opt.value}>{opt.label}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium text-secondary mb-2">状态</label>
                  <select
                    value={statusFilter}
                    onChange={(e) => setStatusFilter(e.target.value)}
                    className="w-full px-4 py-3 rounded-xl bg-card/20 border border-white/5 text-primary focus:outline-none focus:border-accent/30"
                  >
                    {statusOptions.map(opt => (
                      <option key={opt.value} value={opt.value}>{opt.label}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium text-secondary mb-2">关键词</label>
                  <div className="relative">
                    <Search className="absolute left-4 top-1/2 -translate-y-1/2 text-secondary w-5 h-5" />
                    <input
                      type="text"
                      value={keywordFilter}
                      onChange={(e) => setKeywordFilter(e.target.value)}
                      placeholder="搜索标题或作者"
                      className="w-full pl-12 pr-4 py-3 rounded-xl bg-card/20 border border-white/5 text-primary placeholder-secondary focus:outline-none focus:border-accent/30"
                    />
                  </div>
                </div>
              </div>

              <div className="flex gap-3">
                <button className="flex-1 py-3 rounded-xl bg-gradient-to-r from-blue-500 to-blue-600 text-white font-medium flex items-center justify-center gap-2">
                  <RefreshCw className="w-4 h-4" />
                  手动采集
                </button>
                <button className="px-6 py-3 rounded-xl bg-white/5 text-secondary hover:text-primary hover:bg-white/10">
                  批量下载
                </button>
              </div>
            </div>
          </div>

          {/* 视频网格 */}
          <div>
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
              {filteredVideos.map((video) => (
                <div
                  key={video.id}
                  className={`
                    bg-bg-secondary/30 border border-white/5 rounded-xl overflow-hidden
                    hover:border-accent/20 transition-all duration-300
                  `}
                >
                  {/* 封面 */}
                  <div className="relative">
                    <img
                      src={video.coverUrl}
                      alt={video.title}
                      className="w-full aspect-video object-cover"
                    />
                    <div className={`absolute top-2 left-2 px-2 py-1 rounded text-xs font-medium ${getPlatformColor(video.platform)}`}>
                      {getPlatformLabel(video.platform)}
                    </div>
                    <div className="absolute bottom-2 left-2 right-2 bg-gradient-to-t from-black/80 to-transparent p-3">
                      <div className="text-white font-medium text-sm line-clamp-2">{video.title}</div>
                    </div>
                  </div>

                  {/* 信息和操作 */}
                  <div className="p-4 space-y-3">
                    <div className="space-y-2">
                      <div className="flex items-center justify-between">
                        <div className="text-xs text-secondary/60">{video.author}</div>
                        {getStatusBadge(video.status)}
                      </div>
                      <div className="flex items-center gap-4 text-xs text-secondary/60">
                        <div className="flex items-center gap-1">
                          <Play className="w-3 h-3" />
                          <span>{video.duration}</span>
                        </div>
                        <div className="flex items-center gap-1">
                          <span>👁️</span>
                          <span>{(video.playCount / 1000).toFixed(1)}k</span>
                        </div>
                      </div>
                    </div>

                    <div className="flex gap-2">
                      <button
                        onClick={() => setPlayingVideo(video)}
                        className={`
                          flex-1 py-2 rounded-lg font-medium text-sm transition-colors
                          flex items-center justify-center gap-2
                          ${!video.videoUrl
                            ? 'bg-white/10 text-secondary/50 cursor-not-allowed'
                            : 'bg-emerald-500/20 text-emerald-400 hover:bg-emerald-500/30'
                          }
                        `}
                        disabled={!video.videoUrl}
                      >
                        <Play className="w-4 h-4" />
                        播放
                      </button>
                      <button
                        onClick={() => handleDownload(video)}
                        disabled={video.status === 'downloading' || video.status === 'downloaded'}
                        className={`
                          flex-1 py-2 rounded-lg font-medium text-sm transition-colors
                          flex items-center justify-center gap-2
                          ${video.status === 'downloading' || video.status === 'downloaded'
                            ? 'bg-white/10 text-secondary/50 cursor-not-allowed'
                            : 'bg-blue-500/20 text-blue-400 hover:bg-blue-500/30'
                          }
                        `}
                      >
                        <Download className="w-4 h-4" />
                        {video.status === 'downloading' ? '下载中' : video.status === 'downloaded' ? '已下载' : '下载'}
                      </button>
                      <button
                        onClick={() => handlePush(video)}
                        disabled={video.status !== 'downloaded'}
                        className={`
                          p-2 rounded-lg transition-colors
                          ${video.status !== 'downloaded'
                            ? 'text-secondary/50 cursor-not-allowed'
                            : 'text-emerald-400 hover:bg-emerald-400/10'
                          }
                        `}
                        title="推送至Telegram"
                      >
                        <Send className="w-5 h-5" />
                      </button>
                      <button
                        onClick={() => handleDelete(video)}
                        className="p-2 rounded-lg text-secondary hover:text-red-400 hover:bg-red-400/10 transition-colors"
                        title="删除"
                      >
                        <Trash2 className="w-5 h-5" />
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>

            {filteredVideos.length === 0 && (
              <div className="flex flex-col items-center justify-center py-12">
                <Monitor className="w-16 h-16 text-secondary/30 mb-4" />
                <p className="text-secondary/60 text-center">
                  暂无视频数据
                </p>
              </div>
            )}
          </div>

          {/* 分页 */}
          {filteredVideos.length > 0 && (
            <div className="flex justify-center gap-2">
              {[1, 2, 3, 4, 5].map((page) => (
                <button
                  key={page}
                  className={`
                    w-10 h-10 rounded-lg font-medium
                    ${page === 1
                      ? 'bg-primary text-bg-primary'
                      : 'bg-white/5 text-secondary hover:bg-white/10 hover:text-primary'
                    }
                  `}
                >
                  {page}
                </button>
              ))}
              <button className="w-10 h-10 rounded-lg text-secondary hover:bg-white/10 hover:text-primary">
                ...
              </button>
              <button className="w-10 h-10 rounded-lg bg-white/5 text-secondary hover:bg-white/10 hover:text-primary">
                10
              </button>
            </div>
          )}
        </div>
      )}

      {/* Video Player Modal */}
      {playingVideo && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm p-4">
          <div className="bg-bg-primary rounded-2xl overflow-hidden max-w-5xl w-full max-h-[90vh]">
            <div className="flex items-center justify-between p-4 border-b border-white/5">
              <h3 className="text-lg font-medium text-primary truncate">{playingVideo.title}</h3>
              <button
                onClick={handleClosePlayer}
                className="w-10 h-10 rounded-lg bg-white/5 hover:bg-white/10 flex items-center justify-center transition-colors"
              >
                <X className="w-5 h-5 text-secondary" />
              </button>
            </div>
            <div className="aspect-video bg-black">
              <video
                ref={videoPlayerRef}
                src={playingVideo.videoUrl || ''}
                controls
                autoPlay
                className="w-full h-full"
              />
            </div>
            <div className="p-4 space-y-2">
              <div className="flex items-center justify-between text-sm">
                <span className="text-secondary">{playingVideo.author}</span>
                <span className="text-secondary">{playingVideo.duration} • {(playingVideo.playCount / 1000).toFixed(1)}k 播放</span>
              </div>
              <div className="flex gap-2">
                <button
                  onClick={() => handleDownload(playingVideo)}
                  disabled={playingVideo.status === 'downloading' || playingVideo.status === 'downloaded'}
                  className={`
                    px-4 py-2 rounded-lg font-medium transition-colors
                    ${playingVideo.status !== 'downloaded'
                      ? 'bg-white/5 text-secondary/50 cursor-not-allowed'
                      : 'bg-blue-500/20 text-blue-400 hover:bg-blue-500/30'
                    }
                  `}
                >
                  {playingVideo.status === 'downloaded' ? '已下载' : '下载'}
                </button>
                <button
                  onClick={() => handlePush(playingVideo)}
                  disabled={playingVideo.status !== 'downloaded'}
                  className={`
                    px-4 py-2 rounded-lg font-medium flex items-center gap-2
                    ${playingVideo.status !== 'downloaded'
                      ? 'bg-white/5 text-secondary/50 cursor-not-allowed'
                      : 'bg-emerald-500/20 text-emerald-400 hover:bg-emerald-500/30'
                    }
                  `}
                >
                  <Send className="w-4 h-4" />
                  推送至 Telegram
                </button>
                <button
                  onClick={() => handleDelete(playingVideo)}
                  className="px-4 py-2 rounded-lg font-medium bg-white/5 text-secondary hover:text-red-400 hover:bg-red-400/10 transition-colors"
                >
                  删除
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
