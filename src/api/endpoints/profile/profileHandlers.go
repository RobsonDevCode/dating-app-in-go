package profileendpoints

import (
	getprofileservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/getProfileService"
	getprofilesservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/getProfilesService"
	profilewriter "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile"
	profilereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/profile/reader"
	zonereader "github.com/RobsonDevCode/hinge-but-better/src/internal/persistence/zones"
	"net/http"
)

func AddProfileHandlers(mux *http.ServeMux,
	profileReader *profilereader.ProfileReader,
	profileWriter *profilewriter.ProfileWriter,
	getProfileService *getprofileservice.GetProfileService,
	getProfilesService *getprofilesservice.GetProfilesService,
	zoneReader *zonereader.ZoneReader) {
	groupName := "profile"
	AddGetProfileEndpoints(mux, getProfileService, getProfilesService, groupName)
	AddCreatProfileEndpoints(mux, profileWriter, profileReader, zoneReader, groupName)
}
