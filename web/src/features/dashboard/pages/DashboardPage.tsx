import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Badge } from '@/components/ui/badge'
import {
  Users,
  ShoppingCart,
  TrendingUp,
  DollarSign,
  ArrowUpRight,
  ArrowDownRight,
  Activity,
  CreditCard,
  Download,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { MeetingAssistantEntryCard } from '@/plugins/meeting-assistant/components/meeting-assistant-entry-card'

// Mock 数据
const statsData = [
  {
    title: '总用户数',
    value: '12,486',
    change: '+12.5%',
    trend: 'up',
    icon: Users,
    color: 'text-blue-600',
    bgColor: 'bg-blue-100',
  },
  {
    title: '总订单',
    value: '8,642',
    change: '+8.2%',
    trend: 'up',
    icon: ShoppingCart,
    color: 'text-green-600',
    bgColor: 'bg-green-100',
  },
  {
    title: '总收入',
    value: '¥428,900',
    change: '-3.1%',
    trend: 'down',
    icon: DollarSign,
    color: 'text-yellow-600',
    bgColor: 'bg-yellow-100',
  },
  {
    title: '增长率',
    value: '23.5%',
    change: '+4.3%',
    trend: 'up',
    icon: TrendingUp,
    color: 'text-purple-600',
    bgColor: 'bg-purple-100',
  },
]

const recentActivities = [
  { id: 1, user: '张三', action: '创建了新订单', time: '5分钟前', status: 'success' },
  { id: 2, user: '李四', action: '更新了用户信息', time: '12分钟前', status: 'info' },
  { id: 3, user: '王五', action: '删除了商品', time: '1小时前', status: 'warning' },
  { id: 4, user: '赵六', action: '完成了支付', time: '2小时前', status: 'success' },
  { id: 5, user: '钱七', action: '提交了退款申请', time: '3小时前', status: 'error' },
]

const topProducts = [
  { name: '产品 A', sales: 1234, revenue: '¥12,340', progress: 85 },
  { name: '产品 B', sales: 987, revenue: '¥9,870', progress: 72 },
  { name: '产品 C', sales: 756, revenue: '¥7,560', progress: 58 },
  { name: '产品 D', sales: 543, revenue: '¥5,430', progress: 45 },
  { name: '产品 E', sales: 321, revenue: '¥3,210', progress: 28 },
]

function DashboardPage() {
  return (
    <div className="space-y-6">
      {/* 页面标题 */}
      <div>
        <h1 className="text-3xl font-bold">仪表板</h1>
        <p className="text-muted-foreground">欢迎回来，这是您的数据概览</p>
      </div>

      {/* 会议助理入口（有 MeetingAssistant 菜单权限才渲染） */}
      <MeetingAssistantEntryCard />

      {/* 统计卡片 */}
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        {statsData.map((stat, index) => {
          const Icon = stat.icon
          return (
            <Card key={index}>
              <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                <CardTitle className="text-sm font-medium">{stat.title}</CardTitle>
                <div className={`p-2 rounded-lg ${stat.bgColor}`}>
                  <Icon className={`h-4 w-4 ${stat.color}`} />
                </div>
              </CardHeader>
              <CardContent>
                <div className="text-2xl font-bold">{stat.value}</div>
                <div className="flex items-center text-xs text-muted-foreground">
                  {stat.trend === 'up' ? (
                    <ArrowUpRight className="mr-1 h-3 w-3 text-green-500" />
                  ) : (
                    <ArrowDownRight className="mr-1 h-3 w-3 text-red-500" />
                  )}
                  <span className={stat.trend === 'up' ? 'text-green-500' : 'text-red-500'}>
                    {stat.change}
                  </span>
                  <span className="ml-1">较上月</span>
                </div>
              </CardContent>
            </Card>
          )
        })}
      </div>

      {/* 主要内容区域 */}
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-7">
        {/* 图表区域 */}
        <Card className="col-span-4">
          <CardHeader>
            <CardTitle>收入概览</CardTitle>
            <CardDescription>本月收入趋势图</CardDescription>
          </CardHeader>
          <CardContent>
            {/* 这里可以放置图表组件，暂时用占位符 */}
            <div className="h-[300px] flex items-center justify-center bg-muted rounded-lg">
              <p className="text-muted-foreground">图表区域（集成 Recharts 后显示）</p>
            </div>
          </CardContent>
        </Card>

        {/* 最近活动 */}
        <Card className="col-span-3">
          <CardHeader>
            <CardTitle>最近活动</CardTitle>
            <CardDescription>系统最新动态</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              {recentActivities.map((activity) => (
                <div key={activity.id} className="flex items-center">
                  <Activity className="mr-2 h-4 w-4 text-muted-foreground" />
                  <div className="flex-1 space-y-1">
                    <p className="text-sm font-medium leading-none">
                      {activity.user} {activity.action}
                    </p>
                    <p className="text-sm text-muted-foreground">{activity.time}</p>
                  </div>
                  <Badge
                    variant={
                      activity.status === 'success'
                        ? 'default'
                        : activity.status === 'error'
                          ? 'destructive'
                          : activity.status === 'warning'
                            ? 'secondary'
                            : 'outline'
                    }
                  >
                    {activity.status}
                  </Badge>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      </div>

      {/* 标签页区域 */}
      <Tabs defaultValue="overview" className="space-y-4">
        <TabsList>
          <TabsTrigger value="overview">概览</TabsTrigger>
          <TabsTrigger value="analytics">分析</TabsTrigger>
          <TabsTrigger value="reports">报告</TabsTrigger>
        </TabsList>

        <TabsContent value="overview" className="space-y-4">
          <div className="grid gap-4 md:grid-cols-2">
            {/* 热门产品 */}
            <Card>
              <CardHeader>
                <CardTitle>热门产品</CardTitle>
                <CardDescription>本月销量最高的产品</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  {topProducts.map((product, index) => (
                    <div key={index} className="space-y-2">
                      <div className="flex items-center justify-between">
                        <div>
                          <p className="text-sm font-medium">{product.name}</p>
                          <p className="text-xs text-muted-foreground">{product.sales} 销量</p>
                        </div>
                        <div className="text-right">
                          <p className="text-sm font-medium">{product.revenue}</p>
                          <p className="text-xs text-muted-foreground">收入</p>
                        </div>
                      </div>
                      <Progress value={product.progress} className="h-2" />
                    </div>
                  ))}
                </div>
              </CardContent>
            </Card>

            {/* 快捷操作 */}
            <Card>
              <CardHeader>
                <CardTitle>快捷操作</CardTitle>
                <CardDescription>常用功能快速访问</CardDescription>
              </CardHeader>
              <CardContent className="grid gap-2">
                <Button className="w-full justify-start" variant="outline">
                  <Users className="mr-2 h-4 w-4" />
                  用户管理
                </Button>
                <Button className="w-full justify-start" variant="outline">
                  <ShoppingCart className="mr-2 h-4 w-4" />
                  订单管理
                </Button>
                <Button className="w-full justify-start" variant="outline">
                  <CreditCard className="mr-2 h-4 w-4" />
                  财务管理
                </Button>
                <Button className="w-full justify-start" variant="outline">
                  <Download className="mr-2 h-4 w-4" />
                  导出报表
                </Button>
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        <TabsContent value="analytics">
          <Card>
            <CardHeader>
              <CardTitle>数据分析</CardTitle>
              <CardDescription>深入的数据分析内容</CardDescription>
            </CardHeader>
            <CardContent>
              <p className="text-muted-foreground">分析内容开发中...</p>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="reports">
          <Card>
            <CardHeader>
              <CardTitle>报告中心</CardTitle>
              <CardDescription>各类报告生成和下载</CardDescription>
            </CardHeader>
            <CardContent>
              <p className="text-muted-foreground">报告功能开发中...</p>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>
    </div>
  )
}

export default DashboardPage
