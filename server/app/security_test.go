package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"tuneslap/database"
	"tuneslap/models"
	"tuneslap/router"
	"tuneslap/services"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// These tests drive the real middleware and routes. They need MongoDB on
// localhost:27017 and Redis on localhost:6379, and skip without them. They use
// their own database so other packages' cleanup cannot race them.

func newSecurityApp(t *testing.T) *fiber.App {
	t.Helper()
	for key, value := range map[string]string{
		"JWT_SECRET":          "security-test-secret",
		"MONGODB_URI":         "mongodb://localhost:27017",
		"DATABASE":            "tuneslap_security_test",
		"REDIS_URL":           "localhost:6379",
		"REDIS_USERNAME":      "",
		"REDIS_PASSWORD":      "",
		"STORAGE_PROVIDER":    "s3",
		"S3_ENDPOINT":         "http://localhost:9000",
		"S3_ACCESS_KEY":       "test-access",
		"S3_SECRET_KEY":       "test-secret",
		"USER_UPLOADS_BUCKET": "test-uploads",
		"DEMO_MODE":           "false",
		"MAX_STORAGE_BYTES":   "",
		"MAX_UPLOAD_BYTES":    "",
	} {
		t.Setenv(key, value)
	}

	if err := database.StartMongoDB(); err != nil {
		t.Skipf("MongoDB not available: %v", err)
	}
	t.Cleanup(database.CloseMongoDB)
	database.InitRedis()
	if database.GetRedisClient().Ping(context.Background()).Err() != nil {
		t.Skip("Redis not available")
	}
	t.Cleanup(func() { database.CloseRedis() })

	app := fiber.New()
	attachMiddleware(app)
	router.SetupRoutes(app)
	return app
}

func insert(t *testing.T, collection string, document interface{}) {
	t.Helper()
	_, err := database.GetCollection(collection).InsertOne(context.Background(), document)
	require.NoError(t, err)
}

func load[T any](t *testing.T, collection string, id primitive.ObjectID) T {
	t.Helper()
	var result T
	require.NoError(t, database.GetCollection(collection).FindOne(context.Background(), bson.M{"_id": id}).Decode(&result))
	return result
}

func newUser(t *testing.T, name string) (models.User, string) {
	t.Helper()
	id := primitive.NewObjectID()
	hash, err := services.HashPassword("original-password")
	require.NoError(t, err)
	user := models.User{
		ID:           id,
		Name:         name,
		Email:        id.Hex() + "@example.com",
		PasswordHash: hash,
		ImageUrl:     "https://example.com/" + name + ".png",
	}
	insert(t, "users", user)
	token, err := services.GenerateJWT(id.Hex())
	require.NoError(t, err)
	return user, token
}

func newMedia(t *testing.T, author primitive.ObjectID) models.Media {
	t.Helper()
	media := models.Media{
		ID:          primitive.NewObjectID(),
		AuthorId:    author,
		MediaType:   "audio",
		FileName:    "horn.mp3",
		Description: "original",
		FileUrl:     "https://example.com/private/horn.mp3",
	}
	insert(t, "media", media)
	return media
}

func call(t *testing.T, app *fiber.App, method, path, token string, body interface{}) (int, string) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(responseBody)
}

func TestResponsesAreNotSharedBetweenUsers(t *testing.T) {
	app := newSecurityApp(t)
	alice, aliceToken := newUser(t, "alice")
	bob, bobToken := newUser(t, "bob")

	status, body := call(t, app, "GET", "/api/v1/users/me", aliceToken, nil)
	require.Equal(t, http.StatusOK, status)
	require.Contains(t, body, alice.Email)

	status, body = call(t, app, "GET", "/api/v1/users/me", bobToken, nil)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, bob.Email)
	assert.NotContains(t, body, alice.Email)

	status, body = call(t, app, "GET", "/api/v1/users/me", "", nil)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.NotContains(t, body, alice.Email)
}

func TestForgotPasswordLeavesAccountUntouched(t *testing.T) {
	app := newSecurityApp(t)
	user, _ := newUser(t, "carol")

	status, body := call(t, app, "POST", "/api/v1/auth/forgot", "", fiber.Map{"email": user.Email})

	after := load[models.User](t, "users", user.ID)
	assert.Equal(t, user.Name, after.Name)
	assert.Equal(t, user.PasswordHash, after.PasswordHash)
	assert.Equal(t, user.ImageUrl, after.ImageUrl)
	assert.Nil(t, after.ResetToken)

	// Unknown accounts must be indistinguishable
	unknownStatus, unknownBody := call(t, app, "POST", "/api/v1/auth/forgot", "", fiber.Map{"email": "nobody@example.com"})
	assert.Equal(t, http.StatusNotImplemented, status)
	assert.Equal(t, status, unknownStatus)
	assert.Equal(t, body, unknownBody)
}

func TestResetPasswordKeepsProfile(t *testing.T) {
	app := newSecurityApp(t)
	user, _ := newUser(t, "dave")
	resetToken := "reset-" + primitive.NewObjectID().Hex() + "-abcdefgh"
	_, err := database.GetCollection("users").UpdateOne(context.Background(), bson.M{"_id": user.ID},
		bson.M{"$set": bson.M{"resetToken": resetToken, "resetExpiresAt": time.Now().Add(time.Hour)}})
	require.NoError(t, err)

	status, body := call(t, app, "POST", "/api/v1/auth/reset", "", fiber.Map{"token": resetToken, "password": "a-new-password"})
	require.Equal(t, http.StatusOK, status, body)

	after := load[models.User](t, "users", user.ID)
	assert.Equal(t, user.Name, after.Name)
	assert.Equal(t, user.ImageUrl, after.ImageUrl)
	assert.NoError(t, services.CheckPasswordHash("a-new-password", after.PasswordHash))
	assert.Nil(t, after.ResetToken)
	assert.Nil(t, after.ResetExpiresAt)
}

