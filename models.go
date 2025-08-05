package main

import "time"

type User struct {
	ExternalID  string    `gorm:"primaryKey" json:"external_id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	DateOfBirth time.Time `json:"date_of_birth"`
}
