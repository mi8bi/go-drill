package main

import (
	"context"
	"database/sql"
	"testing"
)

// テスト用のDB初期化ヘルパー関数
func setupTestDB(t *testing.T) (*sql.DB, context.Context) {
	t.Helper()
	ctx := context.Background()

	db, err := initSqlite(ctx)
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}

	if _, err := db.ExecContext(ctx, createUsersSQL); err != nil {
		db.Close()
		t.Fatalf("failed to create table: %v", err)
	}

	// テスト終了時に自動でクローズ
	t.Cleanup(func() {
		db.Close()
	})

	return db, ctx
}

func TestTransferBalance(t *testing.T) {
	db, ctx := setupTestDB(t)

	// 事前データ投入
	id1, err := insertUserSQL(ctx, db, User{Name: "Alice", Balance: 1000})
	if err != nil {
		t.Fatalf("failed to insert user1: %v", err)
	}
	id2, err := insertUserSQL(ctx, db, User{Name: "Bob", Balance: 1000})
	if err != nil {
		t.Fatalf("failed to insert user2: %v", err)
	}

	t.Run("正常系: 送金成功", func(t *testing.T) {
		err := TransferBalance(ctx, db, id1, id2, 200)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		user1, _ := selectUserSQL(ctx, db, id1)
		user2, _ := selectUserSQL(ctx, db, id2)

		if user1.Balance != 800 {
			t.Errorf("user1 balance = %d, want 800", user1.Balance)
		}
		if user2.Balance != 1200 {
			t.Errorf("user2 balance = %d, want 1200", user2.Balance)
		}
	})

	t.Run("異常系: 残高不足のためロールバック", func(t *testing.T) {
		// id1 (現在800) から 2000 送金を試みる
		err := TransferBalance(ctx, db, id1, id2, 2000)
		if err == nil {
			t.Fatal("expected error for insufficient balance, got nil")
		}

		// 残高が送金前の状態（800 / 1200）に保たれているか（ロールバックの確認）
		user1, _ := selectUserSQL(ctx, db, id1)
		user2, _ := selectUserSQL(ctx, db, id2)

		if user1.Balance != 800 {
			t.Errorf("user1 balance after rollback = %d, want 800", user1.Balance)
		}
		if user2.Balance != 1200 {
			t.Errorf("user2 balance after rollback = %d, want 1200", user2.Balance)
		}
	})
}

func TestNullStringHandling(t *testing.T) {
	db, ctx := setupTestDB(t)

	// Bio ありと Bio なし（NULL）のユーザーを作成
	idBioExist, _ := insertUserSQL(ctx, db, User{
		Name: "Alice",
		Bio:  sql.NullString{String: "Go言語学習中", Valid: true},
	})
	idBioNull, _ := insertUserSQL(ctx, db, User{
		Name: "Bob",
		Bio:  sql.NullString{Valid: false},
	})

	t.Run("Bioありユーザーの取得", func(t *testing.T) {
		user, err := selectUserSQL(ctx, db, idBioExist)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !user.Bio.Valid || user.Bio.String != "Go言語学習中" {
			t.Errorf("got bio = %+v, want Valid:true, String:'Go言語学習中'", user.Bio)
		}
	})

	t.Run("Bioなし（NULL）ユーザーの取得", func(t *testing.T) {
		user, err := selectUserSQL(ctx, db, idBioNull)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if user.Bio.Valid {
			t.Errorf("got bio.Valid = true, want false (NULL)")
		}
	})
}
