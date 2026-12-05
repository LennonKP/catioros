package files

import (
	"context"
	"io"
	"os"

	"cloud.google.com/go/storage"
)

type Local struct {
	root *os.Root
}

func OpenLocal(dir string) (*Local, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Local{root: root}, nil
}

func (s *Local) Close() error { return s.root.Close() }

func (s *Local) Put(_ context.Context, key, _ string, data []byte) error {
	file, err := s.root.OpenFile(key, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = s.root.Remove(key)
		if writeErr != nil {
			return writeErr
		}
		return closeErr
	}
	return nil
}

func (s *Local) Open(_ context.Context, key string) (io.ReadCloser, error) { return s.root.Open(key) }
func (s *Local) Delete(_ context.Context, key string) error                { return s.root.Remove(key) }

type Cloud struct {
	bucket *storage.BucketHandle
}

func NewCloud(client *storage.Client, bucket string) *Cloud {
	return &Cloud{bucket: client.Bucket(bucket)}
}

func (s *Cloud) Put(ctx context.Context, key, contentType string, data []byte) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	writer := s.bucket.Object(key).If(storage.Conditions{DoesNotExist: true}).NewWriter(ctx)
	writer.ContentType = contentType
	if _, err := writer.Write(data); err != nil {
		cancel()
		_ = writer.Close()
		return err
	}
	return writer.Close()
}

func (s *Cloud) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.bucket.Object(key).NewReader(ctx)
}

func (s *Cloud) Delete(ctx context.Context, key string) error {
	return s.bucket.Object(key).Delete(ctx)
}
