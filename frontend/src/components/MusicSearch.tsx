import React, { useState, useRef } from 'react'
import { Search, Play, Pause, Download, Disc, Music2, AlertCircle, Send } from 'lucide-react'

interface MusicResult {
  id: string
  title: string
  artist: string
  duration: string
  url: string
  coverUrl?: string
  platform: string
}

export default function MusicSearch() {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState<MusicResult[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [playingId, setPlayingId] = useState<string | null>(null)
  const [downloadingId, setDownloadingId] = useState<string | null>(null)
  const [pushingId, setPushingId] = useState<string | null>(null)
  const audioRef = useRef<HTMLAudioElement | null>(null)

  const handleSearch = async () => {
    if (!query.trim()) {
      setError('请输入搜索关键词')
      return
    }

    setError('')
    setLoading(true)
    setResults([])

    try {
      const response = await fetch(`/api/music/search?q=${encodeURIComponent(query.trim())}`)
      const data = await response.json()

      if (!data.success) {
        throw new Error(data.message || '搜索失败')
      }

      setResults(data.data || [])
    } catch (err) {
      setError('搜索失败，请稍后重试')
      console.error('搜索失败:', err)
    } finally {
      setLoading(false)
    }
  }

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') {
      handleSearch()
    }
  }

  const handlePlay = (music: MusicResult) => {
    if (playingId === music.id && audioRef.current) {
      audioRef.current.pause()
      setPlayingId(null)
    } else {
      if (audioRef.current) {
        audioRef.current.pause()
      }

      audioRef.current = new Audio(music.url)
      audioRef.current.play().then(() => {
        setPlayingId(music.id)
      }).catch(err => {
        console.error('播放失败:', err)
        setError('播放失败，音频链接可能不可用')
      })
    }
  }

  const handleDownload = async (music: MusicResult) => {
    setDownloadingId(music.id)
    try {
      const response = await fetch('/api/music/download', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ musicId: music.id })
      })

      const data = await response.json()

      if (!data.success) {
        throw new Error(data.message || '下载失败')
      }

      // 在新标签页打开下载链接
      window.open(data.data.url, '_blank')
    } catch (err) {
      console.error('下载失败:', err)
      setError('下载失败，请稍后重试')
    } finally {
      setDownloadingId(null)
    }
  }

  const handlePushToTelegram = async (music: MusicResult) => {
    setPushingId(music.id)
    try {
      const formData = new FormData()
      formData.append('type', 'audio')
      formData.append('caption', `${music.title} - ${music.artist}`)

      // 获取音频文件并推送
      const audioResponse = await fetch(music.url)
      if (!audioResponse.ok) {
        throw new Error('无法获取音频文件')
      }

      const audioBlob = await audioResponse.blob()
      const file = new File([audioBlob], `${music.title}.mp3`, { type: 'audio/mpeg' })
      formData.append('files', file)

      const response = await fetch('/api/push', {
        method: 'POST',
        body: formData
      })

      const data = await response.json()

      if (!data.success) {
        throw new Error(data.message || '推送失败')
      }

      alert(`已推送至 Telegram：${music.title}`)
    } catch (err) {
      console.error('推送失败:', err)
      setError('推送失败，请稍后重试')
    } finally {
      setPushingId(null)
    }
  }

  return (
    <div className="space-y-8">
      {/* 搜索区域 */}
      <div>
        <div className="flex items-center gap-3 mb-6">
          <div className="h-px flex-1 bg-gradient-to-r from-accent/20 to-transparent" />
          <h2 className="text-sm font-medium text-accent uppercase tracking-wider">音乐搜索</h2>
          <div className="h-px flex-1 bg-gradient-to-l from-accent/20 to-transparent" />
        </div>

        <div className="relative">
          <div className="absolute left-4 top-1/2 -translate-y-1/2 text-secondary">
            <Search className="w-5 h-5" />
          </div>
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyPress={handleKeyPress}
            placeholder="请输入歌曲名称或歌手"
            disabled={loading}
            className={`
              w-full py-4 pl-12 pr-4 rounded-xl bg-card/20 border border-white/5
              text-primary placeholder-secondary focus:outline-none focus:border-accent/30
              transition-all duration-300
              ${loading ? 'opacity-60 cursor-not-allowed' : ''}
            `}
          />
          <button
            onClick={handleSearch}
            disabled={loading || !query.trim()}
            className={`
              absolute right-2 top-1/2 -translate-y-1/2
              px-6 py-2 rounded-lg font-medium text-sm
              transition-all duration-300
              flex items-center gap-2
              ${loading || !query.trim()
                ? 'bg-white/5 text-secondary/50 cursor-not-allowed'
                : 'bg-gradient-to-r from-accent to-accent-hover text-white hover:scale-[1.02]'
              }
            `}
          >
            {loading ? (
              <span className="flex items-center gap-2">
                <span className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                搜索中...
              </span>
            ) : (
              <>
                <Search className="w-4 h-4" />
                搜索
              </>
            )}
          </button>
        </div>

        {error && (
          <div className="mt-3 flex items-center gap-2 text-xs text-amber-400/70 bg-amber-400/10 px-4 py-2 rounded-lg">
            <AlertCircle className="w-4 h-4" />
            <span>{error}</span>
          </div>
        )}
      </div>

      {/* 搜索结果 */}
      {results.length > 0 && (
        <div>
          <div className="flex items-center gap-3 mb-4">
            <div className="h-px flex-1 bg-gradient-to-r from-accent/20 to-transparent" />
            <span className="text-sm text-secondary uppercase tracking-wider">
              找到 {results.length} 首歌曲
            </span>
            <div className="h-px flex-1 bg-gradient-to-l from-accent/20 to-transparent" />
          </div>

          <div className="space-y-3">
            {results.map((music) => (
              <div
                key={music.id}
                className={`
                  flex items-center gap-4 p-5 bg-bg-secondary/30 border border-white/5
                  rounded-xl hover:border-accent/20 transition-all duration-300
                `}
              >
                {/* 封面 */}
                <div className="w-16 h-16 flex-shrink-0">
                  {music.coverUrl ? (
                    <img
                      src={music.coverUrl}
                      alt={music.title}
                      className="w-full h-full object-cover rounded-lg"
                    />
                  ) : (
                    <div className="w-full h-full bg-accent/10 rounded-lg flex items-center justify-center">
                      <Music2 className="w-8 h-8 text-accent" />
                    </div>
                  )}
                </div>

                {/* 歌曲信息 */}
                <div className="flex-1 min-w-0">
                  <div className="text-base font-medium text-primary">{music.title}</div>
                  <div className="text-sm text-secondary/60 mt-1">
                    {music.artist} • {music.duration}
                  </div>
                  <div className="text-xs text-secondary/40 mt-1">
                    来源：{music.platform === 'netease' ? '网易云' : music.platform === 'kugou' ? '酷狗' : 'QQ 音乐'}
                  </div>
                </div>

                {/* 操作按钮 */}
                <div className="flex items-center gap-2">
                  <button
                    onClick={() => handlePlay(music)}
                    disabled={downloadingId === music.id || pushingId === music.id}
                    className={`
                      w-10 h-10 rounded-lg flex items-center justify-center transition-all
                      hover:shadow-lg disabled:opacity-50 disabled:cursor-not-allowed
                      ${playingId === music.id
                        ? 'bg-emerald-500 text-white shadow-lg shadow-emerald-500/30'
                        : 'bg-gradient-to-r from-emerald-500 to-emerald-600 text-white hover:scale-105 hover:shadow-lg hover:shadow-emerald-500/30'
                      }
                    `}
                    title={playingId === music.id ? '暂停' : '播放'}
                  >
                    {playingId === music.id ? (
                      <Pause className="w-5 h-5" />
                    ) : (
                      <Play className="w-5 h-5" />
                    )}
                  </button>
                  <button
                    onClick={() => handleDownload(music)}
                    disabled={downloadingId === music.id || pushingId === music.id}
                    className={`
                      w-10 h-10 rounded-lg flex items-center justify-center
                      bg-gradient-to-r from-blue-500 to-blue-600 text-white
                      hover:scale-105 transition-transform
                      hover:shadow-lg hover:shadow-blue-500/30
                      disabled:opacity-50 disabled:cursor-not-allowed
                    `}
                    title="下载"
                  >
                    {downloadingId === music.id ? (
                      <span className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                    ) : (
                      <Download className="w-5 h-5" />
                    )}
                  </button>
                  <button
                    onClick={() => handlePushToTelegram(music)}
                    disabled={downloadingId === music.id || pushingId === music.id}
                    className={`
                      w-10 h-10 rounded-lg flex items-center justify-center
                      bg-gradient-to-r from-violet-500 to-violet-600 text-white
                      hover:scale-105 transition-transform
                      hover:shadow-lg hover:shadow-violet-500/30
                      disabled:opacity-50 disabled:cursor-not-allowed
                    `}
                    title="推送到 Telegram"
                  >
                    {pushingId === music.id ? (
                      <span className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                    ) : (
                      <Send className="w-5 h-5" />
                    )}
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* 空状态 */}
      {!loading && results.length === 0 && query.trim() && !error && (
        <div className="flex flex-col items-center justify-center py-12">
          <Disc className="w-16 h-16 text-secondary/30 mb-4" />
          <p className="text-secondary/60 text-center">
            暂无搜索结果，请尝试其他关键词
          </p>
        </div>
      )}

      {/* 播放器 */}
      {playingId && (
        <div className="fixed bottom-0 left-0 right-0 bg-card/90 backdrop-blur-md border-t border-white/10 p-4 z-50">
          <div className="max-w-5xl mx-auto flex items-center justify-between">
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 rounded-lg overflow-hidden bg-accent/20 flex items-center justify-center">
                <Music2 className="w-6 h-6 text-accent" />
              </div>
              <div>
                <div className="text-sm font-medium text-primary">
                  {results.find(r => r.id === playingId)?.title}
                </div>
                <div className="text-xs text-secondary">
                  {results.find(r => r.id === playingId)?.artist}
                </div>
              </div>
            </div>
            <div className="flex items-center gap-4">
              <div className="text-xs text-secondary">正在播放</div>
              <button
                onClick={() => {
                  if (audioRef.current) {
                    audioRef.current.pause()
                    setPlayingId(null)
                  }
                }}
                className="w-12 h-12 rounded-full bg-emerald-500 text-white flex items-center justify-center hover:bg-emerald-600 transition-colors"
              >
                <Pause className="w-5 h-5" />
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
