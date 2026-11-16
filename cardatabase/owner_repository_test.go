package main

import (
	"testing"

	"cardatabase/internal/domain"
	"cardatabase/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveOwner(t *testing.T) {
	repo := repository.NewOwnerRepository(setupTestDB(t))

	require.NoError(t, repo.Save(&domain.Owner{Firstname: "Lucy", Lastname: "Smith"}))

	owner, err := repo.FindByFirstname("Lucy")
	require.NoError(t, err)
	assert.Equal(t, "Lucy", owner.Firstname)
}

func TestDeleteOwners(t *testing.T) {
	repo := repository.NewOwnerRepository(setupTestDB(t))

	require.NoError(t, repo.Save(&domain.Owner{Firstname: "Lisa", Lastname: "Morrison"}))
	require.NoError(t, repo.DeleteAll())

	count, err := repo.Count()
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}
