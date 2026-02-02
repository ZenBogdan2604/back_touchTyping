package service

import (
	"errors"
	"typing-backend/models"
)

// Обновление с проверкой
func UpdateUser(id int, user models.User) (models.User, error) {
	if len(user.Name) < 2 {
		return models.User{}, errors.New("Имя слишком короткое")
	}
	return user, nil
}

// Удаление пользователя
func DeleteUser(id int) error {
	return errors.New("Пока не поддерживается")
}
