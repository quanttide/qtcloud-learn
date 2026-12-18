package store

import (
	"github.com/quanttide/qtcloud-learn-provider/internal/domain"
)

// LearnArtifactStore 保存学生作品。首期只提供读取面，写入面在作品数据接入时再定。
type LearnArtifactStore struct {
	*BaseStore[domain.LearnArtifact]
}

func NewLearnArtifactStore() *LearnArtifactStore {
	return &LearnArtifactStore{BaseStore: NewBaseStore[domain.LearnArtifact]("artifact")}
}
