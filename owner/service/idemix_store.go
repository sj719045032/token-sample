/*
Copyright IBM Corp. All Rights Reserved.

SPDX-License-Identifier: Apache-2.0
*/

package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hyperledger-labs/fabric-token-sdk/token/services/identity/idemix/crypto"
	"google.golang.org/protobuf/proto"
)

// IdemixConfigStore 使用SQLite内存数据库存储Idemix配置
type IdemixConfigStore struct {
	db *sql.DB
}

// NewIdemixConfigStore 创建Idemix配置存储器（内存模式）
func NewIdemixConfigStore() (*IdemixConfigStore, error) {
	// 使用SQLite内存数据库
	db, err := sql.Open("sqlite", ":memory:?_pragma=journal_mode(WAL)&_pragma=busy_timeout(20000)")
	if err != nil {
		return nil, fmt.Errorf("failed to open SQLite memory database: %w", err)
	}

	// 初始化表结构
	if err := initSQLiteTables(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize tables: %w", err)
	}

	return &IdemixConfigStore{db: db}, nil
}

// initSQLiteTables 初始化SQLite表结构
func initSQLiteTables(db *sql.DB) error {
	schema := `
		CREATE TABLE IF NOT EXISTS idemix_configs (
			user_id TEXT PRIMARY KEY,
			issuer_public_key BLOB NOT NULL,
			config_data BLOB NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_idemix_configs_user_id ON idemix_configs(user_id);
		CREATE INDEX IF NOT EXISTS idx_idemix_configs_updated_at ON idemix_configs(updated_at);
	`

	_, err := db.Exec(schema)
	return err
}

// StoreConfig 存储Idemix配置到数据库
func (s *IdemixConfigStore) StoreConfig(ctx context.Context, userID string, config *crypto.Config) error {
	configBytes, err := proto.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	query := `
		INSERT OR REPLACE INTO idemix_configs (user_id, issuer_public_key, config_data, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
	`

	_, err = s.db.ExecContext(ctx, query, userID, config.Ipk, configBytes)
	if err != nil {
		return fmt.Errorf("failed to store config for user %s: %w", userID, err)
	}

	return nil
}

// LoadConfig 从数据库加载Idemix配置
func (s *IdemixConfigStore) LoadConfig(ctx context.Context, userID string) ([]byte, error) {
	query := `SELECT config_data FROM idemix_configs WHERE user_id = ?`

	var configBytes []byte
	err := s.db.QueryRowContext(ctx, query, userID).Scan(&configBytes)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user %s not pre-registered", userID)
		}
		return nil, fmt.Errorf("failed to load config for user %s: %w", userID, err)
	}

	return configBytes, nil
}

// ConfigExists 检查配置是否存在
func (s *IdemixConfigStore) ConfigExists(ctx context.Context, userID string) (bool, error) {
	query := `SELECT COUNT(*) FROM idemix_configs WHERE user_id = ?`

	var count int
	err := s.db.QueryRowContext(ctx, query, userID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check config existence for user %s: %w", userID, err)
	}

	return count > 0, nil
}

// ListUsers 列出所有已注册的用户
func (s *IdemixConfigStore) ListUsers(ctx context.Context) ([]string, error) {
	query := `SELECT user_id FROM idemix_configs ORDER BY created_at`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []string
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("failed to scan user ID: %w", err)
		}
		users = append(users, userID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	return users, nil
}

// DeleteConfig 删除用户的Idemix配置
func (s *IdemixConfigStore) DeleteConfig(ctx context.Context, userID string) error {
	query := `DELETE FROM idemix_configs WHERE user_id = ?`

	result, err := s.db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete config for user %s: %w", userID, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user %s not found", userID)
	}

	return nil
}

// Close 关闭数据库连接
func (s *IdemixConfigStore) Close() error {
	return s.db.Close()
}

// GetStats 获取存储统计信息
func (s *IdemixConfigStore) GetStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 用户总数
	var userCount int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM idemix_configs").Scan(&userCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get user count: %w", err)
	}
	stats["user_count"] = userCount

	// 数据库大小估算
	var pageCount int
	err = s.db.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pageCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get page count: %w", err)
	}

	var pageSize int
	err = s.db.QueryRowContext(ctx, "PRAGMA page_size").Scan(&pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to get page size: %w", err)
	}

	stats["db_size_bytes"] = pageCount * pageSize

	return stats, nil
}
