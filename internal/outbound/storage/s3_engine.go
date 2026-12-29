package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/constant/bucketname"
	"github.com/Hidayathamir/storee/pkg/constant/s3key"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

type s3Engine struct {
	Cfg         *config.Config
	AWSS3Client *s3.Client
}

func (c *s3Engine) UploadFile(ctx context.Context, req dto.S3UploadFileRequest) (url string, err error) {
	_, err = c.AWSS3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &bucketname.File,
		Key:    &req.Key,
		Body:   req.Body,
	})
	if err != nil {
		return "", errkit.AddFuncName(err, "storage.(*s3Engine).UploadFile")
	}

	baseEndpoint := c.Cfg.GetAWSBrowserEndpoint()
	url = s3key.FileURL(baseEndpoint, req.Key)

	return url, nil
}

func (c *s3Engine) PresignUploadFile(ctx context.Context, req dto.S3PresignUploadRequest) (dto.S3PresignUploadResponse, error) {
	presigner := s3.NewPresignClient(c.AWSS3Client)

	// The reason uploads are create-only is because the signed URL outlives the upload, so a second PUT could replace a stored file.
	createOnly := "*"
	input := &s3.PutObjectInput{
		Bucket:      &bucketname.File,
		Key:         &req.Key,
		ContentType: &req.ContentType,
		IfNoneMatch: &createOnly,
	}
	if req.ContentLength > 0 {
		input.ContentLength = &req.ContentLength
	}

	presigned, err := presigner.PresignPutObject(ctx, input, s3.WithPresignExpires(req.ExpiresIn))
	if err != nil {
		return dto.S3PresignUploadResponse{}, errkit.AddFuncName(err, "storage.(*s3Engine).PresignUploadFile")
	}

	uploadURL := presigned.URL
	if external := c.Cfg.GetAWSExternalEndpoint(); external != "" {
		uploadURL = s3key.RewritePresignURL(uploadURL, c.Cfg.GetAWSBaseEndpoint(), external)
	}

	return dto.S3PresignUploadResponse{UploadURL: uploadURL, Key: req.Key}, nil
}

func (c *s3Engine) ObjectExists(ctx context.Context, req dto.S3ObjectExistsRequest) (dto.S3ObjectExistsResponse, error) {
	out, err := c.AWSS3Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: &bucketname.File,
		Key:    &req.Key,
	})
	if err == nil {
		var size int64
		if out.ContentLength != nil {
			size = *out.ContentLength
		}
		return dto.S3ObjectExistsResponse{Exists: true, Size: size}, nil
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) && apiErr.ErrorCode() == "NotFound" {
		return dto.S3ObjectExistsResponse{Exists: false}, nil
	}

	return dto.S3ObjectExistsResponse{}, errkit.AddFuncName(err, "storage.(*s3Engine).ObjectExists")
}

func (c *s3Engine) DeleteObject(ctx context.Context, req dto.S3DeleteObjectRequest) (dto.S3DeleteObjectResponse, error) {
	_, err := c.AWSS3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &req.Bucket,
		Key:    &req.Key,
	})
	if err != nil {
		return dto.S3DeleteObjectResponse{}, errkit.AddFuncName(err, "storage.(*s3Engine).DeleteObject")
	}

	return dto.S3DeleteObjectResponse{Deleted: true}, nil
}

func (c *s3Engine) putBytes(ctx context.Context, bucket string, key string, data []byte) error {
	// The reason the type is set is because a browser downloads a file without one, and does not show it.
	contentType := http.DetectContentType(data)
	_, err := c.AWSS3Client.PutObject(ctx, &s3.PutObjectInput{Bucket: &bucket, Key: &key, Body: bytes.NewReader(data), ContentType: &contentType})
	if err != nil {
		return errkit.AddFuncName(err, "storage.(*s3Engine).putBytes")
	}
	return nil
}

func (c *s3Engine) getBytes(ctx context.Context, bucket string, key string) ([]byte, error) {
	out, err := c.AWSS3Client.GetObject(ctx, &s3.GetObjectInput{Bucket: &bucket, Key: &key})
	if err != nil {
		return nil, errkit.AddFuncName(err, "storage.(*s3Engine).getBytes")
	}
	defer func() { _ = out.Body.Close() }()
	data, err := io.ReadAll(out.Body)
	if err != nil {
		return nil, errkit.AddFuncName(err, "storage.(*s3Engine).getBytes")
	}
	return data, nil
}
