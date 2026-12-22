package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"react-golang/internal/platform/httpx"
	"react-golang/internal/platform/ratelimit"
)

// bcrypt only uses the first 72 bytes: longer passwords would be silently
// truncated, so they are refused. maxLength counts characters, this counts bytes.
const maxPasswordBytes = 72

type RegisterRequest struct {
	Email    string `json:"email" format:"email" maxLength:"254" example:"jane@example.com"`
	Password string `json:"password" minLength:"8" maxLength:"72" example:"Password123!"`
	Name     string `json:"name" minLength:"1" maxLength:"100" example:"Jane Editor"`
}

type LoginRequest struct {
	Email    string `json:"email" format:"email" maxLength:"254" example:"admin@example.com"`
	Password string `json:"password" minLength:"1" maxLength:"72" example:"Password123!"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" format:"email" maxLength:"254" example:"jane@example.com"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" minLength:"1" maxLength:"128" doc:"Token from the reset email link"`
	Password string `json:"password" minLength:"8" maxLength:"72" example:"NewPassword123!"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" minLength:"1" maxLength:"128" doc:"Token from the verification email link"`
}

type MessageResponse struct {
	Message string `json:"message" example:"Berhasil keluar"`
}

type registerInput struct{ Body RegisterRequest }

func (in *registerInput) Resolve(huma.Context) []error {
	var errs []error
	if strings.TrimSpace(in.Body.Name) == "" {
		errs = append(errs, &huma.ErrorDetail{Location: "body.name", Message: "tidak boleh kosong"})
	}
	if len(in.Body.Password) > maxPasswordBytes {
		errs = append(errs, &huma.ErrorDetail{Location: "body.password", Message: "maksimal 72 byte"})
	}
	return errs
}

type loginInput struct{ Body LoginRequest }

type resetInput struct{ Body ResetPasswordRequest }

func (in *resetInput) Resolve(huma.Context) []error {
	if len(in.Body.Password) > maxPasswordBytes {
		return []error{&huma.ErrorDetail{Location: "body.password", Message: "maksimal 72 byte"}}
	}
	return nil
}

type cookieInput struct {
	RefreshToken string `cookie:"refresh_token" doc:"httpOnly refresh cookie set by login, register and refresh"`
}

type sessionOutput struct {
	SetCookie string `header:"Set-Cookie" doc:"The httpOnly refresh_token cookie"`
	Body      AuthSuccessResponse
}

type messageOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Body      MessageResponse
}

type profileOutput struct{ Body UserProfileResponse }

// Handlers registers /api/auth/*.
type Handlers struct {
	Service  *Service
	Sessions *Sessions
	Cookie   CookieConfig
	Guard    *Guard
	Limiter  *ratelimit.Limiter
}

func message(text string) *messageOutput { return &messageOutput{Body: MessageResponse{Message: text}} }

