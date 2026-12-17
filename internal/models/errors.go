package models

import "errors"

// общие ошибки бизнес-логики
var (
	ErrInvalid  = errors.New("некорректные данные")
	ErrNotFound = errors.New("запись не найдена")
	ErrConflict = errors.New("версия уже существует")
)
