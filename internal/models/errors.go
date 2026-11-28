package models

import "errors"

var NoEntryFound = errors.New("The requested book does not exist")
var InvalidInput = errors.New("Input is invalid.")
