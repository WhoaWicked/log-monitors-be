package models

import "time"

type Log struct {
	ID        string    `db:"id" json:"id"`
	Timestamp time.Time `db:"timestamp" json:"timestamp"`
	Service   string    `db:"service" json:"service"`
	Level     string    `db:"level" json:"level"`
	Message   string    `db:"message" json:"message"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type LogStats struct {
	Bucket time.Time `db:"bucket" json:"bucket"`
	Level  string    `db:"level" json:"level"`
	Count  int       `db:"count" json:"count"`
}
