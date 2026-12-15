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
  aspectRatio?: number // 宽高比，默认为9/16（封面图）
  cropShape?: 'rect' | 'circle' // 裁剪形状
  title?: string
}

export const ImageCropper: React.FC<ImageCropperProps> = ({
  open,
  onOpenChange,
  imageSrc,
  onConfirm,
  aspectRatio = 16 / 9, // 封面图默认16:9
  cropShape = 'rect',
  title = '裁剪图片',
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

  // 计算裁剪区域尺寸
  const getCropArea = () => {
    const canvasSize = 300
    const padding = 20
    const maxWidth = canvasSize - padding * 2
    const maxHeight = canvasSize - padding * 2

    let cropWidth, cropHeight

    if (cropShape === 'circle') {
      cropWidth = cropHeight = Math.min(maxWidth, maxHeight)
    } else {
      // 矩形裁剪，按aspectRatio计算
      if (aspectRatio > 1) {
        // 宽图
        cropWidth = maxWidth
        cropHeight = cropWidth / aspectRatio
        if (cropHeight > maxHeight) {
          cropHeight = maxHeight
          cropWidth = cropHeight * aspectRatio
        }
      } else {
        // 高图
        cropHeight = maxHeight
        cropWidth = cropHeight * aspectRatio
        if (cropWidth > maxWidth) {
          cropWidth = maxWidth
          cropHeight = cropWidth / aspectRatio
        }
      }
    }

    return {
      width: cropWidth,
      height: cropHeight,
      x: (canvasSize - cropWidth) / 2,
      y: (canvasSize - cropHeight) / 2,
    }
  }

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

    // 计算图片在canvas中的合适尺寸
    const imgAspectRatio = img.naturalWidth / img.naturalHeight
    const canvasAspectRatio = 1 // 正方形canvas

    let displayWidth, displayHeight
    if (imgAspectRatio > canvasAspectRatio) {
      // 图片更宽，以canvas高度为准
      displayHeight = canvasSize * 0.8
      displayWidth = displayHeight * imgAspectRatio
    } else {
      // 图片更高或相等，以canvas宽度为准
      displayWidth = canvasSize * 0.8
      displayHeight = displayWidth / imgAspectRatio
    }

    // 应用缩放
    displayWidth *= scaleValue
    displayHeight *= scaleValue

    // 计算图片绘制位置（考虑用户拖拽的偏移）
    const imgX = position.x + (canvasSize - displayWidth) / 2
    const imgY = position.y + (canvasSize - displayHeight) / 2

    // 绘制图片
    ctx.drawImage(img, imgX, imgY, displayWidth, displayHeight)

    // 绘制半透明遮罩层（覆盖整个画布）
    ctx.fillStyle = 'rgba(0, 0, 0, 0.5)'
    ctx.fillRect(0, 0, canvasSize, canvasSize)

    // 获取裁剪区域
    const cropArea = getCropArea()

    // 在裁剪区域"挖洞"，显示清晰的图片
    ctx.save()
    ctx.globalCompositeOperation = 'destination-out'

    if (cropShape === 'circle') {
      // 圆形裁剪
      ctx.beginPath()
      ctx.arc(
        cropArea.x + cropArea.width / 2,
        cropArea.y + cropArea.height / 2,
        cropArea.width / 2,
        0,
        Math.PI * 2
      )
      ctx.fill()
    } else {
      // 矩形裁剪
      ctx.fillRect(cropArea.x, cropArea.y, cropArea.width, cropArea.height)
    }

    ctx.restore()

    // 绘制裁剪框边框
    ctx.strokeStyle = '#ffffff'
    ctx.lineWidth = 2
    ctx.setLineDash([5, 5]) // 虚线边框

    if (cropShape === 'circle') {
      ctx.beginPath()
      ctx.arc(
        cropArea.x + cropArea.width / 2,
        cropArea.y + cropArea.height / 2,
        cropArea.width / 2,
        0,
        Math.PI * 2
      )
      ctx.stroke()
    } else {
      ctx.strokeRect(cropArea.x, cropArea.y, cropArea.width, cropArea.height)
    }

    ctx.setLineDash([]) // 重置为实线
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

    const cropArea = getCropArea()
    const canvasSize = 300

    // 计算输出尺寸
    let outputWidth, outputHeight
    if (cropShape === 'circle') {
      outputWidth = outputHeight = 200
    } else {
      // 保持宽高比，最大边为400px
      const maxSize = 400
      if (aspectRatio > 1) {
        outputWidth = maxSize
        outputHeight = maxSize / aspectRatio
      } else {
        outputHeight = maxSize
        outputWidth = maxSize * aspectRatio
      }
    }

    // 创建最终裁剪的画布
    const outputCanvas = document.createElement('canvas')
    outputCanvas.width = outputWidth
    outputCanvas.height = outputHeight
    const outputCtx = outputCanvas.getContext('2d')
    if (!outputCtx) return

    // 重新计算图片显示尺寸（与drawImage中的逻辑保持一致）
    const scaleValue = scale[0] / 100
    const imgAspectRatio = img.naturalWidth / img.naturalHeight

    let displayWidth, displayHeight
    if (imgAspectRatio > 1) {
      displayHeight = canvasSize * 0.8
      displayWidth = displayHeight * imgAspectRatio
    } else {
      displayWidth = canvasSize * 0.8
      displayHeight = displayWidth / imgAspectRatio
    }

    displayWidth *= scaleValue
    displayHeight *= scaleValue

    // 计算图片在canvas中的位置
    const imgX = position.x + (canvasSize - displayWidth) / 2
    const imgY = position.y + (canvasSize - displayHeight) / 2

    // 裁剪区域相对于图片的坐标
    const cropRelativeX = cropArea.x - imgX
    const cropRelativeY = cropArea.y - imgY

    // 转换为源图片坐标系
    const scaleRatio = displayWidth / img.naturalWidth / scaleValue
    const srcX = cropRelativeX / (scaleValue * scaleRatio)
    const srcY = cropRelativeY / (scaleValue * scaleRatio)
    const srcWidth = cropArea.width / (scaleValue * scaleRatio)
    const srcHeight = cropArea.height / (scaleValue * scaleRatio)

    if (cropShape === 'circle') {
      // 创建圆形裁剪
      outputCtx.beginPath()
      outputCtx.arc(outputWidth / 2, outputHeight / 2, outputWidth / 2, 0, Math.PI * 2)
      outputCtx.clip()
    }

    // 绘制裁剪后的图片
    outputCtx.drawImage(
      img,
      Math.max(0, srcX),
      Math.max(0, srcY),
      Math.min(srcWidth, img.naturalWidth - Math.max(0, srcX)),
      Math.min(srcHeight, img.naturalHeight - Math.max(0, srcY)),
      0,
      0,
      outputWidth,
      outputHeight
    )

    // 转换为blob并调用回调
    outputCanvas.toBlob(
      (blob) => {
        if (blob) {
          const url = URL.createObjectURL(blob)
          onConfirm(url)
          onOpenChange(false)
        }
      },
      'image/jpeg',
      0.9
    )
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
          <DialogTitle>{title}</DialogTitle>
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
