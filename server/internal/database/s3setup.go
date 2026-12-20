package database

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

//go:embed s3policy.json
var s3PolicyTemplate string

func ensureBucketSetup(ctx context.Context, store *S3, opts S3Options) error {
	if err := ensureBucketExists(ctx, store); err != nil {
		return fmt.Errorf("ensure bucket: %w", err)
	}
	if err := applyPublicBucketPolicy(ctx, store); err != nil {
		return fmt.Errorf("attach public policy: %w", err)
	}
	if err := applyBucketCORS(ctx, store, opts.CORSAllowedOrigins); err != nil {
		return fmt.Errorf("apply cors: %w", err)
	}
	if err := applyUploadLifecycleRule(ctx, store); err != nil {
		return fmt.Errorf("apply upload lifecycle: %w", err)
	}
	if err := ensureFallbackProfilePhoto(ctx, store, opts.FallbackProfilePhotoPath); err != nil {
		return fmt.Errorf("ensure fallback profile photo: %w", err)
	}
	return nil
}

func ensureBucketExists(ctx context.Context, store *S3) error {
	if err := store.Ping(ctx); err == nil {
		return nil
	} else if !IsS3NotFound(err) {
		return err
	}

	input := &s3.CreateBucketInput{
		Bucket: aws.String(store.bucket),
	}
	if store.region != "us-east-1" {
		input.CreateBucketConfiguration = &types.CreateBucketConfiguration{
			LocationConstraint: types.BucketLocationConstraint(store.region),
		}
	}

	if _, err := store.client.CreateBucket(ctx, input); err != nil {
		return err
	}
	return nil
}

func renderPublicBucketPolicy(bucket, publicPrefix string) (string, error) {
	replacer := strings.NewReplacer(
		"__BUCKET__", bucket,
		"__PUBLIC_PREFIX__", publicPrefix,
	)
	rendered := replacer.Replace(s3PolicyTemplate)
	if !json.Valid([]byte(rendered)) {
		return "", fmt.Errorf("rendered s3 policy is invalid JSON")
	}
	return rendered, nil
}

func applyPublicBucketPolicy(ctx context.Context, store *S3) error {
	policy, err := renderPublicBucketPolicy(store.bucket, publicKeyPrefix)
	if err != nil {
		return err
	}

	_, err = store.client.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(store.bucket),
		Policy: aws.String(policy),
	})
	return err
}

func applyBucketCORS(ctx context.Context, store *S3, allowedOrigins []string) error {
	_, err := store.client.PutBucketCors(ctx, &s3.PutBucketCorsInput{
		Bucket: aws.String(store.bucket),
		CORSConfiguration: &types.CORSConfiguration{
			CORSRules: []types.CORSRule{
				{
					AllowedOrigins: allowedOrigins,
					AllowedMethods: []string{"GET", "PUT", "POST", "HEAD", "DELETE"},
					AllowedHeaders: []string{"*"},
					ExposeHeaders:  []string{"ETag"},
					MaxAgeSeconds:  aws.Int32(corsMaxAgeSeconds),
				},
			},
		},
	})
	return err
}

func applyUploadLifecycleRule(ctx context.Context, store *S3) error {
	_, err := store.client.PutBucketLifecycleConfiguration(ctx, &s3.PutBucketLifecycleConfigurationInput{
		Bucket: aws.String(store.bucket),
		LifecycleConfiguration: &types.BucketLifecycleConfiguration{
			Rules: []types.LifecycleRule{
				{
					Status:     types.ExpirationStatusEnabled,
					Filter:     &types.LifecycleRuleFilter{Prefix: aws.String(uploadKeyPrefix)},
					Expiration: &types.LifecycleExpiration{Days: aws.Int32(uploadLifecycleExpirationDays)},
				},
			},
		},
	})
	return err
}

func ensureFallbackProfilePhoto(ctx context.Context, store *S3, assetPath string) error {
	key := store.PublicProfilePhotoKey(FallbackProfilePhotoObjectName)

	_, err := store.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(store.bucket),
		Key:    aws.String(key),
	})
	if err == nil {
		return nil
	}
	if !IsS3NotFound(err) {
		return fmt.Errorf("head object %q: %w", key, err)
	}

	data, err := os.ReadFile(filepath.Clean(assetPath))
	if err != nil {
		return fmt.Errorf("read %q: %w", assetPath, err)
	}

	if _, err := store.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:             aws.String(store.bucket),
		Key:                aws.String(key),
		Body:               bytes.NewReader(data),
		ContentLength:      aws.Int64(int64(len(data))),
		ContentType:        aws.String(fallbackProfilePhotoContentType),
		ContentDisposition: aws.String("inline"),
	}); err != nil {
		return fmt.Errorf("put object %q: %w", key, err)
	}

	return nil
}
