package config

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"

	"gorm.io/gorm"
)

type DBConfig struct {
    Connection  string `json:"connection"`
    Host     	string `json:"host"`
    Port     	string `json:"port"`
    User    	string `json:"user"`
    Pass     	string `json:"pass"`
    Name     	string `json:"name"`
}

type Dialector func(string) gorm.Dialector

type DBConnection struct {
	DNS		string
	Open	Dialector
}

func BuildConnection(cfg DBConfig) DBConnection {
    switch cfg.Connection {
		case "mysql":
			return DBConnection{
				DNS: fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
					cfg.User, cfg.Pass, cfg.Host, cfg.Port, cfg.Name),
				Open: mysql.Open,
			}

		case "postgres":
			return DBConnection{
				DNS: fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
					cfg.User, cfg.Pass, cfg.Host, cfg.Port, cfg.Name),
				Open: postgres.Open,
			}

		case "sqlite":
			return DBConnection{
				DNS: cfg.Name,
				Open: sqlite.Open,
			}

		default:
			panic("Unsupported driver: " + cfg.Connection)
    }
}
