package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type R2Storage struct {
	client *s3.Client
	bucket string
}

var ErrAvatarSize = errors.New("Image must be between 1 byte and 2 MB!")

func NewR2Storage(ctx context.Context, bucketName string, accountID string, accessKeyID string, accessKeySecret string) (*R2Storage, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyID, accessKeySecret, "")),
		config.WithRegion("auto"),
	)

	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID))
	})

	return &R2Storage{client: client, bucket: bucketName}, nil
}

const maxAvatarSize = 2 << 20 // 2 MB

// AvatarKey returns where the avatar of the user with ID uuid is kept in the bucket.
func AvatarKey(uuid string) string {
	return fmt.Sprintf("users/%s/profile/%s.png", uuid, uuid)
}

// CoverKey has no file extension, because a cover can be a PNG or a JPEG.
func CoverKey(novelID string) string {
	return fmt.Sprintf("novels/%s/cover/%s", novelID, novelID)
}

// PresignUpload returns a signed request that uploads a file of exactly
// size bytes to key. The caller must check contentType and who may write to key.
// It returns ErrAvatarSize if size is not allowed.
func (b *R2Storage) PresignUpload(ctx context.Context, key string, contentType string, size int64) (*v4.PresignedHTTPRequest, error) {
	if size <= 0 || size > maxAvatarSize {
		return nil, ErrAvatarSize
	}

	presignClient := s3.NewPresignClient(b.client)
	presignResult, err := presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(b.bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(contentType),
		CacheControl:  aws.String("public, max-age=600"),
		ContentLength: aws.Int64(size),
	})

	if err != nil {
		return nil, err
	}

	return presignResult, nil
}
