package store

// 快照存储适配器：把旧的整表快照（class.json / lea.json / artifact.json，
// 形如 {"data":{id:实体},"seq":N}）接到 core repo.Collection 的集合面接口上，
// 数据形状与对象键不变；persister 为空时纯内存。

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
	corestorage "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// SnapshotStorage 是 repo.Storage 的持久化适配器：每表一个快照对象，写后全量覆盖。
type SnapshotStorage struct {
	mu        sync.Mutex
	persister Persister
	tables    map[string]*snapshotTable
}

type snapshotTable struct {
	data map[string]json.RawMessage
}

// NewSnapshotStorage 创建快照存储；persister 为空时纯内存（测试/默认）。
func NewSnapshotStorage(persister Persister) *SnapshotStorage {
	return &SnapshotStorage{
		persister: persister,
		tables:    make(map[string]*snapshotTable),
	}
}

// table 取某集合的缓存；首次访问时从 persister 懒加载。调用方须持 s.mu。
func (s *SnapshotStorage) table(collection string) (*snapshotTable, error) {
	if t, ok := s.tables[collection]; ok {
		return t, nil
	}
	t := &snapshotTable{data: make(map[string]json.RawMessage)}
	s.tables[collection] = t
	if s.persister == nil {
		return t, nil
	}
	raw, err := s.persister.Load(collection + ".json")
	if err != nil {
		return nil, fmt.Errorf("store: load %s.json: %w", collection, err)
	}
	if len(raw) == 0 {
		return t, nil
	}
	data, err := DecodeSnapshot(raw)
	if err != nil {
		delete(s.tables, collection)
		return nil, fmt.Errorf("store: parse %s.json: %w", collection, err)
	}
	t.data = data
	return t, nil
}

// DecodeSnapshot 解析快照对象（兼容 {"data":{...},"seq":N} 包装与数组格式）。
func DecodeSnapshot(raw []byte) (map[string]json.RawMessage, error) {
	trimmed := bytesTrimSpace(raw)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var items []json.RawMessage
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, err
		}
		data := make(map[string]json.RawMessage, len(items))
		for _, item := range items {
			id := rawID(item)
			if id == "" {
				return nil, errors.New("entity missing id")
			}
			data[id] = item
		}
		return data, nil
	}
	var wrap struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(trimmed, &wrap); err != nil {
		return nil, err
	}
	if wrap.Data == nil {
		wrap.Data = make(map[string]json.RawMessage)
	}
	return wrap.Data, nil
}

// EncodeSnapshot 编码快照对象，`seq` 按现有记录的数字后缀推导，保持旧快照语义。
func EncodeSnapshot(data map[string]json.RawMessage) ([]byte, error) {
	wrap := struct {
		Data map[string]json.RawMessage `json:"data"`
		Seq  int                        `json:"seq"`
	}{Data: data, Seq: snapshotSeq(data)}
	return json.Marshal(wrap)
}

func bytesTrimSpace(b []byte) []byte {
	return bytes.TrimSpace(b)
}

func rawID(raw []byte) string {
	var m struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &m)
	return m.ID
}

func (s *SnapshotStorage) List(collection string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.table(collection)
	if err != nil {
		return nil, err
	}
	items := make([]json.RawMessage, 0, len(t.data))
	// 按 ID 排序保证输出确定性
	ids := make([]string, 0, len(t.data))
	for id := range t.data {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		items = append(items, t.data[id])
	}
	return json.Marshal(items)
}

func (s *SnapshotStorage) Get(collection, id string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.table(collection)
	if err != nil {
		return nil, err
	}
	raw, ok := t.data[id]
	if !ok {
		return nil, fmt.Errorf("store: %s/%s: %w", collection, id, corestorage.ErrNotFound)
	}
	return raw, nil
}

