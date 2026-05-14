package s3

import (
	"context"
	"io"
	"path/filepath"
	"strings"

	"github.com/TokiTori/anyway/internal/sources/source"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	s3AWS "github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Source struct {
	name   string
	config map[string]interface{}
}

func (f *S3Source) Name() string {
	return f.name
}

func (f *S3Source) Type() string {
	return f.config["type"].(string)
}

func New(name string, cfg map[string]interface{}) *S3Source {
	return &S3Source{name: name, config: cfg}
}

func (f *S3Source) List(ctx context.Context, path string) ([]source.File, error) {
	client := getClient(f.config)
	if path == "/" {
		if f.config["buckets"] == nil {
			return listBuckets(ctx, client)
		} else {
			return listConfiguredBuckets(f.config["buckets"].([]interface{}))
		}

	} else {
		return listObjects(ctx, client, path)
	}
}

func listObjects(ctx context.Context, svc *s3AWS.Client, path string) ([]source.File, error) {
	bucket, prefix := parsePath(path)
	output, err := svc.ListObjects(ctx, &s3AWS.ListObjectsInput{
		Bucket:    &bucket,
		Prefix:    &prefix,
		Delimiter: aws.String("/"),
	})

	if err != nil {
		return nil, err
	} else {
		files := make([]source.File, 0, len(output.Contents)+len(output.CommonPrefixes))
		for _, o := range output.Contents {
			name := filepath.Base(*o.Key)
			files = append(files, source.File{Name: name, IsDir: false, Size: *o.Size})
		}
		for _, o := range output.CommonPrefixes {
			name := filepath.Base(*o.Prefix)
			files = append(files, source.File{Name: name, IsDir: true, Size: 0})
		}
		return files, nil
	}
}

func listBuckets(ctx context.Context, svc *s3AWS.Client) ([]source.File, error) {
	output, err := svc.ListBuckets(ctx, &s3AWS.ListBucketsInput{})
	if err != nil {
		return nil, err
	} else {
		files := make([]source.File, 0, len(output.Buckets))
		for _, b := range output.Buckets {
			files = append(files, source.File{Name: *b.Name, IsDir: true, Size: 0})
		}
		return files, nil
	}
}

func (f *S3Source) Delete(ctx context.Context, path string) error {
	bucket, prefix := parsePath(path)
	client := getClient(f.config)
	_, err := client.DeleteObject(ctx, &s3AWS.DeleteObjectInput{Bucket: &bucket, Key: &prefix})
	if err != nil {
		return err
	}
	return nil
}

func (f *S3Source) Write(ctx context.Context, path string, data []byte) (int, error) {
	bucket, prefix := parsePath(path)
	client := getClient(f.config)
	_, err := client.PutObject(ctx, &s3AWS.PutObjectInput{
		Bucket: &bucket,
		Key:    &prefix,
		Body:   strings.NewReader(string(data)),
	})
	if err != nil {
		return 0, err
	}
	return len(data), nil
}

func (f *S3Source) Read(ctx context.Context, path string) ([]byte, error) {
	bucket, prefix := parsePath(path)
	client := getClient(f.config)
	o, err := client.GetObject(ctx, &s3AWS.GetObjectInput{Bucket: &bucket, Key: &prefix})
	if err != nil {
		return nil, err
	}
	defer o.Body.Close()

	bodyBytes, err := io.ReadAll(o.Body)
	if err != nil {
		return nil, err
	}
	return bodyBytes, nil
}

func parsePath(path string) (bucket, prefix string) {
	if strings.HasPrefix(path, "/") {
		paths := strings.SplitN(path, "/", 3)
		if len(paths) >= 3 {
			bucket, prefix = paths[1], paths[2]
		} else {
			bucket, prefix = paths[1], ""
		}
	} else {
		paths := strings.SplitN(path, "/", 2)
		if len(paths) >= 2 {
			bucket, prefix = paths[0], paths[1]
		} else {
			bucket, prefix = paths[0], ""
		}
	}
	return bucket, prefix
}

func getClient(config map[string]interface{}) *s3AWS.Client {
	endpoint := config["endpoint"].(string)
	return s3AWS.New(s3AWS.Options{
		Region:       config["region"].(string),
		BaseEndpoint: &endpoint,
		UsePathStyle: true,
		Credentials:  credentials.NewStaticCredentialsProvider(config["access_key_id"].(string), config["secret_access_key"].(string), ""),
	})
}

func listConfiguredBuckets(buckets []interface{}) ([]source.File, error) {
	files := make([]source.File, 0, len(buckets))
	for _, bucket := range buckets {
		files = append(files, source.File{Name: bucket.(string), IsDir: true, Size: 0})
	}
	return files, nil
}
