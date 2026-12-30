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
	// ErrGrantNotFound 授权记录不存在（handler 回 404）。
	ErrGrantNotFound = errors.New("class admin grant not found")
	// ErrGrantExists 同一班级同一学员已有有效授权（handler 回 409）。
	ErrGrantExists = errors.New("active class admin grant already exists")
	// ErrGrantAlreadyRevoked 授权已收回（handler 回 409）。
	ErrGrantAlreadyRevoked = errors.New("class admin grant already revoked")
	// ErrGrantInvalid 授权缺少班级或学习者（handler 回 400）。
	ErrGrantInvalid = errors.New("class_id and learner_id required")
)

// GrantStore 是 ClassAdminGrant 的快照集合仓储。
type GrantStore struct {
	mu  sync.Mutex
	col *repo.Collection[domain.ClassAdminGrant]
}

func NewGrantStore(storages ...repo.Storage) *GrantStore {
	return &GrantStore{col: repo.NewCollection[domain.ClassAdminGrant](repoStorage(storages), "admin_grant")}
}

func (s *GrantStore) List() []*domain.ClassAdminGrant { return listAll(s.col) }

func (s *GrantStore) Get(id string) (*domain.ClassAdminGrant, bool) { return getOne(s.col, id) }

// Create 授予班级管理员权限。同一班级同一学员已有有效授权时拒绝；历史收回记录不阻止新建。
func (s *GrantStore) Create(g *domain.ClassAdminGrant) (*domain.ClassAdminGrant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(g.ClassID) == "" || strings.TrimSpace(g.LearnerID) == "" {
		return nil, ErrGrantInvalid
	}
	for _, row := range listAll(s.col) {
		if row.ClassID == g.ClassID && row.LearnerID == g.LearnerID && row.IsActive() {
			return nil, ErrGrantExists
		}
	}
	clone := *g
	now := time.Now().UTC().Format(time.RFC3339)
	if clone.ID == "" {
		id, err := nextID(s.col, "grant")
		if err != nil {
			return nil, err
		}
		clone.ID = id
	} else if _, err := s.col.Get(clone.ID); err == nil {
		return nil, ErrGrantExists
	} else if !errors.Is(err, corestorage.ErrNotFound) {
		return nil, err
	}
	clone.Status = domain.GrantStatusActive
	if clone.GrantedAt == "" {
		clone.GrantedAt = now
	}
	clone.RevokedBy = ""
	clone.RevokedAt = ""
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// Revoke 收回授权：状态改为已收回并记录收回人与时间。
func (s *GrantStore) Revoke(id, revokedBy string) (*domain.ClassAdminGrant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	row, err := s.col.Get(id)
	if err != nil {
		if errors.Is(err, corestorage.ErrNotFound) {
			return nil, ErrGrantNotFound
		}
		return nil, err
	}
	if row.Status == domain.GrantStatusRevoked {
		return nil, ErrGrantAlreadyRevoked
	}
	clone := *row
	clone.Status = domain.GrantStatusRevoked
	clone.RevokedBy = revokedBy
	clone.RevokedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.col.Put(clone.ID, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}

// ListByClass 返回某班的全部授权记录（含已收回），按授予时间排序。
func (s *GrantStore) ListByClass(classID string) []*domain.ClassAdminGrant {
	rows := make([]*domain.ClassAdminGrant, 0)
	for _, g := range listAll(s.col) {
		if g.ClassID == classID {
			rows = append(rows, g)
		}
	}
	sortGrants(rows)
	return rows
}

// ActiveByLearner 返回某学习者当前有效的全部授权。
func (s *GrantStore) ActiveByLearner(learnerID string) []*domain.ClassAdminGrant {
	rows := make([]*domain.ClassAdminGrant, 0)
	for _, g := range listAll(s.col) {
		if g.LearnerID == learnerID && g.IsActive() {
			rows = append(rows, g)
		}
	}
	sortGrants(rows)
	return rows
}

// Authorize 判断某学习者在某班是否有有效班级管理员授权。
func (s *GrantStore) Authorize(learnerID, classID string) bool {
	for _, g := range listAll(s.col) {
		if g.LearnerID == learnerID && g.ClassID == classID && g.IsActive() {
			return true
		}
	}
	return false
}

// ClassIDsForLearner 返回某学习者当前有效授权对应的班级标识（去重，稳定排序）。
func (s *GrantStore) ClassIDsForLearner(learnerID string) []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, g := range s.ActiveByLearner(learnerID) {
		if !seen[g.ClassID] {
			seen[g.ClassID] = true
			out = append(out, g.ClassID)
		}
	}
	sort.Strings(out)
	return out
}

func sortGrants(rows []*domain.ClassAdminGrant) {
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].GrantedAt != rows[j].GrantedAt {
			return rows[i].GrantedAt < rows[j].GrantedAt
		}
		return rows[i].ID < rows[j].ID
	})
}
