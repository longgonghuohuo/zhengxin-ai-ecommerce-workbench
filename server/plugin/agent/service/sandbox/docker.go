// docker.go 极简 Docker Engine API 客户端(unix socket)：只做已存在容器的 start/stop。
// 用于沙箱实例的「实时开机/空闲停机」。需要把宿主机 /var/run/docker.sock 挂进本服务容器，
// 并在 agent.sandbox.docker-sock 配置该路径；不配置则动态启停整体停用(纯常驻池)。
package sandbox

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"

	agentplugin "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/plugin"
)

var (
	dockerCli     *http.Client
	dockerCliOnce sync.Once
)

func dockerHTTP() *http.Client {
	dockerCliOnce.Do(func() {
		sock := agentplugin.Config.Sandbox.DockerSock
		dockerCli = &http.Client{
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					var d net.Dialer
					return d.DialContext(ctx, "unix", sock)
				},
			},
		}
	})
	return dockerCli
}

// dockerPost 调 Docker Engine API(POST，无 body)。2xx/304(已是目标状态) 视为成功。
func dockerPost(ctx context.Context, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://docker"+path, nil)
	if err != nil {
		return err
	}
	resp, err := dockerHTTP().Do(req)
	if err != nil {
		return fmt.Errorf("docker api 不可达(docker-sock 挂载了吗?): %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 300 || resp.StatusCode == http.StatusNotModified {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return fmt.Errorf("docker api %s → HTTP %d: %s", path, resp.StatusCode, string(body))
}

// dockerStart 启动已存在的容器(秒级；容器不存在会报 404)。
func dockerStart(ctx context.Context, name string) error {
	return dockerPost(ctx, "/containers/"+name+"/start")
}

// dockerStop 停止容器(默认 10s 优雅期)。
func dockerStop(ctx context.Context, name string) error {
	return dockerPost(ctx, "/containers/"+name+"/stop?t=10")
}
