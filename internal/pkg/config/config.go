package config

type TLSConfig struct {
	Enabled  bool   `yaml:"enabled"`
	CertFile string `yaml:"enabled"` // path to PEM cert
	KeyFile  string `yaml:"enabled"` // path to PEM key
}

type ServerConfig struct {
	Host      string    `yaml:"host"`
	Port      int       `yaml:"port"`
	TLSConfig TLSConfig `yaml:"tls"`
}

type LoggerConfig struct {
	Level string `yaml:"level"`
}

type InfluxDBConfig struct {
	URL   string `yaml:"url"`
	Token string `yaml:"token"`
}

type Config struct {
	ServerConfig   ServerConfig   `yaml:"server"`
	LoggerConfig   LoggerConfig   `yaml:"logger"`
	InfluxDBConfig InfluxDBConfig `yaml:"influxdb"`
}
