package services

import (
	"context"
	"log"
	"strconv"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const (
	minioEndpoint   = "minio:9000"
	minioAccessKey  = "minio_user"
	minioSecretKey  = "minio_password"
	minioBucketName = "user-data"
)

type IntegrationService struct {
	client *minio.Client
	ctx    context.Context
}

func NewIntegrationService() *IntegrationService {
	ctx := context.Background()

	minioClient, err := minio.New(minioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(minioAccessKey, minioSecretKey, ""),
		Secure: false,
	})

	if err != nil {
		log.Fatalf("FATAL: Error connecting to MinIO: %v", err)
	}

	makeBucket(ctx, minioClient)

	return &IntegrationService{
		client: minioClient,
		ctx:    ctx,
	}
}

func makeBucket(ctx context.Context, client *minio.Client) {
	exists, err := client.BucketExists(ctx, minioBucketName)
	if err != nil {
		log.Fatalf("FATAL: Error checking bucket existence: %v", err)
	}

	if !exists {
		err = client.MakeBucket(ctx, minioBucketName, minio.MakeBucketOptions{})
		if err != nil {
			log.Fatalf("FATAL: Error creating bucket %s: %v", minioBucketName, err)
		}
		log.Printf("INFO: MinIO Bucket '%s' created successfully.", minioBucketName)
	} else {
		log.Printf("INFO: MinIO Bucket '%s' already exists.", minioBucketName)
	}
}

func (s *IntegrationService) UploadUserData(userID int, data string) (string, error) {
	objectName := "user/" + strconv.Itoa(userID) + "/profile.json"
	contentType := "application/json"

	reader := strings.NewReader(data)
	size := int64(reader.Len())

	info, err := s.client.PutObject(
		s.ctx,
		minioBucketName,
		objectName,
		reader,
		size,
		minio.PutObjectOptions{
			ContentType: contentType,
		},
	)

	if err != nil {
		return "", err
	}

	log.Printf("[MinIO] Uploaded: %s (Size: %d, ETag: %s)", objectName, info.Size, info.ETag)
	return objectName, nil
}
