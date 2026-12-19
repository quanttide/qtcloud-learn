package store

// 快照持久化后端：文件（本地 dev / 测试）与 OSS（生产 FC 容器——实例临时盘不持久）。

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// Persister 快照读写后端（文件 / OSS）。key 为 store 专属（如 applications.json）。
type Persister interface {
	Load(key string) ([]byte, error)
	Store(key string, data []byte) error
}

// PrefixLister 是可选能力：按前缀列举对象键（报名按一条一对象存储时需要）。
type PrefixLister interface {
	List(prefix string) ([]string, error)
}

// FilePersister 本地文件后端（原子写：临时文件 + rename）。
type FilePersister struct {
	dir string
}

func NewFilePersister(dir string) *FilePersister {
	return &FilePersister{dir: dir}
}

func (p *FilePersister) Load(key string) ([]byte, error) {
	raw, err := os.ReadFile(filepath.Join(p.dir, key))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return raw, nil
}

func (p *FilePersister) Store(key string, data []byte) error {
	path := filepath.Join(p.dir, key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// List 枚举本地目录下以 prefix 开头的文件键（相对路径，使用 / 分隔）。
func (p *FilePersister) List(prefix string) ([]string, error) {
	var keys []string
	err := filepath.WalkDir(p.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(p.dir, path)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return keys, nil
}

// OSSPersister OSS 对象存储后端（生产：FC 容器实例盘在重建后丢失，数据存 OSS 跨实例/发版不丢）。
type OSSPersister struct {
	bucket    *oss.Bucket
	keyPrefix string
}

// NewOSSPersister 创建 OSS 后端。
// 凭证走 FC 运行时环境变量（ALIYUN_ACCESS_KEY_ID / ALIYUN_ACCESS_KEY_SECRET，
// 与 CI 同一组 RAM 凭证；生产建议独立 RAM 角色）。
func NewOSSPersister(bucketName, endpoint, keyPrefix, accessKeyID, accessKeySecret string) (*OSSPersister, error) {
	client, err := oss.New(endpoint, accessKeyID, accessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("oss client: %w", err)
	}
	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("oss bucket %s: %w", bucketName, err)
	}
	return &OSSPersister{bucket: bucket, keyPrefix: keyPrefix}, nil
}

func (p *OSSPersister) Load(key string) ([]byte, error) {
	raw, err := p.bucket.GetObject(p.keyPrefix + key)
	if err != nil {
		var ossErr oss.ServiceError
		if errors.As(err, &ossErr) && ossErr.StatusCode == 404 {
			return nil, nil
		}
		return nil, err
	}
	defer raw.Close()
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(raw); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (p *OSSPersister) Store(key string, data []byte) error {
	return p.bucket.PutObject(p.keyPrefix+key, bytes.NewReader(data), oss.ContentType("application/json"))
}

// List 枚举 OSS 上以 prefix 开头的对象键（去掉 keyPrefix）。
func (p *OSSPersister) List(prefix string) ([]string, error) {
	var keys []string
	marker := ""
	for {
		result, err := p.bucket.ListObjects(oss.Prefix(p.keyPrefix+prefix), oss.Marker(marker), oss.MaxKeys(1000))
		if err != nil {
			return nil, err
		}
		for _, obj := range result.Objects {
			key := strings.TrimPrefix(obj.Key, p.keyPrefix)
			if strings.HasPrefix(key, prefix) {
				keys = append(keys, key)
			}
		}
		if !result.IsTruncated {
			break
		}
		if result.NextMarker != "" {
			marker = result.NextMarker
		} else if len(result.Objects) > 0 {
			marker = result.Objects[len(result.Objects)-1].Key
		} else {
			break
		}
	}
	return keys, nil
}
