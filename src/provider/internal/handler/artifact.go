package handler

import (
	"net/http"

	"github.com/quanttide/qtcloud-learn-provider/internal/store"
)

// ArtifactHandler 提供学生作品读取（公开只读）。
type ArtifactHandler struct {
	Store *store.LearnArtifactStore
}

func NewArtifactHandler(s *store.LearnArtifactStore) *ArtifactHandler {
	return &ArtifactHandler{Store: s}
}

// List GET /artifacts：公开只读，数据来自持久化存储（未导入时为空列表）。
func (h *ArtifactHandler) List(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.Store.List())
}
