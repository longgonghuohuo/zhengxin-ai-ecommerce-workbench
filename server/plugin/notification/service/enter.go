package service

// Service 是 notification 插件的服务聚合入口。
var Service = new(serviceGroup)

type serviceGroup struct {
	Notification *NotificationService
}

func init() {
	Service.Notification = GetNotificationService()
}
