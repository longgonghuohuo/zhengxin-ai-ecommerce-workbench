package service

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"

// ArtifactObserver 每当一个 artifact 版本被应用(create/update/rewrite/user_edit)后回调。
// 用途：让业务插件在自己绑定的会话里对 artifact 落成做旁路处理——
// 典型是「文案首次生成 → 写一条 dy_gen_history 归因」。观察者自行按 sessionID 判断是否属于自己。
type ArtifactObserver func(sessionID string, row *model.AgentArtifact)

var artifactObservers []ArtifactObserver

// RegisterArtifactObserver 注册一个 artifact 应用观察者(init 期调用)。
func RegisterArtifactObserver(o ArtifactObserver) {
	if o != nil {
		artifactObservers = append(artifactObservers, o)
	}
}

// notifyArtifactObservers 异步 best-effort 通知所有观察者，绝不阻塞或影响本次 artifact 应用。
func notifyArtifactObservers(sessionID string, row *model.AgentArtifact) {
	if row == nil || len(artifactObservers) == 0 {
		return
	}
	for _, o := range artifactObservers {
		obs := o
		go func() {
			defer func() { _ = recover() }()
			obs(sessionID, row)
		}()
	}
}
