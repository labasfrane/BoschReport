package db

import (
	"boschreport/config"
	"database/sql"
	"fmt"

	_ "github.com/sijms/go-ora/v2"
)

func ImportData(cfg config.Config, rows []map[string]string) error {
	connStr := fmt.Sprintf("oracle://%s:%s@%s:%s/%s", cfg.OracleUser, cfg.OraclePassword, cfg.OracleHost, cfg.OraclePort, cfg.OracleService)

	db, err := sql.Open("oracle", connStr)
	if err != nil {
		return err
	}

	err = db.Ping()
	if err != nil {
		return fmt.Errorf("Oracle connection failed: %s", err)
	}

	fmt.Println("Ping to Oracle OK!")
	defer db.Close()

	return nil
}

//novi12c	item01@//192.168.16.143:1521/orcl
