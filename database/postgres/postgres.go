package postgres

import (
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"thugcorp.io/alpaca/logger"
)

type postgresDatabase struct {
	db     *gorm.DB
	logger *logger.Logger
}

type PostgresDatabase interface {
	GetDB() *gorm.DB
}

func NewPostgresDatabase(db *gorm.DB, logger *logger.Logger) PostgresDatabase {
	return &postgresDatabase{db: db, logger: logger}
}

func (pd *postgresDatabase) GetDB() *gorm.DB {
	if pd.db != nil {
		return pd.db
	}

	// Prefer single DATABASE_URL (Render/Postgres standard). Example:
	// postgres://user:pass@host:port/dbname?sslmode=require
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Build DSN from discrete env vars as a fallback.
		// Default sslmode to require in production unless explicitly disabled.
		sslmode := os.Getenv("DB_SSLMODE")
		if sslmode == "" {
			sslmode = "require"
		}
		dsn = "host=" + os.Getenv("DB_HOST") +
			" user=" + os.Getenv("DB_USER") +
			" password=" + os.Getenv("DB_PASSWORD") +
			" dbname=" + os.Getenv("DB_NAME") +
			" port=" + os.Getenv("DB_PORT") +
			" sslmode=" + sslmode + " TimeZone=UTC"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		pd.logger.Error("Failed to connect to Postgres database", err)
		return nil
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
	pd.db = db
	return pd.db
}
