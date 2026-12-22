package main

import (
	"github.com/google/uuid"
)

type Book struct {
	ID     uuid.UUID
	Name   string
	Author string
}
