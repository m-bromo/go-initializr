package resolver

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
)

type Request struct {
	Module    string `json:"module"`
	GoVersion string `json:"goVersion"`
}

type Version struct {
	ModuleVersion string `json:"Version"`
}

type Resolver struct {
	client *http.Client
}

func (r *Resolver) ResolveModuleVersion(module, goVesion string) (string, error) {
	req, err := http.NewRequest(
		http.MethodGet,
		fmt.Sprintf("%s/%s/@v/%s/list", "https://proxy.golang.org", module, goVesion),
		nil,
	)
	if err != nil {
		return "", err
	}

	res, err := r.client.Do(req)
	if err != nil {
		return "", err
	}

	var version Version
	if err := json.UnmarshalRead(res.Body, &version); err != nil {
		return "", err
	}

	return version.ModuleVersion, err
}
