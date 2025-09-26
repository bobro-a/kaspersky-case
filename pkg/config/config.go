package config

const (
	port         = ":8080"
	countWorkers = 4
	queueSize    = 64
	maxExecTime  = 500
	minExecTime  = 100
)

type ConfigApp struct {
	Port         string
	CountWorkers int64
}

type ConfigWorker struct {
	QueueSize   int64
	MaxExecTime int64
	MinExecTime int64
}

func NewConfigApp() *ConfigApp {
	return &ConfigApp{
		Port:         port,
		CountWorkers: countWorkers,
	}
}

func NewConfigWorker() *ConfigWorker {
	return &ConfigWorker{
		QueueSize:   queueSize,
		MaxExecTime: maxExecTime,
		MinExecTime: minExecTime,
	}
}
