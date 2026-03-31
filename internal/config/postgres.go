package config

type PostgresConfig struct {
	Host       string
	Port       int
	DbUser     string
	DbPassword string
	DbName     string
}
