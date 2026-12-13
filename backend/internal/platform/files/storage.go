package files

// Storage — байты файлов в S3-хранилище: локально SeaweedFS в Docker, на сервере — S3 Beget.
// Библиотека minio-go — обычный S3-клиент, с MinIO-сервером она не связана.
// Код один и тот же, отличаются только адрес и ключи в настройках.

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

// Storage — бакет в S3-хранилище.
type Storage struct {
	client *minio.Client
	bucket string
}

// Подключается к хранилищу и создаёт бакет, если его ещё нет.
// Хранилище может стартовать чуть позже приложения, поэтому пробуем до 30 секунд.
func NewStorage(endpoint, accessKey, secretKey, bucket string, useSSL bool) *Storage {
	// подключаемся к хранилищу
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatal(err)
	}

	// ждём хранилище и создаём бакет
	for attempt := 1; attempt <= 30; attempt++ {
		err = createBucket(client, bucket)
		if err == nil {
			return &Storage{client: client, bucket: bucket}
		}
		time.Sleep(time.Second)
	}

	log.Fatalf("хранилище файлов недоступно: %v", err)
	return nil
}

// Создаёт бакет, если его нет.
func createBucket(client *minio.Client, bucket string) error {
	ctx := context.Background()

	// бакет уже есть — ничего не делаем
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	return client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
}

// Сохраняет байты из reader и возвращает ключ — имя в хранилище.
// Ключ случайный: имена файлов у разных людей совпадают.
func (s *Storage) Put(reader io.Reader, size int64, contentType string) (string, error) {
	// генерируем случайный ключ
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	key := hex.EncodeToString(b)

	// загружаем файл в хранилище
	_, err = s.client.PutObject(context.Background(), s.bucket, key, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", err
	}

	return key, nil
}

// Открывает файл по ключу для чтения. Закрыть после чтения обязательно.
func (s *Storage) Get(key string) (io.ReadCloser, error) {
	return s.client.GetObject(context.Background(), s.bucket, key, minio.GetObjectOptions{})
}

// Удаляет файлы по ключам; пустые ключи пропускает.
func (s *Storage) Delete(keys []string) error {
	for _, key := range keys {
		// у сообщения без файла ключ пустой
		if key == "" {
			continue
		}

		err := s.client.RemoveObject(context.Background(), s.bucket, key, minio.RemoveObjectOptions{})
		if err != nil {
			return err
		}
	}

	return nil
}
