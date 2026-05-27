package database

import (
	_ "embed"
)

//go:embed schema.sql
var schemaSQL string

func RunMigrations() error {
	_, err := DB.Exec(schemaSQL)
	if err != nil {
		return err
	}
	return nil
}
