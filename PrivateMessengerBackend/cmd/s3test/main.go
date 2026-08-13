package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/privatemessenger/backend/internal/config"
	"github.com/privatemessenger/backend/internal/media"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if cfg.S3.AccessKey == "" || cfg.S3.SecretKey == "" {
		log.Fatal("S3_ACCESS_KEY and S3_SECRET_KEY must be set in .env")
	}

	fmt.Printf("Endpoint : %s\n", cfg.S3.Endpoint)
	fmt.Printf("Bucket   : %s\n", cfg.S3.Bucket)
	fmt.Printf("Region   : %s\n", cfg.S3.Region)

	adapter, err := media.NewS3StorageAdapter(&cfg.S3)
	if err != nil {
		log.Fatalf("create adapter: %v", err)
	}

	ctx := context.Background()
	key := fmt.Sprintf("test/progress-md-%d.md", time.Now().Unix())

	// Get a presigned upload URL.
	uploadURL, err := adapter.PresignedUpload(ctx, key, 10*time.Minute)
	if err != nil {
		log.Fatalf("presign upload: %v", err)
	}
	fmt.Printf("\n✓ Presigned upload URL generated:\n  %s\n", uploadURL)

	// Upload PROGRESS.md directly using the AWS SDK (not via presigned URL,
	// so we can confirm the credential actually has write access).
	data, err := os.ReadFile("PROGRESS.md")
	if err != nil {
		log.Fatalf("read PROGRESS.md: %v", err)
	}

	if err := adapter.PutObject(ctx, key, data, "text/markdown"); err != nil {
		log.Fatalf("put object: %v", err)
	}
	fmt.Printf("✓ Uploaded PROGRESS.md → s3://%s/%s\n", cfg.S3.Bucket, key)

	// Get a presigned download URL.
	downloadURL, err := adapter.PresignedDownload(ctx, key, 15*time.Minute)
	if err != nil {
		log.Fatalf("presign download: %v", err)
	}
	fmt.Printf("✓ Presigned download URL (valid 15 min):\n  %s\n", downloadURL)

	fmt.Printf("\n✓ File kept in bucket at: test/%s\n", key[5:])
	fmt.Println("  You can now see it in the Cloudflare R2 dashboard under the 'test/' prefix.")
	fmt.Println("\nS3/R2 connectivity test PASSED")
}
