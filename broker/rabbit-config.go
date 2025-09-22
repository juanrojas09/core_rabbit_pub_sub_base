package broker

type (
	RabbitMQConfig struct {
		Host string `mapstructure:"host"`
		Port string `mapstructure:"port"`
		User string `mapstructure:"user"`
		Pass string `mapstructure:"pass"`
	}
)

func (rc *RabbitMQConfig) New(host, user, pass string, port string) *RabbitMQConfig {
	return &RabbitMQConfig{
		Host: host,
		User: user,
		Pass: pass,
		Port: port,
	}
}

func (rc *RabbitMQConfig) GetDSN() string {
	return "amqp://" + rc.User + ":" + rc.Pass + "@" + rc.Host + ":" + rc.Port + "/"
}
