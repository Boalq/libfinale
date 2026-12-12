package models

import "errors"

var ErrEntryFound = errors.New("the requested book does not exist")
var ErrInvalidInput = errors.New("input is invalid")
