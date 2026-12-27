package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type S3 struct {
	client *minio.Client
	bucket string
}

func NewS3(endpoint, accessKey, secretKey, bucket string, useSSL bool) *S3 {

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatal(err)
	}

	for attempt := 1; attempt <= 30; attempt++ {
		err = createBucket(client, bucket)
		if err == nil {
			return &S3{client: client, bucket: bucket}
		}
		time.Sleep(time.Second)
	}

	log.Fatalf("хранилище файлов недоступно: %v", err)
	return nil
}

func createBucket(client *minio.Client, bucket string) error {
	ctx := context.Background()

	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	return client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
}

func (s *S3) Put(reader io.Reader, size int64, contentType string) (string, error) {

	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	key := hex.EncodeToString(b)

	return key, s.PutAt(key, reader, size, contentType)
}

func (s *S3) PutAt(key string, reader io.Reader, size int64, contentType string) error {
	_, err := s.client.PutObject(context.Background(), s.bucket, key, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

func (s *S3) Copy(from, to string) error {
	_, err := s.client.CopyObject(context.Background(),
		minio.CopyDestOptions{Bucket: s.bucket, Object: to},
		minio.CopySrcOptions{Bucket: s.bucket, Object: from})
	return err
}

func (s *S3) Get(key string) (io.ReadCloser, error) {
	return s.client.GetObject(context.Background(), s.bucket, key, minio.GetObjectOptions{})
}

func (s *S3) Delete(key string) error {
	return s.client.RemoveObject(context.Background(), s.bucket, key, minio.RemoveObjectOptions{})
}
