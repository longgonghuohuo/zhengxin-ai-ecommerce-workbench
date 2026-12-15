package config

type Config struct {
	SummaryModel string        `mapstructure:"summary-model" json:"summary-model" yaml:"summary-model"`
	Sandbox      SandboxConfig `mapstructure:"sandbox" json:"sandbox" yaml:"sandbox"`
}

// SandboxConfig AIO Sandbox(代码/命令/文件执行沙箱)对接配置。
// 后端持私钥现签短时 RS256 JWT，走 Bearer 调 base-url 的 REST 接口。
type SandboxConfig struct {
	Enabled       bool   `mapstructure:"enabled" json:"enabled" yaml:"enabled"`                         // 总开关：关则不挂任何沙箱工具
	BaseURL       string `mapstructure:"base-url" json:"base-url" yaml:"base-url"`                      // 例：http://aio-sandbox:8080（同机容器内网名）
	PublicBaseURL string `mapstructure:"public-base-url" json:"public-base-url" yaml:"public-base-url"` // 浏览器可达的公网地址(VNC 直播用，如 https://host/sandbox 反代)；空=用 base-url
	JWTPrivateKey string `mapstructure:"jwt-private-key" json:"jwt-private-key" yaml:"jwt-private-key"` // RS256 私钥 PEM(与沙箱 JWT_PUBLIC_KEY 配对)
	Timeout       int    `mapstructure:"timeout" json:"timeout" yaml:"timeout"`                         // 单次请求超时(秒)，默认 60
	// Instances 额外沙箱实例(多开分流：并发会话按会话粘性分配到不同实例，浏览器/文件系统互不干扰)。
	// 主 base-url/public-base-url 是 0 号实例；这里按序追加 1..N 号。所有实例共用同一 jwt-private-key。
	Instances []SandboxInstance `mapstructure:"instances" json:"instances" yaml:"instances"`
	// MinWarm 常驻热机的实例数(含 0 号)。默认 0=全部常驻(不动态启停)。
	// 配了 docker-sock 且 MinWarm < 实例总数时：超出部分空闲 30 分钟自动停机省内存，需要时秒级实时开机。
	MinWarm int `mapstructure:"min-warm" json:"min-warm" yaml:"min-warm"`
	// DockerSock 宿主机 Docker socket 在本容器内的挂载路径(如 /var/run/docker.sock)。
	// 空=不做动态启停。挂 socket 等于给本服务宿主机 root 权限，仅在自有服务器使用。
	DockerSock string `mapstructure:"docker-sock" json:"docker-sock" yaml:"docker-sock"`
}

// SandboxInstance 一个额外沙箱实例的地址对。
type SandboxInstance struct {
	BaseURL       string `mapstructure:"base-url" json:"base-url" yaml:"base-url"`                      // 后端调用地址(容器内网名/回环)
	PublicBaseURL string `mapstructure:"public-base-url" json:"public-base-url" yaml:"public-base-url"` // 浏览器可达地址(VNC 直播)；空=用 base-url
	ContainerName string `mapstructure:"container-name" json:"container-name" yaml:"container-name"`    // 容器名(动态启停用)；空=不参与启停
}
