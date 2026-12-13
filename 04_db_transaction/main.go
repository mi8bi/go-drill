package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

const createUsersSQL = `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	bio TEXT,
	balance INTEGER NOT NULL
);`

// DB (*sql.DB) と トランザクション (*sql.Tx) の両方に対応するインターフェース
type DBExecutor interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type User struct {
	ID      int64
	Name    string
	Bio     sql.NullString
	Balance int
}

func (u *User) String() string {
	bioStr := "<NULL>"
	if u.Bio.Valid {
		bioStr = u.Bio.String
	}
	return fmt.Sprintf("id: %d, name: %s, bio: %s, balance: %d", u.ID, u.Name, bioStr, u.Balance)
}

func initSqlite(ctx context.Context) (*sql.DB, error) {
	sqliteCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		log.Fatalln("sql.Open failed:", err)
		return nil, fmt.Errorf("sql.Open failed: %v", err)
	}

	if err := db.PingContext(sqliteCtx); err != nil {
		log.Fatalln("db.PingContext failed:", err)
		return nil, fmt.Errorf("db.PingContext failed: %v", err)
	}

	return db, nil
}

func insertUserSQL(ctx context.Context, db *sql.DB, user User) (int64, error) {
	res, err := db.ExecContext(
		ctx,
		`INSERT INTO users (name, bio, balance) VALUES (?, ?, ?)`,
		user.Name,
		user.Bio,
		user.Balance,
	)
	if err != nil {
		return -1, fmt.Errorf("insert failed: %v", err)
	}
	lastID, err := res.LastInsertId()
	if err != nil {
		return -1, fmt.Errorf("LastInsertId failed: %v", err)
	}
	return lastID, nil
}

func selectUserSQL(ctx context.Context, exec DBExecutor, id int64) (User, error) {
	var user User
	err := exec.QueryRowContext(
		ctx,
		`SELECT id, name, bio, balance FROM users WHERE id = ?`,
		id,
	).Scan(&user.ID, &user.Name, &user.Bio, &user.Balance)
	if errors.Is(err, sql.ErrNoRows) {
		return user, fmt.Errorf("users not found: %w", err)
	} else if err != nil {
		return user, fmt.Errorf("query row failed: %w", err)
	} else {
		log.Printf("fetched single: %+v\n", user)
	}
	return user, nil
}

func TransferBalance(ctx context.Context, db *sql.DB, fromID, toID int64, amount int) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// 1. 送金元の残高チェック
	// ★ selectUserSQL に tx を渡して安全に再利用！
	fromUser, err := selectUserSQL(ctx, tx, fromID)
	if err != nil {
		return fmt.Errorf("failed to fetch sender: %w", err)
	}
	if fromUser.Balance < amount {
		return errors.New("insufficient balance")
	}

	// 2. 送金元の残高減額
	_, err = tx.ExecContext(ctx, "UPDATE users SET balance = balance - ? WHERE id = ?", amount, fromID)
	if err != nil {
		return fmt.Errorf("failed to deduct balance: %w", err)
	}

	// 3. 送金先の残高加算
	_, err = tx.ExecContext(ctx, "UPDATE users SET balance = balance + ? WHERE id = ?", amount, toID)
	if err != nil {
		return fmt.Errorf("failed to add balance: %w", err)
	}

	// 4. トランザクション確定
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}
	return nil
}

func main() {
	ctx := context.Background()
	db, err := initSqlite(ctx)
	if err != nil {
		log.Fatalln("initSqlite Error:", err)
		return
	}
	defer db.Close()

	if _, err := db.ExecContext(ctx, createUsersSQL); err != nil {
		log.Fatalf("create table failed: %v", err)
		return
	}

	// ユーザー1: Bioあり
	id1, _ := insertUserSQL(ctx, db, User{
		Name:    "Alice",
		Bio:     sql.NullString{String: "Goエンジニア", Valid: true},
		Balance: 1000,
	})

	// ユーザー2: Bioなし (NULL)
	id2, _ := insertUserSQL(ctx, db, User{
		Name:    "Bob",
		Bio:     sql.NullString{Valid: false},
		Balance: 1000,
	})
	TransferBalance(ctx, db, id1, id2, 200)
	TransferBalance(ctx, db, id1, id2, 2000)
	for _, id := range []int64{id1, id2} {
		if user, err := selectUserSQL(ctx, db, id); err != nil {
			log.Println(err)
		} else {
			log.Println(user.String())
		}
	}
}
