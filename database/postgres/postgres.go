package postgres

import (
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"thugcorp.io/alpaca/logger"
)

type postgresDatabase struct {
	db *gorm.DB
	logger *logger.Logger
}

type PostgresDatabase interface {
	GetDB() *gorm.DB
}

func NewPostgresDatabase(db *gorm.DB, logger *logger.Logger) PostgresDatabase {
	return &postgresDatabase{
		db: db,
		logger: logger,
	}
}

func (pd *postgresDatabase) GetDB() *gorm.DB  {
	dsn := "host=" + os.Getenv("DB_HOST") +
		" user=" + os.Getenv("DB_USER") +
		" password=" + os.Getenv("DB_PASSWORD") +
		" dbname=" + os.Getenv("DB_NAME") +
		" port=" + os.Getenv("DB_PORT") +
		" sslmode=disable TimeZone=UTC"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
	})
	
	if err != nil {
		pd.logger.Error("Failed to connect to Postgres database", err)
		return nil
	}

	// Run migrations
	if err := db.AutoMigrate(); err != nil {
		pd.logger.Error("Failed to run migrations", err)
	}

	// Set connection pool
	sqlDB, err := db.DB()
	if err != nil {
		pd.logger.Error("Failed to get database instance", err)
		return nil
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(0)

	pd.logger.Info("Successfully connected to Postgres database")
	return db
}



