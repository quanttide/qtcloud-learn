package handler

import "net/http"

// CORS 允许跨域读取公开只读资源（第三方域的 qtclass lite 直连降级、本地 preview）。
// 公开数据本就允许匿名 GET；CORS 只放宽浏览器跨域读取，不绕过任何鉴权——
// /admin/* 与写路由仍由各自 handler 的鉴权守卫保护。
const corsMaxAge = "86400"

// CORS 为公开读响应补 Access-Control-Allow-*，并直接应答 OPTIONS 预检。
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", corsMaxAge)

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