func (s *SnapshotStorage) Put(collection, id string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.table(collection)
	if err != nil {
		return err
	}
	if !json.Valid(data) {
		return fmt.Errorf("store: %s/%s: 记录不是合法 JSON", collection, id)
	}
	old, had := t.data[id]
	t.data[id] = append([]byte(nil), data...)
	if err := s.persist(collection, t); err != nil {
		if had {
			t.data[id] = old
		} else {
			delete(t.data, id)
		}
		return err
	}
	return nil
}

// PutMany 批量写入同一集合的若干记录并只落盘一次快照；任意写入失败时回滚内存表。
func (s *SnapshotStorage) PutMany(collection string, records map[string][]byte) error {
	if len(records) == 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.table(collection)
	if err != nil {
		return err
	}
	for id, data := range records {
		if !json.Valid(data) {
			return fmt.Errorf("store: %s/%s: 记录不是合法 JSON", collection, id)
		}
	}
	old := make(map[string]json.RawMessage, len(records))
	had := make(map[string]bool, len(records))
	for id, data := range records {
		old[id] = t.data[id]
		_, had[id] = t.data[id]
		t.data[id] = append([]byte(nil), data...)
	}
	if err := s.persist(collection, t); err != nil {
		for id := range records {
			if had[id] {
				t.data[id] = old[id]
			} else {
				delete(t.data, id)
			}
		}
		return err
	}
	return nil
}

func (s *SnapshotStorage) Delete(collection, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.table(collection)
	if err != nil {
		return err
	}
	old, ok := t.data[id]
	if !ok {
		return fmt.Errorf("store: %s/%s: %w", collection, id, corestorage.ErrNotFound)
	}
	delete(t.data, id)
	if err := s.persist(collection, t); err != nil {
		t.data[id] = old
		return err
	}
	return nil
}

func (s *SnapshotStorage) persist(collection string, t *snapshotTable) error {
	if s.persister == nil {
		return nil
	}
	wrap, err := EncodeSnapshot(t.data)
	if err != nil {
		return fmt.Errorf("store: marshal %s: %w", collection, err)
	}
	if err := s.persister.Store(collection+".json", wrap); err != nil {
		return fmt.Errorf("store: persist %s.json: %w", collection, err)
	}
	return nil
}

// snapshotSeq 计算下一个自增号（按现有记录数字后缀 +1），保持旧快照 seq 语义。
func snapshotSeq(data map[string]json.RawMessage) int {
	max := 0
	for id := range data {
		if n, ok := numericSuffix(id); ok && n > max {
			max = n
		}
	}
	return max + 1
}

// ── 供各领域存储复用的小工具 ──

func repoStorage(storages []repo.Storage) repo.Storage {
	if len(storages) > 0 && storages[0] != nil {
		return storages[0]
	}
	return NewSnapshotStorage(nil)
}

func listAll[T any](c *repo.Collection[T]) []*T {
	rows, err := c.List()
	if err != nil || rows == nil {
		return []*T{}
	}
	return rows
}

func getOne[T any](c *repo.Collection[T], id string) (*T, bool) {
	v, err := c.Get(id)
	if err != nil {
		return nil, false
	}
	return v, true
}

func deleteOne[T any](c *repo.Collection[T], id string) bool {
	return c.Delete(id) == nil
}

func nextID[T any](c *repo.Collection[T], prefix string) (string, error) {
	rows, err := c.List()
	if err != nil {
		return "", err
	}
	max := 0
	for _, r := range rows {
		if n, ok := numericSuffix(idOf(r)); ok && n > max {
			max = n
		}
	}
	return fmt.Sprintf("%s-%d", prefix, max+1), nil
}

func idOf[T any](v *T) string {
	raw, _ := json.Marshal(v)
	return rawID(raw)
}

// numericSuffix 提取 ID 的数字后缀（如 "lea-12" → 12）。
func numericSuffix(id string) (int, bool) {
	idx := strings.LastIndex(id, "-")
	if idx < 0 || idx == len(id)-1 {
		return 0, false
	}
	n, err := strconv.Atoi(id[idx+1:])
	if err != nil {
		return 0, false
	}
	return n, true
}
