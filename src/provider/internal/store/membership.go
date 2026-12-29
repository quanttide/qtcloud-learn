package store

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

var (
	// ErrMembershipNotFound 成员任期不存在（handler 回 404）。
	ErrMembershipNotFound = errors.New("membership not found")
	// ErrMembershipExists 同一班级同一学员已有当前在任记录（handler 回 409）。
	ErrMembershipExists = errors.New("active membership already exists for learner in class")
	// ErrInvalidMembershipRole 角色不在枚举内（handler 回 400）。
	ErrInvalidMembershipRole = errors.New("invalid membership role")
	// ErrInvalidMembershipStatus 状态不在枚举内（handler 回 400）。
	ErrInvalidMembershipStatus = errors.New("invalid membership status")
)

// MembershipPatch 是任期局部更新载荷：nil 表示不改；
// Duty 传非 nil 数组（含空数组）表示覆盖；TermStart/TermEnd 空串清空。
type MembershipPatch struct {
	Role      *string   `json:"role"`
	Duty      *[]string `json:"duty"`
	TermStart *string   `json:"term_start"`
	TermEnd   *string   `json:"term_end"`
	Status    *string   `json:"status"`
}

// MembershipStore 是 ClassMembership 的仓储（core repo.Collection + 可选快照持久化）。
type MembershipStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.ClassMembership]
}

func NewMembershipStore(storages ...repo.Storage) *MembershipStore {
	return &MembershipStore{col: repo.NewCollection[domain.ClassMembership](repoStorage(storages), "membership")}
}

func (s *MembershipStore) List() []*domain.ClassMembership { return listAll(s.col) }

func (s *MembershipStore) Get(id string) (*domain.ClassMembership, bool) {
	return getOne(s.col, id)
}

func (s *MembershipStore) Delete(id string) bool { return deleteOne(s.col, id) }

// Create 新建成员任期。id 为空自动生成；同一班级同一学员若已有当前在任记录则拒绝，
// 换届历史（ended/revoked）不阻止新建。
func (s *MembershipStore) Create(m *domain.ClassMembership) (*domain.ClassMembership, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	role := strings.TrimSpace(m.Role)
	if !domain.ValidClassRole(role) {
		return nil, ErrInvalidMembershipRole
	}
	status := strings.TrimSpace(m.Status)
	if status == "" {
		status = domain.MembershipActive
	}
	if !validMembershipStatus(status) {
		return nil, ErrInvalidMembershipStatus
	}
	if strings.TrimSpace(m.ClassID) == "" || strings.TrimSpace(m.LearnerID) == "" {
		return nil, ErrInvalidMembershipRole
	}

	clone := *m
	clone.Role = role
	clone.Status = status
	clone.Duty = normalizeDuties(m.Duty, role)

	now := time.Now().UTC().Format(time.RFC3339)
	if clone.ID == "" {
		id, err := nextID(s.col, "mem")
		if err != nil {
			return nil, err
		}
		clone.ID = id
	} else if _, err := s.col.Get(clone.ID); err == nil {
		return nil, ErrMembershipExists
	} else if !errors.Is(err, corestorage.ErrNotFound) {
		return nil, err
	}

	// 仅当新记录本身当前在任时，才检查同班同学员的在任冲突。
	if clone.IsCurrent(time.Now()) {
		for _, row := range listAll(s.col) {
			if row.ClassID == clone.ClassID && row.LearnerID == clone.LearnerID &&
				row.IsCurrent(time.Now()) {
				return nil, ErrMembershipExists
			}
		}
	}

	if clone.CreatedAt == "" {
		clone.CreatedAt = now
	}
	clone.UpdatedAt = now
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// Update 局部更新一个任期；角色/状态非法返回对应错误。
func (s *MembershipStore) Update(id string, patch MembershipPatch) (*domain.ClassMembership, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, err := s.col.Get(id)
	if err != nil {
		if errors.Is(err, corestorage.ErrNotFound) {
			return nil, ErrMembershipNotFound
		}
		return nil, err
	}
	updated := *existing

	if patch.Role != nil {
		role := strings.TrimSpace(*patch.Role)
		if !domain.ValidClassRole(role) {
			return nil, ErrInvalidMembershipRole
		}
		updated.Role = role
		// 未显式提供 Duty 时，随角色重置为默认，避免旧角色的越权动作残留。
		if patch.Duty == nil {
			updated.Duty = domain.DefaultDuties(role)
		}
	}
	if patch.Duty != nil {
		updated.Duty = normalizeDuties(*patch.Duty, updated.Role)
	}
	if patch.TermStart != nil {
		updated.TermStart = strings.TrimSpace(*patch.TermStart)
	}
	if patch.TermEnd != nil {
		updated.TermEnd = strings.TrimSpace(*patch.TermEnd)
	}
	if patch.Status != nil {
		status := strings.TrimSpace(*patch.Status)
		if !validMembershipStatus(status) {
			return nil, ErrInvalidMembershipStatus
		}
		updated.Status = status
	}
	updated.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := s.col.Put(id, &updated); err != nil {
		return nil, err
	}
	return &updated, nil
}

// ListByClass 返回某班级的全部任期（含历史），按创建时间/id 稳定排序。
func (s *MembershipStore) ListByClass(classID string) []*domain.ClassMembership {
	rows := make([]*domain.ClassMembership, 0)
	for _, m := range listAll(s.col) {
		if m.ClassID == classID {
			rows = append(rows, m)
		}
	}
	sortMemberships(rows)
	return rows
}

// CurrentForLearner 返回某学员当前在任的全部班级任期。
func (s *MembershipStore) CurrentForLearner(learnerID string, at time.Time) []*domain.ClassMembership {
	rows := make([]*domain.ClassMembership, 0)
	for _, m := range listAll(s.col) {
		if m.LearnerID == learnerID && m.IsCurrent(at) {
			rows = append(rows, m)
		}
	}
	sortMemberships(rows)
	return rows
}

// Authorize 判定某学员当前是否可在某班级执行动作；平台管理员由 handler 先行放行。
func (s *MembershipStore) Authorize(learnerID, classID, action string, at time.Time) bool {
	for _, m := range listAll(s.col) {
		if m.LearnerID == learnerID && m.ClassID == classID && m.Allows(action, at) {
			return true
		}
	}
	return false
}

func validMembershipStatus(status string) bool {
	switch status {
	case domain.MembershipAppointed, domain.MembershipActive,
		domain.MembershipEnded, domain.MembershipRevoked:
		return true
	}
	return false
}

// normalizeDuties 规范化动作域：显式列表去空白/去重；为空时回退角色默认。
func normalizeDuties(duties []string, role string) []string {
	if len(duties) == 0 {
		return domain.DefaultDuties(role)
	}
	seen := make(map[string]struct{}, len(duties))
	out := make([]string, 0, len(duties))
	for _, d := range duties {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		if _, ok := seen[d]; ok {
			continue
		}
		seen[d] = struct{}{}
		out = append(out, d)
	}
	sort.Strings(out)
	if len(out) == 0 {
		return domain.DefaultDuties(role)
	}
	return out
}

func sortMemberships(rows []*domain.ClassMembership) {
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].ClassID != rows[j].ClassID {
			return rows[i].ClassID < rows[j].ClassID
		}
		return rows[i].ID < rows[j].ID
	})
}
