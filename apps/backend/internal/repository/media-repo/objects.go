package mediarepo

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
)

type Repository struct {
	client *s3.Client
	bucket string
}

func New(ctx context.Context, region, bucket, endpoint string, pathStyle bool) (*Repository, error) {
	if bucket == "" {
		return nil, errors.New("S3_BUCKET is required")
	}

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(options *s3.Options) {
		if endpoint != "" {
			options.BaseEndpoint = aws.String(endpoint)
		}

		options.UsePathStyle = pathStyle
	})

	return &Repository{client: client, bucket: bucket}, nil
}

func objectKey(hash string) string { return "catalog/" + hash }

func (s *Repository) Put(ctx context.Context, medium *catalogv1.Media, data []byte) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(objectKey(medium.Sha256)),
		ContentType: aws.String(medium.ContentType), ContentLength: aws.Int64(int64(len(data))),
		Body: bytes.NewReader(data), IfNoneMatch: aws.String("*"),
		Metadata: map[string]string{"sha256": medium.Sha256},
	})
	if err == nil {
		return nil
	}

	var apiError smithy.APIError
	if errors.As(err, &apiError) && (apiError.ErrorCode() == "PreconditionFailed" || apiError.ErrorCode() == "ConditionalRequestConflict") {
		return s.Verify(ctx, medium)
	}

	return err
}

func (s *Repository) Verify(ctx context.Context, medium *catalogv1.Media) error {
	info, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(objectKey(medium.Sha256)),
	})
	if err != nil {
		return err
	}

	if !matchesObject(medium, info.ContentLength, info.ContentType, info.Metadata) {
		return fmt.Errorf("S3 object %s failed metadata verification", medium.Sha256)
	}

	return nil
}

func matchesObject(medium *catalogv1.Media, length *int64, mime *string, metadata map[string]string) bool {
	return aws.ToInt64(length) == int64(medium.Size) &&
		aws.ToString(mime) == medium.ContentType && metadata["sha256"] == medium.Sha256
}

// VerifyContent checks stored bytes independently of ETags and user metadata.
func (s *Repository) VerifyContent(ctx context.Context, medium *catalogv1.Media) error {
	object, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(objectKey(medium.Sha256)),
	})
	if err != nil {
		return err
	}
	defer object.Body.Close()

	if !matchesObject(medium, object.ContentLength, object.ContentType, object.Metadata) {
		return fmt.Errorf("S3 object %s failed metadata verification", medium.Sha256)
	}

	digest := sha256.New()

	size, err := io.Copy(digest, io.LimitReader(object.Body, int64(medium.Size)+1))
	if err != nil {
		return err
	}

	if size != int64(medium.Size) || hex.EncodeToString(digest.Sum(nil)) != medium.Sha256 {
		return fmt.Errorf("S3 object %s failed content verification", medium.Sha256)
	}

	return nil
}

func (s *Repository) Get(ctx context.Context, hash string) (io.ReadCloser, error) {
	object, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(objectKey(hash)),
	})
	if err != nil {
		return nil, err
	}

	return object.Body, nil
}
