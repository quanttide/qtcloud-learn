package handler

import "net/http"

// CORS 放宽浏览器跨域访问：公开只读资源允许任意来源 GET；
// 班委/管理员 Studio（跨域直连 FC 基址、或经不同域的网关）需要带
// Authorization 调用 POST/PUT/PATCH/DELETE，故预检放行这些方法与头。
// CORS 只解除浏览器的跨域读取限制，不绕过任何鉴权——写路由仍由各自守卫校验 token/角色。
const corsMaxAge = "86400"

const corsAllowMethods = "GET, POST, PUT, PATCH, DELETE, OPTIONS"
const corsAllowHeaders = "Content-Type, Authorization"

// CORS 为响应补 Access-Control-Allow-*，并直接应答 OPTIONS 预检。
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", corsAllowMethods)
		w.Header().Set("Access-Control-Allow-Headers", corsAllowHeaders)
		w.Header().Set("Access-Control-Max-Age", corsMaxAge)

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