func TestUpdateMediaRejectsNonOwner(t *testing.T) {
	app := newSecurityApp(t)
	owner, ownerToken := newUser(t, "erin")
	_, otherToken := newUser(t, "mallory")
	media := newMedia(t, owner.ID)
	path := "/api/v1/media/" + media.ID.Hex()

	status, _ := call(t, app, "PATCH", path, otherToken, fiber.Map{"description": "overwritten"})
	assert.GreaterOrEqual(t, status, 400)
	assert.Equal(t, "original", load[models.Media](t, "media", media.ID).Description)

	status, body := call(t, app, "PATCH", path, ownerToken, fiber.Map{"description": "renamed"})
	require.Equal(t, http.StatusOK, status, body)
	assert.Equal(t, "renamed", load[models.Media](t, "media", media.ID).Description)
}

func TestKeysCannotReferenceAnotherUsersMedia(t *testing.T) {
	app := newSecurityApp(t)
	victim, _ := newUser(t, "frank")
	attacker, attackerToken := newUser(t, "mallory")
	editor, editorToken := newUser(t, "grace")
	secret := newMedia(t, victim.ID)
	own := newMedia(t, attacker.ID)

	board := models.Board{
		ID:            primitive.NewObjectID(),
		AuthorId:      attacker.ID,
		Name:          "board",
		Collaborators: []models.Collaborator{{ID: primitive.NewObjectID(), UserId: editor.ID, Role: "editor"}},
		Keys:          []models.Key{},
	}
	insert(t, "boards", board)
	keys := "/api/v1/boards/" + board.ID.Hex() + "/keys"
	newKey := func(audio, image string) fiber.Map {
		key := fiber.Map{"boardId": board.ID.Hex(), "name": "horn", "hotKey": "a", "audioMediaId": audio}
		if image != "" {
			key["imageMediaId"] = image
		}
		return key
	}

	status, body := call(t, app, "POST", keys, attackerToken, newKey(secret.ID.Hex(), ""))
	assert.Equal(t, http.StatusBadRequest, status)
	assert.NotContains(t, body, secret.FileUrl)
	status, _ = call(t, app, "POST", keys, attackerToken, newKey(own.ID.Hex(), secret.ID.Hex()))
	assert.Equal(t, http.StatusBadRequest, status)
	require.Empty(t, load[models.Board](t, "boards", board.ID).Keys)

	status, body = call(t, app, "POST", keys, attackerToken, newKey(own.ID.Hex(), ""))
	require.Equal(t, http.StatusCreated, status, body)
	keyPath := keys + "/" + load[models.Board](t, "boards", board.ID).Keys[0].ID.Hex()

	for _, field := range []string{"audioMediaId", "imageMediaId"} {
		status, _ = call(t, app, "PATCH", keyPath, attackerToken, fiber.Map{field: secret.ID.Hex()})
		assert.Equal(t, http.StatusBadRequest, status, field)
	}
	stored := load[models.Board](t, "boards", board.ID).Keys[0]
	assert.Equal(t, own.ID, stored.AudioMediaId)
	assert.True(t, stored.ImageMediaId.IsZero())

	// A collaborator can edit a key while keeping media already on the board
	status, body = call(t, app, "PATCH", keyPath, editorToken, fiber.Map{"name": "renamed", "audioMediaId": own.ID.Hex()})
	assert.Equal(t, http.StatusOK, status, body)
}

func TestUploadURLLimits(t *testing.T) {
	app := newSecurityApp(t)
	_, token := newUser(t, "heidi")
	request := func(name, contentType string, size int64) (int, string) {
		return call(t, app, "POST", "/api/v1/media/upload-url", token,
			fiber.Map{"fileName": name, "contentType": contentType, "fileSize": size})
	}

	status, body := request("horn.mp3", "audio/mpeg", 1024)
	require.Equal(t, http.StatusOK, status, body)
	status, body = request("Dr. Smith intro", "audio/x-wav", 1024)
	assert.Equal(t, http.StatusOK, status, body)

	for name, rejected := range map[string]struct {
		fileName, contentType string
		size                  int64
	}{
		"html":                {"page.html", "text/html", 10},
		"svg":                 {"icon.svg", "image/svg+xml", 10},
		"mismatched ext":      {"page.html", "audio/mpeg", 10},
		"path in file name":   {"../../other/audio/horn.mp3", "audio/mpeg", 10},
		"over default limit":  {"big.mp3", "audio/mpeg", 100*1024*1024 + 1},
		"negative size":       {"neg.mp3", "audio/mpeg", -5},
		"unknown binary type": {"tool.mp3", "application/octet-stream", 10},
	} {
		status, _ := request(rejected.fileName, rejected.contentType, rejected.size)
		assert.Equal(t, http.StatusBadRequest, status, name)
	}

	t.Setenv("MAX_UPLOAD_BYTES", "2048")
	status, _ = request("horn.mp3", "audio/mpeg", 4096)
	assert.Equal(t, http.StatusBadRequest, status, "configured limit")
}
