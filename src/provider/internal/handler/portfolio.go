package handler

import "net/http"

// Portfolio GET /learners/{learnerSlug}/portfolios/{workSlug}：
// 按学员公开 slug 与作品公开 slug 读取作品档案。匿名返回带学员身份的公开投影，
// 管理员返回全量模型。学员 slug 未知返回 404 learner_not_found；
// 作品 slug 不存在或不属于该学员返回 404 portfolio_not_found。
func (h *ArtifactHandler) Portfolio(w http.ResponseWriter, r *http.Request) {
	learnerSlug := r.PathValue("learnerSlug")
	workSlug := r.PathValue("workSlug")
	learner, ok := h.Learners.FindBySlug(learnerSlug)
	if !ok {
		writeError(w, http.StatusNotFound, codeLearnerNotFound, "learner not found")
		return
	}
	a, ok := h.Store.FindBySlug(learner.ID, workSlug)
	if !ok {
		writeError(w, http.StatusNotFound, codePortfolioNotFound, "portfolio not found")
		return
	}
	admin := requestIsAdmin(r, h.Auth)
	w.Header().Set("Vary", "Authorization")
	writeJSON(w, http.StatusOK, h.portfolioView(a, admin))
}
