package uploadprofilepictureservice

import (
	"context"
	"fmt"
	profilepicturewriter "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/aws/images/writer"
	profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
	"github.com/google/uuid"
	"log/slog"
	"mime/multipart"
	"path/filepath"
	"strings"
	"sync"
)

type UploadProfilePictureService struct {
	imageWriter   *profilepicturewriter.ProfilePictureWriter
	profileReader *profilereader.ProfileReader
}

func NewUploadProfilePictuService(iw *profilepicturewriter.ProfilePictureWriter, pr *profilereader.ProfileReader) *UploadProfilePictureService {
	return &UploadProfilePictureService{
		imageWriter:   iw,
		profileReader: pr,
	}
}

type UploadResult struct {
	S3Key        string
	OriginalName string
	Err          error
}

type UploadResponse struct {
	Success []string
	Failed  []string
}

func (s *UploadProfilePictureService) UploadPhotos(id uuid.UUID, photos []*multipart.FileHeader, ctx context.Context) (*UploadResponse, error) {
	exists, err := s.profileReader.Exists(id, ctx)
	if err != nil {
		return nil, fmt.Errorf("error checking if user %s exists: %v", id, err)
	}

	if !exists {
		return nil, fmt.Errorf("user %s not found", id)
	}

	results := make(chan UploadResult, len(photos))
	var wg sync.WaitGroup

	for _, photo := range photos {
		wg.Add(1)
		go func(p *multipart.FileHeader) {
			defer wg.Done()
			if photo == nil {
				slog.Info("skipping nil photo")
				return
			}

			key := fmt.Sprintf("%s/%s-%s", id, id, strings.TrimSuffix(p.Filename, filepath.Ext(p.Filename)))
			err = s.imageWriter.Upload(key, p, ctx)
			result := UploadResult{
				S3Key:        key,
				OriginalName: p.Filename,
				Err:          err,
			}

			results <- result
		}(photo)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var succesful []string
	var failed []string

	for result := range results {
		if result.Err != nil {
			slog.Error("error uploading image", "image", result.OriginalName)
			failed = append(failed, result.OriginalName)
			continue
		}

		succesful = append(succesful, result.OriginalName)
	}

	return &UploadResponse{
		Success: succesful,
		Failed:  failed,
	}, nil
}
