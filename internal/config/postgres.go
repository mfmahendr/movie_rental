package config

import "time"

type PostgresConfig struct {
	Host       string
	Port       int
	DbUser     string
	DbPassword string
	DbName     string

	MaxConnLifetimeJitter time.Duration
	MaxConnIdleTime       time.Duration
	MaxConns              int32
	MinConns              int32
}
