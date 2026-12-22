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
func NewAPI(mux *http.ServeMux, title, version, description string, docsEnabled bool) huma.API {
	cfg := huma.DefaultConfig(title, version)
	cfg.Info.Description = description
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

// Group returns the /api group.
func Group(api huma.API) *huma.Group {
	return huma.NewGroup(api, "/api")
}

// errorDocs is what each error status means in this API, with an example body:
// whoever tests an endpoint sees what to expect without reading the code.
var errorDocs = map[string]struct {
	description string
	example     *ErrorResponse
}{
	"400": {"Invalid input; `message` is a list when several fields are wrong", BadRequest("email: format email tidak valid")},
	"401": {"Missing, invalid or expired credentials", Unauthorized("Token tidak valid atau sudah kedaluwarsa")},
	"403": {"Authenticated but not allowed", Forbidden("Anda tidak memiliki hak akses untuk aksi ini")},
	"404": {"Not found, soft deleted or not visible to the caller", NotFound("Data tidak ditemukan")},
	"409": {"Unique value already taken (soft-deleted rows keep theirs)", Conflict("Data sudah ada (duplikat)")},
	"429": {"Rate limit exceeded; wait `Retry-After` seconds", NewError(http.StatusTooManyRequests, "Terlalu banyak permintaan. Coba lagi beberapa saat lagi.")},
	"500": {"Unexpected error; details are only in the server log, under `requestId`", NewError(http.StatusInternalServerError, internalErrorMessage)},
}

// FinalizeSpec documents validation failures as 400 (what toErrorResponse
// answers) instead of huma's default 422, and points every error response
// to one shared description and example (components/responses/Error404, …). Call it after every route is registered.
func FinalizeSpec(api huma.API) {
	shared := make(map[string]*huma.Response, len(errorDocs))
	for status, doc := range errorDocs {
		doc.example.RequestID = "0193f0c2-4e9b-7d4c-8f53-1b7f3c2d9e10"
		shared["Error"+status] = &huma.Response{
			Description: doc.description,
			Content: map[string]*huma.MediaType{
				"application/json": {Schema: &huma.Schema{Ref: "#/components/schemas/ErrorResponse"}, Example: doc.example},
			},
		}
	}
	api.OpenAPI().Components.Responses = shared

	for _, item := range api.OpenAPI().Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if op == nil {
				continue
			}
			if resp, ok := op.Responses["422"]; ok {
				if _, has400 := op.Responses["400"]; !has400 {
					op.Responses["400"] = resp
				}
				delete(op.Responses, "422")
			}
			for status := range errorDocs {
				if _, ok := op.Responses[status]; ok {
					op.Responses[status] = &huma.Response{Ref: "#/components/responses/Error" + status}
				}
			}
		}
	}
}
