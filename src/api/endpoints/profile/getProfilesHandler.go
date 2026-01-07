package profileendpoints

import (
	"github.com/RobsonDevCode/hinge-but-better/src/api/contracts/filters"
	"github.com/RobsonDevCode/hinge-but-better/src/api/errorhandling"
	httpextensions "github.com/RobsonDevCode/hinge-but-better/src/api/extensions/http"
	results "github.com/RobsonDevCode/hinge-but-better/src/api/responses/paging"
	profilefilterdomainmapper "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/mappers/filter/domain"
	domainFilter "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/filters"
	profilesmodels "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/models/profiles"
	getprofilesservice "github.com/RobsonDevCode/hinge-but-better/src/internal/domain/services/profile/getProfilesService"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

type GetProfilesHanlder struct {
	getProfilesService *getprofilesservice.GetProfilesService
}

func NewGetProfilesHandler(service *getprofilesservice.GetProfilesService) *GetProfilesHanlder {
	return &GetProfilesHanlder{
		getProfilesService: service,
	}
}

func (h *GetProfilesHanlder) GetAll(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	slog.Info("Getting all")
	profileFilter, pagingFilter, validationErrors := parseFilteres(&query)
	if len(validationErrors) > 0 {
		errors := strings.Join(validationErrors, " | ")
		errorhandling.BadRequest(w, errors)
		return
	}
	ctx := r.Context()
	mappedFilter := profilefilterdomainmapper.MapProfileFilterToDomain(*profileFilter)
	response, totalCount, err := h.getProfilesService.GetAll(mappedFilter, domainFilter.PaginationModel{
		Page: pagingFilter.Page,
		Size: pagingFilter.Size,
	}, ctx)
	if err != nil {
		slog.Error("error getting all profiles with filters", "profileFilter", profileFilter, "pagingFilter", pagingFilter, "error", err)
		errorhandling.InternalServerError(w)
		return
	}
	if response == nil {
		response = make([]profilesmodels.ProfileModel, 0)
	}
	httpextensions.ResponseOk(w, results.PagedResult[profilesmodels.ProfileModel]{
		Data:  response,
		Page:  pagingFilter.Page,
		Size:  pagingFilter.Size,
		Total: totalCount,
	})
}

func parseFilteres(query *url.Values) (*filters.ProfileFilter, *filters.Paging, []string) {
	var wg sync.WaitGroup
	var profileFilter *filters.ProfileFilter
	var pagingFilter *filters.Paging
	var profileValidationErros []string
	var pagingValidationErrors []string
	wg.Add(2)

	go func() {
		defer wg.Done()
		profileFilter, profileValidationErros = filters.ParseProfileFilters(query)
	}()

	go func() {
		defer wg.Done()
		pagingFilter, pagingValidationErrors = filters.ParsePagingFilters(query)
	}()

	wg.Wait()

	validationErrors := append(profileValidationErros, pagingValidationErrors...)
	return profileFilter, pagingFilter, validationErrors
}
