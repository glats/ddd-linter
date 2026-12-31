package web

import (
	"database/sql" // want `\[stdlib-boundaries\]`
	"encoding/json"
	"net/http"

	"violations/internal/app"
	"violations/internal/app/mock" // want `\[layer-deps\]`
	"violations/internal/domain/alpha"
)

type badDTO struct { // want `\[no-dto-naming\]`
	A alpha.A `json:"a"` // want `\[no-domain-direct-encoding\]`
}

type untaggedResponse struct { // want `\[port-json-tags\]`
	ID string
}

type partialResponse struct { // want `\[port-json-tags\]`
	ID   string `json:"id"`
	Name string
}

type nestedItem struct { // want `\[port-json-tags\]`
	Label string
}

type parentResponse struct {
	Items []nestedItem `json:"items"`
}

func writeJSON(body any) {
	_ = json.NewEncoder(nil).Encode(body)
}

func Handle() error {
	_ = mock.Repo{}
	_, _ = json.Marshal(badDTO{}) // want `\[no-domain-direct-encoding\]`
	var a alpha.A
	_, _ = json.Marshal(map[string]any{"a": a}) // want `\[no-domain-direct-encoding\]`
	writeJSON(map[string]any{"item": untaggedResponse{}})
	_ = partialResponse{}
	_ = parentResponse{}
	_ = alpha.A{}          // want `\[port-no-domain-logic\]`
	_, _ = alpha.Encode(a) // want `\[port-no-domain-logic\]`
	_ = alpha.Encode       // want `\[port-no-domain-logic\]`
	_ = a.Validate()       // want `\[port-no-domain-logic\]`
	var appInst *app.Application
	mux := http.NewServeMux()
	if appInst.Query.Get != nil { // want `\[port-static-routes\]`
		mux.HandleFunc("GET /x", nil)
	}
	return sql.ErrNoRows
}
