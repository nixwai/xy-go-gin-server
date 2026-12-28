package storage

import (
	"bytes"
	"context"
	"errors"
	"strings"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
	"github.com/nixwai/xy-go-gin-server/app/module/upload/contract"
)

// AliOSSStorage stores objects through the official Alibaba Cloud OSS SDK.
type AliOSSStorage struct {
	client *oss.Client
	bucket string
}

// NewAliOSSStorage constructs an OSS storage client without making a network request.
func NewAliOSSStorage(cfg contract.OSSConfig) (*AliOSSStorage, error) {
	if strings.TrimSpace(cfg.Region) == "" || strings.TrimSpace(cfg.Bucket) == "" {
		return nil, errors.New("OSS region and bucket are required")
	}
	if strings.TrimSpace(cfg.AccessKeyID) == "" || strings.TrimSpace(cfg.AccessKeySecret) == "" {
		return nil, errors.New("OSS access credentials are required")
	}
	ossConfig := oss.LoadDefaultConfig().
		WithRegion(cfg.Region).
		WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.AccessKeySecret))
	if strings.TrimSpace(cfg.Endpoint) != "" {
		ossConfig.WithEndpoint(cfg.Endpoint)
	}
	return &AliOSSStorage{client: oss.NewClient(ossConfig), bucket: cfg.Bucket}, nil
}

// Put uploads one object and returns the key only after OSS confirms success.
func (s *AliOSSStorage) Put(ctx context.Context, key string, content []byte, mimeType string) (contract.StoredObject, error) {
	if s == nil || s.client == nil {
		return contract.StoredObject{}, errors.New("OSS storage is not initialized")
	}
	if strings.TrimSpace(key) == "" || len(content) == 0 || strings.TrimSpace(mimeType) == "" {
		return contract.StoredObject{}, errors.New("invalid OSS object")
	}
	_, err := s.client.PutObject(ctx, &oss.PutObjectRequest{
		Bucket:      oss.Ptr(s.bucket),
		Key:         oss.Ptr(key),
		Body:        bytes.NewReader(content),
		ContentType: oss.Ptr(mimeType),
	})
	if err != nil {
		return contract.StoredObject{}, err
	}
	return contract.StoredObject{StorageKey: key}, nil
}

// Delete removes one object after a metadata transaction rolls back.
func (s *AliOSSStorage) Delete(ctx context.Context, key string) error {
	if s == nil || s.client == nil {
		return errors.New("OSS storage is not initialized")
	}
	if strings.TrimSpace(key) == "" {
		return errors.New("invalid OSS object key")
	}
	_, err := s.client.DeleteObject(ctx, &oss.DeleteObjectRequest{
		Bucket: oss.Ptr(s.bucket),
		Key:    oss.Ptr(key),
	})
	return err
}

var _ contract.ObjectStorage = (*AliOSSStorage)(nil)
