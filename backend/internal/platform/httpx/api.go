package httpx

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/danielgtaylor/huma/v2/validation"
)

// MaxBodyBytes bounds request bodies: long text fields (50k characters, up to
// ~200 KB in UTF-8) must fit.
const MaxBodyBytes = 256 << 10

// BearerAuth is the OpenAPI security scheme name for the access token.
const BearerAuth = "bearer"

func init() {
	// The UI shows these to users. Keep one verb per verb of the original
	// (%.0s swallows an English detail).
	validation.MsgUnexpectedProperty = "properti tidak dikenal"
	validation.MsgExpectedRFC5322Email = "format email tidak valid%.0s"
	validation.MsgExpectedRFC5322EmailBare = "format email tidak valid"
	validation.MsgExpectedRFC4122UUID = "harus berupa UUID yang valid%.0s"
	validation.MsgExpectedBoolean = "harus berupa boolean"
	validation.MsgExpectedNumber = "harus berupa angka"
	validation.MsgExpectedInteger = "harus berupa integer"
	validation.MsgExpectedString = "harus berupa string"
	validation.MsgExpectedObject = "harus berupa objek JSON"
	validation.MsgExpectedOneOf = "harus salah satu dari: %s"
	validation.MsgExpectedMinimumNumber = "minimal bernilai %v"
	validation.MsgExpectedMaximumNumber = "maksimal bernilai %v"
	validation.MsgExpectedMinLength = "minimal %d karakter"
	validation.MsgExpectedMaxLength = "maksimal %d karakter"
	validation.MsgExpectedRequiredProperty = "%s wajib diisi"
	validation.MsgExpectedMatchPattern = "format tidak valid"

	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		return NewError(status, msg)
	}
	huma.NewErrorWithContext = func(ctx huma.Context, status int, msg string, errs ...error) huma.StatusError {
		return toErrorResponse(ctx.Context(), status, msg, errs...)
	}
}

// NewAPI creates the huma API on mux. The OpenAPI spec is served at
// /api/openapi.json and the docs UI at /api/docs when docsEnabled.
func NewAPI(mux *http.ServeMux, title, version string, docsEnabled bool) huma.API {
	cfg := huma.DefaultConfig(title, version)
	// No `$schema` links in bodies: responses stay exactly the documented shape.
	cfg.CreateHooks = nil
	cfg.SchemasPath = ""
	cfg.OpenAPIPath = ""
	cfg.DocsPath = ""
	if docsEnabled {
		cfg.OpenAPIPath = "/api/openapi"
		cfg.DocsPath = "/api/docs"
		cfg.DocsRenderer = huma.DocsRendererSwaggerUI
	}
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		BearerAuth: {Type: "http", Scheme: "bearer", BearerFormat: "JWT"},
	}
	cfg.Transformers = append(cfg.Transformers, attachRequestID)
	return humago.New(mux, cfg)
}

// Group returns the /api group with the shared operation defaults.
func Group(api huma.API) *huma.Group {
	group := huma.NewGroup(api, "/api")
	group.UseSimpleModifier(func(op *huma.Operation) {
		op.MaxBodyBytes = MaxBodyBytes
	})
	return group
}

// FinalizeSpec documents validation failures as 400 (what toErrorResponse
// answers) instead of huma's default 422. Call it after every route is registered.
func FinalizeSpec(api huma.API) {
	for _, item := range api.OpenAPI().Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if op == nil {
				continue
			}
			if resp, ok := op.Responses["422"]; ok {
				if _, has400 := op.Responses["400"]; !has400 {
					resp.Description = http.StatusText(http.StatusBadRequest)
					op.Responses["400"] = resp
				}
				delete(op.Responses, "422")
			}
		}
	}
}