func (h *Handlers) Register(api huma.API) {
	limit := func(rule ratelimit.Rule) huma.Middlewares { return huma.Middlewares{h.Limiter.Route(api, rule)} }

	huma.Register(api, huma.Operation{
		OperationID: "register", Method: http.MethodPost, Path: "/auth/register", Tags: []string{"auth"},
		Summary:       "Create an account and start a session",
		Description:   "Also sets the httpOnly refresh_token cookie and emails a verification link.\n\nEdge cases:\n- an email that is taken, also by a soft-deleted account, is 409\n- a password over 72 bytes (not characters) is 400\n- a name of only spaces is 400",
		DefaultStatus: http.StatusCreated,
		Middlewares:   limit(ratelimit.Register),
		Errors:        []int{400, 409, 429},
	}, func(ctx context.Context, in *registerInput) (*sessionOutput, error) {
		profile, err := h.Service.Register(ctx, in.Body.Email, in.Body.Password, in.Body.Name)
		if err != nil {
			return nil, err
		}
		return h.startSession(ctx, profile)
	})

	huma.Register(api, huma.Operation{
		OperationID: "login", Method: http.MethodPost, Path: "/auth/login", Tags: []string{"auth"},
		Summary:     "Log in and start a session",
		Description: "Also sets the httpOnly refresh_token cookie.\n\nEdge cases:\n- wrong password, unknown email, deleted account and locked account are the same 401\n- five failed attempts in a row lock the account for 15 minutes (a password reset unlocks it)\n- 5 requests per minute per IP, then 429",
		Middlewares: limit(ratelimit.Login),
		Errors:      []int{400, 401, 429},
	}, func(ctx context.Context, in *loginInput) (*sessionOutput, error) {
		profile, err := h.Service.Login(ctx, in.Body.Email, in.Body.Password)
		if err != nil {
			return nil, err
		}
		return h.startSession(ctx, profile)
	})

	huma.Register(api, huma.Operation{
		OperationID: "refresh", Method: http.MethodPost, Path: "/auth/refresh", Tags: []string{"auth"},
		Summary:     "Rotate the refresh cookie and get a new access token",
		Description: "Edge cases:\n- no cookie, an unknown, expired or already rotated token is 401\n- reusing a rotated token after the 10 second grace period revokes the whole session family",
		Middlewares: limit(ratelimit.Refresh),
		Errors:      []int{401, 429},
	}, func(ctx context.Context, in *cookieInput) (*sessionOutput, error) {
		if in.RefreshToken == "" {
			return nil, httpx.Unauthorized("Sesi tidak ditemukan, silakan login")
		}
		issued, userID, err := h.Sessions.Rotate(ctx, in.RefreshToken)
		if err != nil {
			return nil, h.withClearedCookie(err)
		}
		profile, err := h.Service.Profile(ctx, userID)
		if err != nil {
			return nil, h.withClearedCookie(err)
		}
		body, err := h.Service.AuthResponse(profile)
		if err != nil {
			return nil, err
		}
		return &sessionOutput{SetCookie: h.Cookie.Set(issued.Token, issued.ExpiresAt), Body: body}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "logout", Method: http.MethodPost, Path: "/auth/logout", Tags: []string{"auth"},
		Summary:     "Revoke the current session and clear the cookie",
		Description: "Edge case: without a cookie, or with an unknown one, it is still 200.",
	}, func(ctx context.Context, in *cookieInput) (*messageOutput, error) {
		if in.RefreshToken != "" {
			if err := h.Sessions.Revoke(ctx, in.RefreshToken); err != nil {
				return nil, err
			}
		}
		out := message("Berhasil keluar")
		out.SetCookie = h.Cookie.Clear()
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "forgotPassword", Method: http.MethodPost, Path: "/auth/password/forgot", Tags: []string{"auth"},
		Summary:       "Email a password reset link",
		Description:   "Edge cases:\n- always 202 with the same message, whether or not the email is registered\n- 3 requests per minute per IP, then 429",
		DefaultStatus: http.StatusAccepted,
		Middlewares:   limit(ratelimit.EmailSending),
		Errors:        []int{400, 429},
	}, func(ctx context.Context, in *struct{ Body ForgotPasswordRequest }) (*messageOutput, error) {
		if err := h.Service.RequestPasswordReset(ctx, in.Body.Email); err != nil {
			return nil, err
		}
		return message("Jika email terdaftar, link reset password sudah dikirim. Periksa kotak masuk Anda."), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "resetPassword", Method: http.MethodPost, Path: "/auth/password/reset", Tags: []string{"auth"},
		Summary:     "Set a new password with the emailed token",
		Description: "Unlocks the account and signs out every existing session.\n\nEdge cases:\n- a used, expired or unknown token is 400\n- a new password over 72 bytes is 400",
		Middlewares: limit(ratelimit.TokenRedeem),
		Errors:      []int{400, 429},
	}, func(ctx context.Context, in *resetInput) (*messageOutput, error) {
		if err := h.Service.ResetPassword(ctx, in.Body.Token, in.Body.Password); err != nil {
			return nil, err
		}
		return message("Password berhasil diubah. Silakan login kembali."), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "verifyEmail", Method: http.MethodPost, Path: "/auth/email/verify", Tags: []string{"auth"},
		Summary:     "Verify the email address with the emailed token",
		Description: "Edge case: a used, expired or unknown token is 400.",
		Middlewares: limit(ratelimit.TokenRedeem),
		Errors:      []int{400, 429},
	}, func(ctx context.Context, in *struct{ Body VerifyEmailRequest }) (*messageOutput, error) {
		if err := h.Service.VerifyEmail(ctx, in.Body.Token); err != nil {
			return nil, err
		}
		return message("Email berhasil diverifikasi."), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "resendVerification", Method: http.MethodPost, Path: "/auth/email/verify/resend", Tags: []string{"auth"},
		Summary:       "Send the verification email again",
		Description:   "Edge case: an already verified email is 400.",
		DefaultStatus: http.StatusAccepted,
		Security:      Security,
		Middlewares:   append(h.Guard.Authenticated(), h.Limiter.Route(api, ratelimit.EmailSending)),
		Errors:        []int{400, 401, 429},
	}, func(ctx context.Context, _ *struct{}) (*messageOutput, error) {
		user, _ := UserFrom(ctx)
		if err := h.Service.SendVerificationEmail(ctx, user.ID); err != nil {
			return nil, err
		}
		return message("Link verifikasi sudah dikirim ke email Anda."), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "me", Method: http.MethodGet, Path: "/auth/me", Tags: []string{"auth"},
		Summary:     "Current user profile",
		Security:    Security,
		Middlewares: h.Guard.Authenticated(),
		Errors:      []int{401},
	}, func(ctx context.Context, _ *struct{}) (*profileOutput, error) {
		user, _ := UserFrom(ctx)
		profile, err := h.Service.Profile(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		return &profileOutput{Body: profile}, nil
	})
}

func (h *Handlers) startSession(ctx context.Context, profile UserProfileResponse) (*sessionOutput, error) {
	issued, err := h.Sessions.Issue(ctx, profile.ID)
	if err != nil {
		return nil, err
	}
	body, err := h.Service.AuthResponse(profile)
	if err != nil {
		return nil, err
	}
	return &sessionOutput{SetCookie: h.Cookie.Set(issued.Token, issued.ExpiresAt), Body: body}, nil
}

// withClearedCookie: a refresh that fails also drops the dead cookie.
func (h *Handlers) withClearedCookie(err error) error {
	return huma.ErrorWithHeaders(err, http.Header{"Set-Cookie": {h.Cookie.Clear()}})
}
