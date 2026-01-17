package storage

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"
)

type S3Store struct {
	client        *s3.Client
	bucket        string
	publicBaseURL string
}

func NewS3Store(ctx context.Context, endpoint, region, bucket, accessKey, secretKey, publicBaseURL string) (*S3Store, error) {
	if bucket == "" || accessKey == "" || secretKey == "" {
		return nil, errors.New("missing object storage configuration")
	}
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
	)
	if err != nil {
		return nil, err
	}
	client := s3.NewFromConfig(cfg, func(options *s3.Options) {
		if endpoint != "" {
			options.BaseEndpoint = aws.String(endpoint)
		}
	})
	return &S3Store{client: client, bucket: bucket, publicBaseURL: publicBaseURL}, nil
}

func (s *S3Store) UploadFromURL(ctx context.Context, sourceURL string, keyPrefix string) (string, error) {
	if sourceURL == "" {
		return "", errors.New("empty source url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sourceURL, nil)
	if err != nil {
		return "", err
	}
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("failed to download image: %s", resp.Status)
	}
	contentType := resp.Header.Get("Content-Type")
	key := fmt.Sprintf("%s/%s", strings.TrimSuffix(keyPrefix, "/"), uuid.NewString())
	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        resp.Body,
		ContentType: aws.String(contentType),
		ACL:         types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		return "", err
	}
	if s.publicBaseURL != "" {
		return fmt.Sprintf("%s/%s", strings.TrimSuffix(s.publicBaseURL, "/"), key), nil
	}
	return fmt.Sprintf("%s/%s", s.bucket, key), nil
}
