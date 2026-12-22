package handler

import (
	"net/http"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// authenticate 用调用方 Bearer 向身份云核对身份；失败时已写好响应。
func authenticate(w http.ResponseWriter, r *http.Request, auth *identity.Client) (identity.User, bool) {
	if auth == nil {
		writeError(w, http.StatusServiceUnavailable, codeAuthUnavailable, "auth unavailable")
		return identity.User{}, false
	}
	user, err := auth.UserInfo(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeAuthError(w, err)
		return identity.User{}, false
	}
	return user, true
}

// writeAuthError 对外错误口径：状态码与挑战头归 toolkit，响应体用统一错误结构，
// code 沿用身份云的稳定错误码。
func writeAuthError(w http.ResponseWriter, err error) {
	status, code, message := identity.HTTPError(err)
	if challenge := identity.WWWAuthenticate(err); challenge != "" {
		w.Header().Set("WWW-Authenticate", challenge)
	}
	writeError(w, status, code, message)
}

// isAdmin 管理员判定只看身份云给的角色，本服务不维护管理员名单。
func isAdmin(user identity.User) bool { return user.Role == "admin" }
