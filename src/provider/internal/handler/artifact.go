package handler

import (
	"net/http"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

// ListArtifacts 产出物读取（预留）：GET /artifacts
//
// 只挂 lite 要用的读取面。数据源未接，先回空列表——路由与响应形状就此固定，
// 接入时换实现，lite 侧（src/lite）暂不接入、届时也不用改接口。
func ListArtifacts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, []domain.Artifact{})
}
