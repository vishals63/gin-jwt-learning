package repository

import (
	"jwt-learning/config"
	"jwt-learning/models"
)

func CreateUser(username string, password string) error {

	query := `INSERT INTO users(username,password)VALUES(@p1,@p2)`

	_, err := config.DB.Exec(query, username, password)

	return err
}

func FetchUserDetails(username string) (*models.User, error) {

	query := `
	SELECT id, username, password
	FROM users
	WHERE username = @p1
	`

	var user models.User

	err := config.DB.QueryRow(
		query,
		username,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
