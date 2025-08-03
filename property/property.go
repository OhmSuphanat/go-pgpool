package property

import (
	"log"

	"github.com/kelseyhightower/envconfig"
)

type config struct {
	Server server
	PgPool pgPool
}

var cfg config

func Get() config {
	return cfg
}

func Init() {
	if err := envconfig.Process("", &cfg); err != nil {
		log.Fatalf("read env error: %+v", err)
	}
}

type server struct {
	Host string `envconfig:"HOST"`
	Port string `envconfig:"PORT"`
}

type pgPool struct {
	PgHosts     []string `envconfig:"PG_HOSTS"`
	PgPorts     []string `envconfig:"PG_PORTS"`
	PgDatabases []string `envconfig:"PG_DATABASES"`
	PgSchemas   []string `envconfig:"PG_SCHEMAS"`
	Usernames   []string `envconfig:"PG_USERNAMES"`
	Passwords   []string `envconfig:"PG_PASSWORDS"`
}
