package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"runtime"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Version number constant.
const Version = "0.1.0"

var pathExp = regexp.MustCompile(`s3:\/\/(?P<bucket>[a-zA-Z0-9\-]+)\/(?P<key>.+)`)

func main() {
	numArgs := len(os.Args[1:])
	if numArgs >= 1 && os.Args[1] == "-v" {
		fmt.Printf("Version: v%s %s\n", Version, runtime.Version())
		os.Exit(0)
	}
	if numArgs < 2 {
		fmt.Printf("Usage: %s [-v] source-file [source-file...] s3://bucket/key/path\n", os.Args[0])
		os.Exit(0)
	}

	// Last argument is the S3 destination
	destfile := os.Args[len(os.Args)-1]
	sourcefiles := os.Args[1 : len(os.Args)-1]

	// Parse S3 destination
	match := pathExp.FindStringSubmatch(destfile)
	results := make(map[string]string)
	for i, name := range match {
		results[pathExp.SubexpNames()[i]] = name
	}
	if results["bucket"] == "" || results["key"] == "" {
		log.Fatalf("Couldn't parse destination: %s\n", destfile)
	}

	// Initialize AWS client
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("error loading AWS config: %v", err)
	}
	client := s3.NewFromConfig(cfg)
	uploader := transfermanager.New(client)

	// Track upload results
	successCount := 0
	failCount := 0

	// Upload each file
	for _, sourcefile := range sourcefiles {
		info, err := os.Stat(sourcefile)
		if err != nil {
			log.Printf("Error: Couldn't stat file %s: %v\n", sourcefile, err)
			failCount++
			continue
		}
		if info.IsDir() {
			log.Printf("Error: Source %s is a directory, skipping\n", sourcefile)
			failCount++
			continue
		}

		f, err := os.Open(sourcefile)
		if err != nil {
			log.Printf("Error: Couldn't open file %s: %v\n", sourcefile, err)
			failCount++
			continue
		}

		// Construct S3 key by appending filename to the base path
		s3Key := results["key"]
		if s3Key[len(s3Key)-1] != '/' {
			s3Key += "/"
		}
		s3Key += info.Name()

		result, err := uploader.UploadObject(ctx, &transfermanager.UploadObjectInput{
			Bucket: aws.String(results["bucket"]),
			Key:    aws.String(s3Key),
			Body:   f,
		})
		f.Close()

		if err != nil {
			log.Printf("Error: Failed to upload %s: %v\n", sourcefile, err)
			failCount++
			continue
		}

		log.Printf("✓ Uploaded %s to %s\n", sourcefile, *result.Location)
		successCount++
	}

	// Summary
	log.Printf("\nUpload Summary: %d succeeded, %d failed\n", successCount, failCount)
	if failCount > 0 {
		os.Exit(1)
	}
}
