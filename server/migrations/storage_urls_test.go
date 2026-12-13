package migrations

import (
	"context"
	"testing"
	"tuneslap/database"
	"tuneslap/testutils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestStorageURLs(t *testing.T) {
	cleanup := testutils.SetupTestMongoDBWithSkip(t)
	defer cleanup()
	require.NoError(t, testutils.ClearTestCollections())

	t.Setenv("STORAGE_PROVIDER", "s3")
	t.Setenv("S3_ENDPOINT", "http://s3:8333")
	t.Setenv("S3_EXTERNAL_ENDPOINT", "https://media.example.com")
	t.Setenv("S3_PUBLIC_URL", "")
	t.Setenv("S3_ACCESS_KEY", "test-access")
	t.Setenv("S3_SECRET_KEY", "test-secret")
	t.Setenv("MEDIA_BUCKET", "media")
	t.Setenv("USER_UPLOADS_BUCKET", "uploads")

	ctx := context.Background()
	mediaID, boardID, keyID := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	const external = "https://images.unsplash.com/photo-1"

	_, err := database.GetCollection("media").InsertOne(ctx, bson.M{
		"_id":          mediaID,
		"fileName":     "a.mp3",
		"fileUrl":      "https://media.example.com/uploads/u/audio/a.mp3",
		"processedUrl": "https://media.example.com/media/u/audio/a.webm",
		"waveformUrl":  "",
	})
	require.NoError(t, err)
	_, err = database.GetCollection("boards").InsertOne(ctx, bson.M{
		"_id":      boardID,
		"imageUrl": external,
		"keys": bson.A{
			bson.M{"_id": primitive.NewObjectID(), "name": "untouched", "audioUrl": ""},
			bson.M{"_id": keyID, "name": "kept", "audioUrl": "https://media.example.com/media/u/audio/a.webm", "imageUrl": external},
		},
	})
	require.NoError(t, err)

	read := func(collection string, id primitive.ObjectID) bson.M {
		var doc bson.M
		require.NoError(t, database.GetCollection(collection).FindOne(ctx, bson.M{"_id": id}).Decode(&doc))
		return doc
	}
	before := []bson.M{read("media", mediaID), read("boards", boardID)}

	// A dry run reports but does not write.
	report, err := StorageURLs(ctx, Options{})
	require.NoError(t, err)
	assert.Equal(t, map[string]int{"media.fileUrl": 1, "media.processedUrl": 1, "boards.keys.audioUrl": 1}, report.Changed)
	assert.Equal(t, 2, report.Skipped["images.unsplash.com"])
	assert.Equal(t, before, []bson.M{read("media", mediaID), read("boards", boardID)})

	_, err = StorageURLs(ctx, Options{Apply: true})
	require.NoError(t, err)

	media := read("media", mediaID)
	assert.Equal(t, "storage://uploads/u/audio/a.mp3", media["fileUrl"])
	assert.Equal(t, "storage://media/u/audio/a.webm", media["processedUrl"])
	assert.Equal(t, "a.mp3", media["fileName"])
	key := read("boards", boardID)["keys"].(bson.A)[1].(bson.M)
	assert.Equal(t, "storage://media/u/audio/a.webm", key["audioUrl"])
	assert.Equal(t, external, key["imageUrl"])
	assert.Equal(t, "kept", key["name"])

	// Running again changes nothing.
	report, err = StorageURLs(ctx, Options{Apply: true})
	require.NoError(t, err)
	assert.Empty(t, report.Changed)

	// Revert restores the original values exactly.
	_, err = StorageURLs(ctx, Options{Apply: true, Revert: true})
	require.NoError(t, err)
	assert.Equal(t, before, []bson.M{read("media", mediaID), read("boards", boardID)})
}
