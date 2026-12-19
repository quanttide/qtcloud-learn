package handler

import (
	"net/http"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// writeJSON 写入 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, v any) {
	httpx.WriteJSON(w, status, v)
}

type errorMapperFunc func(error) (int, string, string)

func (f errorMapperFunc) Map(err error) (int, string, string) { return f(err) }
