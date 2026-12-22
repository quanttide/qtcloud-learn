package store

import "os"

// NewPersisterFromEnv 按环境变量选择持久化后端：
// OSS_BUCKET 非空 → OSS；否则 DATA_DIR 非空 → 本地 JSON 文件；都为空 → nil（纯内存）。
// provider 与迁移命令共用同一套选择逻辑，避免部署口径分叉。
func NewPersisterFromEnv() (Persister, error) {
	if bucket := os.Getenv("OSS_BUCKET"); bucket != "" {
		return NewOSSPersister(
			bucket,
			os.Getenv("OSS_ENDPOINT"),
			os.Getenv("OSS_KEY_PREFIX"),
			os.Getenv("ALIYUN_ACCESS_KEY_ID"),
			os.Getenv("ALIYUN_ACCESS_KEY_SECRET"),
		)
	}
	if dataDir := os.Getenv("DATA_DIR"); dataDir != "" {
		return NewFilePersister(dataDir), nil
	}
	return nil, nil
}
