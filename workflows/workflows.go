// Package workflows holds the Temporal maintenance workflows and activities.
package workflows

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.temporal.io/sdk/workflow"

	"github.com/mini4141/go-observability-platform/internal/store"
)

// TaskQueue is the queue the worker listens on.
const TaskQueue = "maintenance"

// BackupPostgres runs one activity that dumps the services table.
func BackupPostgres(ctx workflow.Context) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: time.Minute})
	var out string
	err := workflow.ExecuteActivity(ctx, "BackupActivity").Get(ctx, &out)
	return out, err
}

// RebuildIndex runs one activity that reindexes the services table.
func RebuildIndex(ctx workflow.Context) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: time.Minute})
	var out string
	err := workflow.ExecuteActivity(ctx, "ReindexActivity").Get(ctx, &out)
	return out, err
}

// Activities holds what the activities need.
type Activities struct {
	PG     *store.Postgres
	Bucket string // S3 bucket; empty means write to BackupDir
	Dir    string
}

// BackupActivity writes the services table as JSON to S3 or to a local folder.
func (a *Activities) BackupActivity(ctx context.Context) (string, error) {
	svcs, err := a.PG.Services(ctx)
	if err != nil {
		return "", err
	}
	body, _ := json.MarshalIndent(svcs, "", "  ")
	key := fmt.Sprintf("backups/services-%s.json", time.Now().UTC().Format("20060102T150405Z"))
	where := ""
	if a.Bucket != "" {
		cfg, err := awsconfig.LoadDefaultConfig(ctx)
		if err != nil {
			return "", err
		}
		_, err = s3.NewFromConfig(cfg).PutObject(ctx, &s3.PutObjectInput{
			Bucket: aws.String(a.Bucket), Key: aws.String(key), Body: strings.NewReader(string(body)),
		})
		if err != nil {
			return "", err
		}
		where = "s3://" + a.Bucket + "/" + key
	} else {
		path := filepath.Join(a.Dir, filepath.Base(key))
		if err := os.MkdirAll(a.Dir, 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(path, body, 0o644); err != nil {
			return "", err
		}
		where = path
	}
	return where, a.PG.RecordRun(ctx, "BackupPostgres", "completed")
}

// ReindexActivity rebuilds the services indexes.
func (a *Activities) ReindexActivity(ctx context.Context) (string, error) {
	if _, err := a.PG.Pool.Exec(ctx, "REINDEX TABLE services"); err != nil {
		return "", err
	}
	return "reindexed services", a.PG.RecordRun(ctx, "RebuildIndex", "completed")
}
