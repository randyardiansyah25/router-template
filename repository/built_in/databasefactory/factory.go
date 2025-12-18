package databasefactory

import (
	"errors"
	"os"
)

var AppDb Database

func GetDatabase() (db Database, err error) {
	driverName := os.Getenv("app.database_driver")
	if driverName == "" {
		driverName = DRIVER_MOCK
	}

	switch driverName {
	case DRIVER_MYSQL:
		return newMysqlImpl(), nil
	case DRIVER_MOCK:
		return newMockImpl(), nil
	default:
		return db, errors.New("unimplement database driver")
	}
}
