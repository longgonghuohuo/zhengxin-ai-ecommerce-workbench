package service

type serviceGroup struct {
	Engine *Engine
}

var Service = new(serviceGroup)

func RefreshEngine() error {
	engine, err := NewEngineFromEnv()
	if err != nil {
		Service.Engine = nil
		return err
	}
	Service.Engine = engine
	return nil
}
