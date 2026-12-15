package database

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Options struct {
	Endpoint                 string
	Region                   string
	Bucket                   string
	AccessKeyID              string
	SecretAccessKey          string
	ForcePathStyle           bool
	PublicPrefix             string
	PublicBaseURL            string
	PresignExpires           time.Duration
	CORSAllowedOrigins       []string
	FallbackProfilePhotoPath string
	PingTimeout              time.Duration
}

type S3 struct {
	client         *s3.Client
	presignClient  *s3.PresignClient
	bucket         string
	region         string
	publicPrefix   string
	publicBaseURL  string
	presignExpires time.Duration
}

func NewS3(ctx context.Context, opts S3Options) (*S3, error) {
	endpoint, err := validateOptionalHTTPURL(opts.Endpoint, "endpoint")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(opts.Region) == "" {
		return nil, errors.New("s3: region is required")
	}
	if strings.TrimSpace(opts.Bucket) == "" {
		return nil, errors.New("s3: bucket name is required")
	}
	if strings.TrimSpace(opts.AccessKeyID) == "" {
		return nil, errors.New("s3: access key id is required")
	}
	if strings.TrimSpace(opts.SecretAccessKey) == "" {
		return nil, errors.New("s3: secret access key is required")
	}

	publicPrefix, err := normalizeS3Prefix(opts.PublicPrefix)
	if err != nil {
		return nil, err
	}

	publicBaseURL, err := validateRequiredHTTPURL(opts.PublicBaseURL, "public base url")
	if err != nil {
		return nil, err
	}
	if opts.PresignExpires <= 0 {
		return nil, fmt.Errorf("s3: presign expires %v must be greater than zero", opts.PresignExpires)
	}
	if len(opts.CORSAllowedOrigins) == 0 {
		return nil, errors.New("s3: cors allowed origins are required")
	}
	for _, origin := range opts.CORSAllowedOrigins {
		if _, err := validateRequiredHTTPURL(origin, "cors origin"); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(opts.FallbackProfilePhotoPath) == "" {
		return nil, errors.New("s3: fallback profile photo path is required")
	}

	awsCfg := aws.Config{
		Region:      opts.Region,
		Credentials: credentials.NewStaticCredentialsProvider(opts.AccessKeyID, opts.SecretAccessKey, ""),
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
		o.UsePathStyle = opts.ForcePathStyle
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
	})

	store := &S3{
		client:         client,
		presignClient:  s3.NewPresignClient(client),
		bucket:         opts.Bucket,
		region:         opts.Region,
		publicPrefix:   publicPrefix,
		publicBaseURL:  publicBaseURL,
		presignExpires: opts.PresignExpires,
	}

	setupCtx := ctx
	if opts.PingTimeout > 0 {
		var cancel context.CancelFunc
		setupCtx, cancel = context.WithTimeout(ctx, opts.PingTimeout)
		defer cancel()
	}

	if err := ensureBucketSetup(setupCtx, store, opts); err != nil {
		return nil, fmt.Errorf("s3: bucket setup: %w", err)
	}

	pingCtx := ctx
	if opts.PingTimeout > 0 {
		var cancel context.CancelFunc
		pingCtx, cancel = context.WithTimeout(ctx, opts.PingTimeout)
		defer cancel()
	}

	if err := store.Ping(pingCtx); err != nil {
		return nil, fmt.Errorf("s3: ping: %w", err)
	}

	return store, nil
}

func (s *S3) Client() *s3.Client {
	return s.client
}

func (s *S3) PresignClient() *s3.PresignClient {
	return s.presignClient
}

func (s *S3) Bucket() string {
	return s.bucket
}

func (s *S3) Region() string {
	return s.region
}

func (s *S3) PublicPrefix() string {
	return s.publicPrefix
}

func (s *S3) PublicBaseURL() string {
	return s.publicBaseURL
}

func (s *S3) PresignExpires() time.Duration {
	return s.presignExpires
}

func (s *S3) Ping(ctx context.Context) error {
	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(s.bucket),
	})
	return err
}

func normalizeS3Prefix(raw string) (string, error) {
	trimmed := strings.Trim(strings.TrimSpace(raw), "/")
	if trimmed == "" {
		return "", errors.New("s3: public prefix is required")
	}
	return trimmed + "/", nil
}

func validateOptionalHTTPURL(raw, label string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	return validateRequiredHTTPURL(trimmed, label)
}

func validateRequiredHTTPURL(raw, label string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("s3: %s is required", label)
	}
	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("s3: invalid %s %q", label, raw)
	}
	return strings.TrimRight(trimmed, "/"), nil
}
