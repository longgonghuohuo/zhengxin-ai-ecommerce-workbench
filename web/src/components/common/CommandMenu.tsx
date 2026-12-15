import React, { useState, useEffect, useImperativeHandle, forwardRef } from 'react'
import { Dialog, DialogContent, DialogHeader, DialogFooter } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { useNavigate } from 'react-router-dom'

interface MenuItem {
  label: string
  func: () => void
}

interface MenuOption {
  label: string
  children: MenuItem[]
}

interface CommandMenuProps {
  menus?: any[] // 路由菜单数据
  onThemeChange?: (darkMode: boolean) => void
  onLogout?: () => void
}

export interface CommandMenuRef {
  open: () => void
}

const CommandMenu = forwardRef<CommandMenuRef, CommandMenuProps>(
  ({ menus = [], onThemeChange, onLogout }, ref) => {
    const [dialogVisible, setDialogVisible] = useState(false)
    const [searchInput, setSearchInput] = useState('')
    const [options, setOptions] = useState<MenuOption[]>([])
    const navigate = useNavigate()

    // 深度遍历菜单
    const deepMenus = (menuList: any[]): MenuItem[] => {
      const arr: MenuItem[] = []
      menuList?.forEach((menu) => {
        if (!menu?.children) return

        if (menu.children && menu.children.length > 0) {
          arr.push(...deepMenus(menu.children))
        } else {
          if (menu.meta?.title && menu.meta.title.indexOf(searchInput) > -1) {
            arr.push({
              label: menu.meta.title,
              func: () => changeRouter(menu),
            })
          }
        }
      })
      return arr
    }

    // 添加快捷菜单
    const addQuickMenu = () => {
      const option: MenuOption = {
        label: '跳转',
        children: [],
      }
      const menuItems = deepMenus(menus)
      option.children.push(...menuItems)
      return option
    }

    // 添加快捷操作
    const addQuickOption = () => {
      const option: MenuOption = {
        label: '操作',
        children: [],
      }
      const quickArr = [
        {
          label: '亮色主题',
          func: () => changeMode(false),
        },
        {
          label: '暗色主题',
          func: () => changeMode(true),
        },
        {
          label: '退出登录',
          func: () => onLogout?.(),
        },
      ]

      option.children.push(...quickArr.filter((item) => item.label.indexOf(searchInput) > -1))
      return option
    }

    // 更新选项
    const updateOptions = () => {
      const newOptions: MenuOption[] = []
      const menuOption = addQuickMenu()
      const actionOption = addQuickOption()

      if (menuOption.children.length > 0) {
        newOptions.push(menuOption)
      }
      if (actionOption.children.length > 0) {
        newOptions.push(actionOption)
      }

      setOptions(newOptions)
    }

    // 路由跳转
    const changeRouter = (menu: any) => {
      const path = menu.path || menu.name

      if (path?.indexOf('http://') > -1 || path?.indexOf('https://') > -1) {
        window.open(path)
      } else {
        navigate(path)
      }
      setDialogVisible(false)
    }

    // 切换主题
    const changeMode = (darkMode: boolean) => {
      onThemeChange?.(darkMode)
      setDialogVisible(false)
    }

    // 关闭对话框
    const close = () => {
      setDialogVisible(false)
      setSearchInput('')
    }

    // 打开对话框
    const open = () => {
      setDialogVisible(true)
    }

    // 暴露方法给父组件
    useImperativeHandle(ref, () => ({
      open,
    }))

    // 监听搜索输入变化
    useEffect(() => {
      updateOptions()
    }, [searchInput, menus])

    return (
      <Dialog open={dialogVisible} onOpenChange={setDialogVisible}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader className="p-0">
            <Input
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              placeholder="请输入你需要快捷到达的功能"
              className="border-0 border-b rounded-none focus-visible:ring-0 text-base"
              autoFocus
            />
          </DialogHeader>

          <div className="max-h-96 overflow-auto py-2">
            {options.map((option, index) => (
              <div key={index}>
                {option.children.length > 0 && (
                  <div className="mt-2 mb-1 text-xs font-semibold text-muted-foreground dark:text-muted-foreground">
                    {option.label}
                  </div>
                )}
                {option.children.map((item, key) => (
                  <div
                    key={`${index}-${key}`}
                    className="text-sm p-2 my-1 hover:bg-muted dark:hover:bg-muted cursor-pointer rounded transition-colors"
                    onClick={item.func}
                  >
                    {item.label}
                  </div>
                ))}
              </div>
            ))}

            {options.every((option) => option.children.length === 0) && (
              <div className="text-center text-muted-foreground py-8">没有找到相关功能</div>
            )}
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={close}>
              关闭
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    )
  }
)

CommandMenu.displayName = 'CommandMenu'

export default CommandMenu
