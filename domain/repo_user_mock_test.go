// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package domain

import (
	"errors"
	"testing"
)

func TestUserMockRepo_GetUserByID(t *testing.T) {
	repo := NewUserMockRepo()

	user, err := repo.GetUserByID("1")
	if err != nil {
		t.Fatalf("GetUserByID(1): %v", err)
	}
	if user.ID != "1" || user.Name != "John" {
		t.Fatalf("unexpected user: %+v", user)
	}

	user.Name = "mutated"
	stored, err := repo.GetUserByID("1")
	if err != nil {
		t.Fatalf("GetUserByID(1) after mutate: %v", err)
	}
	if stored.Name != "John" {
		t.Fatalf("GetUserByID returned aliased data: %+v", stored)
	}
}

func TestUserMockRepo_GetUserByID_NotFound(t *testing.T) {
	repo := NewUserMockRepo()

	_, err := repo.GetUserByID("missing")
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got: %v", err)
	}
}
