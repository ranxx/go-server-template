package storage

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/sirupsen/logrus"
)

var (
	_s3 Storager
)

type s3Storage struct {
	client *s3.Client
	cfg    config.S3
}

func initS3Storage(region string, cfg config.S3) *s3Storage {
	storage := &s3Storage{
		cfg: cfg,
	}

	// Use the region from StorageConfig if available, otherwise fall back to the provided region
	s3Region := cfg.Region
	if s3Region == "" {
		s3Region = region
	}

	// Build AWS config using IAM role credentials from EC2 instance metadata
	// This will automatically use the IAM role attached to the EC2 instance
	_cfg := aws.Config{
		Region:      s3Region,
		Credentials: aws.NewCredentialsCache(storage),
		// No credentials specified - will use default credential chain:
		// 1. Environment variables (AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)
		// 2. Shared credentials file (~/.aws/credentials)
		// 3. IAM role from EC2 instance metadata (recommended for EC2/ECS/Lambda)
	}

	storage.client = s3.NewFromConfig(_cfg)
	return storage
}

func (s *s3Storage) Retrieve(ctx context.Context) (aws.Credentials, error) {
	return aws.Credentials{
		AccessKeyID:     s.cfg.AccessKeyID,
		SecretAccessKey: s.cfg.SecretAccessKey,
	}, nil
}

func (s *s3Storage) Save(ctx context.Context, key string, fileName string, fileSize int64, reader io.Reader) error {
	if s.client == nil {
		return errors.New("S3 client is not initialized")
	}

	contentDisposition := fmt.Sprintf("attachment; filename=\"%s\"", fileName)
	put := &s3.PutObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
		Body:   reader,
		Metadata: map[string]string{
			"content-disposition": base64.StdEncoding.EncodeToString([]byte(contentDisposition)),
		},
		ContentType:   aws.String(detectContentType(fileName)),
		ContentLength: aws.Int64(fileSize),
	}

	_, err := s.client.PutObject(ctx, put)
	if err != nil {
		log.Logrus().WithFields(logrus.Fields{
			"key":      key,
			"fileName": fileName,
			"fileSize": fileSize,
			"bucket":   s.cfg.Bucket,
			"region":   s.cfg.Region,
		}).Errorf("failed to upload file to S3: %v", err)
		return err
	}

	return nil
}

func (s *s3Storage) Delete(ctx context.Context, key string) error {
	if s.client == nil {
		return errors.New("S3 client is not initialized")
	}

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		log.Logrus().Errorf("failed to delete file from S3: %v", err)
		return err
	}
	return nil
}

// download
func (s *s3Storage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	if s.client == nil {
		return nil, errors.New("S3 client is not initialized")
	}

	result, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		log.Logrus().Errorf("failed to download file from S3: %v", err)
		return nil, err
	}

	return result.Body, nil
}

// Get
func (s *s3Storage) Get(ctx context.Context, key string) (*File, error) {
	if s.client == nil {
		return nil, errors.New("S3 client is not initialized")
	}

	result, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		log.Logrus().Errorf("failed to download file from S3: %v", err)
		return nil, err
	}
	return &File{GetObjectOutput: *result}, nil
}

// Storager interface
type Storager interface {
	Save(ctx context.Context, key string, fileName string, fileSize int64, reader io.Reader) error

	Download(ctx context.Context, key string) (io.ReadCloser, error)

	Get(ctx context.Context, key string) (*File, error)
}

// Init initialize s3 storager
func Init(cfg config.S3) Storager {
	_s3 = initS3Storage(cfg.Region, cfg)
	return _s3
}

// Get get s3 storager
func Get() Storager {
	return _s3
}

// File s3 file
type File struct {
	s3.GetObjectOutput
}

func detectContentType(fileName string) string {
	ext := strings.ToLower(filepath.Ext(fileName))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain"
	case ".csv":
		return "text/csv"
	case ".json":
		return "application/json"
	case ".zip":
		return "application/zip"
	case ".doc":
		return "application/msword"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".xls":
		return "application/vnd.ms-excel"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	default:
		return "application/octet-stream"
	}
}
