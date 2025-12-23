package getProfileService

import (
	"context"
	profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
	"github.com/google/uuid"
)

type GetProfileService struct {
	profileReader *profilereader.ProfileReader
}

func NewGetProfileHanlder(pr *profilereader.ProfileReader) *GetProfileService {
	return &GetProfileService{
		profileReader: pr,
	}
}

func (g *GetProfileService) GetFeedById(id uuid.UUID, ctx context.Context)
