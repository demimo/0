package storage

import (
	"context"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type S3 struct {
	client *minio.Client
	signer *minio.Client
	bucket string
}

func NewS3(endpoint, publicURL, accessKey, secretKey, bucket string, useSSL bool) *S3 {

	public, err := url.Parse(publicURL)
	if err != nil || (public.Scheme != "http" && public.Scheme != "https") || public.Host == "" ||
		public.User != nil || (public.Path != "" && public.Path != "/") || public.RawQuery != "" || public.Fragment != "" {
		log.Fatal("неверный S3_PUBLIC_URL")
	}
	creds := credentials.NewStaticV4(accessKey, secretKey, "")
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  creds,
		Secure: useSSL,
	})
	if err != nil {
		log.Fatal(err)
	}

	for attempt := 1; attempt <= 30; attempt++ {
		err = createBucket(client, bucket)
		if err == nil {
			// Host участвует в подписи. Регион узнаём по внутреннему адресу,
			// чтобы контейнеру не требовался доступ к публичному домену.
			region, err := client.GetBucketLocation(context.Background(), bucket)
			if err != nil {
				log.Fatal(err)
			}
			signer, err := minio.New(public.Host, &minio.Options{
				Creds: creds, Secure: public.Scheme == "https", Region: region,
			})
			if err != nil {
				log.Fatal(err)
			}
			return &S3{client: client, signer: signer, bucket: bucket}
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

func (s *S3) UploadURL(key, contentType string, size int64, ttl time.Duration) (string, error) {
	h := http.Header{}
	h.Set("Content-Type", contentType)
	h.Set("Content-Length", strconv.FormatInt(size, 10))
	u, err := s.signer.PresignHeader(context.Background(), http.MethodPut, s.bucket, key, ttl, nil, h)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

func (s *S3) DownloadURL(key, name string) (string, error) {
	params := url.Values{}
	params.Set("response-cache-control", "private, no-store")
	if name != "" {
		params.Set("response-content-disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	}
	u, err := s.signer.PresignedGetObject(context.Background(), s.bucket, key, 5*time.Minute, params)
	if err != nil {
		return "", err
	}
	return u.String(), nil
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

// Проверяем уже скопированный объект: временный ключ по-прежнему
// доступен для PUT до конца срока действия ссылки.
func (s *S3) CopyUpload(from, to string) (int64, string, error) {
	if err := s.Copy(from, to); err != nil {
		switch minio.ToErrorResponse(err).Code {
		case "NoSuchKey", "NoSuchObject":
			return 0, "", fs.ErrNotExist
		}
		return 0, "", err
	}
	info, err := s.client.StatObject(context.Background(), s.bucket, to, minio.StatObjectOptions{})
	return info.Size, info.ContentType, err
}

func (s *S3) Delete(key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}
