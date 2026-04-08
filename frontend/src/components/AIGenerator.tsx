import { useState } from 'react'
import { Sparkles, Image as ImageIcon, Download, Send, AlertCircle, RotateCcw } from 'lucide-react'

interface GeneratedImage {
  id: string
  url: string
  seed: number
  size: string
}

export default function AIGenerator() {
  const [prompt, setPrompt] = useState('')
  const [size, setSize] = useState('1024x1024')
  const [style, setStyle] = useState('natural')
  const [quality, setQuality] = useState('hd')
  const [seed, setSeed] = useState(42)
  const [count, setCount] = useState(1)
  const [showAdvanced, setShowAdvanced] = useState(false)
  const [generating, setGenerating] = useState(false)
  const [images, setImages] = useState<GeneratedImage[]>([])
  const [error, setError] = useState('')

  const sizeOptions = [
    { value: '512x512', label: '512x512' },
    { value: '1024x1024', label: '1024x1024' },
    { value: '1024x768', label: '1024x768 (横向)' },
    { value: '768x1024', label: '768x1024 (纵向)' }
  ]

  const styleOptions = [
    { value: 'realistic', label: '写实', emoji: '📸' },
    { value: 'anime', label: '动漫', emoji: '🎨' },
    { value: 'abstract', label: '抽象', emoji: '✨' },
    { value: 'vivid', label: '生动', emoji: '🌈' },
    { value: 'natural', label: '自然', emoji: '🌿' }
  ]

  const qualityOptions = [
    { value: 'standard', label: '标准' },
    { value: 'hd', label: '高清' }
  ]

  const handleGenerate = async () => {
    if (!prompt.trim()) {
      setError('请输入提示词')
      return
    }

    setError('')
    setGenerating(true)
    setImages([])

    try {
      // TODO: 调用真实API
      // const response = await fetch('/api/ai/generate', {
      //   method: 'POST',
      //   headers: { 'Content-Type': 'application/json' },
      //   body: JSON.stringify({ prompt, size, style, quality, seed, count })
      // })
      // const data = await response.json()

      // Mock数据
      await new Promise(resolve => setTimeout(resolve, 2000))

      const mockImages: GeneratedImage[] = []
      for (let i = 0; i < count; i++) {
        mockImages.push({
          id: `img_${Date.now()}_${i}`,
          url: `https://picsum.photos/seed/${seed + i}/${size.split('x')[0]}/${size.split('x')[1]}`,
          seed: seed + i,
          size
        })
      }

      setImages(mockImages)
    } catch (err) {
      setError('生成失败，请稍后重试')
      console.error('生成失败:', err)
    } finally {
      setGenerating(false)
    }
  }

  const handleRandomSeed = () => {
    setSeed(Math.floor(Math.random() * 1000000))
  }

  const handleDownload = (image: GeneratedImage) => {
    console.log('下载:', image)
    alert(`开始下载图片 (种子: ${image.seed})`)
  }

  const handlePushToTelegram = async () => {
    if (images.length === 0) return

    try {
      // TODO: 调用推送API
      // const response = await fetch('/api/ai/push', {
      //   method: 'POST',
      //   headers: { 'Content-Type': 'application/json' },
      //   body: JSON.stringify({ image_ids: images.map(i => i.id) })
      // })

      alert(`已推送 ${images.length} 张图片到 Telegram`)
    } catch (err) {
      alert('推送失败，请稍后重试')
      console.error('推送失败:', err)
    }
  }

  return (
    <div className="space-y-8">
      {/* 提示词输入 */}
      <div>
        <div className="flex items-center gap-3 mb-6">
          <div className="h-px flex-1 bg-gradient-to-r from-accent/20 to-transparent" />
          <h2 className="text-sm font-medium text-accent uppercase tracking-wider">AI绘图</h2>
          <div className="h-px flex-1 bg-gradient-to-l from-accent/20 to-transparent" />
        </div>

        <div>
          <label className="block text-sm font-medium text-secondary mb-2">
            <Sparkles className="inline w-4 h-4 mr-1" />
            提示词 <span className="text-amber-400">(必填)</span>
          </label>
          <textarea
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            placeholder="描述你想要的画面，例如：一只可爱的猫咪坐在窗台上，阳光洒进来，温暖的氛围"
            disabled={generating}
            className={`
              w-full min-h-[100px] px-4 py-3 rounded-xl bg-card/20 border border-white/5
              text-primary placeholder-secondary focus:outline-none focus:border-accent/30
              transition-all duration-300 resize-none
              ${generating ? 'opacity-60 cursor-not-allowed' : ''}
            `}
          />
        </div>

        {error && (
          <div className="mt-3 flex items-center gap-2 text-xs text-amber-400/70 bg-amber-400/10 px-4 py-2 rounded-lg">
            <AlertCircle className="w-4 h-4" />
            <span>{error}</span>
          </div>
        )}
      </div>

      {/* 基础参数 */}
      <div>
        <div className="flex items-center gap-3 mb-4">
          <div className="h-px flex-1 bg-gradient-to-r from-accent/20 to-transparent" />
          <span className="text-sm text-secondary uppercase tracking-wider">基础参数</span>
          <div className="h-px flex-1 bg-gradient-to-l from-accent/20 to-transparent" />
        </div>

        {/* 图像尺寸 */}
        <div className="mb-6">
          <label className="block text-sm font-medium text-secondary mb-3">
            ● 图像尺寸
          </label>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
            {sizeOptions.map((option) => (
              <button
                key={option.value}
                onClick={() => setSize(option.value)}
                disabled={generating}
                className={`
                  p-4 rounded-xl border-2 transition-all duration-300
                  flex flex-col items-center justify-center gap-2
                  ${size === option.value
                    ? 'border-accent bg-accent/10'
                    : 'border-white/10 hover:border-accent/30 hover:bg-white/5'
                  }
                  ${generating ? 'opacity-50 cursor-not-allowed' : ''}
                `}
              >
                <ImageIcon className="w-6 h-6 text-secondary" />
                <span className="text-sm font-medium">{option.label}</span>
              </button>
            ))}
          </div>
        </div>

        {/* 风格 */}
        <div className="mb-6">
          <label className="block text-sm font-medium text-secondary mb-3">
            ● 风格
          </label>
          <div className="flex flex-wrap gap-3">
            {styleOptions.map((option) => (
              <button
                key={option.value}
                onClick={() => setStyle(option.value)}
                disabled={generating}
                className={`
                  px-5 py-3 rounded-xl border-2 transition-all duration-300
                  flex items-center gap-2
                  ${style === option.value
                    ? 'border-accent bg-accent/10 text-accent'
                    : 'border-white/10 hover:border-accent/30 hover:bg-white/5 text-secondary'
                  }
                  ${generating ? 'opacity-50 cursor-not-allowed' : ''}
                `}
              >
                <span>{option.emoji}</span>
                <span className="font-medium">{option.label}</span>
              </button>
            ))}
          </div>
        </div>

        {/* 质量 */}
        <div>
          <label className="block text-sm font-medium text-secondary mb-3">
            ● 质量
          </label>
          <div className="flex gap-3">
            {qualityOptions.map((option) => (
              <button
                key={option.value}
                onClick={() => setQuality(option.value)}
                disabled={generating}
                className={`
                  flex-1 py-4 rounded-xl border-2 transition-all duration-300
                  flex items-center justify-center gap-2
                  ${quality === option.value
                    ? 'border-accent bg-accent/10 text-accent font-medium'
                    : 'border-white/10 hover:border-accent/30 hover:bg-white/5 text-secondary'
                  }
                  ${generating ? 'opacity-50 cursor-not-allowed' : ''}
                `}
              >
                {option.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* 高级参数 */}
      <div>
        <button
          onClick={() => setShowAdvanced(!showAdvanced)}
          className="flex items-center gap-2 text-sm text-secondary hover:text-primary transition-colors mb-4"
        >
          <span>{showAdvanced ? '▼' : '▶'}</span>
          <span>高级参数</span>
        </button>

        {showAdvanced && (
          <div className="space-y-4 pt-4 border-t border-white/5">
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="block text-sm font-medium text-secondary mb-2">
                  ● 随机种子
                </label>
                <div className="flex gap-2">
                  <input
                    type="number"
                    value={seed}
                    onChange={(e) => setSeed(Number(e.target.value))}
                    disabled={generating}
                    className={`
                      flex-1 px-4 py-3 rounded-xl bg-card/20 border border-white/5
                      text-primary focus:outline-none focus:border-accent/30
                    `}
                  />
                  <button
                    onClick={handleRandomSeed}
                    disabled={generating}
                    className={`
                      px-4 py-3 rounded-xl border border-white/5 text-secondary
                      hover:bg-white/5 hover:text-primary transition-colors
                      ${generating ? 'opacity-50 cursor-not-allowed' : ''}
                    `}
                  >
                    <RotateCcw className="w-4 h-4" />
                  </button>
                </div>
              </div>

              <div>
                <label className="block text-sm font-medium text-secondary mb-2">
                  ● 生成数量
                </label>
                <div className="flex items-center gap-3">
                  <button
                    onClick={() => setCount(Math.max(1, count - 1))}
                    disabled={count <= 1 || generating}
                    className={`
                      w-10 h-10 rounded-lg border border-white/5 text-secondary
                      hover:bg-white/5 hover:text-primary transition-colors
                      ${generating ? 'opacity-50 cursor-not-allowed' : ''}
                    `}
                  >
                    -
                  </button>
                  <span className="text-primary font-medium w-8 text-center">{count}</span>
                  <button
                    onClick={() => setCount(Math.min(4, count + 1))}
                    disabled={count >= 4 || generating}
                    className={`
                      w-10 h-10 rounded-lg border border-white/5 text-secondary
                      hover:bg-white/5 hover:text-primary transition-colors
                      ${generating ? 'opacity-50 cursor-not-allowed' : ''}
                    `}
                  >
                    +
                  </button>
                  <span className="text-sm text-secondary/60">张</span>
                </div>
              </div>
            </div>
          </div>
        )}
      </div>

      {/* 生成按钮 */}
      <div>
        <button
          onClick={handleGenerate}
          disabled={generating || !prompt.trim()}
          className={`
            w-full py-5 px-6 rounded-2xl font-semibold text-base transition-all duration-300 relative overflow-hidden
            flex items-center justify-center gap-3
            ${generating || !prompt.trim()
              ? 'bg-white/5 text-secondary/50 cursor-not-allowed'
              : 'bg-gradient-to-r from-accent to-accent-hover text-white hover:shadow-lg hover:shadow-accent/20 hover:scale-[1.01]'
            }
          `}
        >
          {generating ? (
            <span className="flex items-center gap-2">
              <span className="w-5 h-5 border-2 border-white/30 border-t-white rounded-full animate-spin" />
              生成中... ({Math.floor(Math.random() * 100)}%)
            </span>
          ) : (
            <>
              <Sparkles className="w-5 h-5" />
              生成图片
            </>
          )}
        </button>
      </div>

      {/* 生成结果 */}
      {images.length > 0 && (
        <>
          <div>
            <div className="flex items-center gap-3 mb-4">
              <div className="h-px flex-1 bg-gradient-to-r from-accent/20 to-transparent" />
              <span className="text-sm text-secondary uppercase tracking-wider">
                生成结果 ({images.length} 张)
              </span>
              <div className="h-px flex-1 bg-gradient-to-l from-accent/20 to-transparent" />
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
              {images.map((image) => (
                <div
                  key={image.id}
                  className="group relative bg-bg-secondary/30 border border-white/5 rounded-xl overflow-hidden hover:border-accent/20 transition-all duration-300"
                >
                  <img
                    src={image.url}
                    alt={`Generated image ${image.seed}`}
                    className="w-full aspect-square object-cover"
                  />
                  <div className="absolute inset-0 bg-gradient-to-t from-black/80 to-transparent opacity-0 group-hover:opacity-100 transition-opacity flex items-end p-4">
                    <div className="w-full space-y-2">
                      <div className="text-white text-sm font-medium">
                        种子: {image.seed}
                      </div>
                      <div className="text-white/80 text-xs">
                        尺寸: {image.size}
                      </div>
                    </div>
                  </div>
                  <div className="absolute top-3 right-3 opacity-0 group-hover:opacity-100 transition-opacity">
                    <button
                      onClick={() => handleDownload(image)}
                      className="w-10 h-10 rounded-lg bg-white/10 backdrop-blur-sm border border-white/20 flex items-center justify-center text-white hover:bg-white/20 transition-colors"
                    >
                      <Download className="w-5 h-5" />
                    </button>
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* 推送按钮 */}
          <div>
            <button
              onClick={handlePushToTelegram}
              className={`
                w-full py-4 px-6 rounded-2xl font-semibold text-base transition-all duration-300 relative overflow-hidden
                flex items-center justify-center gap-3 bg-gradient-to-r from-emerald-500 to-emerald-600 text-white
                hover:shadow-lg hover:shadow-emerald-500/30 hover:scale-[1.01]
              `}
            >
              <Send className="w-5 h-5" />
              推送 {images.length} 张图片至 Telegram
            </button>
          </div>
        </>
      )}
    </div>
  )
}
