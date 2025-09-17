package internal

type (
	RabbitMQConfig struct {
		Host string `mapstructure:"host"`
		Port int    `mapstructure:"port"`
		User string `mapstructure:"user"`
		Pass string `mapstructure:"pass"`
	}
)

func (rc *RabbitMQConfig) New(host, user, pass string, port int) *RabbitMQConfig {
	return &RabbitMQConfig{
		Host: host,
		User: user,
		Pass: pass,
		Port: port,
	}
}

func (rc *RabbitMQConfig) GetDSN() string {
	return "amqp://" + rc.User + ":" + rc.Pass + "@" + rc.Host + ":" + string(rune(rc.Port)) + "/"
}
