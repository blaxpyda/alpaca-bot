package user

import (
	"thugcorp.io/alpaca/database/postgres"
	"thugcorp.io/alpaca/logger"
	models "thugcorp.io/alpaca/models/user"
)


type userRepository struct {
	db postgres.PostgresDatabase
	logger *logger.Logger
}

type UserRepository interface {
	SaveAlpacaUser(user *models.User) error
	GetAlpacaUserByID(userID string) (*models.User, error)
}

func NewUserRepository(db postgres.PostgresDatabase, logger *logger.Logger) UserRepository {
	return &userRepository{
		db: db,
		logger: logger,
	}
}

func (ur *userRepository) SaveAlpacaUser(user *models.User) error {
	result := ur.db.GetDB().Save(user)
	if result.Error != nil {
		ur.logger.Error("Failed to save Alpaca user", result.Error)
		return result.Error
	}
	ur.logger.Info("Successfully saved Alpaca user")
	return nil
}

func (ur *userRepository) GetAlpacaUserByID(userID string) (*models.User, error) {
	var user models.User
	result := ur.db.GetDB().First(&user, "user_id = ?", userID)
	if result.Error != nil {
		ur.logger.Error("Failed to get Alpaca user by ID", result.Error)
		return nil, result.Error
	}
	ur.logger.Info("Successfully retrieved Alpaca user by ID")
	return &user, nil
}