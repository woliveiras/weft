//go:build e2e

package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/woliveiras/weft/server/internal/app"
	"github.com/woliveiras/weft/server/internal/environment"
)

// These records belong to the fixture's SQLite store and simulated Docker CLI.
func seedCleanupGenerations(ctx context.Context, a *app.App) error {
	for _, id := range []string{"shared_reviewone", "shared_reviewtwo"} {
		cache := "/home/sandbox/.cache/pip"
		data, err := json.Marshal(map[string]any{"id": id, "reuseKey": strings.Repeat("a", 64), "daemon": fmt.Sprintf("%x", sha256.Sum256([]byte(os.Getenv("DOCKER_HOST")))), "image": "weft-shared/" + id + ":ready-user", "caches": []environment.CacheMount{{Path: cache, Volume: environment.CacheVolume(id, cache)}}})
		if err != nil {
			return err
		}
		if err = a.Store.KVPut(ctx, "environment-generations-v1", id, data); err != nil {
			return err
		}
	}
	return nil
}
