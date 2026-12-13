// Package migrations holds one-off data migrations run from the server binary.
package migrations

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
	"tuneslap/config"
	"tuneslap/database"
	"tuneslap/services/storage"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// StorageURLsCommand rewrites full storage URLs in the database to references.
const StorageURLsCommand = "migrate-storage-urls"

// Options controls a storage URL migration run.
type Options struct {
	Apply  bool     // write changes; otherwise only report them
	Revert bool     // turn references back into full URLs
	From   []string // old S3 endpoints that existing rows may use
}

// Report summarizes a storage URL migration run.
type Report struct {
	Changed map[string]int // field name to number of values rewritten
	Skipped map[string]int // host of values left alone to number of values
}

type endpointList []string

func (l *endpointList) String() string     { return strings.Join(*l, ",") }
func (l *endpointList) Set(v string) error { *l = append(*l, v); return nil }

// RunStorageURLs is the command line entry point.
func RunStorageURLs(args []string, out io.Writer) error {
	var opts Options
	flags := flag.NewFlagSet(StorageURLsCommand, flag.ContinueOnError)
	flags.SetOutput(out)
	flags.BoolVar(&opts.Apply, "apply", false, "write the changes (default is a dry run)")
	flags.BoolVar(&opts.Revert, "revert", false, "turn references back into full URLs")
	flags.Var((*endpointList)(&opts.From), "from", "old S3 endpoint used by existing rows (repeatable)")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if err := config.LoadENV(); err != nil {
		return err
	}
	if os.Getenv("MEDIA_BUCKET") == "" || os.Getenv("USER_UPLOADS_BUCKET") == "" {
		return errors.New("MEDIA_BUCKET and USER_UPLOADS_BUCKET must be set")
	}
	if opts.Revert {
		if _, err := storage.GetMediaStorage(); err != nil {
			return err
		}
		if _, err := storage.GetUserUploadsStorage(); err != nil {
			return err
		}
	}
	if err := database.StartMongoDB(); err != nil {
		return err
	}
	defer database.CloseMongoDB()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	report, err := StorageURLs(ctx, opts)
	if err != nil {
		return err
	}

	verb := "would change"
	if opts.Apply {
		verb = "changed"
	}
	for _, field := range sortedKeys(report.Changed) {
		fmt.Fprintf(out, "%s %d values in %s\n", verb, report.Changed[field], field)
	}
	if len(report.Changed) == 0 {
		fmt.Fprintln(out, "nothing to change")
	}
	if !opts.Revert {
		for _, host := range sortedKeys(report.Skipped) {
			fmt.Fprintf(out, "left %d values on %s unchanged\n", report.Skipped[host], host)
		}
	}
	if !opts.Apply {
		fmt.Fprintln(out, "dry run: pass --apply to write")
	}
	return nil
}

// StorageURLs converts stored URLs in media, boards and users. It only updates
// the individual URL fields, and is safe to run more than once.
func StorageURLs(ctx context.Context, opts Options) (Report, error) {
	report := Report{Changed: map[string]int{}, Skipped: map[string]int{}}

	convert := func(field string, raw interface{}) (string, bool) {
		value, ok := raw.(string)
		if !ok || value == "" {
			return "", false
		}
		var next string
		if opts.Revert {
			next = storage.PlainURL(value)
		} else {
			next = storage.ToRef(value, opts.From...)
		}
		if next == value {
			if u, err := url.Parse(value); err == nil && u.Scheme != "storage" {
				report.Skipped[u.Host]++
			}
			return "", false
		}
		report.Changed[field]++
		return next, true
	}

	collections := []struct {
		name   string
		fields []string
	}{
		{"media", []string{"fileUrl", "processedUrl", "waveformUrl"}},
		{"boards", []string{"imageUrl"}},
		{"users", []string{"imageUrl"}},
	}

	for _, c := range collections {
		collection := database.GetCollection(c.name)
		cursor, err := collection.Find(ctx, bson.M{})
		if err != nil {
			return report, fmt.Errorf("failed to read %s: %w", c.name, err)
		}
		defer cursor.Close(ctx)

		for cursor.Next(ctx) {
			var doc bson.M
			if err := cursor.Decode(&doc); err != nil {
				return report, fmt.Errorf("failed to decode %s document: %w", c.name, err)
			}

			set := bson.M{}
			for _, field := range c.fields {
				if next, ok := convert(c.name+"."+field, doc[field]); ok {
					set[field] = next
				}
			}

			// Board keys are embedded; address each one by its id.
			var filters []interface{}
			if keys, ok := doc["keys"].(bson.A); ok && c.name == "boards" {
				for i, item := range keys {
					key, ok := item.(bson.M)
					if !ok {
						continue
					}
					name := fmt.Sprintf("k%d", i)
					used := false
					for _, field := range []string{"audioUrl", "imageUrl"} {
						if next, ok := convert("boards.keys."+field, key[field]); ok {
							set["keys.$["+name+"]."+field] = next
							used = true
						}
					}
					if used {
						filters = append(filters, bson.M{name + "._id": key["_id"]})
					}
				}
			}

			if !opts.Apply || len(set) == 0 {
				continue
			}
			update := options.Update()
			if len(filters) > 0 {
				update.SetArrayFilters(options.ArrayFilters{Filters: filters})
			}
			if _, err := collection.UpdateOne(ctx, bson.M{"_id": doc["_id"]}, bson.M{"$set": set}, update); err != nil {
				return report, fmt.Errorf("failed to update %s %v: %w", c.name, doc["_id"], err)
			}
		}
		if err := cursor.Err(); err != nil {
			return report, fmt.Errorf("failed to read %s: %w", c.name, err)
		}
	}

	return report, nil
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
