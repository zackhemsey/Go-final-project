package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
id INTEGER PRIMARY KEY AUTOINCREMENT,
date CHAR(8) NOT NULL DEFAULT '',
title VARCHAR(225) NOT NULL,
comment TEXT,
repeat VARCHAR(128)
);
CREATE INDEX IF NOT EXISTS idc_date ON scheduler(date);
`

func Init(dbFile string) error {
	//проверим дб 
	_, err := os.Stat(dbFile)
	needSchema := os.IsNotExist(err)

	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	if needSchema {
		_, err = DB.Exec(schema)
		if err != nil {
			return err
		}
	}
	return nil
}