package main

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	_ "modernc.org/sqlite"
)

func Test_SelectClient_WhenOk(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	assert.NoError(t, err)
	defer db.Close()

	clientID := 1

	client, err := selectClient(db, clientID)
	assert.NoError(t, err)
	assert.Equal(t, clientID, client.ID)
	assert.NotEmpty(t, client.FIO)
	assert.NotEmpty(t, client.Login)
	assert.NotEmpty(t, client.Birthday)
	assert.NotEmpty(t, client.Email)
	// напиши тест здесь
}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	assert.NoError(t, err)
	defer db.Close()

	clientID := -1

	client, err := selectClient(db, clientID)
	assert.ErrorIs(t, err, sql.ErrNoRows)

	assert.Equal(t, 0, client.ID)
	assert.Empty(t, client.FIO)
	assert.Empty(t, client.Login)
	assert.Empty(t, client.Birthday)
	assert.Empty(t, client.Email)
	// напиши тест здесь
}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	assert.NoError(t, err)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}
	id, err := insertClient(db, cl)
	assert.NoError(t, err)
	assert.NotZero(t, id)
	cl.ID = int(id)

	client, err := selectClient(db, cl.ID)
	assert.NoError(t, err)
	assert.Equal(t, cl.ID, client.ID)
	assert.Equal(t, cl.FIO, client.FIO)
	assert.Equal(t, cl.Login, client.Login)
	assert.Equal(t, cl.Birthday, client.Birthday)
	assert.Equal(t, cl.Email, client.Email)
	// напиши тест здесь
}

func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	assert.NoError(t, err)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}
	id, err := insertClient(db, cl)
	assert.NoError(t, err)
	assert.NotZero(t, id)
	cl.ID = int(id)

	client, err := selectClient(db, cl.ID)
	assert.NoError(t, err)
	assert.Equal(t, cl.ID, client.ID)
	assert.Equal(t, cl.FIO, client.FIO)
	assert.Equal(t, cl.Login, client.Login)
	assert.Equal(t, cl.Birthday, client.Birthday)
	assert.Equal(t, cl.Email, client.Email)

	err = deleteClient(db, cl.ID)
	assert.NoError(t, err)

	client, err = selectClient(db, cl.ID)
	assert.ErrorIs(t, err, sql.ErrNoRows)
	// напиши тест здесь
}
