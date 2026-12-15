import React, { useState, useRef } from 'react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { X, Plus } from 'lucide-react'

interface ArrayCtrlProps {
  value: string[]
  onChange: (value: string[]) => void
  editable?: boolean
}

const ArrayCtrl: React.FC<ArrayCtrlProps> = ({ value = [], onChange, editable = false }) => {
  const [inputVisible, setInputVisible] = useState(false)
  const [inputValue, setInputValue] = useState('')
  const inputRef = useRef<HTMLInputElement>(null)

  const handleClose = (tag: string) => {
    const newValue = value.filter((item) => item !== tag)
    onChange(newValue)
  }

  const showInput = () => {
    setInputVisible(true)
    setTimeout(() => {
      inputRef.current?.focus()
    }, 0)
  }

  const handleInputConfirm = () => {
    if (inputValue.trim()) {
      const newValue = [...value, inputValue.trim()]
      onChange(newValue)
    }
    setInputVisible(false)
    setInputValue('')
  }

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter') {
      handleInputConfirm()
    }
  }

  return (
    <div className="flex gap-2 flex-wrap">
      {value.map((tag, index) => (
        <Badge key={`${tag}-${index}`} variant="secondary" className="flex items-center gap-1">
          {tag}
          {editable && (
            <X
              className="h-3 w-3 cursor-pointer hover:text-destructive"
              onClick={() => handleClose(tag)}
            />
          )}
        </Badge>
      ))}

      {editable && (
        <>
          {inputVisible ? (
            <Input
              ref={inputRef}
              value={inputValue}
              onChange={(e) => setInputValue(e.target.value)}
              onKeyPress={handleKeyPress}
              onBlur={handleInputConfirm}
              className="w-20 h-6"
            />
          ) : (
            <Button variant="outline" size="sm" onClick={showInput} className="h-6 px-2 text-xs">
              <Plus className="h-3 w-3 mr-1" />
              新增
            </Button>
          )}
        </>
      )}
    </div>
  )
}

export default ArrayCtrl
