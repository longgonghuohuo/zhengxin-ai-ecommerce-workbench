import React, { useState, useRef, useEffect } from 'react'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Slider } from '@/components/ui/slider'
import { RotateCcw, Check, X } from 'lucide-react'

interface ImageCropperProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  imageSrc: string
  onConfirm: (croppedImageUrl: string) => void
  aspectRatio?: number // 宽高比，默认为1（正方形）
}

export const ImageCropper: React.FC<ImageCropperProps> = ({
  open,
  onOpenChange,
  imageSrc,
  onConfirm,
  aspectRatio = 1,
}) => {
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const [scale, setScale] = useState([100])
  const [position, setPosition] = useState({ x: 0, y: 0 })
  const [isDragging, setIsDragging] = useState(false)
  const [dragStart, setDragStart] = useState({ x: 0, y: 0 })
  const [imageLoaded, setImageLoaded] = useState(false)
  const imageRef = useRef<HTMLImageElement>(null)

  // 重置状态
  useEffect(() => {
    if (open) {
      setScale([100])
      setPosition({ x: 0, y: 0 })
      setImageLoaded(false)

      // 预加载图片
      const img = new Image()
      img.onload = () => {
        setImageLoaded(true)
        drawImage()
      }
      img.src = imageSrc
      imageRef.current = img
    }
  }, [open, imageSrc])

  // 绘制图片和裁剪框
  const drawImage = () => {
    const canvas = canvasRef.current
    const img = imageRef.current
    if (!canvas || !img) return

    const ctx = canvas.getContext('2d')
    if (!ctx) return

    const canvasSize = 300
    canvas.width = canvasSize
    canvas.height = canvasSize

    // 清除画布
    ctx.clearRect(0, 0, canvasSize, canvasSize)

    // 计算图片缩放和位置
    const scaleValue = scale[0] / 100
    const imgWidth = img.naturalWidth * scaleValue
    const imgHeight = img.naturalHeight * scaleValue

    // 绘制图片
    ctx.drawImage(img, position.x, position.y, imgWidth, imgHeight)

    // 绘制遮罩层
    ctx.fillStyle = 'rgba(0, 0, 0, 0.5)'
    ctx.fillRect(0, 0, canvasSize, canvasSize)

    // 创建圆形裁剪区域
    const centerX = canvasSize / 2
    const centerY = canvasSize / 2
    const radius = Math.min(canvasSize * 0.4)

    ctx.save()
    ctx.globalCompositeOperation = 'destination-out'
    ctx.beginPath()
    ctx.arc(centerX, centerY, radius, 0, Math.PI * 2)
    ctx.fill()
    ctx.restore()

    // 绘制裁剪框边框
    ctx.strokeStyle = '#ffffff'
    ctx.lineWidth = 2
    ctx.beginPath()
    ctx.arc(centerX, centerY, radius, 0, Math.PI * 2)
    ctx.stroke()
  }

  // 重绘图片
  useEffect(() => {
    if (imageLoaded) {
      drawImage()
    }
  }, [scale, position, imageLoaded])

  // 鼠标事件处理
  const handleMouseDown = (e: React.MouseEvent<HTMLCanvasElement>) => {
    setIsDragging(true)
    const rect = canvasRef.current?.getBoundingClientRect()
    if (rect) {
      setDragStart({
        x: e.clientX - rect.left - position.x,
        y: e.clientY - rect.top - position.y,
      })
    }
  }

  const handleMouseMove = (e: React.MouseEvent<HTMLCanvasElement>) => {
    if (!isDragging) return

    const rect = canvasRef.current?.getBoundingClientRect()
    if (rect) {
      setPosition({
        x: e.clientX - rect.left - dragStart.x,
        y: e.clientY - rect.top - dragStart.y,
      })
    }
  }

  const handleMouseUp = () => {
    setIsDragging(false)
  }

  // 确认裁剪
  const handleConfirm = () => {
    const canvas = canvasRef.current
    const img = imageRef.current
    if (!canvas || !img) return

    // 创建最终裁剪的画布
    const outputSize = 200
    const outputCanvas = document.createElement('canvas')
    outputCanvas.width = outputSize
    outputCanvas.height = outputSize
    const outputCtx = outputCanvas.getContext('2d')
    if (!outputCtx) return

    const canvasSize = 300
    const centerX = canvasSize / 2
    const centerY = canvasSize / 2
    const radius = Math.min(canvasSize * 0.4)

    // 计算源图片在裁剪区域的位置和尺寸
    const scaleValue = scale[0] / 100
    const imgWidth = img.naturalWidth * scaleValue
    const imgHeight = img.naturalHeight * scaleValue

    // 裁剪区域相对于图片的位置
    const cropX = centerX - radius - position.x
    const cropY = centerY - radius - position.y
    const cropSize = radius * 2

    // 转换为源图片坐标
    const srcX = cropX / scaleValue
    const srcY = cropY / scaleValue
    const srcSize = cropSize / scaleValue

    // 创建圆形裁剪
    outputCtx.beginPath()
    outputCtx.arc(outputSize / 2, outputSize / 2, outputSize / 2, 0, Math.PI * 2)
    outputCtx.clip()

    // 绘制裁剪后的图片
    outputCtx.drawImage(img, srcX, srcY, srcSize, srcSize, 0, 0, outputSize, outputSize)

    // 转换为blob并调用回调
    outputCanvas.toBlob((blob) => {
      if (blob) {
        const url = URL.createObjectURL(blob)
        onConfirm(url)
        onOpenChange(false)
      }
    }, 'image/png')
  }

  // 重置
  const handleReset = () => {
    setScale([100])
    setPosition({ x: 0, y: 0 })
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[400px]">
        <DialogHeader>
          <DialogTitle>裁剪头像</DialogTitle>
        </DialogHeader>

        <div className="space-y-4">
          {/* 裁剪区域 */}
          <div className="flex justify-center">
            <canvas
              ref={canvasRef}
              width={300}
              height={300}
              className="border rounded-lg cursor-move"
              onMouseDown={handleMouseDown}
              onMouseMove={handleMouseMove}
              onMouseUp={handleMouseUp}
              onMouseLeave={handleMouseUp}
            />
          </div>

          {/* 缩放控制 */}
          <div className="space-y-2">
            <label className="text-sm font-medium">缩放</label>
            <Slider
              value={scale}
              onValueChange={setScale}
              max={200}
              min={50}
              step={5}
              className="w-full"
            />
            <div className="flex justify-between text-xs text-muted-foreground">
              <span>50%</span>
              <span>200%</span>
            </div>
          </div>
        </div>

        <DialogFooter className="gap-2">
          <Button variant="outline" onClick={handleReset} size="sm">
            <RotateCcw className="w-4 h-4 mr-1" />
            重置
          </Button>
          <Button variant="outline" onClick={() => onOpenChange(false)} size="sm">
            <X className="w-4 h-4 mr-1" />
            取消
          </Button>
          <Button onClick={handleConfirm} size="sm" disabled={!imageLoaded}>
            <Check className="w-4 h-4 mr-1" />
            确认
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
