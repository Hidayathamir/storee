package provider

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/constant/bucketname"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

func NewAWSS3Client(cfg *config.Config) *s3.Client {
	region := cfg.GetAWSRegion()

	awsConfig, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "testtesttest", "")),
		awsconfig.WithRetryMaxAttempts(3),
	)
	if err != nil {
		logkit.Logger.Panic(err)
	}

	baseEndpoint := cfg.GetAWSBaseEndpoint()

	awsS3Client := s3.NewFromConfig(awsConfig, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(baseEndpoint)
		o.UsePathStyle = true
	})

	ensureBucketExists(awsS3Client, bucketname.File, ensureBucketPublicRead)
	ensureBucketExists(awsS3Client, bucketname.ChatPhoto, ensureBucketPrivate)
	ensureBucketExists(awsS3Client, bucketname.ReturnPhoto, ensureBucketPrivate)

	return awsS3Client
}

// ensureBucketExists creates the bucket when missing so a fresh environment
// (local MinIO) works without a manual setup step. Both binaries call
// NewAWSS3Client, so this is the single bootstrap point. S3 may not be ready
// the instant the app boots, hence the retry loop, mirroring NewDatabase.
func ensureBucketExists(client *s3.Client, bucket string, ensure func(client *s3.Client, ctx context.Context, bucket string) error) {
	const maxAttempts = 5

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := ensure(client, context.Background(), bucket); err != nil {
			logkit.Logger.Warnf("s3 bucket %q attempt %d/%d failed", bucket, attempt, maxAttempts)
			time.Sleep(1 * time.Second)
			continue
		}
		return
	}

	logkit.Logger.Panicf("failed to ensure s3 bucket %q", bucket)
}

// ensureBucketPublicRead creates the bucket when missing and applies the
// public-read policy every attempt, so a bucket created before the policy
// existed gains it on the next boot. Retrying this on every boot also
// repairs a policy that was removed out of band.
func ensureBucketPublicRead(client *s3.Client, ctx context.Context, bucket string) error {
	if err := createBucketIfMissing(client, bucket); err != nil {
		return err
	}

	// The reason the whole bucket gets a public-read policy is because stored URLs are unsigned GETs and presigned uploads carry no ACL, so a per-object ACL on one path would still leave the other path and every existing object at 403.
	policy, err := json.Marshal(publicReadPolicy(bucket))
	if err != nil {
		return err
	}

	_, err = client.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(bucket),
		Policy: aws.String(string(policy)),
	})

	return err
}

// ensureBucketPrivate creates the bucket when missing and removes any policy, so
// nobody can read it without the server credentials.
func ensureBucketPrivate(client *s3.Client, ctx context.Context, bucket string) error {
	if err := createBucketIfMissing(client, bucket); err != nil {
		return err
	}
	_, err := client.DeleteBucketPolicy(ctx, &s3.DeleteBucketPolicyInput{Bucket: aws.String(bucket)})
	return err
}

func publicReadPolicy(bucket string) map[string]interface{} {
	// The reason Principal is "*" with a GetObject-only statement is because only reads must be anonymous, and writes still require the presigned URL or server credentials.
	return map[string]interface{}{
		"Version": "2012-10-17",
		"Statement": []map[string]interface{}{
			{
				"Effect":    "Allow",
				"Principal": "*",
				"Action":    []string{"s3:GetObject"},
				"Resource":  []string{"arn:aws:s3:::" + bucket + "/*"},
			},
		},
	}
}

func createBucketIfMissing(client *s3.Client, bucket string) error {
	ctx := context.Background()

	if _, err := client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &bucket}); err == nil {
		return nil
	}

	_, err := client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &bucket})
	if err == nil {
		logkit.Logger.Infof("created s3 bucket %q", bucket)
		return nil
	}

	var alreadyExists *types.BucketAlreadyExists
	var alreadyOwned *types.BucketAlreadyOwnedByYou
	if errors.As(err, &alreadyExists) || errors.As(err, &alreadyOwned) {
		return nil
	}

	var apiErr smithy.APIError
	if errors.As(err, &apiErr) && apiErr.ErrorCode() == "BucketAlreadyOwnedByYou" {
		return nil
	}

	return err
}
