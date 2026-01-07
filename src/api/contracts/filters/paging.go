package filters

import (
    "log/slog"
    "net/url"
    "strconv"
)

type Paging struct {
    Page int
    Size int
}

func ParsePagingFilters(query *url.Values) (*Paging, []string) {
    page := 1
    size := 100
    var err error
    var validationErrors []string
    slog.Info("parsing page")
    if pageStr := query.Get("size"); pageStr != "" {
        page, err = strconv.Atoi(pageStr)
        if err != nil {
            validationErrors = append(validationErrors, "size must be a number")
        }
    }

    if sizeStr := query.Get("size"); sizeStr != "" {
        size, err = strconv.Atoi(sizeStr)
        if err != nil {
            validationErrors = append(validationErrors, "size must be a number")
        }
    }

    return &Paging{
        Page: page,
        Size: size,
    }, validationErrors
}
