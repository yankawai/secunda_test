package mysql

import (
	"errors"

	mysqlDriver "github.com/go-sql-driver/mysql"

	"taskforge/internal/domain"
)

var ErrNotFound = domain.ErrNotFound

func normalizeWriteError(err error) error {
	if err == nil {
		return nil
	}
	var mysqlErr *mysqlDriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return domain.ErrConflict
	}
	return err
}
