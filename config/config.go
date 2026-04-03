package config

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

type Config struct {
	DB *sql.DB
}

func NewConfig() *Config {
	return &Config{}
}

func (c *Config) ConnectDB(dbPath string) error {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}

	err = db.Ping()
	if err != nil {
		return err
	}

	c.DB = db
	log.Println("Connected to SQLite database")
	return nil
}

func (c *Config) CloseDB() {
	if c.DB != nil {
		c.DB.Close()
	}
}