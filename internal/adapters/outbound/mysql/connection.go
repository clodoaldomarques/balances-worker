package mysql

import (
	"context"
	"database/sql"

	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"

	_ "github.com/go-sql-driver/mysql"
)

// Connect opens and verifies the pool supplied to the composition root.
func Connect(connectionString string) (*sql.DB, error) {
	db, err := sql.Open("mysql", connectionString)
	if err != nil {
		logger.Error(context.Background(), "error on connect database", logger.Fields{
			"error":             err.Error(),
			"connection_string": connectionString,
		})
		return nil, err
	}
	if err = db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
