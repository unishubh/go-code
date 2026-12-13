package repositories

// import (
// 	"context"
// 	"errors"
// 	"go-code/exceptions"
// 	"go-code/infrastructure/logging"
// 	"net/http"

// 	"github.com/go-sql-driver/mysql"
// 	"gorm.io/gorm"
// )

// var logger = logging.New("db")

// type DbCalls interface {
// 	Ping(ctx context.Context) error
// 	GetDummyData() string
// 	Find(condition map[string]interface{}, data interface{}) (interface{}, error)
// 	Create(data interface{}) (interface{}, error)
// 	Update(oldDao interface{}, newDao interface{}) (interface{}, int64, error)
// 	CustomQuery(data interface{}, query string) (interface{}, error)
// }

// type Repository struct {
// 	Db *gorm.DB
// }

// func NewRepository(db *gorm.DB) *Repository {
// 	return &Repository{
// 		Db: db,
// 	}
// }

// func handleDbErr(err error) error {
// 	if err == nil {
// 		return nil
// 	}
// 	var mysqlErr *mysql.MySQLError
// 	logger.Error(context.Background(), "db call failed: %v", err.Error())
// 	if errors.Is(err, gorm.ErrRecordNotFound) {
// 		return exceptions.GenerateNewServerError(exceptions.DBRecordNotFoundError, err, "not able to find results", http.StatusNotFound)
// 	}
// 	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
// 		return exceptions.GenerateNewServerError(exceptions.DBDuplicateKeyError, err, "key already exists", http.StatusConflict)
// 	}
// 	return exceptions.GenerateNewServerError(exceptions.DBReadError, err, "database operation failed", http.StatusInternalServerError)
// }

// func (repo *Repository) ensureDB() error {
// 	if repo == nil || repo.Db == nil {
// 		return exceptions.GenerateNewServerError(exceptions.DBConnectionError, errors.New("database is not initialized"), "database connection unavailable", http.StatusServiceUnavailable)
// 	}
// 	return nil
// }

// func (repo *Repository) Ping(ctx context.Context) error {
// 	if err := repo.ensureDB(); err != nil {
// 		return err
// 	}
// 	sqlDB, err := repo.Db.DB()
// 	if err != nil {
// 		return handleDbErr(err)
// 	}
// 	return handleDbErr(sqlDB.PingContext(ctx))
// }

// func (repo *Repository) GetDummyData() string {
// 	return "Dummy data from database"
// }

// func (repo *Repository) Find(condition map[string]interface{}, data interface{}) (interface{}, error) {
// 	if err := repo.ensureDB(); err != nil {
// 		return nil, err
// 	}
// 	tx := repo.Db.Find(data, condition)
// 	if tx.Error != nil {
// 		return data, handleDbErr(tx.Error)
// 	}
// 	if tx.RowsAffected == 0 {
// 		return data, handleDbErr(gorm.ErrRecordNotFound)
// 	}
// 	return data, nil
// }

// func (repo *Repository) Create(data interface{}) (interface{}, error) {
// 	if err := repo.ensureDB(); err != nil {
// 		return nil, err
// 	}
// 	err := repo.Db.Create(data).Error
// 	return data, handleDbErr(err)
// }

// func (repo *Repository) Update(oldDao interface{}, newDao interface{}) (interface{}, int64, error) {
// 	if err := repo.ensureDB(); err != nil {
// 		return nil, 0, err
// 	}
// 	queryResult := repo.Db.Model(oldDao).Where(oldDao).Updates(newDao)
// 	return oldDao, queryResult.RowsAffected, handleDbErr(queryResult.Error)
// }

// func (repo *Repository) CustomQuery(data interface{}, query string) (interface{}, error) {
// 	if err := repo.ensureDB(); err != nil {
// 		return nil, err
// 	}
// 	err := repo.Db.Raw(query).Scan(data).Error
// 	return data, handleDbErr(err)
// }
