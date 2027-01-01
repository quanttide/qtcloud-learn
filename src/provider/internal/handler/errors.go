package handler

import (
	"net/http"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// 对外错误体统一为 {"error":{"code","message"}}：code 是稳定机器标识，message 供人阅读。
// 状态冲突信息写入 message，不再在顶层另附 status。
const (
	codeInvalidBody            = "invalid_body"
	codeInvalidRequest         = "invalid_request"
	codeInvalidQuery           = "invalid_query"
	codeInvalidSlug            = "invalid_slug"
	codeAdminRequired          = "admin_required"
	codeAuthUnavailable        = "auth_unavailable"
	codeResourceInUse          = "resource_in_use"
	codeCheckLinksInProgress   = "check_links_in_progress"
	codeCheckContentInProgress = "check_content_in_progress"

	codeIDRequired                  = "id_required"
	codeNameRequired                = "name_required"
	codeTitleRequired               = "title_required"
	codeNoteRequired                = "note_required"
	codeStateRequired               = "state_required"
	codeURLRequired                 = "url_required"
	codeLearnerIDRequired           = "learner_id_required"
	codeClassIDRequired             = "class_id_required"
	codeLearnerOrUserNeeded         = "learner_or_user_id_required"
	codeInvalidStatus               = "invalid_status"
	codeInvalidTransition           = "invalid_status_transition"
	codeInvalidPhase                = "invalid_phase"
	codeInvalidEnrollmentSource     = "invalid_enrollment_source"
	codeInvalidEnrollmentStatus     = "invalid_enrollment_status"
	codeClassArchived               = "class_archived"
	codeInvalidGraduationConclusion = "invalid_graduation_conclusion"
	codeGraduationNotSaved          = "graduation_not_saved"

	codeClassNotFound      = "class_not_found"
	codeClassAlreadyExists = "class_already_exists"
	codeClassNotOpen       = "class_not_open_for_enrollment"
	codeClassNotSaved      = "class_not_saved"

	codeMembershipNotFound      = "membership_not_found"
	codeMembershipExists        = "membership_already_exists"
	codeMembershipRoleInvalid   = "invalid_membership_role"
	codeMembershipStatusInvalid = "invalid_membership_status"
	codeClassForbidden          = "class_forbidden"

	codeGrantNotFound       = "grant_not_found"
	codeGrantExists         = "grant_already_exists"
	codeGrantAlreadyRevoked = "grant_already_revoked"
	codeGrantNotSaved       = "grant_not_saved"

	codeEnrollmentNotFound = "enrollment_not_found"
	codeEnrollmentNotSaved = "enrollment_not_saved"
	codeNotEnrollmentOwner = "not_enrollment_owner"

	codeLearnerNotFound       = "learner_not_found"
	codeLearnerAlreadyExists  = "learner_already_exists"
	codeLearnerUserIDConflict = "learner_user_id_conflict"
	codeLearnerSlugConflict   = "learner_slug_conflict"
	codeLearnerNotSaved       = "learner_not_saved"
	codePortfolioNotFound     = "portfolio_not_found"

	codeArtifactNotFound       = "artifact_not_found"
	codeArtifactAlreadyExists  = "artifact_already_exists"
	codeHostedURLRequired      = "hosted_url_required"
	codeArtifactSlugConflict   = "artifact_slug_conflict"
	codeArtifactNotSaved       = "artifact_not_saved"
	codeArtifactLearnerMissing = "artifact_learner_not_found"
	codeArtifactClassMissing   = "artifact_class_not_found"
	codeInvalidArtifactRef     = "invalid_artifact_ref"

	codeGiteaNotConfigured = "gitea_not_configured"
	codeGiteaUnavailable   = "gitea_unavailable"
	codeContentNotFound    = "content_not_found"
	codeInvalidContentKind = "invalid_content_kind"
	codeInvalidEntryPath   = "invalid_entry_path"

	codeAssignmentNotFound         = "assignment_not_found"
	codeAssignmentAlreadyExists    = "assignment_already_exists"
	codeAssignmentNotSaved         = "assignment_not_saved"
	codeInvalidAssignmentType      = "invalid_assignment_type"
	codeExamNotFound               = "exam_not_found"
	codeExamAlreadyExists          = "exam_already_exists"
	codeExamNotSaved               = "exam_not_saved"
	codeInvalidExam                = "invalid_exam"
	codeInvalidExamStatus          = "invalid_exam_status"
	codeInvalidExamWindow          = "invalid_exam_window"
	codeExamNotOpen                = "exam_not_open"
	codeExamWindowClosed           = "exam_window_closed"
	codeInvalidExamStep            = "invalid_exam_step"
	codeExamAttemptsExhausted      = "exam_attempts_exhausted"
	codeExamRoundExists            = "exam_round_exists"
	codeExamSubmissionNotSaved     = "exam_submission_not_saved"
	codeInvalidExamGrade           = "invalid_exam_grade"
	codeExamGradeNotSaved          = "exam_grade_not_saved"
	codeEntitlementNotSaved        = "entitlement_not_saved"
	codeEntitlementNotFound        = "entitlement_not_found"
	codeEntitlementNotActive       = "entitlement_not_active"
	codeReasonRequired             = "reason_required"
	codeSubmissionNotFound         = "submission_not_found"
	codeInvalidExceptionResolution = "invalid_exception_resolution"
	codeExceptionNotFound          = "exception_not_found"
	codeExceptionNotSaved          = "exception_not_saved"
)

// validationCodes 把 crud 校验文案映射到稳定错误码；未登记文案落到 invalid_request。
var validationCodes = map[string]string{
	"id is required":                              codeIDRequired,
	"name is required":                            codeNameRequired,
	"title is required":                           codeTitleRequired,
	"note is required":                            codeNoteRequired,
	"state is required":                           codeStateRequired,
	"url is required":                             codeURLRequired,
	"learner_id is required":                      codeLearnerIDRequired,
	"class_id is required":                        codeClassIDRequired,
	"artifact learner not found":                  codeArtifactLearnerMissing,
	"artifact class not found":                    codeArtifactClassMissing,
	"artifact_refs must not contain empty values": codeInvalidArtifactRef,
	"slug is invalid":                             codeInvalidSlug,
	"content_kind is invalid":                     codeInvalidContentKind,
	"entry_path is invalid":                       codeInvalidEntryPath,
}

// validationCode 返回校验文案对应的稳定错误码。
func validationCode(msg string) string {
	if code, ok := validationCodes[msg]; ok {
		return code
	}
	return codeInvalidRequest
}

// writeError 写统一错误体。
func writeError(w http.ResponseWriter, status int, code, message string) {
	httpx.WriteError(w, httpx.Nested, status, code, message)
}

// requestIsAdmin 仅当请求带有效 Bearer 且身份云判定 role=admin 时为真。
// 公开读接口对无效凭据按匿名处理，不因过期令牌拒绝公开数据。
func requestIsAdmin(r *http.Request, auth *identity.Client) bool {
	if auth == nil || r.Header.Get("Authorization") == "" {
		return false
	}
	user, err := auth.UserInfo(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		return false
	}
	return isAdmin(user)
}
